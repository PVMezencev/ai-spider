// Package storage — хранилища spider-go: PostgreSQL, ClickHouse, S3.
package storage

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"spider-go/internal/core"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Postgres — пул подключений к PostgreSQL.
type Postgres struct {
	pool *pgxpool.Pool
}

// NewPostgres создаёт пул подключений и ждёт, пока БД примет соединения.
func NewPostgres(ctx context.Context, dsn string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("storage: postgres connect: %w", err)
	}
	p := &Postgres{pool: pool}
	if err := p.waitReady(ctx, 30*time.Second); err != nil {
		pool.Close()
		return nil, err
	}
	return p, nil
}

// waitReady опрашивает БД до готовности (pgxpool подключается лениво).
func (p *Postgres) waitReady(ctx context.Context, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		if err := p.pool.Ping(ctx); err == nil {
			return nil
		} else {
			lastErr = err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	return fmt.Errorf("storage: postgres not ready: %w", lastErr)
}

// Ping проверяет живое подключение.
func (p *Postgres) Ping(ctx context.Context) error {
	if err := p.pool.Ping(ctx); err != nil {
		return fmt.Errorf("storage: postgres ping: %w", err)
	}
	return nil
}

// Migrate применяет SQL-миграции из migrations/ по порядку имён.
// Вызывается явно при старте приложения (после NewPostgres).
func (p *Postgres) Migrate(ctx context.Context) error {
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("storage: read migrations: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		sql, err := migrationsFS.ReadFile(filepath.Join("migrations", name))
		if err != nil {
			return fmt.Errorf("storage: read %s: %w", name, err)
		}
		if _, err := p.pool.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("storage: apply %s: %w", name, err)
		}
		slog.Info("migration applied", "file", name)
	}
	return nil
}

// Close закрывает пул подключений.
func (p *Postgres) Close() { p.pool.Close() }

// PushJob сохраняет новую задачу и возвращает её ID.
func (p *Postgres) PushJob(ctx context.Context, job core.Job) (int64, error) {
	row := p.pool.QueryRow(ctx,
		`INSERT INTO jobs (source, url, page, options, status, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		job.Source, job.URL, job.Page, job.Options, string(job.Status), job.CreatedAt,
	)
	var id int64
	if err := row.Scan(&id); err != nil {
		return 0, fmt.Errorf("storage: push job: %w", err)
	}
	return id, nil
}

// UpdateJobStatus обновляет статус задачи.
func (p *Postgres) UpdateJobStatus(ctx context.Context, id int64, status core.JobStatus, errMsg string) error {
	tag, err := p.pool.Exec(ctx,
		`UPDATE jobs SET status = $2, finished_at = now(), error = $3 WHERE id = $1`,
		id, string(status), errMsg,
	)
	if err != nil {
		return fmt.Errorf("storage: update job %d: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("storage: job %d not found", id)
	}
	return nil
}

// GetJob возвращает задачу по ID.
func (p *Postgres) GetJob(ctx context.Context, id int64) (core.Job, error) {
	var (
		job   core.Job
		opts  []byte
		fin   any
		errStr any
	)
	err := p.pool.QueryRow(ctx,
		`SELECT id, source, url, page, options, status, created_at, finished_at, error
		 FROM jobs WHERE id = $1`, id,
	).Scan(&job.ID, &job.Source, &job.URL, &job.Page, &opts, &job.Status, &job.CreatedAt, &fin, &errStr)
	if err != nil {
		return job, fmt.Errorf("storage: get job %d: %w", id, err)
	}
	if len(opts) > 0 {
		_ = json.Unmarshal(opts, &job.Options)
	}
	if t, ok := fin.(time.Time); ok && !t.IsZero() {
		job.FinishedAt = &t
	}
	if s, ok := errStr.(string); ok {
		job.Error = s
	}
	return job, nil
}

// ListPendingJobs возвращает pending-задачи в порядке создания.
func (p *Postgres) ListPendingJobs(ctx context.Context, limit int) ([]core.Job, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT id, source, url, page, options, created_at
		 FROM jobs WHERE status = 'pending'
		 ORDER BY id LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("storage: list pending: %w", err)
	}
	defer rows.Close()

	var jobs []core.Job
	for rows.Next() {
		var (
			job   core.Job
			opts  []byte
		)
		if err := rows.Scan(&job.ID, &job.Source, &job.URL, &job.Page, &opts, &job.CreatedAt); err != nil {
			return nil, fmt.Errorf("storage: scan job: %w", err)
		}
		job.Status = core.JobPending
		if len(opts) > 0 {
			var m map[string]any
			if err := json.Unmarshal(opts, &m); err == nil {
				job.Options = m
			}
		}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}

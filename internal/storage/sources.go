package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// Source — запись об источнике.
type Source struct {
	Name          string
	Config        map[string]any
	Schedule      string
	Enabled       bool
	LastFetchedAt *time.Time
}

// UpsertSource создаёт или обновляет источник.
func (p *Postgres) UpsertSource(ctx context.Context, s Source) error {
	cfg, err := json.Marshal(s.Config)
	if err != nil {
		return fmt.Errorf("storage: marshal source config: %w", err)
	}
	var schedule any
	if s.Schedule != "" {
		schedule = s.Schedule
	}
	_, err = p.pool.Exec(ctx,
		`INSERT INTO sources (name, config, schedule, enabled)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (name) DO UPDATE
		   SET config = EXCLUDED.config,
		       schedule = EXCLUDED.schedule,
		       enabled = EXCLUDED.enabled`,
		s.Name, cfg, schedule, s.Enabled,
	)
	if err != nil {
		return fmt.Errorf("storage: upsert source %s: %w", s.Name, err)
	}
	return nil
}

// GetSource возвращает источник по имени.
func (p *Postgres) GetSource(ctx context.Context, name string) (Source, error) {
	var (
		s       Source
		cfg     []byte
		sched   any
		fetched any
	)
	err := p.pool.QueryRow(ctx,
		`SELECT name, config, schedule, enabled, last_fetched_at FROM sources WHERE name = $1`,
		name,
	).Scan(&s.Name, &cfg, &sched, &s.Enabled, &fetched)
	if err != nil {
		return s, fmt.Errorf("storage: get source %s: %w", name, err)
	}
	s.Schedule, _ = sched.(string)
	if t, ok := fetched.(time.Time); ok && !t.IsZero() {
		s.LastFetchedAt = &t
	}
	if len(cfg) > 0 {
		if err := json.Unmarshal(cfg, &s.Config); err != nil {
			return s, fmt.Errorf("storage: unmarshal source config: %w", err)
		}
	}
	return s, nil
}

// ListSources возвращает все источники в порядке имён.
func (p *Postgres) ListSources(ctx context.Context) ([]Source, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT name, config, schedule, enabled, last_fetched_at FROM sources ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("storage: list sources: %w", err)
	}
	defer rows.Close()

	var out []Source
	for rows.Next() {
		var (
			s       Source
			cfg     []byte
			sched   any
			fetched any
		)
		if err := rows.Scan(&s.Name, &cfg, &sched, &s.Enabled, &fetched); err != nil {
			return nil, fmt.Errorf("storage: scan source: %w", err)
		}
		s.Schedule, _ = sched.(string)
		if t, ok := fetched.(time.Time); ok && !t.IsZero() {
			s.LastFetchedAt = &t
		}
		if len(cfg) > 0 {
			_ = json.Unmarshal(cfg, &s.Config)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// SetSourceLastFetched обновляет метку времени последней выборки.
func (p *Postgres) SetSourceLastFetched(ctx context.Context, name string, at time.Time) error {
	tag, err := p.pool.Exec(ctx,
		`UPDATE sources SET last_fetched_at = $2 WHERE name = $1`, name, at)
	if err != nil {
		return fmt.Errorf("storage: set last_fetched %s: %w", name, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("storage: source %s not found", name)
	}
	return nil
}

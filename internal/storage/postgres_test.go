package storage

import (
	"context"
	"testing"

	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"spider-go/internal/core"
)

// withPostgres поднимает PostgreSQL через testcontainers и передаёт DSN.
func withPostgres(t *testing.T, fn func(ctx context.Context, dsn string)) {
	t.Parallel()
	ctx := context.Background()

	container, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("spider"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("spider"),
	)
	if err != nil {
		t.Skipf("testcontainers unavailable: %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(ctx) })

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}

	fn(ctx, dsn)
}

func TestPostgresMigrateAndCRUD(t *testing.T) {
	withPostgres(t, func(ctx context.Context, dsn string) {
		pg, err := NewPostgres(ctx, dsn)
		if err != nil {
			t.Fatalf("NewPostgres: %v", err)
		}
		defer pg.Close()
		if err := pg.Migrate(ctx); err != nil {
			t.Fatalf("Migrate: %v", err)
		}

		job := core.NewJob("echo", "https://example.com/1", 0, map[string]any{"k": "v"})
		id, err := pg.PushJob(ctx, job)
		if err != nil {
			t.Fatalf("PushJob: %v", err)
		}
		if id <= 0 {
			t.Fatalf("bad id: %d", id)
		}

		pending, err := pg.ListPendingJobs(ctx, 10)
		if err != nil {
			t.Fatalf("ListPendingJobs: %v", err)
		}
		if len(pending) != 1 || pending[0].ID != id || pending[0].URL != job.URL {
			t.Fatalf("unexpected pending: %+v", pending)
		}

		if err := pg.UpdateJobStatus(ctx, id, core.JobDone, ""); err != nil {
			t.Fatalf("UpdateJobStatus: %v", err)
		}
		pending, err = pg.ListPendingJobs(ctx, 10)
		if err != nil {
			t.Fatalf("ListPendingJobs after update: %v", err)
		}
		if len(pending) != 0 {
			t.Fatalf("job still pending after done: %+v", pending)
		}
	})
}

func TestPostgresRestoreAfterRestart(t *testing.T) {
	withPostgres(t, func(ctx context.Context, dsn string) {
		// Первый "процесс": пушим задачи.
		pg1, err := NewPostgres(ctx, dsn)
		if err != nil {
			t.Fatalf("NewPostgres #1: %v", err)
		}
		if err := pg1.Migrate(ctx); err != nil {
			t.Fatalf("Migrate #1: %v", err)
		}
		for i := 0; i < 3; i++ {
			if _, err := pg1.PushJob(ctx, core.NewJob("echo", "https://example.com/x", i, nil)); err != nil {
				t.Fatalf("PushJob: %v", err)
			}
		}
		pg1.Close()

		// Второй "процесс": pending-задачи восстановлены.
		pg2, err := NewPostgres(ctx, dsn)
		if err != nil {
			t.Fatalf("NewPostgres #2: %v", err)
		}
		defer pg2.Close()
		if err := pg2.Migrate(ctx); err != nil {
			t.Fatalf("Migrate #2: %v", err)
		}
		pending, err := pg2.ListPendingJobs(ctx, 10)
		if err != nil {
			t.Fatalf("ListPendingJobs: %v", err)
		}
		if len(pending) != 3 {
			t.Fatalf("expected 3 restored jobs, got %d", len(pending))
		}
	})
}

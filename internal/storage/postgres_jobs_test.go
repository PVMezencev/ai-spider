package storage

import (
	"context"
	"testing"
	"time"

	"spider-go/internal/core"
)

func TestPostgresJobLifecycle(t *testing.T) {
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

		// pending → running.
		if err := pg.UpdateJobStatus(ctx, id, core.JobRunning, ""); err != nil {
			t.Fatalf("UpdateJobStatus running: %v", err)
		}
		// running → done с временами.
		if err := pg.UpdateJobStatus(ctx, id, core.JobDone, ""); err != nil {
			t.Fatalf("UpdateJobStatus done: %v", err)
		}

		got, err := pg.GetJob(ctx, id)
		if err != nil {
			t.Fatalf("GetJob: %v", err)
		}
		if got.Status != core.JobDone {
			t.Fatalf("status = %s, want done", got.Status)
		}
		if got.FinishedAt == nil || got.CreatedAt.IsZero() {
			t.Fatalf("times not set: %+v", got)
		}
		if !got.FinishedAt.After(got.CreatedAt.Add(-time.Second)) {
			t.Fatal("finished_at must be >= created_at")
		}
		if got.Options["k"] != "v" {
			t.Fatalf("options lost: %v", got.Options)
		}

		// failed с ошибкой.
		id2, _ := pg.PushJob(ctx, core.NewJob("echo", "https://example.com/2", 0, nil))
		if err := pg.UpdateJobStatus(ctx, id2, core.JobFailed, "boom"); err != nil {
			t.Fatalf("UpdateJobStatus failed: %v", err)
		}
		got2, _ := pg.GetJob(ctx, id2)
		if got2.Status != core.JobFailed || got2.Error != "boom" {
			t.Fatalf("unexpected failed job: %+v", got2)
		}

		// Неизвестный id.
		if err := pg.UpdateJobStatus(ctx, 999999, core.JobDone, ""); err == nil {
			t.Fatal("expected error for unknown job id")
		}
	})
}

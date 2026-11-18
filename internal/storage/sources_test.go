package storage

import (
	"context"
	"testing"
	"time"
)

func TestPostgresSourcesCRUD(t *testing.T) {
	withPostgres(t, func(ctx context.Context, dsn string) {
		pg, err := NewPostgres(ctx, dsn)
		if err != nil {
			t.Fatalf("NewPostgres: %v", err)
		}
		defer pg.Close()
		if err := pg.Migrate(ctx); err != nil {
			t.Fatalf("Migrate: %v", err)
		}

		src := Source{
			Name:     "echo",
			Config:   map[string]any{"rps": 2},
			Schedule: "0 4 * * *",
			Enabled:  true,
		}
		if err := pg.UpsertSource(ctx, src); err != nil {
			t.Fatalf("UpsertSource: %v", err)
		}

		got, err := pg.GetSource(ctx, "echo")
		if err != nil {
			t.Fatalf("GetSource: %v", err)
		}
		if got.Name != "echo" || got.Schedule != "0 4 * * *" || !got.Enabled {
			t.Fatalf("unexpected source: %+v", got)
		}
		if got.Config["rps"] != float64(2) {
			t.Fatalf("config lost: %v", got.Config)
		}

		// Upsert обновляет существующую запись.
		src.Enabled = false
		src.Schedule = "0 5 * * *"
		if err := pg.UpsertSource(ctx, src); err != nil {
			t.Fatalf("UpsertSource #2: %v", err)
		}
		got, _ = pg.GetSource(ctx, "echo")
		if got.Enabled || got.Schedule != "0 5 * * *" {
			t.Fatalf("upsert did not update: %+v", got)
		}

		// ListSources.
		_ = pg.UpsertSource(ctx, Source{Name: "avito", Enabled: true})
		list, err := pg.ListSources(ctx)
		if err != nil {
			t.Fatalf("ListSources: %v", err)
		}
		if len(list) != 2 || list[0].Name != "avito" || list[1].Name != "echo" {
			t.Fatalf("unexpected list: %+v", list)
		}

		// LastFetched.
		at := time.Now().UTC()
		if err := pg.SetSourceLastFetched(ctx, "echo", at); err != nil {
			t.Fatalf("SetSourceLastFetched: %v", err)
		}
		got, _ = pg.GetSource(ctx, "echo")
		if got.LastFetchedAt == nil {
			t.Fatal("last_fetched_at not set")
		}
		if err := pg.SetSourceLastFetched(ctx, "nosuch", at); err == nil {
			t.Fatal("expected error for unknown source")
		}

		// Неизвестный источник.
		if _, err := pg.GetSource(ctx, "nosuch"); err == nil {
			t.Fatal("expected error for missing source")
		}
	})
}

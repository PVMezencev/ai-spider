package storage

import (
	"context"
	"testing"
	"time"

	tcch "github.com/testcontainers/testcontainers-go/modules/clickhouse"

	"spider-go/internal/core"
)

func withClickHouse(t *testing.T, fn func(ctx context.Context, dsn string)) {
	t.Parallel()
	ctx := context.Background()

	container, err := tcch.Run(ctx, "clickhouse/clickhouse-server:24.8-alpine")
	if err != nil {
		t.Skipf("testcontainers unavailable: %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(ctx) })

	dsn, err := container.ConnectionString(ctx)
	if err != nil {
		t.Fatal(err)
	}
	fn(ctx, dsn)
}

func TestClickHouseSchemaAndInsert(t *testing.T) {
	withClickHouse(t, func(ctx context.Context, dsn string) {
		ch, err := NewClickHouse(ctx, dsn, nil)
		if err != nil {
			t.Fatalf("NewClickHouse: %v", err)
		}
		defer ch.Close()

		items := make([]core.Item, 0, 100)
		for i := 0; i < 100; i++ {
			items = append(items, core.NewItem(
				"echo", "page", string(rune('a'+i%26))+string(rune('0'+i/26)),
				"https://example.com/"+string(rune('a'+i%26)),
				map[string]any{"n": i},
			))
		}
		if err := ch.InsertItems(ctx, items); err != nil {
			t.Fatalf("InsertItems: %v", err)
		}

		count, err := ch.CountItems(ctx, "echo")
		if err != nil {
			t.Fatalf("CountItems: %v", err)
		}
		if count != 100 {
			t.Fatalf("count = %d, want 100", count)
		}
	})
}

func TestClickHouseBatchSizes(t *testing.T) {
	withClickHouse(t, func(ctx context.Context, dsn string) {
		ch, err := NewClickHouse(ctx, dsn, nil)
		if err != nil {
			t.Fatalf("NewClickHouse: %v", err)
		}
		defer ch.Close()

		// 10k элементов — проверка производительности batch-вставки.
		items := make([]core.Item, 0, 10000)
		for i := 0; i < 10000; i++ {
			items = append(items, core.NewItem(
				"big", "row", string(rune('a'+i%26))+string(rune('0'+i/26))+string(rune('0'+(i/26)%26)),
				"https://example.com/x",
				map[string]any{"i": i},
			))
		}
		start := time.Now()
		if err := ch.InsertItems(ctx, items); err != nil {
			t.Fatalf("InsertItems 10k: %v", err)
		}
		t.Logf("10k insert took %v", time.Since(start))

		count, err := ch.CountItems(ctx, "big")
		if err != nil {
			t.Fatalf("CountItems: %v", err)
		}
		if count != 10000 {
			t.Fatalf("count = %d, want 10000", count)
		}
	})
}

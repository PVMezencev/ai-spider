package storage

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"spider-go/internal/core"
	"spider-go/internal/core/steps"
	"spider-go/internal/httpclient"
	echo "spider-go/parsers/echo"
)

// TestE2EPipelineToClickHouse — полный цикл:
// httptest-сервер → echo-парсер → scheduler → pipeline (validate, normalize, dedupe, store) → ClickHouse.
func TestE2EPipelineToClickHouse(t *testing.T) {
	withClickHouse(t, func(ctx context.Context, dsn string) {
		// Тестовый сайт.
		mux := http.NewServeMux()
		for i := 1; i <= 3; i++ {
			path := "/e" + string(rune('0'+i))
			mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, "<html><body>e2e content</body></html>")
			})
		}
		srv := httptest.NewServer(mux)
		defer srv.Close()

		// Store → ClickHouse.
		store, err := NewCHItemStore(ctx, dsn)
		if err != nil {
			t.Fatalf("NewCHItemStore: %v", err)
		}
		defer store.Close()

		// Pipeline: validate → normalize → dedupe → store.
		pipeline := core.NewPipeline(nil,
			steps.Validate(steps.ValidateOptions{}),
			steps.Normalize(steps.NormalizeOptions{}),
			steps.Dedupe(steps.DedupeOptions{}),
			steps.Store(store),
		)

		var sinkMu sync.Mutex
		var stored int
		sink := func(ctx context.Context, items []core.Item) {
			res := pipeline.Process(ctx, items)
			sinkMu.Lock()
			stored += res.Stored
			sinkMu.Unlock()
		}

		parser := echo.NewWithClient(httpclient.New(httpclient.Options{Timeout: 5 * time.Second}))
		sched := core.NewScheduler(core.SchedulerOptions{
			Workers:     2,
			TaskTimeout: 5 * time.Second,
			Sink:        sink,
		})
		parsers := map[string]core.Parser{"echo": parser}

		runCtx, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() {
			sched.Run(runCtx, parsers)
			close(done)
		}()

		urls := []string{srv.URL + "/e1", srv.URL + "/e2", srv.URL + "/e3"}
		if err := sched.Submit(runCtx, "echo", urls); err != nil {
			t.Fatalf("Submit: %v", err)
		}

		deadline := time.Now().Add(10 * time.Second)
		for {
			sinkMu.Lock()
			n := stored
			sinkMu.Unlock()
			if n == 3 || time.Now().After(deadline) {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		cancel()
		<-done

		if err := store.Flush(ctx); err != nil {
			t.Fatalf("Flush: %v", err)
		}

		sinkMu.Lock()
		storedN := stored
		sinkMu.Unlock()
		if storedN != 3 {
			t.Fatalf("pipeline stored %d, want 3", storedN)
		}

		ch, err := NewClickHouse(ctx, dsn, nil)
		if err != nil {
			t.Fatalf("NewClickHouse: %v", err)
		}
		defer ch.Close()
		count, err := ch.CountItems(ctx, "echo")
		if err != nil {
			t.Fatalf("CountItems: %v", err)
		}
		if count != 3 {
			t.Fatalf("clickhouse count = %d, want 3", count)
		}
	})
}

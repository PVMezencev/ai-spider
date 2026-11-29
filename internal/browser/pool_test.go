package browser

import (
	"context"
	"testing"
	"time"
)

func TestPoolCreateClose(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{Headless: true})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	pool, err := NewPool(ctx, b, 2)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	if pool.Size() != 2 {
		t.Fatalf("expected size 2, got %d", pool.Size())
	}
	if pool.FreeCount() != 2 {
		t.Fatalf("expected 2 free, got %d", pool.FreeCount())
	}
}

func TestPoolAcquireRelease(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{Headless: true})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	pool, err := NewPool(ctx, b, 2)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	page, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	if page == nil {
		t.Fatal("expected page, got nil")
	}
	pool.Release(page)

	if pool.FreeCount() != 2 {
		t.Fatalf("expected 2 free after release, got %d", pool.FreeCount())
	}
}

func TestPoolFetch(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{Headless: true})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	pool, err := NewPool(ctx, b, 1)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	// Открываем about:blank.
	page, err := pool.Fetch(ctx, "about:blank", FetchOpts{
		Timeout: 10 * time.Second,
	})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	defer pool.Release(page)

	html, err := page.HTML()
	if err != nil {
		t.Fatalf("HTML: %v", err)
	}
	if html == "" {
		t.Fatal("expected non-empty HTML")
	}
}

func TestPoolParallelFetch(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{Headless: true})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	pool, err := NewPool(ctx, b, 2)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	// 2 параллельных Fetch.
	done := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() {
			page, err := pool.Fetch(ctx, "about:blank", FetchOpts{
				Timeout: 10 * time.Second,
			})
			if err != nil {
				done <- err
				return
			}
			pool.Release(page)
			done <- nil
		}()
	}

	for i := 0; i < 2; i++ {
		if err := <-done; err != nil {
			t.Fatalf("parallel fetch: %v", err)
		}
	}
}

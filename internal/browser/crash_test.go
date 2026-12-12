package browser

import (
	"context"
	"sync"
	"testing"
	"time"
)

// TestPoolCrashRestart — симуляция краха браузера: следующий Fetch рестартит браузер.
// Крах эмулируется через b.Close() (IsConnected → false), что эквивалентно
// потере соединения с chromium; внешний kill процессов в тесте не используется.
func TestPoolCrashRestart(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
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

	if !b.IsConnected() {
		t.Fatal("browser should be connected initially")
	}

	// Симулируем крах: закрываем браузер.
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if b.IsConnected() {
		t.Fatal("browser should be disconnected after Close")
	}

	// Следующий Fetch должен рестартнуть браузер и отработать.
	page, err := pool.Fetch(ctx, "about:blank", FetchOpts{Timeout: 15 * time.Second})
	if err != nil {
		t.Fatalf("Fetch after crash: %v", err)
	}
	pool.Release(page)

	if pool.Restarts() != 1 {
		t.Fatalf("expected 1 restart, got %d", pool.Restarts())
	}

	// Ещё один Fetch — пул работает без повторного рестарта.
	page2, err := pool.Fetch(ctx, "about:blank", FetchOpts{Timeout: 15 * time.Second})
	if err != nil {
		t.Fatalf("second Fetch after crash: %v", err)
	}
	pool.Release(page2)

	if pool.Restarts() != 1 {
		t.Fatalf("expected still 1 restart, got %d", pool.Restarts())
	}
}

// TestPoolCrashRestartConcurrent — несколько горутинок одновременно обнаруживают крах:
// рестарт ровно один, все Fetch отрабатывают.
func TestPoolCrashRestartConcurrent(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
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

	if !b.IsConnected() {
		t.Fatal("browser should be connected initially")
	}

	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// 2 параллельных Fetch — оба должны отработать, рестарт ровно один.
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			page, err := pool.Fetch(ctx, "about:blank", FetchOpts{Timeout: 20 * time.Second})
			if err != nil {
				errs <- err
				return
			}
			pool.Release(page)
			errs <- nil
		}()
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent fetch after crash: %v", err)
		}
	}

	if pool.Restarts() != 1 {
		t.Fatalf("expected exactly 1 restart, got %d", pool.Restarts())
	}
}

// TestFetchCancelContext — Fetch отменён контекстом, страница возвращается в пул.
func TestFetchCancelContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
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

	// Поддомен с очень маленьким таймаутом.
	ctxShort, cancelShort := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancelShort()

	_, err = pool.Fetch(ctxShort, "https://nonexistent.invalid/very-slow-path", FetchOpts{
		Timeout: 30 * time.Second, // сам таймаут большой, но контекст отменяется
	})
	if err == nil {
		t.Fatal("expected error from cancelled context")
	}

	// Страница должна быть в пуле.
	if pool.FreeCount() != 1 {
		t.Fatalf("expected 1 free page, got %d", pool.FreeCount())
	}
}

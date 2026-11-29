package python

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestPoolAcquireRelease(t *testing.T) {
	ctx := context.Background()
	pool, err := NewPool(ctx, PoolOptions{
		Size:      2,
		Process:   ProcessOptions{Script: testScript(t)},
		AutoStart: true,
	})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	if pool.Size() != 2 {
		t.Fatalf("expected size 2, got %d", pool.Size())
	}

	proc, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	if !proc.Alive() {
		t.Fatal("acquired process is dead")
	}
	pool.Release(proc)

	if pool.FreeCount() != 2 {
		t.Fatalf("expected 2 free, got %d", pool.FreeCount())
	}
}

func TestPoolParallelCalls(t *testing.T) {
	ctx := context.Background()
	pool, err := NewPool(ctx, PoolOptions{
		Size:      3,
		Process:   ProcessOptions{Script: testScript(t)},
		AutoStart: true,
	})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	const n = 10
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			proc, err := pool.Acquire(ctx)
			if err != nil {
				errs <- fmt.Errorf("acquire: %w", err)
				return
			}
			resp, err := proc.Call(ctx, Request{Call: "math.add", Args: map[string]any{"a": i, "b": 1}})
			pool.Release(proc)
			if err != nil {
				errs <- fmt.Errorf("call: %w", err)
				return
			}
			if resp.IsError() {
				errs <- fmt.Errorf("call error: %s", resp.Error)
				return
			}
			if resp.Result != float64(i+1) {
				errs <- fmt.Errorf("bad result: got %v want %d", resp.Result, i+1)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}

func TestPoolDeadProcessRestart(t *testing.T) {
	ctx := context.Background()
	pool, err := NewPool(ctx, PoolOptions{
		Size:      1,
		Process:   ProcessOptions{Script: testScript(t)},
		AutoStart: true,
	})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	// Берём процесс и убиваем его.
	proc, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	proc.Terminate()
	time.Sleep(150 * time.Millisecond) // даём детекту смерти сработать
	pool.Release(proc)                 // Release должен запустить рестарт

	// Ждём, пока рестарт завершится и новый процесс ответит.
	var got *Process
	var callErr error
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		got, callErr = pool.Acquire(ctx)
		if callErr != nil {
			time.Sleep(100 * time.Millisecond)
			continue
		}
		resp, err := got.Call(ctx, Request{Call: "echo.echo", Args: map[string]any{"ok": true}})
		pool.Release(got)
		if err != nil || resp.IsError() {
			time.Sleep(100 * time.Millisecond)
			callErr = err
			continue
		}
		break
	}
	if callErr != nil {
		t.Fatalf("call after restart: %v", callErr)
	}
	if got == proc {
		t.Fatal("expected a new process after restart, got the same dead one")
	}
}

func TestPoolClosed(t *testing.T) {
	ctx := context.Background()
	pool, err := NewPool(ctx, PoolOptions{
		Size:      1,
		Process:   ProcessOptions{Script: testScript(t)},
		AutoStart: true,
	})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	if err := pool.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := pool.Acquire(ctx); err == nil {
		t.Fatal("expected error after Close")
	}
}

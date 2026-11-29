package python

import (
	"context"
	"errors"
	"testing"
	"time"
)

// T5.6: таймаут вызова → kill процесса, пул восстанавливается.

func TestCallFuncTimeoutKillsAndRestarts(t *testing.T) {
	pool := newTestPool(t, 1)
	ctx := context.Background()

	// Скрипт зависает — вызов должен упасть по таймауту,
	// процесс убит, пул рестартует.
	start := time.Now()
	_, err := pool.CallFuncOpts(ctx, "test_helpers.sleep", map[string]any{"secs": 60}, CallFuncOptions{
		Timeout: 500 * time.Millisecond,
	})
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("timeout took too long: %s", elapsed)
	}

	// Пул должен восстановиться: следующий вызов работает.
	var ok bool
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		result, callErr := pool.CallFunc(ctx, "json.dumps", map[string]any{"obj": "alive"})
		if callErr == nil && result == `"alive"` {
			ok = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !ok {
		t.Fatal("pool did not recover after timeout kill")
	}
}

func TestCallFuncTimeoutThenPoolUsable(t *testing.T) {
	pool := newTestPool(t, 2)
	ctx := context.Background()

	// Зависший вызов на одном процессе не должен ломать весь пул.
	_, _ = pool.CallFuncOpts(ctx, "test_helpers.sleep", map[string]any{"secs": 60}, CallFuncOptions{
		Timeout: 300 * time.Millisecond,
	})

	// Второй процесс должен быть свободен и отвечать сразу.
	result, err := pool.CallFunc(ctx, "json.dumps", map[string]any{"obj": 42})
	if err != nil {
		t.Fatalf("CallFunc after timeout on another proc: %v", err)
	}
	if result != "42" {
		t.Fatalf("bad result: %v", result)
	}
}

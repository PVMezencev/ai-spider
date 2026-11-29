package python

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func pyScript(t *testing.T, name string) string {
	t.Helper()
	return filepath.Join("..", "..", "python", name)
}

func newTestPool(t *testing.T, size int) *Pool {
	t.Helper()
	pool, err := NewPool(context.Background(), PoolOptions{
		Size:      size,
		Process:   ProcessOptions{Script: rpcServerScript(t)},
		AutoStart: true,
	})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	return pool
}

func TestCallFunc(t *testing.T) {
	pool := newTestPool(t, 1)
	ctx := context.Background()

	result, err := pool.CallFunc(ctx, "json.dumps", map[string]any{"obj": map[string]any{"a": 1}})
	if err != nil {
		t.Fatalf("CallFunc: %v", err)
	}
	if result != `{"a": 1}` {
		t.Fatalf("bad result: %v", result)
	}
}

func TestCallFuncError(t *testing.T) {
	pool := newTestPool(t, 1)
	ctx := context.Background()

	_, err := pool.CallFunc(ctx, "no_such_module.fn", nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if err.Error() == "" {
		t.Fatal("empty error message")
	}
}

func TestRunScript(t *testing.T) {
	pool := newTestPool(t, 1)
	ctx := context.Background()

	out, err := pool.RunScript(ctx, pyScript(t, "test_script.py"), nil, RunScriptOptions{
		Timeout: 10 * time.Second,
	})
	if err != nil {
		t.Fatalf("RunScript: %v", err)
	}
	greeting, _ := out["greeting"].(string)
	if greeting != "hello world" {
		t.Fatalf("bad greeting: %v", out)
	}
}

func TestRunScriptWithArgs(t *testing.T) {
	pool := newTestPool(t, 1)
	ctx := context.Background()

	out, err := pool.RunScript(ctx, pyScript(t, "test_script.py"), []string{
		"--json-args", `{"name": "spider"}`,
	}, RunScriptOptions{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("RunScript: %v", err)
	}
	greeting, _ := out["greeting"].(string)
	if greeting != "hello spider" {
		t.Fatalf("bad greeting: %v", out)
	}
}

func TestRunScriptTimeout(t *testing.T) {
	pool := newTestPool(t, 1)
	ctx := context.Background()

	start := time.Now()
	_, err := pool.RunScript(ctx, pyScript(t, "test_hang.py"), nil, RunScriptOptions{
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
}

func TestRunScriptOutputLimit(t *testing.T) {
	pool := newTestPool(t, 1)
	ctx := context.Background()

	_, err := pool.RunScript(ctx, pyScript(t, "test_big_output.py"), nil, RunScriptOptions{
		Timeout:   10 * time.Second,
		MaxOutput: 1 << 20, // 1 МБ
	})
	if err == nil {
		t.Fatal("expected output limit error")
	}
	if !errors.Is(err, ErrOutputLimit) {
		t.Fatalf("expected ErrOutputLimit, got: %v", err)
	}
}

func TestRunScriptBadJSON(t *testing.T) {
	pool := newTestPool(t, 1)
	ctx := context.Background()

	_, err := pool.RunScript(ctx, pyScript(t, "test_hang.py"), nil, RunScriptOptions{
		Timeout: 200 * time.Millisecond,
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunScriptFailing(t *testing.T) {
	pool := newTestPool(t, 1)
	ctx := context.Background()

	_, err := pool.RunScript(ctx, pyScript(t, "no_such_script.py"), nil, RunScriptOptions{
		Timeout: 5 * time.Second,
	})
	if err == nil {
		t.Fatal("expected error for missing script")
	}
}

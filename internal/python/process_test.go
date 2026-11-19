package python

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func testScript(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..", "python", "test_rpc_server.py")
}

func TestProcessCallEcho(t *testing.T) {
	ctx := context.Background()
	p, err := StartProcess(ctx, ProcessOptions{Script: testScript(t)}, nil)
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}
	defer p.Terminate()

	resp, err := p.Call(ctx, Request{Call: "echo.echo", Args: map[string]any{"x": 1, "s": "hi"}})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if resp.IsError() {
		t.Fatalf("unexpected error: %s", resp.Error)
	}
	result, ok := resp.Result.(map[string]any)
	if !ok {
		t.Fatalf("result is not map: %T", resp.Result)
	}
	if result["x"] != float64(1) || result["s"] != "hi" {
		t.Fatalf("bad echo: %v", result)
	}
}

func TestProcessCallMath(t *testing.T) {
	ctx := context.Background()
	p, err := StartProcess(ctx, ProcessOptions{Script: testScript(t)}, nil)
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}
	defer p.Terminate()

	resp, err := p.Call(ctx, Request{Call: "math.add", Args: map[string]any{"a": 2, "b": 3}})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if resp.IsError() || resp.Result != float64(5) {
		t.Fatalf("bad result: %+v", resp)
	}
}

func TestProcessCallError(t *testing.T) {
	ctx := context.Background()
	p, err := StartProcess(ctx, ProcessOptions{Script: testScript(t)}, nil)
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}
	defer p.Terminate()

	resp, err := p.Call(ctx, Request{Call: "boom.raise"})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if !resp.IsError() || resp.Error == "" {
		t.Fatal("expected error response")
	}
}

func TestProcessPing(t *testing.T) {
	ctx := context.Background()
	p, err := StartProcess(ctx, ProcessOptions{Script: testScript(t)}, nil)
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}
	defer p.Terminate()

	if err := p.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

func TestProcessTimeout(t *testing.T) {
	ctx := context.Background()
	p, err := StartProcess(ctx, ProcessOptions{Script: testScript(t)}, nil)
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}
	defer p.Terminate()

	shortCtx, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()
	// Запрос с очень коротким таймаутом может не успеть — это нормально.
	_, err = p.Call(shortCtx, Request{Call: "echo.echo", Args: map[string]any{"x": 1}})
	if err == nil {
		// Успел — тоже ок.
		return
	}
	if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
		t.Fatalf("expected deadline error, got %v", err)
	}
}

func TestProcessDead(t *testing.T) {
	ctx := context.Background()
	p, err := StartProcess(ctx, ProcessOptions{Script: testScript(t)}, nil)
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}
	p.Terminate()
	time.Sleep(100 * time.Millisecond)

	if p.Alive() {
		t.Fatal("process must be dead after Terminate")
	}
	if _, err := p.Call(ctx, Request{Call: "echo.echo"}); !errors.Is(err, ErrProcessDead) {
		t.Fatalf("expected ErrProcessDead, got %v", err)
	}
}

package python

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// Тесты T5.4: rpc_server.py — импорт реальных модулей через importlib.

func rpcServerScript(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..", "python", "rpc_server.py")
}

func TestRPCServerPing(t *testing.T) {
	ctx := context.Background()
	p, err := StartProcess(ctx, ProcessOptions{Script: rpcServerScript(t)}, nil)
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}
	defer p.Terminate()

	if err := p.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
}

func TestRPCServerCallJSONDumps(t *testing.T) {
	ctx := context.Background()
	p, err := StartProcess(ctx, ProcessOptions{Script: rpcServerScript(t)}, nil)
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}
	defer p.Terminate()

	resp, err := p.Call(ctx, Request{Call: "json.dumps", Args: map[string]any{"obj": map[string]any{"a": 1}}})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if resp.IsError() {
		t.Fatalf("unexpected error: %s", resp.Error)
	}
	if resp.Result != `{"a": 1}` {
		t.Fatalf("bad result: %v", resp.Result)
	}
}

func TestRPCServerCallModuleAttr(t *testing.T) {
	ctx := context.Background()
	p, err := StartProcess(ctx, ProcessOptions{Script: rpcServerScript(t)}, nil)
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}
	defer p.Terminate()

	resp, err := p.Call(ctx, Request{Call: "sys.version"})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if resp.IsError() {
		t.Fatalf("unexpected error: %s", resp.Error)
	}
	s, ok := resp.Result.(string)
	if !ok || s == "" {
		t.Fatalf("bad version result: %v", resp.Result)
	}
}

func TestRPCServerUnknownModule(t *testing.T) {
	ctx := context.Background()
	p, err := StartProcess(ctx, ProcessOptions{Script: rpcServerScript(t)}, nil)
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}
	defer p.Terminate()

	resp, err := p.Call(ctx, Request{Call: "no_such_module_xyz.fn"})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if !resp.IsError() {
		t.Fatal("expected error for unknown module")
	}
}

func TestRPCServerBadCallFormat(t *testing.T) {
	ctx := context.Background()
	p, err := StartProcess(ctx, ProcessOptions{Script: rpcServerScript(t)}, nil)
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}
	defer p.Terminate()

	resp, err := p.Call(ctx, Request{Call: "no_dot_here"})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if !resp.IsError() {
		t.Fatal("expected error for bad call format")
	}
}

func TestRPCServerSequentialCalls(t *testing.T) {
	ctx := context.Background()
	p, err := StartProcess(ctx, ProcessOptions{Script: rpcServerScript(t)}, nil)
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}
	defer p.Terminate()

	// Несколько последовательных вызовов — процесс живёт и отвечает.
	for i := 0; i < 5; i++ {
		resp, err := p.Call(ctx, Request{Call: "json.dumps", Args: map[string]any{"obj": i}})
		if err != nil {
			t.Fatalf("Call %d: %v", i, err)
		}
		if resp.IsError() {
			t.Fatalf("call %d error: %s", i, resp.Error)
		}
	}
}

func TestRPCServerTimeout(t *testing.T) {
	ctx := context.Background()
	p, err := StartProcess(ctx, ProcessOptions{Script: rpcServerScript(t)}, nil)
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}
	defer p.Terminate()

	shortCtx, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()
	_, _ = p.Call(shortCtx, Request{Call: "json.dumps", Args: map[string]any{"obj": 1}})
	// После таймаута процесс помечается мёртвым (консервативно).
	if p.Alive() {
		t.Log("process still alive after timeout (ok)")
	} else {
		t.Log("process marked dead after timeout (expected)")
	}
}

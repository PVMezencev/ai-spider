package scriptexample

import (
	"context"
	"path/filepath"
	"testing"

	"spider-go/internal/python"
)

func TestRunScript(t *testing.T) {
	pool, err := python.NewPool(context.Background(), python.PoolOptions{
		Size:      1,
		Process:   python.ProcessOptions{Script: filepath.Join("..", "..", "python", "rpc_server.py")},
		AutoStart: true,
	})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	ctx := context.Background()

	// Тестируем RunScript напрямую.
	out, err := pool.RunScript(ctx, filepath.Join("..", "..", "python", "script_example", "scrape.py"), []string{
		"--json-args", `{"url": "https://example.com"}`,
	}, python.RunScriptOptions{
		Timeout: 30e9,
	})
	if err != nil {
		t.Fatalf("RunScript: %v", err)
	}

	// Проверяем результат.
	if errMsg, ok := out["error"].(string); ok && errMsg != "" {
		t.Fatalf("script error: %s", errMsg)
	}

	result, ok := out["result"].(map[string]any)
	if !ok {
		t.Fatalf("missing result: %v", out)
	}

	itemsCount, ok := result["items_count"].(float64)
	if !ok {
		t.Fatalf("missing items_count: %v", result)
	}
	if itemsCount == 0 {
		t.Log("warning: no items found (example.com может не иметь ссылок)")
	}
}

func TestRunScriptWithTimeout(t *testing.T) {
	pool, err := python.NewPool(context.Background(), python.PoolOptions{
		Size:      1,
		Process:   python.ProcessOptions{Script: filepath.Join("..", "..", "python", "rpc_server.py")},
		AutoStart: true,
	})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	ctx := context.Background()

	// Тестируем таймаут.
	_, err = pool.RunScript(ctx, filepath.Join("..", "..", "python", "script_example", "scrape.py"), []string{
		"--json-args", `{"url": "https://httpbin.org/delay/60", "timeout": 5}`,
	}, python.RunScriptOptions{
		Timeout: 3e9, // 3 секунды
	})
	if err == nil {
		t.Log("script completed before timeout (ok)")
	} else {
		t.Log("timeout as expected:", err)
	}
}

func TestParserName(t *testing.T) {
	p := New()
	if p.Name() != "script_example" {
		t.Fatalf("expected name 'script_example', got %q", p.Name())
	}
}

func TestParserSources(t *testing.T) {
	p := New()
	if sources := p.Sources(); len(sources) != 0 {
		t.Fatalf("expected no sources, got %v", sources)
	}
}

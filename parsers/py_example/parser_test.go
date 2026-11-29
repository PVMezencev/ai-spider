package pyexample

import (
	"context"
	"path/filepath"
	"testing"

	"spider-go/internal/python"
)

func TestParsePrice(t *testing.T) {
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

	// Тестируем Python-функцию напрямую.
	price, err := pool.CallFunc(ctx, "py_example.parse_price", map[string]any{
		"html": `<div class="price">1234 ₽</div>`,
	})
	if err != nil {
		t.Fatalf("CallFunc: %v", err)
	}
	priceFloat, ok := price.(float64)
	if !ok {
		t.Fatalf("price is not float64: %T", price)
	}
	if priceFloat != 1234 {
		t.Fatalf("expected 1234, got %v", priceFloat)
	}
}

func TestParsePriceComplex(t *testing.T) {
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

	tests := []struct {
		html     string
		expected float64
	}{
		{`<span>1 234,56 руб.</span>`, 1234.56},
		{`<p>цена: 99.99</p>`, 99.99},
		{`<div>price: 500</div>`, 500},
		{`<p>нет цены</p>`, 0},
	}

	for i, tt := range tests {
		price, err := pool.CallFunc(ctx, "py_example.parse_price", map[string]any{
			"html": tt.html,
		})
		if err != nil {
			t.Fatalf("test %d: CallFunc: %v", i, err)
		}
		priceFloat, ok := price.(float64)
		if !ok {
			t.Fatalf("test %d: price is not float64: %T", i, price)
		}
		if priceFloat != tt.expected {
			t.Fatalf("test %d: expected %v, got %v", i, tt.expected, priceFloat)
		}
	}
}

func TestExtractTitle(t *testing.T) {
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

	title, err := pool.CallFunc(ctx, "py_example.extract_title", map[string]any{
		"html": `<html><head><title>Test Title</title></head><body></body></html>`,
	})
	if err != nil {
		t.Fatalf("CallFunc: %v", err)
	}
	titleStr, ok := title.(string)
	if !ok {
		t.Fatalf("title is not string: %T", title)
	}
	if titleStr != "Test Title" {
		t.Fatalf("expected 'Test Title', got %q", titleStr)
	}
}

func TestParserName(t *testing.T) {
	p := New()
	if p.Name() != "py_example" {
		t.Fatalf("expected name 'py_example', got %q", p.Name())
	}
}

func TestParserSources(t *testing.T) {
	p := New()
	if sources := p.Sources(); len(sources) != 0 {
		t.Fatalf("expected no sources, got %v", sources)
	}
}

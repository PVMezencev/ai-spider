package core

import (
	"context"
	"testing"
)

// stubParser — тестовый парсер.
type stubParser struct{ name string }

func (s stubParser) Name() string { return s.name }
func (s stubParser) Parse(ctx context.Context, req Request) ([]Item, error) {
	return []Item{NewItem(s.name, "test", "1", req.URL, nil)}, nil
}
func (s stubParser) Sources() []Source { return []Source{{Kind: "list", Value: "https://example.com"}} }

func TestRegisterAndGet(t *testing.T) {
	Register(stubParser{name: "unit_test_a"})
	p, ok := Get("unit_test_a")
	if !ok || p.Name() != "unit_test_a" {
		t.Fatalf("Get failed: ok=%v", ok)
	}
	if _, ok := Get("nonexistent"); ok {
		t.Fatal("expected not found for nonexistent parser")
	}
}

func TestRegisterDuplicateIgnored(t *testing.T) {
	// Дубликат игнорируется (идемпотентность), первый парсер остаётся.
	first := stubParser{name: "unit_test_dup"}
	Register(first)
	Register(stubParser{name: "unit_test_dup"})
	p, ok := Get("unit_test_dup")
	if !ok || p.Name() != "unit_test_dup" {
		t.Fatalf("Get after duplicate: ok=%v", ok)
	}
}

func TestRegisterEmptyNamePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic on empty name")
		}
	}()
	Register(stubParser{name: ""})
}

func TestAllSorted(t *testing.T) {
	Register(stubParser{name: "unit_test_b"})
	all := All()
	names := make([]string, 0, len(all))
	for _, p := range all {
		names = append(names, p.Name())
	}
	for i := 1; i < len(names); i++ {
		if names[i-1] > names[i] {
			t.Fatalf("All() not sorted: %v", names)
		}
	}
	found := false
	for _, n := range names {
		if n == "unit_test_a" {
			found = true
		}
	}
	if !found {
		t.Fatal("unit_test_a missing from All()")
	}
}

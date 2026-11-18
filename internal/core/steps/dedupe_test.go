package steps

import (
	"context"
	"errors"
	"testing"

	"spider-go/internal/core"
)

func TestContentHashStable(t *testing.T) {
	a := core.NewItem("ozon", "product", "1", "u", map[string]any{"price": 100, "title": "x"})
	b := core.NewItem("ozon", "product", "1", "u", map[string]any{"title": "x", "price": 100})
	if ContentHash(a) != ContentHash(b) {
		t.Fatal("hash must not depend on field order")
	}
}

func TestContentHashDiffers(t *testing.T) {
	a := core.NewItem("ozon", "product", "1", "u", map[string]any{"price": 100})
	b := core.NewItem("ozon", "product", "1", "u", map[string]any{"price": 200})
	if ContentHash(a) == ContentHash(b) {
		t.Fatal("different content must give different hashes")
	}
	c := core.NewItem("ozon", "review", "1", "u", map[string]any{"price": 100})
	if ContentHash(a) == ContentHash(c) {
		t.Fatal("different type must give different hashes")
	}
}

type fakeChecker struct {
	changed bool
	err     error
	calls   int
}

func (f *fakeChecker) IsChanged(ctx context.Context, source, typ, id, hash string) (bool, error) {
	f.calls++
	return f.changed, f.err
}

func TestDedupeFirstTimeChanged(t *testing.T) {
	step := Dedupe(DedupeOptions{})
	it := core.NewItem("ozon", "product", "1", "u", map[string]any{"price": 100})
	out, err := step(context.Background(), it)
	if err != nil {
		t.Fatalf("Dedupe: %v", err)
	}
	if out.Fields["__changed"] != true {
		t.Fatal("first occurrence must be changed")
	}
}

func TestDedupeMemoryCacheWithoutChecker(t *testing.T) {
	// Без checker повторное обращение — всегда changed (безопасный дефолт),
	// но кэш фиксирует, что элемент уже виделся.
	step := Dedupe(DedupeOptions{})
	it := core.NewItem("ozon", "product", "1", "u", map[string]any{"price": 100})
	if _, err := step(context.Background(), it); err != nil {
		t.Fatal(err)
	}
	out, err := step(context.Background(), it)
	if err != nil {
		t.Fatal(err)
	}
	if out.Fields["__changed"] != true {
		t.Fatal("without checker repeated item stays changed")
	}
}

func TestDedupeWithChecker(t *testing.T) {
	fc := &fakeChecker{changed: false}
	step := Dedupe(DedupeOptions{Checker: fc})
	it := core.NewItem("ozon", "product", "1", "u", map[string]any{"price": 100})
	// Первый раз: всегда changed, checker не вызывается.
	out, err := step(context.Background(), it)
	if err != nil {
		t.Fatal(err)
	}
	if fc.calls != 0 {
		t.Fatalf("checker must not be called on first sight, got %d", fc.calls)
	}
	if out.Fields["__changed"] != true {
		t.Fatal("first occurrence must be changed")
	}
	// Второй раз: checker отвечает — unchanged.
	out2, err := step(context.Background(), it)
	if err != nil {
		t.Fatal(err)
	}
	if fc.calls != 1 {
		t.Fatalf("checker must be called on repeat, got %d", fc.calls)
	}
	if out2.Fields["__changed"] != false {
		t.Fatal("checker says unchanged")
	}
	// Третий раз: checker снова спрашивается (кэш только фиксирует «виделся").
	fc.changed = true
	out3, _ := step(context.Background(), it)
	if fc.calls != 2 || out3.Fields["__changed"] != true {
		t.Fatalf("repeat must query checker again: calls=%d changed=%v", fc.calls, out3.Fields["__changed"])
	}
}

func TestDedupeCheckerError(t *testing.T) {
	fc := &fakeChecker{err: errors.New("db down")}
	step := Dedupe(DedupeOptions{Checker: fc})
	it := core.NewItem("ozon", "product", "1", "u", map[string]any{"price": 100})
	// Первый раз — без обращения к checker.
	if _, err := step(context.Background(), it); err != nil {
		t.Fatalf("first sight must not call checker: %v", err)
	}
	// Второй раз — ошибка checker пробрасывается.
	if _, err := step(context.Background(), it); err == nil {
		t.Fatal("checker error must propagate")
	}
}

func TestHashCacheEviction(t *testing.T) {
	c := newHashCache(2)
	c.put("a", "1")
	c.put("b", "2")
	c.put("c", "3") // вытесняет "a"
	if _, ok := c.get("a"); ok {
		t.Fatal("evicted entry must be gone")
	}
	if h, ok := c.get("b"); !ok || h != "2" {
		t.Fatal("recent entry must survive")
	}
	// LRU: доступ к b продлевает его жизнь.
	c.put("d", "4") // вытесняет "c" (b был использован)
	if _, ok := c.get("c"); ok {
		t.Fatal("c must be evicted, not b")
	}
	if _, ok := c.get("b"); !ok {
		t.Fatal("b must survive due to recent access")
	}
}

package steps

import (
	"context"
	"errors"
	"sync"
	"testing"

	"spider-go/internal/core"
)

type fakeStore struct {
	mu     sync.Mutex
	stored []core.Item
	err    error
}

func (f *fakeStore) Store(ctx context.Context, items []core.Item) error {
	if f.err != nil {
		return f.err
	}
	f.mu.Lock()
	f.stored = append(f.stored, items...)
	f.mu.Unlock()
	return nil
}

func TestStoreStep(t *testing.T) {
	fs := &fakeStore{}
	step := Store(fs)
	it := core.NewItem("ozon", "product", "1", "u", map[string]any{"price": 10})
	out, err := step(context.Background(), it)
	if err != nil {
		t.Fatalf("Store: %v", err)
	}
	if out.ID != "1" {
		t.Fatal("item must pass through unchanged")
	}
	fs.mu.Lock()
	n := len(fs.stored)
	fs.mu.Unlock()
	if n != 1 || fs.stored[0].ID != "1" {
		t.Fatalf("store did not receive item: %+v", fs.stored)
	}
}

func TestStoreStepError(t *testing.T) {
	fs := &fakeStore{err: errors.New("db down")}
	step := Store(fs)
	it := core.NewItem("ozon", "product", "1", "u", nil)
	if _, err := step(context.Background(), it); err == nil {
		t.Fatal("store error must propagate")
	}
}

func TestStoreInPipeline(t *testing.T) {
	fs := &fakeStore{}
	p := core.NewPipeline(nil,
		Validate(ValidateOptions{}),
		Normalize(NormalizeOptions{}),
		Store(fs),
	)
	items := []core.Item{
		core.NewItem("ozon", "product", "1", "https://x.com/1", map[string]any{"price": 1}),
		core.NewItem("ozon", "product", "2", "https://x.com/2", map[string]any{"price": 2}),
	}
	res := p.Process(context.Background(), items)
	if res.Stored != 2 || len(res.Errors) != 0 {
		t.Fatalf("pipeline result: %+v", res)
	}
	fs.mu.Lock()
	defer fs.mu.Unlock()
	if len(fs.stored) != 2 {
		t.Fatalf("expected 2 stored, got %d", len(fs.stored))
	}
}

package core

import (
	"testing"
	"time"
)

func TestNewItem(t *testing.T) {
	before := time.Now().UTC()
	it := NewItem("ozon", "product", "123", "https://example.com/123", map[string]any{"price": 100})
	after := time.Now().UTC()

	if it.Source != "ozon" || it.Type != "product" || it.ID != "123" || it.URL != "https://example.com/123" {
		t.Fatalf("unexpected item: %+v", it)
	}
	if it.Fields["price"] != 100 {
		t.Fatalf("fields lost: %+v", it.Fields)
	}
	if it.FetchedAt.Before(before) || it.FetchedAt.After(after) {
		t.Fatalf("FetchedAt out of range: %v", it.FetchedAt)
	}
}

func TestNewItemNilFields(t *testing.T) {
	it := NewItem("ozon", "product", "1", "u", nil)
	if it.Fields == nil {
		t.Fatal("Fields must be initialized even for nil input")
	}
	if len(it.Fields) != 0 {
		t.Fatalf("expected empty fields, got %v", it.Fields)
	}
}

package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"spider-go/internal/core"
)

// fakeItemSource — тестовый источник элементов.
type fakeItemSource struct {
	items []core.Item
}

func (f *fakeItemSource) QueryItems(ctx context.Context, filter ItemFilter, cursor string, limit int) ([]core.Item, string, error) {
	var out []core.Item
	for _, it := range f.items {
		if filter.Source != "" && it.Source != filter.Source {
			continue
		}
		if filter.Type != "" && it.Type != filter.Type {
			continue
		}
		if !filter.Since.IsZero() && it.FetchedAt.Before(filter.Since) {
			continue
		}
		out = append(out, it)
		if len(out) >= limit {
			break
		}
	}
	next := ""
	if len(out) == limit && len(f.items) > len(out) {
		next = "next"
	}
	return out, next, nil
}

func testItems() []core.Item {
	return []core.Item{
		core.NewItem("ozon", "product", "1", "https://x.com/1", map[string]any{"price": 10}),
		core.NewItem("ozon", "product", "2", "https://x.com/2", map[string]any{"price": 20}),
		core.NewItem("ozon", "review", "3", "https://x.com/3", map[string]any{"stars": 5}),
		core.NewItem("avito", "ad", "4", "https://x.com/4", map[string]any{"price": 100}),
	}
}

func TestItemsHandler(t *testing.T) {
	h := NewItemsHandler(&fakeItemSource{items: testItems()})

	t.Run("all", func(t *testing.T) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/items", nil))
		var resp itemsResponse
		json.NewDecoder(w.Body).Decode(&resp)
		if len(resp.Items) != 4 {
			t.Fatalf("expected 4 items, got %d", len(resp.Items))
		}
	})

	t.Run("filter source", func(t *testing.T) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/items?source=ozon", nil))
		var resp itemsResponse
		json.NewDecoder(w.Body).Decode(&resp)
		if len(resp.Items) != 3 {
			t.Fatalf("expected 3 ozon items, got %d", len(resp.Items))
		}
		for _, it := range resp.Items {
			if it.Source != "ozon" {
				t.Fatalf("non-ozon item: %v", it.Source)
			}
		}
	})

	t.Run("filter type", func(t *testing.T) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/items?source=ozon&type=product", nil))
		var resp itemsResponse
		json.NewDecoder(w.Body).Decode(&resp)
		if len(resp.Items) != 2 {
			t.Fatalf("expected 2 products, got %d", len(resp.Items))
		}
	})

	t.Run("limit and cursor", func(t *testing.T) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/items?limit=2", nil))
		var resp itemsResponse
		json.NewDecoder(w.Body).Decode(&resp)
		if len(resp.Items) != 2 || resp.NextCursor == "" {
			t.Fatalf("expected 2 items + cursor: %+v", resp)
		}
	})

	t.Run("invalid since", func(t *testing.T) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/items?since=bad", nil))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", w.Code)
		}
	})

	t.Run("invalid limit", func(t *testing.T) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/items?limit=0", nil))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", w.Code)
		}
	})

	t.Run("method not allowed", func(t *testing.T) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/items", nil))
		if w.Code != http.StatusMethodNotAllowed {
			t.Fatalf("expected 405, got %d", w.Code)
		}
	})
}

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"spider-go/internal/core"
)

// ItemSource — источник элементов для API.
type ItemSource interface {
	// QueryItems возвращает страницу элементов (keyset-пагинация).
	// cursor — "fetched_at|id" (пустой — первая страница).
	QueryItems(ctx context.Context, filter ItemFilter, cursor string, limit int) ([]core.Item, string, error)
}

// ItemFilter — фильтры запроса.
type ItemFilter struct {
	Source string
	Type   string
	Since  time.Time
	Until  time.Time
}

// ItemsHandler — GET /api/v1/items.
type ItemsHandler struct {
	src ItemSource
}

// NewItemsHandler создаёт обработчик.
func NewItemsHandler(src ItemSource) *ItemsHandler {
	return &ItemsHandler{src: src}
}

// itemsResponse — формат ответа.
type itemsResponse struct {
	Items     []core.Item `json:"items"`
	NextCursor string     `json:"next_cursor,omitempty"`
}

// ServeHTTP — GET /api/v1/items?source=&type=&since=&until=&cursor=&limit=
func (h *ItemsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query()

	filter := ItemFilter{
		Source: q.Get("source"),
		Type:   q.Get("type"),
	}
	if s := q.Get("since"); s != "" {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			http.Error(w, "invalid since: use RFC3339", http.StatusBadRequest)
			return
		}
		filter.Since = t
	}
	if u := q.Get("until"); u != "" {
		t, err := time.Parse(time.RFC3339, u)
		if err != nil {
			http.Error(w, "invalid until: use RFC3339", http.StatusBadRequest)
			return
		}
		filter.Until = t
	}

	limit := 100
	if l := q.Get("limit"); l != "" {
		var err error
		limit, err = parseInt(l)
		if err != nil || limit <= 0 || limit > 1000 {
			http.Error(w, "invalid limit: 1..1000", http.StatusBadRequest)
			return
		}
	}

	items, nextCursor, err := h.src.QueryItems(r.Context(), filter, q.Get("cursor"), limit)
	if err != nil {
		http.Error(w, fmt.Sprintf("query failed: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(itemsResponse{Items: items, NextCursor: nextCursor})
}

func parseInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}

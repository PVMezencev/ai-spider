package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"spider-go/internal/storage"
)

// SourceStore — доступ к источникам (реализация — storage.Postgres).
type SourceStore interface {
	ListSources(ctx context.Context) ([]storage.Source, error)
	GetSource(ctx context.Context, name string) (storage.Source, error)
}

// JobStats — статистика задач источника.
type JobStats struct {
	ItemsTotal      int64
	JobsFailedRecent int64
	LastJobStatus   string
}

// JobStatsProvider — источник статистики задач.
type JobStatsProvider interface {
	Stats(ctx context.Context, source string) (JobStats, error)
}

// SourcesHandler — GET /api/v1/sources и GET /api/v1/sources/{name}/status.
type SourcesHandler struct {
	sources SourceStore
	stats   JobStatsProvider // опционально; nil — без статистики
}

// NewSourcesHandler создаёт обработчик.
func NewSourcesHandler(sources SourceStore, stats JobStatsProvider) *SourcesHandler {
	return &SourcesHandler{sources: sources, stats: stats}
}

// List — GET /api/v1/sources.
func (h *SourcesHandler) List(w http.ResponseWriter, r *http.Request) {
	sources, err := h.sources.ListSources(r.Context())
	if err != nil {
		http.Error(w, fmt.Sprintf("list sources: %v", err), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"sources": sources})
}

// Status — GET /api/v1/sources/{name}/status.
func (h *SourcesHandler) Status(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		http.Error(w, "missing source name", http.StatusBadRequest)
		return
	}
	src, err := h.sources.GetSource(r.Context(), name)
	if err != nil {
		http.Error(w, fmt.Sprintf("source not found: %v", err), http.StatusNotFound)
		return
	}

	resp := map[string]any{
		"name":            src.Name,
		"schedule":        src.Schedule,
		"enabled":         src.Enabled,
		"last_fetched_at": src.LastFetchedAt,
	}
	if h.stats != nil {
		if st, err := h.stats.Stats(r.Context(), name); err == nil {
			resp["items_total"] = st.ItemsTotal
			resp["jobs_failed_recent"] = st.JobsFailedRecent
			resp["last_job_status"] = st.LastJobStatus
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

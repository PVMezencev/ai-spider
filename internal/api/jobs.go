package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"spider-go/internal/core"
)

// JobSubmitter — постановка задач (реализация — Scheduler + Postgres).
type JobSubmitter interface {
	Submit(ctx context.Context, source string, urls []string) error
}

// JobGetter — чтение задачи по ID.
type JobGetter interface {
	GetJob(ctx context.Context, id int64) (core.Job, error)
}

// JobsHandler — POST /api/v1/jobs и GET /api/v1/jobs/{id}.
type JobsHandler struct {
	submitter JobSubmitter
	getter    JobGetter
}

// NewJobsHandler создаёт обработчик.
func NewJobsHandler(submitter JobSubmitter, getter JobGetter) *JobsHandler {
	return &JobsHandler{submitter: submitter, getter: getter}
}

// jobRequest — тело POST /api/v1/jobs.
type jobRequest struct {
	Source string         `json:"source"`
	URL    string         `json:"url"`
	Page   int            `json:"page"`
	Options map[string]any `json:"options"`
}

// Create — POST /api/v1/jobs.
func (h *JobsHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req jobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body: "+err.Error(), http.StatusBadRequest)
		return
	}
	if req.Source == "" {
		http.Error(w, "source is required", http.StatusBadRequest)
		return
	}
	if req.URL == "" {
		http.Error(w, "url is required", http.StatusBadRequest)
		return
	}
	if u, err := url.Parse(req.URL); err != nil || u.Scheme == "" || u.Host == "" {
		http.Error(w, "invalid url", http.StatusBadRequest)
		return
	}
	if err := h.submitter.Submit(r.Context(), req.Source, []string{req.URL}); err != nil {
		if err == core.ErrQuarantined {
			http.Error(w, "source is quarantined", http.StatusServiceUnavailable)
			return
		}
		http.Error(w, "submit failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]any{"status": "accepted"})
}

// Get — GET /api/v1/jobs/{id}.
func (h *JobsHandler) Get(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	var id int64
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil || id <= 0 {
		http.Error(w, "invalid job id", http.StatusBadRequest)
		return
	}
	job, err := h.getter.GetJob(r.Context(), id)
	if err != nil {
		http.Error(w, "job not found: "+err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(job)
}

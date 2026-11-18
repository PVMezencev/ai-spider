package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"spider-go/internal/storage"
)

type fakeSourceStore struct {
	sources []storage.Source
}

func (f *fakeSourceStore) ListSources(ctx context.Context) ([]storage.Source, error) {
	return f.sources, nil
}

func (f *fakeSourceStore) GetSource(ctx context.Context, name string) (storage.Source, error) {
	for _, s := range f.sources {
		if s.Name == name {
			return s, nil
		}
	}
	return storage.Source{}, fmt.Errorf("not found")
}

type fakeStats struct{}

func (fakeStats) Stats(ctx context.Context, source string) (JobStats, error) {
	return JobStats{ItemsTotal: 42, JobsFailedRecent: 1, LastJobStatus: "done"}, nil
}

func TestSourcesList(t *testing.T) {
	h := NewSourcesHandler(&fakeSourceStore{sources: []storage.Source{
		{Name: "echo", Schedule: "0 0 4 * * *", Enabled: true},
		{Name: "habr", Schedule: "0 0 6 * * *", Enabled: true},
	}}, nil)

	w := httptest.NewRecorder()
	h.List(w, httptest.NewRequest(http.MethodGet, "/api/v1/sources", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("code = %d", w.Code)
	}
	var body map[string]any
	json.NewDecoder(w.Body).Decode(&body)
	sources := body["sources"].([]any)
	if len(sources) != 2 {
		t.Fatalf("expected 2 sources, got %d", len(sources))
	}
}

func TestSourceStatus(t *testing.T) {
	last := time.Now().UTC()
	h := NewSourcesHandler(&fakeSourceStore{sources: []storage.Source{
		{Name: "echo", Schedule: "0 0 4 * * *", Enabled: true, LastFetchedAt: &last},
	}}, fakeStats{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/sources/echo/status", nil)
	req.SetPathValue("name", "echo")
	w := httptest.NewRecorder()
	h.Status(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("code = %d: %s", w.Code, w.Body)
	}
	var body map[string]any
	json.NewDecoder(w.Body).Decode(&body)
	if body["name"] != "echo" || body["items_total"] != float64(42) {
		t.Fatalf("bad body: %v", body)
	}
}

func TestSourceStatusNotFound(t *testing.T) {
	h := NewSourcesHandler(&fakeSourceStore{}, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/sources/nosuch/status", nil)
	req.SetPathValue("name", "nosuch")
	w := httptest.NewRecorder()
	h.Status(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"spider-go/internal/core"
)

type fakeSubmitter struct {
	submitted []string
	err       error
}

func (f *fakeSubmitter) Submit(ctx context.Context, source string, urls []string) error {
	if f.err != nil {
		return f.err
	}
	f.submitted = append(f.submitted, source+":"+strings.Join(urls, ","))
	return nil
}

type fakeGetter struct {
	job core.Job
	err error
}

func (f *fakeGetter) GetJob(ctx context.Context, id int64) (core.Job, error) {
	if f.err != nil {
		return core.Job{}, f.err
	}
	f.job.ID = id
	return f.job, nil
}

func TestJobsCreate(t *testing.T) {
	sub := &fakeSubmitter{}
	h := NewJobsHandler(sub, &fakeGetter{})

	t.Run("valid", func(t *testing.T) {
		body := `{"source":"echo","url":"https://example.com/1"}`
		w := httptest.NewRecorder()
		h.Create(w, httptest.NewRequest(http.MethodPost, "/api/v1/jobs", strings.NewReader(body)))
		if w.Code != http.StatusAccepted {
			t.Fatalf("code = %d: %s", w.Code, w.Body)
		}
		if len(sub.submitted) != 1 || sub.submitted[0] != "echo:https://example.com/1" {
			t.Fatalf("bad submit: %v", sub.submitted)
		}
	})

	t.Run("missing source", func(t *testing.T) {
		w := httptest.NewRecorder()
		h.Create(w, httptest.NewRequest(http.MethodPost, "/api/v1/jobs", strings.NewReader(`{"url":"https://x.com"}`)))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", w.Code)
		}
	})

	t.Run("missing url", func(t *testing.T) {
		w := httptest.NewRecorder()
		h.Create(w, httptest.NewRequest(http.MethodPost, "/api/v1/jobs", strings.NewReader(`{"source":"echo"}`)))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", w.Code)
		}
	})

	t.Run("invalid url", func(t *testing.T) {
		w := httptest.NewRecorder()
		h.Create(w, httptest.NewRequest(http.MethodPost, "/api/v1/jobs", strings.NewReader(`{"source":"echo","url":"not a url"}`)))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", w.Code)
		}
	})

	t.Run("quarantined", func(t *testing.T) {
		sub2 := &fakeSubmitter{err: core.ErrQuarantined}
		h2 := NewJobsHandler(sub2, &fakeGetter{})
		w := httptest.NewRecorder()
		h2.Create(w, httptest.NewRequest(http.MethodPost, "/api/v1/jobs", strings.NewReader(`{"source":"echo","url":"https://x.com"}`)))
		if w.Code != http.StatusServiceUnavailable {
			t.Fatalf("expected 503, got %d", w.Code)
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		w := httptest.NewRecorder()
		h.Create(w, httptest.NewRequest(http.MethodPost, "/api/v1/jobs", strings.NewReader(`{bad`)))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", w.Code)
		}
	})
}

func TestJobsGet(t *testing.T) {
	h := NewJobsHandler(&fakeSubmitter{}, &fakeGetter{job: core.Job{Source: "echo", Status: core.JobDone}})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/jobs/7", nil)
	req.SetPathValue("id", "7")
	w := httptest.NewRecorder()
	h.Get(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("code = %d", w.Code)
	}
	var job core.Job
	json.NewDecoder(w.Body).Decode(&job)
	if job.ID != 7 || job.Source != "echo" {
		t.Fatalf("bad job: %+v", job)
	}
}

func TestJobsGetNotFound(t *testing.T) {
	h := NewJobsHandler(&fakeSubmitter{}, &fakeGetter{err: errors.New("no such job")})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/jobs/99", nil)
	req.SetPathValue("id", "99")
	w := httptest.NewRecorder()
	h.Get(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestJobsGetInvalidID(t *testing.T) {
	h := NewJobsHandler(&fakeSubmitter{}, &fakeGetter{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/jobs/abc", nil)
	req.SetPathValue("id", "abc")
	w := httptest.NewRecorder()
	h.Get(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

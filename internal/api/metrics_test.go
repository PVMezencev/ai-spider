package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestMetrics(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := NewMetrics(reg)
	m.Register(reg)

	// Значения по умолчанию.
	if got := testutil.ToFloat64(m.QueueDepth); got != 0 {
		t.Fatalf("queue depth = %v", got)
	}

	// Учёт событий.
	m.JobsTotal.WithLabelValues("echo", "done").Inc()
	m.JobsTotal.WithLabelValues("echo", "done").Inc()
	m.ErrorsTotal.WithLabelValues("echo").Inc()
	m.ItemsTotal.WithLabelValues("echo", "page").Add(5)
	m.ParseDuration.WithLabelValues("echo").Observe(0.123)
	m.QueueDepth.Set(7)

	if got := testutil.ToFloat64(m.JobsTotal.WithLabelValues("echo", "done")); got != 2 {
		t.Fatalf("jobs = %v", got)
	}
	if got := testutil.ToFloat64(m.ItemsTotal.WithLabelValues("echo", "page")); got != 5 {
		t.Fatalf("items = %v", got)
	}
	if got := testutil.ToFloat64(m.QueueDepth); got != 7 {
		t.Fatalf("queue = %v", got)
	}

	// /metrics отдаёт данные.
	w := httptest.NewRecorder()
	m.HandlerFor(reg).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := w.Body.String()
	for _, want := range []string{
		"spider_jobs_total",
		"spider_parse_errors_total",
		"spider_items_total",
		"spider_parse_duration_seconds",
		"spider_queue_depth",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("metrics output missing %q", want)
		}
	}
}

package browser

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// TestBrowserMetrics — метрики браузера видны в /metrics после Fetch.
func TestBrowserMetrics(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{Headless: true})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	reg := prometheus.NewRegistry()
	metrics := NewMetrics()
	metrics.Register(reg)

	pool, err := newPool(ctx, b, 1, "test", metrics)
	if err != nil {
		t.Fatalf("newPool: %v", err)
	}
	defer pool.Close()

	// Локальный тестовый сервер.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html><body><h1>test</h1></body></html>"))
	}))
	defer srv.Close()

	page, err := pool.Fetch(ctx, srv.URL, FetchOpts{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	pool.Release(page)

	// Проверяем метрики.
	body, err := doMetrics(reg)
	if err != nil {
		t.Fatalf("metrics: %v", err)
	}

	// fetch_duration должен быть зафиксирован для host тестового сервера.
	if !strings.Contains(body, "spider_browser_fetch_duration_seconds_count") {
		t.Error("missing fetch_duration_seconds_count")
	}

	// restarts_total — CounterVec: появляется после первого Inc (T6.5).
	metrics.RestartsTotal.WithLabelValues("crash").Inc()
	body2, err := doMetrics(reg)
	if err != nil {
		t.Fatalf("metrics after inc: %v", err)
	}
	if !strings.Contains(body2, "spider_browser_restarts_total") {
		t.Error("missing spider_browser_restarts_total after Inc")
	}
}

func doMetrics(reg prometheus.Gatherer) (string, error) {
	srv := httptest.NewServer(promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

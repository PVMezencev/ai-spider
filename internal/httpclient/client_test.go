package httpclient

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// fakeServer — httptest-сервер с настраиваемым поведением.
func fakeServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
}

func TestGetSuccess(t *testing.T) {
	srv := fakeServer(t, 200, "hello")
	defer srv.Close()

	c := New(Options{Timeout: 5 * time.Second})
	resp, err := c.Get(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if resp.Status != 200 || string(resp.Body) != "hello" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestGet404NoRetry(t *testing.T) {
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		http.NotFound(w, r)
	}))
	defer srv.Close()

	c := New(Options{Timeout: 5 * time.Second, Retries: 3})
	if _, err := c.Get(context.Background(), srv.URL); err == nil {
		t.Fatal("expected error for 404")
	}
	if calls.Load() != 1 {
		t.Fatalf("404 must not be retried, got %d calls", calls.Load())
	}
}

func TestGetTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
	}))
	defer srv.Close()

	c := New(Options{Timeout: 100 * time.Millisecond, Retries: 0})
	start := time.Now()
	if _, err := c.Get(context.Background(), srv.URL); err == nil {
		t.Fatal("expected timeout error")
	}
	if time.Since(start) > 1500*time.Millisecond {
		t.Fatalf("timeout not respected: %v", time.Since(start))
	}
}

func TestGet500Then200(t *testing.T) {
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) <= 2 {
			w.WriteHeader(500)
			return
		}
		io.WriteString(w, "ok")
	}))
	defer srv.Close()

	c := New(Options{Timeout: 5 * time.Second, Retries: 3})
	resp, err := c.Get(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("Get after retries: %v", err)
	}
	if string(resp.Body) != "ok" || calls.Load() != 3 {
		t.Fatalf("expected success on 3rd attempt, body=%q calls=%d", resp.Body, calls.Load())
	}
}

func TestProxyPoolRoundRobin(t *testing.T) {
	pool, err := NewProxyPool([]string{"http://p1:8080", "http://p2:8080", "http://p3:8080"})
	if err != nil {
		t.Fatalf("NewProxyPool: %v", err)
	}
	if pool.Len() != 3 {
		t.Fatalf("Len = %d", pool.Len())
	}
	for i, want := range []string{"p1", "p2", "p3", "p1"} {
		u := pool.Next()
		if u == nil || u.Hostname() != want {
			t.Fatalf("call %d: got %v, want %s", i, u, want)
		}
	}
}

func TestProxyPoolEmpty(t *testing.T) {
	pool, err := NewProxyPool(nil)
	if err != nil {
		t.Fatalf("NewProxyPool: %v", err)
	}
	if u := pool.Next(); u != nil {
		t.Fatalf("empty pool must return nil, got %v", u)
	}
}

func TestProxyPoolInvalidScheme(t *testing.T) {
	if _, err := NewProxyPool([]string{"ftp://bad:8080"}); err == nil {
		t.Fatal("expected error for invalid scheme")
	}
}

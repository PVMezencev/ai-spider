package echo

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"spider-go/internal/core"
	"spider-go/internal/httpclient"
)

func TestEchoParseE2E(t *testing.T) {
	// Тестовый сервер: страницы и CAPTCHA-страница.
	mux := http.NewServeMux()
	mux.HandleFunc("/page1", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "<html><body>hello page1</body></html>")
	})
	mux.HandleFunc("/page2", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "<html><body>hello page2</body></html>")
	})
	mux.HandleFunc("/captcha", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "<html><body>please complete captcha challenge</body></html>")
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := httpclient.New(httpclient.Options{Timeout: 5 * time.Second})
	parser := NewWithClient(client)

	ctx := context.Background()

	// Нормальная страница.
	items, err := parser.Parse(ctx, core.Request{URL: srv.URL + "/page1"})
	if err != nil {
		t.Fatalf("Parse page1: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	it := items[0]
	if it.Source != "echo" || it.Type != "page" || it.URL != srv.URL+"/page1" {
		t.Fatalf("unexpected item: %+v", it)
	}
	if it.Fields["html_len"].(int) <= 0 {
		t.Fatalf("html_len must be > 0: %v", it.Fields)
	}
	if it.ID == "" || len(it.ID) != 16 {
		t.Fatalf("bad ID: %q", it.ID)
	}
	// ID стабилен для одного URL.
	items2, _ := parser.Parse(ctx, core.Request{URL: srv.URL + "/page1"})
	if items2[0].ID != it.ID {
		t.Fatal("ID must be stable for the same URL")
	}

	// CAPTCHA-страница → ErrBlocked.
	if _, err := parser.Parse(ctx, core.Request{URL: srv.URL + "/captcha"}); err != core.ErrBlocked {
		t.Fatalf("expected ErrBlocked, got %v", err)
	}
}

func TestEchoThroughScheduler(t *testing.T) {
	mux := http.NewServeMux()
	for i := 1; i <= 5; i++ {
		path := "/p" + string(rune('0'+i))
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, "<html><body>content</body></html>")
		})
	}
	srv := httptest.NewServer(mux)
	defer srv.Close()

	var mu sync.Mutex
	var got []core.Item
	sink := func(ctx context.Context, items []core.Item) {
		mu.Lock()
		got = append(got, items...)
		mu.Unlock()
	}

	client := httpclient.New(httpclient.Options{Timeout: 5 * time.Second})
	parsers := map[string]core.Parser{"echo": NewWithClient(client)}
	sched := core.NewScheduler(core.SchedulerOptions{
		Workers:     2,
		TaskTimeout: 5 * time.Second,
		Sink:        sink,
	})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		sched.Run(ctx, parsers)
		close(done)
	}()

	urls := make([]string, 5)
	for i := range urls {
		urls[i] = srv.URL + "/p" + string(rune('0'+i+1))
	}
	if err := sched.Submit(ctx, "echo", urls); err != nil {
		t.Fatalf("Submit: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		n := len(got)
		mu.Unlock()
		if n == 5 || time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done

	mu.Lock()
	defer mu.Unlock()
	if len(got) != 5 {
		t.Fatalf("expected 5 items through scheduler, got %d", len(got))
	}
	for _, it := range got {
		if it.Source != "echo" || it.URL == "" {
			t.Fatalf("bad item: %+v", it)
		}
	}
}

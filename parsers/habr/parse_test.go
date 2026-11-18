package habr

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

// testServer поднимает httptest-сервер, имитирующий Хабр:
// список с 2 статьями и 2 страницы статей.
func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	listHTML := `<html><body>
		<h3><a href="/ru/articles/100/" class="tm-title__link" data-article-link="true"><span>Статья 1</span></a></h3>
		<h3><a href="/ru/articles/200/" class="tm-title__link" data-article-link="true"><span>Статья 2</span></a></h3>
		<a id="pagination-next-page" href="/ru/articles/page2/">Туда</a>
	</body></html>`
	article1 := `<html><body>
		<h1 class="tm-title tm-title_h1"><span>Заголовок 1</span></h1>
		<meta property="og:description" content="Описание 1">
		<time datetime="2026-01-01T00:00:00.000Z"></time>
		<a class="tm-user-info__username">Автор 1</a>
	</body></html>`
	article2 := `<html><body>
		<h1 class="tm-title tm-title_h1"><span>Заголовок 2</span></h1>
		<meta property="og:description" content="Описание 2">
		<time datetime="2026-01-02T00:00:00.000Z"></time>
	</body></html>`
	captcha := `<html><body>please complete captcha challenge</body></html>`

	mux := http.NewServeMux()
	mux.HandleFunc("/ru/articles/", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, listHTML)
	})
	mux.HandleFunc("/ru/articles/page2/", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, listHTML)
	})
	mux.HandleFunc("/ru/articles/100/", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, article1)
	})
	mux.HandleFunc("/ru/articles/200/", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, article2)
	})
	mux.HandleFunc("/blocked/", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, captcha)
	})
	return httptest.NewServer(mux)
}

func TestParseListPage(t *testing.T) {
	srv := testServer(t)
	defer srv.Close()
	p := NewWithClient(httpclient.New(httpclient.Options{Timeout: 5 * time.Second}))

	items, err := p.Parse(context.Background(), core.Request{URL: srv.URL + "/ru/articles/"})
	if err != nil {
		t.Fatalf("Parse list: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].Type != "article_ref" || items[0].ID != "100" {
		t.Fatalf("bad first item: %+v", items[0])
	}
	if items[0].Fields["title"] != "Статья 1" {
		t.Fatalf("bad title: %v", items[0].Fields["title"])
	}
}

func TestParseArticlePage(t *testing.T) {
	srv := testServer(t)
	defer srv.Close()
	p := NewWithClient(httpclient.New(httpclient.Options{Timeout: 5 * time.Second}))

	items, err := p.Parse(context.Background(), core.Request{URL: srv.URL + "/ru/articles/100/"})
	if err != nil {
		t.Fatalf("Parse article: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	it := items[0]
	if it.Type != "article" || it.ID != "100" {
		t.Fatalf("bad item: %+v", it)
	}
	if it.Fields["title"] != "Заголовок 1" {
		t.Fatalf("bad title: %v", it.Fields["title"])
	}
	if it.Fields["author"] != "Автор 1" {
		t.Fatalf("bad author: %v", it.Fields["author"])
	}
	if it.Fields["published_at"] != "2026-01-01T00:00:00Z" {
		t.Fatalf("bad date: %v", it.Fields["published_at"])
	}
	if len(it.Raw) == 0 {
		t.Fatal("Raw must be set")
	}
}

func TestParseBlocked(t *testing.T) {
	srv := testServer(t)
	defer srv.Close()
	p := NewWithClient(httpclient.New(httpclient.Options{Timeout: 5 * time.Second}))

	_, err := p.Parse(context.Background(), core.Request{URL: srv.URL + "/blocked/"})
	if err != core.ErrBlocked {
		t.Fatalf("expected ErrBlocked, got %v", err)
	}
}

func TestParseThroughScheduler(t *testing.T) {
	srv := testServer(t)
	defer srv.Close()

	var mu sync.Mutex
	var got []core.Item
	sink := func(ctx context.Context, items []core.Item) {
		mu.Lock()
		got = append(got, items...)
		mu.Unlock()
	}

	p := NewWithClient(httpclient.New(httpclient.Options{Timeout: 5 * time.Second}))
	sched := core.NewScheduler(core.SchedulerOptions{
		Workers:     2,
		TaskTimeout: 5 * time.Second,
		Sink:        sink,
	})
	parsers := map[string]core.Parser{"habr": p}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		sched.Run(ctx, parsers)
		close(done)
	}()

	// Список + 2 статьи.
	urls := []string{
		srv.URL + "/ru/articles/",
		srv.URL + "/ru/articles/100/",
		srv.URL + "/ru/articles/200/",
	}
	if err := sched.Submit(ctx, "habr", urls); err != nil {
		t.Fatalf("Submit: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		n := len(got)
		mu.Unlock()
		if n >= 4 || time.Now().After(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	<-done

	mu.Lock()
	defer mu.Unlock()
	// 2 article_ref (из списка) + 2 article (статьи) = 4.
	if len(got) != 4 {
		t.Fatalf("expected 4 items, got %d", len(got))
	}
	var refs, articles int
	for _, it := range got {
		switch it.Type {
		case "article_ref":
			refs++
		case "article":
			articles++
		}
	}
	if refs != 2 || articles != 2 {
		t.Fatalf("refs=%d articles=%d", refs, articles)
	}
}


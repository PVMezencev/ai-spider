package habr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("load fixture %s: %v", name, err)
	}
	return data
}

func TestParseList(t *testing.T) {
	html := loadFixture(t, "list_page1.html")
	res, err := parseList(html)
	if err != nil {
		t.Fatalf("parseList: %v", err)
	}

	if len(res.articles) == 0 {
		t.Fatal("no articles found")
	}
	// Первая страница Хабра — ~24 статьи.
	if len(res.articles) < 10 {
		t.Fatalf("too few articles: %d", len(res.articles))
	}

	// URL-ы в абсолютном виде с ID.
	for _, a := range res.articles {
		if a.URL == "" {
			t.Fatal("empty article URL")
		}
		if id := articleIDFromURL(a.URL); id == "" {
			t.Fatalf("bad article URL: %s", a.URL)
		}
		if !strings.Contains(a.URL, "habr.com") || !strings.Contains(a.URL, "/articles/") {
			t.Fatalf("bad URL: %s", a.URL)
		}
	}

	// Заголовки заполнены.
	if res.articles[0].Title == "" {
		t.Fatal("first article has empty title")
	}

	// Пагинация: есть следующая страница и ссылки на страницы.
	if res.nextPage == "" {
		t.Fatal("next page not found")
	}
	if !strings.Contains(res.nextPage, "page2") {
		t.Fatalf("unexpected next page: %s", res.nextPage)
	}
	if len(res.pageLinks) < 2 {
		t.Fatalf("too few page links: %d", len(res.pageLinks))
	}
}

func TestParseListEmpty(t *testing.T) {
	res, err := parseList([]byte("<html><body></body></html>"))
	if err != nil {
		t.Fatalf("parseList empty: %v", err)
	}
	if len(res.articles) != 0 {
		t.Fatalf("expected no articles, got %d", len(res.articles))
	}
}

func TestArticleIDFromURL(t *testing.T) {
	cases := []struct {
		url  string
		want string
	}{
		{"https://habr.com/ru/articles/1108804/", "1108804"},
		{"https://habr.com/ru/articles/42", "42"},
		{"https://habr.com/ru/articles/", ""},
		{"https://example.com/x", ""},
	}
	for _, tc := range cases {
		if got := articleIDFromURL(tc.url); got != tc.want {
			t.Fatalf("articleIDFromURL(%q) = %q, want %q", tc.url, got, tc.want)
		}
	}
}

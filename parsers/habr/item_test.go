package habr

import (
	"testing"
)

func TestParseItem(t *testing.T) {
	html := loadFixture(t, "article_1108804.html")
	url := "https://habr.com/ru/articles/1108804/"
	it := parseItem(html, url)

	if it.Source != "habr" || it.Type != "article" {
		t.Fatalf("bad source/type: %+v", it)
	}
	if it.ID != "1108804" {
		t.Fatalf("bad ID: %q", it.ID)
	}
	if it.URL != url {
		t.Fatalf("bad URL: %q", it.URL)
	}

	// Заголовок из fixture.
	wantTitle := "Программное обеспечение ломается на системном уровне"
	if it.Fields["title"] != wantTitle {
		t.Fatalf("title = %q, want %q", it.Fields["title"], wantTitle)
	}

	// Описание заполнено.
	if it.Fields["description"] == "" {
		t.Fatal("empty description")
	}

	// Дата: 2026-11-17T10:42:15Z (из fixture).
	if it.Fields["published_at"] != "2026-11-17T10:42:15Z" {
		t.Fatalf("published_at = %v", it.Fields["published_at"])
	}
}

func TestParseItemEmptyHTML(t *testing.T) {
	it := parseItem([]byte("<html><body></body></html>"), "https://habr.com/ru/articles/42/")
	if it.ID != "42" {
		t.Fatalf("ID must come from URL: %q", it.ID)
	}
	if it.Fields["title"] != "" {
		t.Fatal("title must be empty for empty html")
	}
	// Ошибка парсинга поля не роняет элемент.
	if it.Source != "habr" {
		t.Fatal("item must still be valid")
	}
}

func TestParseItemTableDriven(t *testing.T) {
	cases := []struct {
		name     string
		html     string
		url      string
		wantID   string
		wantTitle string
	}{
		{
			name:      "full article",
			html:      `<html><body><h1 class="tm-title tm-title_h1"><span>Тест</span></h1><meta property="og:description" content="Описание"><time datetime="2026-01-01T00:00:00.000Z"></time><a class="tm-user-info__username">Автор</a></body></html>`,
			url:       "https://habr.com/ru/articles/7/",
			wantID:    "7",
			wantTitle: "Тест",
		},
		{
			name:      "no h1, og:title fallback",
			html:      `<html><body><meta property="og:title" content="OG Title"></body></html>`,
			url:       "https://habr.com/ru/articles/8/",
			wantID:    "8",
			wantTitle: "OG Title",
		},
		{
			name:      "empty",
			html:      `<html><body></body></html>`,
			url:       "https://habr.com/ru/articles/9/",
			wantID:    "9",
			wantTitle: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			it := parseItem([]byte(tc.html), tc.url)
			if it.ID != tc.wantID {
				t.Fatalf("ID = %q, want %q", it.ID, tc.wantID)
			}
			if it.Fields["title"] != tc.wantTitle {
				t.Fatalf("title = %q, want %q", it.Fields["title"], tc.wantTitle)
			}
		})
	}
}

package habr

import (
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"

	"spider-go/internal/core"
)

// parseItem разбирает HTML страницы статьи и возвращает Item.
// Ошибки отдельных полей не роняют элемент — поле остаётся пустым.
func parseItem(html []byte, url string) core.Item {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(html)))
	if err != nil {
		return core.Item{Source: "habr", Type: "article", URL: url}
	}

	id := articleIDFromURL(url)

	// Заголовок: h1, fallback — og:title.
	title := strings.TrimSpace(doc.Find(selH1).First().Text())
	if title == "" {
		if v, ok := doc.Find(selOGTitle).First().Attr("content"); ok {
			title = strings.TrimSpace(v)
		}
	}

	// Описание: og:description.
	description := ""
	if v, ok := doc.Find(selOGDesc).First().Attr("content"); ok {
		description = strings.TrimSpace(v)
	}

	// Дата публикации.
	var publishedAt time.Time
	if dt, ok := doc.Find(selDateTime).First().Attr("datetime"); ok {
		publishedAt, _ = time.Parse(time.RFC3339, dt)
	}

	// Автор (может отсутствовать — корпоративные блоги).
	author := ""
	if a := doc.Find(selAuthorName).First(); a.Length() > 0 {
		author = strings.TrimSpace(a.Text())
	}

	fields := map[string]any{
		"title":       title,
		"description": description,
		"author":      author,
	}
	if !publishedAt.IsZero() {
		fields["published_at"] = publishedAt.UTC().Format(time.RFC3339)
	}

	item := core.NewItem("habr", "article", id, url, fields)
	return item
}

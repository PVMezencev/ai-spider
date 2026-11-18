package habr

import (
	"context"
	"strings"

	"spider-go/internal/core"
)

// blockedMarkers — признаки CAPTCHA/антибота.
var blockedMarkers = []string{"captcha", "cf-challenge", "antibot", "access denied"}

// Parse — полный разбор одной страницы:
//   - список (/ru/articles/...) → Items-заглушки на статьи (type "article_ref");
//   - статья (/ru/articles/{id}/) → Item с полями (type "article").
func (p *Parser) Parse(ctx context.Context, req core.Request) ([]core.Item, error) {
	resp, err := p.client.Get(ctx, req.URL)
	if err != nil {
		return nil, err
	}
	if looksBlocked(resp.Body) {
		return nil, core.ErrBlocked
	}

	switch {
	case isArticleURL(req.URL):
		item := parseItem(resp.Body, req.URL)
		item.Raw = resp.Body
		return []core.Item{item}, nil
	default:
		return p.parseListPage(resp.Body, req.URL)
	}
}

// isArticleURL — URL ведёт на конкретную статью.
func isArticleURL(rawURL string) bool {
	return articleIDFromURL(rawURL) != ""
}

// parseListPage разбирает страницу списка и возвращает Items-ссылки.
// Поля: title (из списка), url. Детальный разбор — при парсинге самой статьи.
func (p *Parser) parseListPage(html []byte, listURL string) ([]core.Item, error) {
	res, err := parseList(html)
	if err != nil {
		return nil, err
	}
	items := make([]core.Item, 0, len(res.articles))
	for _, a := range res.articles {
		id := articleIDFromURL(a.URL)
		items = append(items, core.NewItem("habr", "article_ref", id, a.URL, map[string]any{
			"title": a.Title,
			"list_url": listURL,
		}))
	}
	return items, nil
}

// looksBlocked — признаки блокировки в начале HTML.
func looksBlocked(body []byte) bool {
	n := len(body)
	if n > 4096 {
		n = 4096
	}
	s := strings.ToLower(string(body[:n]))
	for _, m := range blockedMarkers {
		if strings.Contains(s, m) {
			return true
		}
	}
	return false
}


// ParseFromHTML разбирает готовый HTML (без HTTP-запроса) — для тестов
// и smoke-проверок на fixture.
func (p *Parser) ParseFromHTML(html []byte, url string) ([]core.Item, error) {
	if looksBlocked(html) {
		return nil, core.ErrBlocked
	}
	switch {
	case isArticleURL(url):
		item := parseItem(html, url)
		item.Raw = html
		return []core.Item{item}, nil
	default:
		return p.parseListPage(html, url)
	}
}

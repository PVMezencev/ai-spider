// Package echo — тестовый парсер «эхо»: GET-запрос и возврат HTML-метаданных.
// Используется для проверки полного цикла: URL → парсинг → pipeline → storage.
package echo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"spider-go/internal/core"
	"spider-go/internal/httpclient"
)

func init() {
	core.Register(New())
}

// Parser — парсер «эхо».
type Parser struct {
	client *httpclient.Client
}

// New создаёт парсер с дефолтным HTTP-клиентом.
func New() *Parser {
	return &Parser{client: httpclient.New(httpclient.Options{})}
}

// NewWithClient создаёт парсер с переданным клиентом (для тестов).
func NewWithClient(c *httpclient.Client) *Parser {
	return &Parser{client: c}
}

// Name — имя источника.
func (p *Parser) Name() string { return "echo" }

// Sources — источники не используются (задачи ставятся вручную/через API).
func (p *Parser) Sources() []core.Source { return nil }

// Parse выполняет GET и возвращает Item с метаданными HTML.
func (p *Parser) Parse(ctx context.Context, req core.Request) ([]core.Item, error) {
	resp, err := p.client.Get(ctx, req.URL)
	if err != nil {
		return nil, err
	}
	// Детект блокировки: 403/429 обрабатывает httpclient (ретраи),
	// здесь проверяем только явные признаки CAPTCHA в теле.
	if looksBlocked(resp.Body) {
		return nil, core.ErrBlocked
	}

	sum := sha256.Sum256([]byte(req.URL))
	id := hex.EncodeToString(sum[:8])
	item := core.NewItem("echo", "page", id, req.URL, map[string]any{
		"html_len":  len(resp.Body),
		"status":    resp.Status,
		"final_url": resp.FinalURL,
	})
	item.Raw = resp.Body
	return []core.Item{item}, nil
}

// looksBlocked — простые признаки CAPTCHA/антибота в HTML.
func looksBlocked(body []byte) bool {
	s := string(body[:min(len(body), 4096)])
	for _, marker := range []string{"captcha", "cf-challenge", "antibot", "access denied"} {
		if containsFold(s, marker) {
			return true
		}
	}
	return false
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func containsFold(s, sub string) bool {
	return len(s) >= len(sub) && indexOfFold(s, sub) >= 0
}

func indexOfFold(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		match := true
		for j := 0; j < len(sub); j++ {
			if toLower(s[i+j]) != toLower(sub[j]) {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func toLower(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return c
}

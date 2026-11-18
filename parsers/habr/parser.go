// Package habr — парсер статей Хабра (habr.com).
// Стратегия: net/http + goquery (SSR-сайт, браузер не нужен).
package habr

import (
	"context"

	"spider-go/internal/core"
	"spider-go/internal/httpclient"
)

func init() {
	core.Register(New())
}

// Parser — парсер Хабра.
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
func (p *Parser) Name() string { return "habr" }

// Sources — список статей (первая страница).
func (p *Parser) Sources() []core.Source {
	return []core.Source{{Kind: "list", Value: listBaseURL}}
}

// Parse парсит одну страницу: список → Items-заглушки на статьи,
// статья → Item с полями.
//
// Разбор разбит на parseList/parseItem (см. list.go, item.go) —
// они реализуются в T3.3/T3.4. Пока Parse возвращает ошибку.
func (p *Parser) Parse(ctx context.Context, req core.Request) ([]core.Item, error) {
	// Реализация — в T3.5 (интеграция parseList/parseItem).
	return nil, nil
}

// Package habr — парсер статей Хабра (habr.com).
// Стратегия: net/http + goquery (SSR-сайт, браузер не нужен).
package habr

import (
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


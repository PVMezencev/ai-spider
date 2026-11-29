// Package py_example — пример парсера с Python-фрагментом.
// HTML получает через httpclient, сложный разбор (цена) — через Pool.CallFunc.
package pyexample

import (
	"context"
	"fmt"
	"strconv"

	"spider-go/internal/core"
	"spider-go/internal/httpclient"
	"spider-go/internal/python"
)

func init() {
	core.Register(New())
}

// Parser — парсер с Python-фрагментом.
type Parser struct {
	client *httpclient.Client
	pool   *python.Pool
}

// New создаёт парсер с дефолтным HTTP-клиентом и без пула.
func New() *Parser {
	return &Parser{client: httpclient.New(httpclient.Options{})}
}

// NewWithPool создаёт парсер с переданным пулом Python-процессов.
func NewWithPool(pool *python.Pool) *Parser {
	return &Parser{
		client: httpclient.New(httpclient.Options{}),
		pool:   pool,
	}
}

// Name — имя источника.
func (p *Parser) Name() string { return "py_example" }

// Sources — источники не используются.
func (p *Parser) Sources() []core.Source { return nil }

// Parse выполняет GET и извлекает данные через Python.
func (p *Parser) Parse(ctx context.Context, req core.Request) ([]core.Item, error) {
	resp, err := p.client.Get(ctx, req.URL)
	if err != nil {
		return nil, err
	}

	fields := map[string]any{
		"url": req.URL,
	}

	// Извлекаем цену через Python-функцию.
	if p.pool != nil {
		price, err := p.pool.CallFunc(ctx, "py_example.parse_price", map[string]any{
			"html": string(resp.Body),
		})
		if err != nil {
			return nil, fmt.Errorf("py_example: parse_price: %w", err)
		}
		if priceFloat, ok := price.(float64); ok {
			fields["price"] = priceFloat
		}

		// Извлекаем title.
		title, err := p.pool.CallFunc(ctx, "py_example.extract_title", map[string]any{
			"html": string(resp.Body),
		})
		if err == nil {
			if titleStr, ok := title.(string); ok {
				fields["title"] = titleStr
			}
		}
	}

	id := fmt.Sprintf("py_example_%s", req.URL)
	return []core.Item{core.NewItem("py_example", "product", id, req.URL, fields)}, nil
}

// SetPool устанавливает пул Python-процессов.
func (p *Parser) SetPool(pool *python.Pool) {
	p.pool = pool
}

// GetPrice — вспомогательная функция для тестов.
func GetPrice(html string) float64 {
	// Это заглушка для случаев, когда пул недоступен.
	// В реальном использовании всегда вызывается через pool.CallFunc.
	return 0
}

// PriceToString — конвертация цены в строку для тестов.
func PriceToString(price float64) string {
	return strconv.FormatFloat(price, 'f', 2, 64)
}

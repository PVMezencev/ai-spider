// Package script_example — пример парсера с полноценным Python-скриптом.
// Скрипт сам делает HTTP-запросы и возвращает JSON с items.
package scriptexample

import (
	"context"
	"fmt"

	"spider-go/internal/core"
	"spider-go/internal/python"
)

func init() {
	core.Register(New())
}

// Parser — парсер с полноценным Python-скриптом.
type Parser struct {
	pool *python.Pool
}

// New создаёт парсер без пула (для тестов).
func New() *Parser {
	return &Parser{}
}

// NewWithPool создаёт парсер с переданным пулом.
func NewWithPool(pool *python.Pool) *Parser {
	return &Parser{pool: pool}
}

// Name — имя источника.
func (p *Parser) Name() string { return "script_example" }

// Sources — источники не используются.
func (p *Parser) Sources() []core.Source { return nil }

// Parse вызывает Python-скрипт, который делает запросы и возвращает items.
func (p *Parser) Parse(ctx context.Context, req core.Request) ([]core.Item, error) {
	if p.pool == nil {
		return nil, fmt.Errorf("script_example: pool is nil")
	}

	// Вызываем скрипт.
	out, err := p.pool.RunScript(ctx, "python/script_example/scrape.py", []string{
		"--json-args", fmt.Sprintf(`{"url": %q}`, req.URL),
	}, python.RunScriptOptions{
		Timeout: 30e9, // 30 секунд
	})
	if err != nil {
		return nil, fmt.Errorf("script_example: run script: %w", err)
	}

	// Проверяем ошибку.
	if errMsg, ok := out["error"].(string); ok && errMsg != "" {
		return nil, fmt.Errorf("script_example: %s", errMsg)
	}

	// Извлекаем items.
	result, ok := out["result"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("script_example: missing result")
	}

	itemsData, ok := result["items"].([]any)
	if !ok {
		return nil, fmt.Errorf("script_example: missing items")
	}

	// Преобразуем в core.Item.
	items := make([]core.Item, 0, len(itemsData))
	for _, itemData := range itemsData {
		itemMap, ok := itemData.(map[string]any)
		if !ok {
			continue
		}
		id, _ := itemMap["id"].(string)
		url, _ := itemMap["url"].(string)
		typ, _ := itemMap["type"].(string)

		items = append(items, core.NewItem("script_example", typ, id, url, map[string]any{
			"url": url,
		}))
	}

	return items, nil
}

// SetPool устанавливает пул Python-процессов.
func (p *Parser) SetPool(pool *python.Pool) {
	p.pool = pool
}

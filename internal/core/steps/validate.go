// Package steps — стандартные шаги pipeline spider-go.
package steps

import (
	"context"
	"fmt"
	"net/url"

	"spider-go/internal/core"
)

// ValidateOptions — настройки шага валидации.
type ValidateOptions struct {
	// MaxRawSize — максимальный размер Raw в байтах, по умолчанию 1 МБ.
	MaxRawSize int
}

// Validate проверяет обязательные поля элемента.
func Validate(opts ValidateOptions) core.Step {
	maxRaw := opts.MaxRawSize
	if maxRaw <= 0 {
		maxRaw = 1 << 20 // 1 МБ
	}
	return func(ctx context.Context, item core.Item) (core.Item, error) {
		if item.Source == "" {
			return item, fmt.Errorf("steps: empty source")
		}
		if item.Type == "" {
			return item, fmt.Errorf("steps: empty type")
		}
		if item.ID == "" {
			return item, fmt.Errorf("steps: empty id")
		}
		if item.URL != "" {
			if u, err := url.Parse(item.URL); err != nil || u.Scheme == "" || u.Host == "" {
				return item, fmt.Errorf("steps: invalid url %q", item.URL)
			}
		}
		if len(item.Raw) > maxRaw {
			return item, fmt.Errorf("steps: raw too large: %d > %d", len(item.Raw), maxRaw)
		}
		return item, nil
	}
}

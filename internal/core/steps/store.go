package steps

import (
	"context"

	"spider-go/internal/core"
)

// ItemStore — запись элементов в хранилище.
type ItemStore interface {
	Store(ctx context.Context, items []core.Item) error
}

// Store — шаг pipeline: записывает элемент в хранилище.
// Запись идёт по одному элементу (batch-оптимизация — на уровне ItemStore).
func Store(s ItemStore) core.Step {
	return func(ctx context.Context, item core.Item) (core.Item, error) {
		if err := s.Store(ctx, []core.Item{item}); err != nil {
			return item, err
		}
		return item, nil
	}
}

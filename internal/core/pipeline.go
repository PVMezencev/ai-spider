package core

import (
	"context"
	"log/slog"
)

// Step — один шаг конвейера обработки элементов.
type Step func(ctx context.Context, item Item) (Item, error)

// Pipeline — цепочка шагов: Validate → Normalize → Deduplicate → Store.
type Pipeline struct {
	steps  []Step
	logger *slog.Logger
}

// NewPipeline создаёт конвейер из шагов в заданном порядке.
func NewPipeline(logger *slog.Logger, steps ...Step) *Pipeline {
	if logger == nil {
		logger = slog.Default()
	}
	return &Pipeline{steps: steps, logger: logger}
}

// ProcessResult — итоги обработки партии.
type ProcessResult struct {
	Stored int      // сколько элементов прошло все шаги
	Errors []error  // ошибки по элементам (элемент пропускается, партия не падает)
}

// Process прогоняет партию элементов через все шаги.
// Ошибка на любом шаге — элемент пропускается, ошибка логируется и
// попадает в Result.Errors; остальные элементы обрабатываются.
func (p *Pipeline) Process(ctx context.Context, items []Item) ProcessResult {
	res := ProcessResult{}
	for _, item := range items {
		ok := true
		for i, step := range p.steps {
			var err error
			item, err = step(ctx, item)
			if err != nil {
				p.logger.Warn("pipeline step failed",
					"step", i, "source", item.Source, "id", item.ID, "error", err)
				res.Errors = append(res.Errors, err)
				ok = false
				break
			}
		}
		if ok {
			res.Stored++
		}
	}
	return res
}

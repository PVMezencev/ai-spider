package core

import (
	"context"
	"log/slog"
	"time"

	"github.com/robfig/cron/v3"
)


// SourcePlanner — запускает обход источников по cron-расписанию.
type SourcePlanner struct {
	cron     *cron.Cron
	sched    *Scheduler
	parsers  map[string]Parser
	logger   *slog.Logger
}

// NewSourcePlanner создаёт планировщик расписаний.
func NewSourcePlanner(sched *Scheduler, parsers map[string]Parser, logger *slog.Logger) *SourcePlanner {
	if logger == nil {
		logger = slog.Default()
	}
	return &SourcePlanner{
		cron:    cron.New(cron.WithSeconds()),
		sched:   sched,
		parsers: parsers,
		logger:  logger,
	}
}

// AddSource регистрирует источник по расписанию (cron-выражение).
// При срабатывании расписания генерируются Job'ы на все Sources() парсера.
func (p *SourcePlanner) AddSource(name, schedule string) error {
	parser, ok := p.parsers[name]
	if !ok {
		return ErrUnknownSource(name)
	}
	_, err := p.cron.AddFunc(schedule, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		sources := parser.Sources()
		for _, src := range sources {
			if err := p.sched.Submit(ctx, name, []string{src.Value}); err != nil {
				p.logger.Warn("submit source failed", "source", name, "error", err)
			}
		}
		p.logger.Info("scheduled run submitted", "source", name, "urls", len(sources))
	})
	return err
}

// Start запускает cron.
func (p *SourcePlanner) Start() { p.cron.Start() }

// Stop останавливает cron; возвращает контекст для ожидания завершения.
func (p *SourcePlanner) Stop() context.Context { return p.cron.Stop() }

// ErrUnknownSource — источник не зарегистрирован в реестре парсеров.
func ErrUnknownSource(name string) error {
	return &unknownSourceError{name: name}
}

type unknownSourceError struct{ name string }

func (e *unknownSourceError) Error() string {
	return "core: unknown source " + e.name
}

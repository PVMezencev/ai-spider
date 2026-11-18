package core

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

// ItemSink — куда воркер передаёт напарсенные элементы (pipeline).
type ItemSink func(ctx context.Context, items []Item)

// SchedulerOptions — настройки планировщика.
type SchedulerOptions struct {
	Workers      int           // число воркеров, по умолчанию 4
	TaskTimeout  time.Duration // таймаут одной задачи, по умолчанию 60с
	QueueSize    int           // размер очереди, по умолчанию 1024
	Limiter      *SourceLimiter
	Quarantine   *Quarantine   // карантин при блокировке; nil — без карантина
	Sink         ItemSink
	Logger       *slog.Logger
}

// Scheduler — планировщик: очередь задач, воркеры, rate-limit, карантин.
type Scheduler struct {
	queue   *Queue
	opts    SchedulerOptions
	logger  *slog.Logger
	sink    ItemSink
	limit   *SourceLimiter
	quar    *Quarantine
	timeout time.Duration
}

// NewScheduler создаёт планировщик с дефолтами.
func NewScheduler(opts SchedulerOptions) *Scheduler {
	if opts.Workers <= 0 {
		opts.Workers = 4
	}
	if opts.TaskTimeout <= 0 {
		opts.TaskTimeout = 60 * time.Second
	}
	if opts.QueueSize <= 0 {
		opts.QueueSize = 1024
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	return &Scheduler{
		queue:   NewQueue(opts.QueueSize),
		opts:    opts,
		logger:  opts.Logger,
		sink:    opts.Sink,
		limit:   opts.Limiter,
		quar:    opts.Quarantine,
		timeout: opts.TaskTimeout,
	}
}

// Submit кладёт в очередь задачи на URL-ы источника.
// Если источник в карантине — возвращает ErrQuarantined.
func (s *Scheduler) Submit(ctx context.Context, source string, urls []string) error {
	if s.quar != nil && s.quar.IsBlocked(source) {
		return ErrQuarantined
	}
	for _, url := range urls {
		job := NewJob(source, url, 0, nil)
		if err := s.queue.Push(ctx, job); err != nil {
			return err
		}
	}
	return nil
}

// QueueLen — текущая глубина очереди.
func (s *Scheduler) QueueLen() int { return s.queue.Len() }

// Run запускает воркеров и обрабатывает задачи до отмены ctx.
// После отмены остающиеся задачи в очереди теряются (персистентность — в PG).
// Run идемпотентен: повторный вызов стартует новых воркеров.
func (s *Scheduler) Run(ctx context.Context, parsers map[string]Parser) {
	for i := 0; i < s.opts.Workers; i++ {
		go s.worker(ctx, parsers)
	}
	<-ctx.Done()
	s.queue.Close()
}

func (s *Scheduler) worker(ctx context.Context, parsers map[string]Parser) {
	for {
		job, err := s.queue.Pop(ctx)
		if err != nil {
			return // ctx отменён или очередь закрыта и опустошена
		}
		s.process(ctx, job, parsers)
	}
}

func (s *Scheduler) process(ctx context.Context, job Job, parsers map[string]Parser) {
	parser, ok := parsers[job.Source]
	if !ok {
		job.Finish(JobFailed, "unknown source")
		s.logger.Warn("job failed", "job", job.ID, "source", job.Source, "error", job.Error)
		return
	}

	taskCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	if s.limit != nil {
		if err := s.limit.Wait(taskCtx, job.Source); err != nil {
			job.Finish(JobFailed, "rate limit: "+err.Error())
			return
		}
	}

	var items []Item
	parseErr := func() (err error) {
		defer func() {
			if p := recover(); p != nil {
				err = errors.New("panic: ") // паника парсера не роняет воркер
				s.logger.Error("parser panic", "source", job.Source, "url", job.URL, "panic", p)
			}
		}()
		items, err = parser.Parse(taskCtx, Request{URL: job.URL, Page: job.Page, Options: job.Options})
		return err
	}()

	switch {
	case parseErr == nil:
		job.Finish(JobDone, "")
		if s.sink != nil && len(items) > 0 {
			s.sink(taskCtx, items)
		}
		s.logger.Debug("job done", "source", job.Source, "url", job.URL, "items", len(items))
	case errors.Is(parseErr, ErrBlocked):
		job.Finish(JobBlocked, "blocked")
		if s.quar != nil {
			s.quar.Mark(job.Source)
		}
		s.logger.Warn("source blocked, quarantined", "source", job.Source, "url", job.URL)
	default:
		job.Finish(JobFailed, parseErr.Error())
		s.logger.Warn("job failed", "source", job.Source, "url", job.URL, "error", parseErr)
	}
}

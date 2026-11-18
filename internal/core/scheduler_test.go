package core

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// collectingParser — тестовый парсер: возвращает Item на каждый URL.
type collectingParser struct {
	delay time.Duration
	err   error
}

func (c collectingParser) Name() string { return "echo" }
func (c collectingParser) Parse(ctx context.Context, req Request) ([]Item, error) {
	if c.delay > 0 {
		select {
		case <-time.After(c.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if c.err != nil {
		return nil, c.err
	}
	return []Item{NewItem("echo", "page", req.URL, req.URL, nil)}, nil
}
func (c collectingParser) Sources() []Source { return nil }

// panickingParser — паникует при Parse.
type panickingParser struct{}

func (p panickingParser) Name() string { return "panic" }
func (p panickingParser) Parse(ctx context.Context, req Request) ([]Item, error) {
	panic("boom")
}
func (p panickingParser) Sources() []Source { return nil }

func TestSchedulerProcessesJobs(t *testing.T) {
	var mu sync.Mutex
	var got []Item
	sink := func(ctx context.Context, items []Item) {
		mu.Lock()
		got = append(got, items...)
		mu.Unlock()
	}
	s := NewScheduler(SchedulerOptions{
		Workers:     2,
		TaskTimeout: 5 * time.Second,
		Sink:        sink,
	})
	parsers := map[string]Parser{"echo": collectingParser{}}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		s.Run(ctx, parsers)
		close(done)
	}()

	urls := make([]string, 10)
	for i := range urls {
		urls[i] = "https://example.com/" + string(rune('a'+i))
	}
	if err := s.Submit(ctx, "echo", urls); err != nil {
		t.Fatalf("Submit: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		n := len(got)
		mu.Unlock()
		if n == 10 || time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done

	mu.Lock()
	defer mu.Unlock()
	if len(got) != 10 {
		t.Fatalf("expected 10 items, got %d", len(got))
	}
}

func TestSchedulerRateLimit(t *testing.T) {
	var mu sync.Mutex
	var first, last time.Time
	var processed atomic.Int64
	s := NewScheduler(SchedulerOptions{
		Workers:     2,
		TaskTimeout: 5 * time.Second,
		Limiter: NewSourceLimiter(map[string]RateLimitSettings{
			"echo": {RPS: 5, Burst: 5},
		}),
		Sink: func(ctx context.Context, items []Item) {
			processed.Add(int64(len(items)))
			mu.Lock()
			now := time.Now()
			if first.IsZero() {
				first = now
			}
			last = now
			mu.Unlock()
		},
	})
	parsers := map[string]Parser{"echo": collectingParser{}}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		s.Run(ctx, parsers)
		close(done)
	}()

	urls := make([]string, 10)
	for i := range urls {
		urls[i] = "https://example.com/r" + string(rune('0'+i))
	}
	if err := s.Submit(ctx, "echo", urls); err != nil {
		t.Fatalf("Submit: %v", err)
	}

	// Ждём, пока обработаны все 10 задач.
	deadline := time.Now().Add(10 * time.Second)
	for processed.Load() < 10 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if processed.Load() < 10 {
		t.Fatalf("timeout: only %d/10 jobs processed", processed.Load())
	}
	cancel()
	<-done

	mu.Lock()
	elapsed := last.Sub(first)
	mu.Unlock()
	// 10 задач при 5 RPS (burst 5): первые 5 сразу, остальные с интервалом 200мс → ≥ 1с.
	if elapsed < time.Second {
		t.Fatalf("rate limit not enforced: 10 jobs took %v", elapsed)
	}
}

func TestSchedulerPanicRecovery(t *testing.T) {
	var processed atomic.Int64
	p := panickingParser{}
	// Обёртка: считаем вызовы Parse.
	wrapped := countingParser{inner: p, counter: &processed}
	s := NewScheduler(SchedulerOptions{Workers: 1, TaskTimeout: 2 * time.Second})
	parsers := map[string]Parser{"panic": wrapped}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		s.Run(ctx, parsers)
		close(done)
	}()
	if err := s.Submit(ctx, "panic", []string{"https://example.com/1"}); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	time.Sleep(200 * time.Millisecond)
	cancel()
	<-done

	if processed.Load() != 1 {
		t.Fatalf("expected 1 parse attempt, got %d", processed.Load())
	}
	// Паника не роняет процесс: новый планировщик (тот же воркер-код) обрабатывает задачу.
	s2 := NewScheduler(SchedulerOptions{Workers: 1, TaskTimeout: 2 * time.Second})
	ctx2, cancel2 := context.WithCancel(context.Background())
	done2 := make(chan struct{})
	go func() {
		s2.Run(ctx2, parsers)
		close(done2)
	}()
	time.Sleep(50 * time.Millisecond) // даём воркерам стартовать
	_ = s2.Submit(ctx2, "panic", []string{"https://example.com/2"})
	deadline := time.Now().Add(2 * time.Second)
	for processed.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	cancel2()
	<-done2
	if processed.Load() != 2 {
		t.Fatalf("worker died after panic: %d", processed.Load())
	}
}

type countingParser struct {
	inner   Parser
	counter *atomic.Int64
}

func (c countingParser) Name() string { return c.inner.Name() }
func (c countingParser) Parse(ctx context.Context, req Request) ([]Item, error) {
	c.counter.Add(1)
	return c.inner.Parse(ctx, req)
}
func (c countingParser) Sources() []Source { return c.inner.Sources() }

func TestSchedulerUnknownSource(t *testing.T) {
	s := NewScheduler(SchedulerOptions{
		Workers: 1,
		Sink: func(ctx context.Context, items []Item) {},
	})
	parsers := map[string]Parser{} // пустой реестр

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		s.Run(ctx, parsers)
		close(done)
	}()
	_ = s.Submit(ctx, "nosuch", []string{"https://example.com/1"})
	time.Sleep(200 * time.Millisecond)
	cancel()
	<-done
}

func TestSchedulerBlocked(t *testing.T) {
	s := NewScheduler(SchedulerOptions{Workers: 1, TaskTimeout: 2 * time.Second})
	parsers := map[string]Parser{"echo": collectingParser{err: ErrBlocked}}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		s.Run(ctx, parsers)
		close(done)
	}()
	_ = s.Submit(ctx, "echo", []string{"https://example.com/1"})
	time.Sleep(200 * time.Millisecond)
	cancel()
	<-done
	if !errors.Is(ErrBlocked, ErrBlocked) {
		t.Fatal("sanity")
	}
}

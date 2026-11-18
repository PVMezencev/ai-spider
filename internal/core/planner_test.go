package core

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

// everySecondParser — парсер с одним источником.
type everySecondParser struct{}

func (e everySecondParser) Name() string { return "planner_test" }
func (e everySecondParser) Parse(ctx context.Context, req Request) ([]Item, error) {
	return []Item{NewItem("planner_test", "x", "1", req.URL, nil)}, nil
}
func (e everySecondParser) Sources() []Source {
	return []Source{{Kind: "list", Value: "https://example.com/list"}}
}

func TestPlannerAddSource(t *testing.T) {
	sched := NewScheduler(SchedulerOptions{Workers: 1, TaskTimeout: 2 * time.Second})
	parsers := map[string]Parser{"planner_test": everySecondParser{}}
	p := NewSourcePlanner(sched, parsers, nil)

	// Валидное расписание.
	if err := p.AddSource("planner_test", "* * * * * *"); err != nil {
		t.Fatalf("AddSource: %v", err)
	}

	// Неизвестный источник.
	if err := p.AddSource("nosuch", "* * * * *"); !errors.Is(err, &unknownSourceError{}) && err.Error() == "" {
		t.Fatalf("expected unknown source error: %v", err)
	}

	// Неверное cron-выражение.
	if err := p.AddSource("planner_test", "not a cron"); err == nil {
		t.Fatal("expected error for bad cron")
	}
}

func TestPlannerSchedulesRun(t *testing.T) {
	var submitted atomic.Int64
	sink := func(ctx context.Context, items []Item) { submitted.Add(int64(len(items))) }
	sched := NewScheduler(SchedulerOptions{
		Workers:     1,
		TaskTimeout: 2 * time.Second,
		Sink:        sink,
	})
	parsers := map[string]Parser{"planner_test": everySecondParser{}}
	p := NewSourcePlanner(sched, parsers, nil)

	// Расписание: каждая секунда.
	if err := p.AddSource("planner_test", "* * * * * *"); err != nil {
		t.Fatalf("AddSource: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		sched.Run(ctx, parsers)
		close(done)
	}()
	p.Start()

	// Ждём, пока расписание сгенерирует задачу и воркер её обработает.
	// "* * * * *" срабатывает на границе секунды — даём 3.5с.
	deadline := time.Now().Add(4 * time.Second)
	for submitted.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
	}
	cancel()
	p.Stop()
	<-done

	if submitted.Load() == 0 {
		t.Fatal("scheduled run did not produce items")
	}
}

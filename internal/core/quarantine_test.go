package core

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestQuarantineMarkAndCheck(t *testing.T) {
	q := NewQuarantine(time.Hour)
	if q.IsBlocked("ozon") {
		t.Fatal("fresh source must not be blocked")
	}
	q.Mark("ozon")
	if !q.IsBlocked("ozon") {
		t.Fatal("source must be blocked after Mark")
	}
	if q.IsBlocked("avito") {
		t.Fatal("other source must not be affected")
	}
	if r := q.Remaining("ozon"); r <= 0 || r > time.Hour {
		t.Fatalf("bad remaining: %v", r)
	}
	if q.Remaining("avito") != 0 {
		t.Fatal("remaining for unmarked source must be 0")
	}
}

func TestQuarantineExpiry(t *testing.T) {
	var now time.Time
	q := &Quarantine{
		until:    map[string]time.Time{},
		duration: time.Minute,
		now:      func() time.Time { return now },
	}
	now = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	q.Mark("ozon")
	if !q.IsBlocked("ozon") {
		t.Fatal("must be blocked right after Mark")
	}
	now = now.Add(30 * time.Second)
	if !q.IsBlocked("ozon") {
		t.Fatal("must still be blocked at 30s")
	}
	now = now.Add(31 * time.Second) // 61 секунда с момента Mark
	if q.IsBlocked("ozon") {
		t.Fatal("must expire after duration")
	}
	if len(q.until) != 0 {
		t.Fatal("expired entry must be cleaned up")
	}
}

func TestSchedulerQuarantine(t *testing.T) {
	q := NewQuarantine(time.Hour)
	s := NewScheduler(SchedulerOptions{
		Workers:    1,
		TaskTimeout: 2 * time.Second,
		Quarantine: q,
	})
	parsers := map[string]Parser{"echo": collectingParser{err: ErrBlocked}}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		s.Run(ctx, parsers)
		close(done)
	}()
	time.Sleep(50 * time.Millisecond)

	if err := s.Submit(ctx, "echo", []string{"https://example.com/1"}); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	// Ждём, пока задача уйдёт в blocked и источник — в карантин.
	deadline := time.Now().Add(2 * time.Second)
	for !q.IsBlocked("echo") && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if !q.IsBlocked("echo") {
		t.Fatal("source not quarantined after blocked job")
	}

	// Новые задачи в карантине не принимаются.
	if err := s.Submit(ctx, "echo", []string{"https://example.com/2"}); !errors.Is(err, ErrQuarantined) {
		t.Fatalf("expected ErrQuarantined, got %v", err)
	}
	cancel()
	<-done
}

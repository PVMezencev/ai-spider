package core

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestJobNewAndFinish(t *testing.T) {
	j := NewJob("echo", "https://example.com", 2, map[string]any{"a": 1})
	if j.Status != JobPending || j.ID != 0 {
		t.Fatalf("unexpected job: %+v", j)
	}
	j.Finish(JobDone, "")
	if j.Status != JobDone || j.FinishedAt == nil {
		t.Fatalf("finish failed: %+v", j)
	}
	j.Finish(JobBlocked, "captcha")
	if j.Error != "captcha" {
		t.Fatalf("error lost: %+v", j)
	}
}

func TestQueuePushPop(t *testing.T) {
	q := NewQueue(10)
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		if err := q.Push(ctx, NewJob("s", "u", i, nil)); err != nil {
			t.Fatalf("Push: %v", err)
		}
	}
	if q.Len() != 5 {
		t.Fatalf("Len = %d", q.Len())
	}
	for i := 0; i < 5; i++ {
		job, err := q.Pop(ctx)
		if err != nil {
			t.Fatalf("Pop: %v", err)
		}
		if job.Page != i {
			t.Fatalf("FIFO violated: got page %d, want %d", job.Page, i)
		}
	}
}

func TestQueueBackpressure(t *testing.T) {
	q := NewQueue(1)
	ctx := context.Background()
	if err := q.Push(ctx, NewJob("s", "u", 0, nil)); err != nil {
		t.Fatalf("Push: %v", err)
	}
	// Второй Push должен заблокироваться, пока очередь не освободится.
	pushed := make(chan struct{})
	go func() {
		if err := q.Push(ctx, NewJob("s", "u", 1, nil)); err != nil {
			t.Errorf("Push blocked: %v", err)
		}
		close(pushed)
	}()
	select {
	case <-pushed:
		t.Fatal("second Push returned before queue drained")
	case <-time.After(50 * time.Millisecond):
	}
	job, err := q.Pop(ctx)
	if err != nil || job.Page != 0 {
		t.Fatalf("Pop: %v %+v", err, job)
	}
	select {
	case <-pushed:
	case <-time.After(time.Second):
		t.Fatal("Push did not unblock after Pop")
	}
}

func TestQueueContextCancel(t *testing.T) {
	q := NewQueue(10)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()
	if _, err := q.Pop(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Pop cancel: %v", err)
	}
	// После отмены контекста Push должен сразу вернуть ошибку.
	for i := 0; i < 100; i++ {
		if err := q.Push(ctx, NewJob("s", "u", 0, nil)); errors.Is(err, context.Canceled) {
			return // cancel уже доставлен — всё корректно
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("Push did not observe canceled context in 100ms")
}

func TestQueueCloseDrains(t *testing.T) {
	q := NewQueue(10)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		_ = q.Push(ctx, NewJob("s", "u", i, nil))
	}
	q.Close()
	for i := 0; i < 3; i++ {
		if _, err := q.Pop(ctx); err != nil {
			t.Fatalf("Pop after close (drain): %v", err)
		}
	}
	if _, err := q.Pop(ctx); err == nil {
		t.Fatal("Pop on closed empty queue must error")
	}
}

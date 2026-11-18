package core

import (
	"context"
	"errors"
	"sync"
)

// ErrClosed — очередь закрыта и опустошена.
var ErrClosed = errors.New("core: queue is closed")

// ErrQueueFull — очередь заполнена (backpressure).
var ErrQueueFull = errors.New("core: queue is full")

// Queue — очередь задач с ограничением размера (backpressure).
// Push блокирует, пока есть место; Pop блокирует, пока есть задача.
type Queue struct {
	mu     sync.Mutex
	closed bool
	ch     chan Job
}

// NewQueue создаёт очередь на capacity задач.
func NewQueue(capacity int) *Queue {
	if capacity <= 0 {
		capacity = 1024
	}
	return &Queue{ch: make(chan Job, capacity)}
}

// Push кладёт задачу в очередь, блокируясь при заполнении.
func (q *Queue) Push(ctx context.Context, job Job) error {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return ErrClosed
	}
	q.mu.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case q.ch <- job:
		return nil
	}
}

// Pop извлекает задачу, блокируясь до её появления или отмены контекста.
// На закрытой и опустошенной очереди возвращает ErrClosed.
func (q *Queue) Pop(ctx context.Context) (Job, error) {
	select {
	case job, ok := <-q.ch:
		if !ok {
			return Job{}, ErrClosed
		}
		return job, nil
	case <-ctx.Done():
		return Job{}, ctx.Err()
	}
}

// Len — текущее число задач в очереди.
func (q *Queue) Len() int { return len(q.ch) }

// Close закрывает очередь: накопленные задачи остаются доступными,
// после их опустошения Pop возвращает ErrClosed. Дальнейшие Push — ErrClosed.
func (q *Queue) Close() {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return
	}
	q.closed = true
	q.mu.Unlock()
	close(q.ch)
}

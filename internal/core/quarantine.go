package core

import (
	"sync"
	"time"
)

// Quarantine — карантин источников при блокировке (CAPTCHA, антибот).
// Во время карантина планировщик не выдаёт задачи источника.
type Quarantine struct {
	mu       sync.Mutex
	until    map[string]time.Time
	duration time.Duration
	now      func() time.Time
}

// NewQuarantine создаёт карантин с длительностью по умолчанию (30 минут).
func NewQuarantine(duration time.Duration) *Quarantine {
	if duration <= 0 {
		duration = 30 * time.Minute
	}
	return &Quarantine{
		until:    map[string]time.Time{},
		duration: duration,
		now:      time.Now,
	}
}

// Mark переводит источник в карантин.
func (q *Quarantine) Mark(source string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.until[source] = q.now().Add(q.duration)
}

// IsBlocked — находится ли источник сейчас в карантине.
func (q *Quarantine) IsBlocked(source string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	until, ok := q.until[source]
	if !ok {
		return false
	}
	if q.now().After(until) {
		delete(q.until, source)
		return false
	}
	return true
}

// Remaining — сколько времени осталось до конца карантина (0, если нет).
func (q *Quarantine) Remaining(source string) time.Duration {
	q.mu.Lock()
	defer q.mu.Unlock()
	until, ok := q.until[source]
	if !ok {
		return 0
	}
	if d := time.Until(until); d > 0 {
		return d
	}
	delete(q.until, source)
	return 0
}

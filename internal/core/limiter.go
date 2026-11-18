package core

import (
	"context"
	"sync"

	"golang.org/x/time/rate"
)

// SourceLimiter — token bucket rate-limit на каждый источник.
type SourceLimiter struct {
	mu      sync.RWMutex
	buckets map[string]*rate.Limiter
}

// NewSourceLimiter создаёт ограничители для источников из конфига.
func NewSourceLimiter(settings map[string]RateLimitSettings) *SourceLimiter {
	l := &SourceLimiter{buckets: map[string]*rate.Limiter{}}
	for name, s := range settings {
		l.buckets[name] = rate.NewLimiter(rate.Limit(s.RPS), s.Burst)
	}
	return l
}

// RateLimitSettings — параметры ограничения для источника.
type RateLimitSettings struct {
	RPS   float64 // запросов в секунду
	Burst int     // максимальный всплеск
}

// Wait блокирует до тех пор, пока источник разрешит запрос.
// Неизвестный источник не ограничивается.
func (l *SourceLimiter) Wait(ctx context.Context, source string) error {
	l.mu.RLock()
	bucket, ok := l.buckets[source]
	l.mu.RUnlock()
	if !ok {
		return nil
	}
	return bucket.Wait(ctx)
}

// Allow — неблокирующая проверка: можно ли делать запрос сейчас.
func (l *SourceLimiter) Allow(source string) bool {
	l.mu.RLock()
	bucket, ok := l.buckets[source]
	l.mu.RUnlock()
	if !ok {
		return true
	}
	return bucket.Allow()
}

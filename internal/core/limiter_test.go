package core

import (
	"context"
	"testing"
	"time"
)

func TestLimiterRate(t *testing.T) {
	l := NewSourceLimiter(map[string]RateLimitSettings{
		"echo": {RPS: 2, Burst: 2},
	})
	ctx := context.Background()

	start := time.Now()
	for i := 0; i < 10; i++ {
		if err := l.Wait(ctx, "echo"); err != nil {
			t.Fatalf("Wait: %v", err)
		}
	}
	elapsed := time.Since(start)
	// 10 запросов при 2 RPS: первые 2 сразу (burst), остальные по 500мс → ≥ 4с.
	if elapsed < 4*time.Second {
		t.Fatalf("rate limit not enforced: 10 requests took %v", elapsed)
	}
}

func TestLimiterUnknownSource(t *testing.T) {
	l := NewSourceLimiter(map[string]RateLimitSettings{
		"echo": {RPS: 1, Burst: 1},
	})
	start := time.Now()
	for i := 0; i < 10; i++ {
		if err := l.Wait(context.Background(), "unknown"); err != nil {
			t.Fatalf("Wait: %v", err)
		}
	}
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("unknown source must not be limited: %v", elapsed)
	}
}

func TestLimiterAllow(t *testing.T) {
	l := NewSourceLimiter(map[string]RateLimitSettings{
		"echo": {RPS: 1, Burst: 1},
	})
	if !l.Allow("echo") {
		t.Fatal("first Allow must be true (burst)")
	}
	if l.Allow("echo") {
		t.Fatal("second Allow immediately must be false")
	}
	if !l.Allow("unknown") {
		t.Fatal("unknown source must always allow")
	}
}

func TestLimiterContextCancel(t *testing.T) {
	l := NewSourceLimiter(map[string]RateLimitSettings{
		"echo": {RPS: 0.001, Burst: 0}, // почти никогда не выдаёт токены
	})
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := l.Wait(ctx, "echo"); err == nil {
		t.Fatal("expected context deadline error")
	}
}

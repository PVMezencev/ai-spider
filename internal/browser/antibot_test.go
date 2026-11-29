package browser

import (
	"context"
	"testing"
	"time"
)

func TestBrowserDefaultOptions(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{Headless: true})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	// Проверяем, что дефолты установлены.
	if b.opts.UserAgent == "" {
		t.Fatal("expected default UserAgent")
	}
	if b.opts.Viewport.Width != 1920 || b.opts.Viewport.Height != 1080 {
		t.Fatalf("expected default Viewport 1920x1080, got %dx%d", b.opts.Viewport.Width, b.opts.Viewport.Height)
	}
	if b.opts.Locale != "ru-RU" {
		t.Fatalf("expected default Locale ru-RU, got %q", b.opts.Locale)
	}
	if b.opts.TimezoneID != "Europe/Moscow" {
		t.Fatalf("expected default TimezoneID Europe/Moscow, got %q", b.opts.TimezoneID)
	}
}

func TestBrowserCustomOptions(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{
		Headless:   true,
		UserAgent:  "Custom-UA/1.0",
		Viewport:   Viewport{Width: 800, Height: 600},
		Locale:     "en-US",
		TimezoneID: "America/New_York",
	})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	if b.opts.UserAgent != "Custom-UA/1.0" {
		t.Fatalf("expected custom UserAgent, got %q", b.opts.UserAgent)
	}
	if b.opts.Viewport.Width != 800 || b.opts.Viewport.Height != 600 {
		t.Fatalf("expected custom Viewport 800x600, got %dx%d", b.opts.Viewport.Width, b.opts.Viewport.Height)
	}
	if b.opts.Locale != "en-US" {
		t.Fatalf("expected custom Locale en-US, got %q", b.opts.Locale)
	}
	if b.opts.TimezoneID != "America/New_York" {
		t.Fatalf("expected custom TimezoneID America/New_York, got %q", b.opts.TimezoneID)
	}
}

func TestBrowserDelay(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{
		Headless: true,
		DelayMin: 100 * time.Millisecond,
		DelayMax: 200 * time.Millisecond,
	})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	// Проверяем, что Delay возвращает значение в диапазоне.
	for i := 0; i < 10; i++ {
		delay := b.Delay()
		if delay < 100*time.Millisecond || delay > 200*time.Millisecond {
			t.Fatalf("delay %v out of range [100ms, 200ms]", delay)
		}
	}
}

func TestBrowserDelayZero(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{
		Headless: true,
		DelayMin: 0,
		DelayMax: 0,
	})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	// Если задержки не заданы — возвращаем дефолтные (500ms-2s).
	delay := b.Delay()
	if delay < 500*time.Millisecond || delay > 2*time.Second {
		t.Fatalf("expected default delay in [500ms, 2s], got %v", delay)
	}
}

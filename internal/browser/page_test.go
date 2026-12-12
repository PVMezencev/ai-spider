package browser

import (
	"context"
	"testing"
	"time"
)

func TestPageHTML(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{Headless: true})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	ctxBrowser, err := b.NewContext(ctx)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	page, err := ctxBrowser.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}
	p := NewPage(page)

	// Открываем about:blank.
	if err := p.Goto("about:blank", 10*time.Second); err != nil {
		t.Fatalf("Goto: %v", err)
	}

	html, err := p.HTML()
	if err != nil {
		t.Fatalf("HTML: %v", err)
	}
	if html == "" {
		t.Fatal("expected non-empty HTML")
	}
}

func TestPageWaitSelector(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{Headless: true})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	ctxBrowser, err := b.NewContext(ctx)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	page, err := ctxBrowser.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}
	p := NewPage(page)

	// Устанавливаем контент с селектором.
	if err := p.RawPage().SetContent(`<div id="test">Hello</div>`); err != nil {
		t.Fatalf("SetContent: %v", err)
	}

	// Ждём селектор.
	if err := p.WaitSelector("#test", 5*time.Second); err != nil {
		t.Fatalf("WaitSelector: %v", err)
	}
}

func TestPageEvaluate(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{Headless: true})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	ctxBrowser, err := b.NewContext(ctx)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	page, err := ctxBrowser.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}
	p := NewPage(page)

	// Выполняем JS.
	result, err := p.Evaluate("1 + 1")
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	// playwright-go возвращает целые числа как int (parseValue).
	if result != 2 {
		t.Fatalf("expected 2, got %v (%T)", result, result)
	}
}

func TestPageScreenshot(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{Headless: true})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	ctxBrowser, err := b.NewContext(ctx)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	page, err := ctxBrowser.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}
	p := NewPage(page)

	if err := p.Goto("about:blank", 10*time.Second); err != nil {
		t.Fatalf("Goto: %v", err)
	}

	screenshot, err := p.Screenshot()
	if err != nil {
		t.Fatalf("Screenshot: %v", err)
	}
	if len(screenshot) == 0 {
		t.Fatal("expected non-empty screenshot")
	}
}

func TestPageClick(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{Headless: true})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	ctxBrowser, err := b.NewContext(ctx)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	page, err := ctxBrowser.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}
	p := NewPage(page)

	// Устанавливаем контент с кнопкой.
	if err := p.RawPage().SetContent(`<button id="btn">Click</button>`); err != nil {
		t.Fatalf("SetContent: %v", err)
	}

	// Кликаем.
	if err := p.Click("#btn"); err != nil {
		t.Fatalf("Click: %v", err)
	}
}

func TestPageScrollToBottom(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{Headless: true})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	ctxBrowser, err := b.NewContext(ctx)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	page, err := ctxBrowser.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}
	p := NewPage(page)

	if err := p.Goto("about:blank", 10*time.Second); err != nil {
		t.Fatalf("Goto: %v", err)
	}

	// Прокручиваем.
	if err := p.ScrollToBottom(2); err != nil {
		t.Fatalf("ScrollToBottom: %v", err)
	}
}

func TestPageURL(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{Headless: true})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	ctxBrowser, err := b.NewContext(ctx)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	page, err := ctxBrowser.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}
	p := NewPage(page)

	if err := p.Goto("about:blank", 10*time.Second); err != nil {
		t.Fatalf("Goto: %v", err)
	}

	if p.URL() != "about:blank" {
		t.Fatalf("expected about:blank, got %q", p.URL())
	}
}

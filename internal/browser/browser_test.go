package browser

import (
	"context"
	"testing"
	"time"
)

func TestBrowserStartClose(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	b, err := New(ctx, Options{
		Headless: true,
	})
	if err != nil {
		t.Skipf("browser not available: %v", err)
	}
	defer b.Close()

	if b.IsClosed() {
		t.Fatal("browser should be open")
	}

	// Создаём контекст и страницу.
	ctxBrowser, err := b.NewContext(ctx)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}

	page, err := ctxBrowser.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}

	// Открываем about:blank.
	if _, err := page.Goto("about:blank"); err != nil {
		t.Fatalf("Goto: %v", err)
	}

	// Закрываем.
	_ = page.Close()
	_ = ctxBrowser.Close()

	b.Close()
	if !b.IsClosed() {
		t.Fatal("browser should be closed")
	}
}

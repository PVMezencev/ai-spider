// Package browser — инкапсуляция playwright-go для парсинга JS-сайтов.
package browser

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/mxschmitt/playwright-go"
)

// Viewport — размеры окна браузера.
type Viewport struct {
	Width  int
	Height int
}

// Options — настройки браузера.
type Options struct {
	ExecutablePath string
	Headless       bool
	Proxy          *url.URL
	UserAgent      string
	Viewport       Viewport
	Locale         string
	TimezoneID     string
}

// Browser — обёртка над playwright.Browser.
type Browser struct {
	playwright *playwright.Playwright
	browser    playwright.Browser
	opts       Options
	closed     bool
}

// New создаёт и запускает браузер.
func New(ctx context.Context, opts Options) (*Browser, error) {
	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("browser: run playwright: %w", err)
	}

	opts.Headless = true // всегда headless для spider

	browserOpts := playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(opts.Headless),
	}

	if opts.ExecutablePath != "" {
		browserOpts.ExecutablePath = playwright.String(opts.ExecutablePath)
	}
	if opts.Proxy != nil {
		browserOpts.Proxy = &playwright.Proxy{Server: opts.Proxy.String()}
	}

	b, err := pw.Chromium.Launch(browserOpts)
	if err != nil {
		_ = pw.Stop()
		return nil, fmt.Errorf("browser: launch chromium: %w", err)
	}

	return &Browser{
		playwright: pw,
		browser:    b,
		opts:       opts,
	}, nil
}

// Close закрывает браузер и останавливает playwright.
func (b *Browser) Close() error {
	if b.closed {
		return nil
	}
	b.closed = true
	if b.browser != nil {
		_ = b.browser.Close()
	}
	if b.playwright != nil {
		_ = b.playwright.Stop()
	}
	return nil
}

// NewContext создаёт новый контекст браузера.
func (b *Browser) NewContext(ctx context.Context) (playwright.BrowserContext, error) {
	contextOpts := playwright.BrowserNewContextOptions{}
	if b.opts.UserAgent != "" {
		contextOpts.UserAgent = playwright.String(b.opts.UserAgent)
	}
	if b.opts.Locale != "" {
		contextOpts.Locale = playwright.String(b.opts.Locale)
	}
	if b.opts.TimezoneID != "" {
		contextOpts.TimezoneId = playwright.String(b.opts.TimezoneID)
	}
	if b.opts.Viewport.Width > 0 && b.opts.Viewport.Height > 0 {
		contextOpts.Viewport = &playwright.Size{
			Width:  b.opts.Viewport.Width,
			Height: b.opts.Viewport.Height,
		}
	}
	return b.browser.NewContext(contextOpts)
}

// IsClosed — закрыт ли браузер.
func (b *Browser) IsClosed() bool {
	return b.closed || b.browser == nil
}

// DefaultTimeout — таймаут по умолчанию.
const DefaultTimeout = 30 * time.Second

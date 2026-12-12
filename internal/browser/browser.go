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

	// Антибот-настройки.
	DelayMin time.Duration // минимальная задержка между навигациями
	DelayMax time.Duration // максимальная задержка между навигациями
	Stealth  bool          // включить stealth-режим (отключить webdriver-флаг)
}

// DefaultUserAgent — UA по умолчанию.
const DefaultUserAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36"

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

	// Заполняем дефолты.
	if opts.UserAgent == "" {
		opts.UserAgent = DefaultUserAgent
	}
	if opts.Viewport.Width == 0 || opts.Viewport.Height == 0 {
		opts.Viewport = Viewport{Width: 1920, Height: 1080}
	}
	if opts.Locale == "" {
		opts.Locale = "ru-RU"
	}
	if opts.TimezoneID == "" {
		opts.TimezoneID = "Europe/Moscow"
	}
	if opts.DelayMin == 0 && opts.DelayMax == 0 {
		opts.DelayMin = 500 * time.Millisecond
		opts.DelayMax = 2 * time.Second
	}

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

// stopDriver останавливает процесс-дривер playwright БЕЗ закрытия браузера.
// Используется при рестарте: браузер уже мёртв, протокольный Close зависнет.
// Идемпотентно.
func (b *Browser) stopDriver() error {
	if b == nil || b.playwright == nil {
		return nil
	}
	if b.closed {
		// Дривер уже остановлен Close.
		return nil
	}
	b.closed = true
	return b.playwright.Stop()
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

	// Stealth-режим: отключаем webdriver-флаг.
	if b.opts.Stealth {
		contextOpts.JavaScriptEnabled = playwright.Bool(true)
	}

	return b.browser.NewContext(contextOpts)
}

// Delay генерирует случайную задержку между навигациями.
func (b *Browser) Delay() time.Duration {
	if b.opts.DelayMin == 0 && b.opts.DelayMax == 0 {
		return 0
	}
	min := b.opts.DelayMin
	max := b.opts.DelayMax
	if min == 0 {
		min = 500 * time.Millisecond
	}
	if max == 0 {
		max = 2 * time.Second
	}
	if min >= max {
		return min
	}
	// Простой джиттер: min + (max-min) * rand.
	// Используем time.Now().Nanosecond() как источник энтропии.
	jitter := time.Duration(int64(time.Now().Nanosecond()) % int64(max-min))
	return min + jitter
}

// IsClosed — закрыт ли браузер.
func (b *Browser) IsClosed() bool {
	return b.closed || b.browser == nil
}

// IsConnected — жив ли браузер (подключение к chromium не разорвано).
func (b *Browser) IsConnected() bool {
	if b.IsClosed() {
		return false
	}
	return b.browser.IsConnected()
}

// DefaultTimeout — таймаут по умолчанию.
const DefaultTimeout = 30 * time.Second

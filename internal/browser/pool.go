package browser

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"sync"
	"time"
)

// FetchOpts — настройки Fetch.
type FetchOpts struct {
	WaitSelector string        // селектор для ожидания
	Timeout      time.Duration // таймаут, по умолчанию 30с
	JSBeforeLoad string        // JS для выполнения перед загрузкой
}

// Pool — пул страниц браузера.
type Pool struct {
	browser *Browser
	pages   chan *Page
	size    int
	mu      sync.Mutex
	closed  bool
	name    string
	metrics *Metrics
	logger  *slog.Logger

	// restartMu защищает рестарт браузера (одновременно один).
	restartMu sync.Mutex
	// restarts — счётчик рестартов (для тестов).
	restarts int
}

// NewPool создаёт пул страниц.
func NewPool(ctx context.Context, b *Browser, size int) (*Pool, error) {
	return newPool(ctx, b, size, "default", nil)
}

// NewPoolNamed создаёт пул страниц с именем (для метрик).
func NewPoolNamed(ctx context.Context, b *Browser, size int, name string) (*Pool, error) {
	return newPool(ctx, b, size, name, nil)
}

func newPool(ctx context.Context, b *Browser, size int, name string, metrics *Metrics) (*Pool, error) {
	if size <= 0 {
		size = 2
	}
	if name == "" {
		name = "default"
	}

	p := &Pool{
		browser: b,
		pages:   make(chan *Page, size),
		size:    size,
		name:    name,
		metrics: metrics,
		logger:  slog.Default(),
	}

	// Создаём страницы.
	for i := 0; i < size; i++ {
		page, err := p.newPage(ctx)
		if err != nil {
			p.Close()
			return nil, fmt.Errorf("browser: pool create page %d: %w", i, err)
		}
		p.pages <- page
	}

	return p, nil
}

// newPage создаёт новую страницу.
func (p *Pool) newPage(ctx context.Context) (*Page, error) {
	context, err := p.browser.NewContext(ctx)
	if err != nil {
		return nil, err
	}
	page, err := context.NewPage()
	if err != nil {
		_ = context.Close()
		return nil, err
	}
	return NewPage(page), nil
}

// ensureBrowser проверяет, что браузер жив; если упал — рестартует его и пул.
func (p *Pool) ensureBrowser(ctx context.Context) error {
	if p.browser.IsConnected() {
		return nil
	}

	p.restartMu.Lock()
	defer p.restartMu.Unlock()

	// Двойная проверка (другая горутина могла уже рестартнуть).
	if p.browser.IsConnected() {
		return nil
	}

	p.logger.Warn("browser crashed, restarting", "pool", p.name)
	if err := p.restartBrowser(ctx); err != nil {
		return fmt.Errorf("browser: restart: %w", err)
	}
	return nil
}

// restartBrowser останавливает старый браузер и запускает новый.
// Вызывается под p.restartMu (см. ensureBrowser).
func (p *Pool) restartBrowser(ctx context.Context) error {
	// Старая страница принадлежит мёртвому браузеру — отбрасываем её.
	// Сначала закрываем канал, чтобы range завершился когда буфер пуст.
	oldPages := p.pages
	p.pages = make(chan *Page, p.size)
	close(oldPages)
	for range oldPages {
		// старые страницы уже недействительны
	}

	// Останавливаем старый процесс playwright БЕЗ закрытия браузера:
	// браузер уже мёртв (IsConnected == false), протокольный Close зависнет.
	oldOpts := p.browser.opts
	if p.browser != nil {
		_ = p.browser.stopDriver()
	}

	b, err := New(ctx, oldOpts)
	if err != nil {
		return err
	}
	p.browser = b
	p.restarts++

	// Инкремент метрики рестартов.
	if p.metrics != nil && p.metrics.RestartsTotal != nil {
		p.metrics.RestartsTotal.WithLabelValues("crash").Inc()
	}

	// Пересоздаём страницы пула.
	for i := 0; i < p.size; i++ {
		page, err := p.newPage(ctx)
		if err != nil {
			return fmt.Errorf("browser: recreate page %d: %w", i, err)
		}
		p.pages <- page
	}

	p.logger.Info("browser restarted", "pool", p.name, "restarts", p.restarts)
	return nil
}

// Acquire забирает страницу из пула.
func (p *Pool) Acquire(ctx context.Context) (*Page, error) {
	if p.closed {
		return nil, fmt.Errorf("browser: pool is closed")
	}
	if err := p.ensureBrowser(ctx); err != nil {
		return nil, err
	}
	select {
	case page := <-p.pages:
		p.observeActive(1)
		return page, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Release возвращает страницу в пул.
func (p *Pool) Release(page *Page) {
	if p.closed {
		return
	}
	select {
	case p.pages <- page:
		p.observeActive(-1)
	default:
		// Пул переполнен — закрываем страницу.
		_ = page.Close()
		p.observeActive(-1)
	}
}

// observeActive обновляет метрику активных страниц.
func (p *Pool) observeActive(delta int) {
	if p.metrics == nil || p.metrics.PagesActive == nil {
		return
	}
	p.metrics.PagesActive.WithLabelValues(p.name).Add(float64(delta))
}

// Fetch открывает URL и возвращает страницу.
func (p *Pool) Fetch(ctx context.Context, url string, opts FetchOpts) (*Page, error) {
	if opts.Timeout <= 0 {
		opts.Timeout = DefaultTimeout
	}

	start := time.Now()
	page, err := p.Acquire(ctx)
	if err != nil {
		return nil, err
	}

	// Антибот: случайная задержка перед навигацией.
	if delay := p.browser.Delay(); delay > 0 {
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			p.Release(page)
			p.observeFetch(url, start)
			return nil, ctx.Err()
		}
	}

	// Открываем URL.
	if err := page.Goto(url, opts.Timeout); err != nil {
		p.Release(page)
		p.observeFetch(url, start)
		return nil, fmt.Errorf("browser: goto %s: %w", url, err)
	}

	// Ждём селектор, если указан.
	if opts.WaitSelector != "" {
		if err := page.WaitSelector(opts.WaitSelector, opts.Timeout); err != nil {
			p.Release(page)
			p.observeFetch(url, start)
			return nil, fmt.Errorf("browser: wait selector %s: %w", opts.WaitSelector, err)
		}
	}

	p.logger.Info("browser fetch", "url", url, "duration", time.Since(start).Round(time.Millisecond))
	p.observeFetch(url, start)
	return page, nil
}

// observeFetch фиксирует длительность Fetch в метриках.
func (p *Pool) observeFetch(rawURL string, start time.Time) {
	if p.metrics == nil || p.metrics.FetchDuration == nil {
		return
	}
	// Не используем сам URL как label (кардинальность) — только host.
	host := "unknown"
	if u, err := url.Parse(rawURL); err == nil && u.Host != "" {
		host = u.Host
	}
	p.metrics.FetchDuration.WithLabelValues(host).Observe(time.Since(start).Seconds())
}

// Restarts — сколько раз браузер рестартнулся (для тестов).
func (p *Pool) Restarts() int {
	p.restartMu.Lock()
	defer p.restartMu.Unlock()
	return p.restarts
}

// Size — размер пула.
func (p *Pool) Size() int { return p.size }

// FreeCount — сколько страниц свободно.
func (p *Pool) FreeCount() int { return len(p.pages) }

// Close закрывает пул и все страницы.
func (p *Pool) Close() error {
	if p.closed {
		return nil
	}
	p.closed = true

	p.restartMu.Lock()
	pages := p.pages
	p.pages = make(chan *Page) // пустой канал, чтобы Release не падал
	p.restartMu.Unlock()

	// Страницы принадлежат браузеру; его Close корректно утилизирует
	// все контексты и страницы. Не закрываем страницы напрямую —
	// это зависнет, если браузер уже мёртв.
	close(pages)
	for range pages {
		// старые страницы игнорируем
	}

	// Закрываем браузер пула (за которого отвечает пул).
	if p.browser != nil {
		return p.browser.Close()
	}
	return nil
}

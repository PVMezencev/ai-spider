package browser

import (
	"fmt"
	"time"

	"github.com/mxschmitt/playwright-go"
)

// Page — обёртка над playwright.Page с удобными методами.
type Page struct {
	page playwright.Page
}

// NewPage создаёт обёртку над playwright.Page.
func NewPage(page playwright.Page) *Page {
	return &Page{page: page}
}

// HTML возвращает HTML-контент страницы.
func (p *Page) HTML() (string, error) {
	return p.page.Content()
}

// WaitSelector ждёт появления селектора.
func (p *Page) WaitSelector(selector string, timeout time.Duration) error {
	timeoutMs := float64(timeout.Milliseconds())
	_, err := p.page.WaitForSelector(selector, playwright.PageWaitForSelectorOptions{
		Timeout: &timeoutMs,
	})
	return err
}

// Evaluate выполняет JavaScript-выражение.
func (p *Page) Evaluate(js string, args ...any) (any, error) {
	return p.page.Evaluate(js, args...)
}

// Screenshot делает скриншот страницы.
func (p *Page) Screenshot() ([]byte, error) {
	return p.page.Screenshot()
}

// Click кликает по элементу.
func (p *Page) Click(selector string) error {
	return p.page.Click(selector)
}

// ScrollToBottom прокручивает страницу вниз n раз (для lazy-контента).
func (p *Page) ScrollToBottom(n int) error {
	for i := 0; i < n; i++ {
		_, err := p.page.Evaluate("window.scrollTo(0, document.body.scrollHeight)")
		if err != nil {
			return fmt.Errorf("browser: scroll: %w", err)
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil
}

// Goto открывает URL.
func (p *Page) Goto(url string, timeout time.Duration) error {
	timeoutMs := float64(timeout.Milliseconds())
	_, err := p.page.Goto(url, playwright.PageGotoOptions{
		Timeout: &timeoutMs,
	})
	return err
}

// Close закрывает страницу.
func (p *Page) Close() error {
	return p.page.Close()
}

// URL возвращает текущий URL страницы.
func (p *Page) URL() string {
	return p.page.URL()
}

// RawPage возвращает исходный playwright.Page.
func (p *Page) RawPage() playwright.Page {
	return p.page
}

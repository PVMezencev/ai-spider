# Этап 6. Playwright-браузеры — декомпозиция

Цель этапа: JS/SPA-сайты парсятся через playwright-go; лимиты ресурсов соблюдены.

## T6.1. Инкапсуляция playwright-go
- Файл `internal/browser/browser.go`:
  ```go
  type Browser struct { ... } // playwright.Browser + настройки
  func New(ctx context.Context, opts Options) (*Browser, error)
  func (b *Browser) Close() error
  type Options struct {
      ExecutablePath string
      Headless       bool
      Proxy          *url.URL
      UserAgent      string
      Viewport       Viewport
  }
  ```
- Запуск chromium: `playwright.Chromium().Launch(ctx, opts)`.
- **Критерий**: тест — браузер стартует, открывает about:blank, закрывается.

## T6.2. Пул страниц и Fetch
- Файл `internal/browser/pool.go`:
  - `Pool{browser, pages chan *Page, size int}` (конфиг: 1–3 браузера, N страниц).
  - `Fetch(ctx, url, FetchOpts) (*Page, error)`:
    - Взять страницу из пула → `Goto(url)` → ждать `load`/селектор → вернуть.
    - После использования — сброс (новый контекст или reload) и возврат в пул.
  - `FetchOpts{WaitSelector string, Timeout time.Duration, JSBeforeLoad string}`.
- **Критерий**: тест — 2 параллельных Fetch не конфликтуют; лимит страниц соблюдается.

## T6.3. API страницы
- В `internal/browser/page.go`:
  ```go
  type Page struct { ... }
  func (p *Page) HTML() (string, error)
  func (p *Page) WaitSelector(sel string, timeout time.Duration) error
  func (p *Page) Evaluate(js string, args ...any) (any, error)
  func (p *Page) Screenshot() ([]byte, error)
  func (p *Page) Click(sel string) error
  func (p *Page) ScrollToBottom(n int) error  // подгрузка lazy-контента
  ```
- **Критерий**: тесты на тестовой SPA-странице (локальный сервер с JS).

## T6.4. Антибот-настройки
- В Options: UA, viewport, locale, timezone.
- Задержки между навигациями (джиттер, конфиг).
- Прокси — те же, что у httpclient (общий пул).
- Опционально: `Stealth`-настройки (отключение webdriver-флага и т.п.) — документировать.
- **Критерий**: тест — запросы идут через прокси (проверка по IP на тестовом сервере).

## T6.5. Обработка ошибок и таймауты ✅
- Таймаут на Fetch (конфиг, по умолчанию 30с) → ошибка, страница в пул.
- Детект CAPTCHA-страницы (селектор/паттерн) → `core.ErrBlocked`.
- Падение браузера (segfault chromium) → рестарт браузера и пула, лог.
- **Критерий**: тест — убить chromium → следующий Fetch стартует новый браузер.

## T6.6. Пример: парсер SPA-сайта
- `parsers/<spa_example>/parser.go`:
  - Стратегия: browser (не httpclient).
  - Fetch → WaitSelector на контент → HTML → разбор goquery/XPath.
  - Лимит: не более M одновременных страниц (общий пул).
- **Критерий**: e2e — JS-страница отрендерена, Items извлечены.

## T6.7. Docker: chromium + зависимости
- Dockerfile: базовый образ с chromium (`playwright install --with-deps chromium`
  или debian + apt-пакеты).
- Переменная `PLAYWRIGHT_BROWSERS_PATH`.
- **Критерий**: в контейнере `browser.New` работает, тест T6.1 зелёный.

## T6.8. Метрики и логирование браузера ✅
- Метрики: `spider_browser_pages_active`, `spider_browser_fetch_duration`,
  `spider_browser_restarts_total`.
- Лог: URL, длительность, ошибки (уровень info/warn).
- **Критерий**: метрики видны в /metrics после прогона SPA-парсера.

# Этап 1. HTTP-клиент и планировщик — декомпозиция

Цель этапа: тестовый парсер «эхо» парсит список URL с rate-limit, ретраями, персистентностью задач.

## T1.1. `internal/httpclient`: базовый клиент ✅
- Файл `internal/httpclient/client.go`:
  ```go
  type Client struct {
      http     *http.Client
      proxyPool *ProxyPool
      uas      []string // ротация User-Agent
      limiter  *rate.Limiter // общий лимит RPS
  }
  func New(opts Options) *Client
  func (c *Client) Get(ctx context.Context, url string) (*Response, error)
  type Response struct { Body []byte; Status int; Headers http.Header; FinalURL string }
  ```
- Таймауты по умолчанию (30с), настройка через Options.
- **Критерий**: unit-тест на httptest-сервер: GET, таймаут, код 500.

## T1.2. Прокси-пул ✅
- Файл `internal/httpclient/proxy.go`:
  - `ProxyPool{proxies []url.URL, idx atomic.Int64}` — round-robin.
  - `Next() *url.URL` — следующий прокси (или nil, если пул пуст).
  - Опционально: отметка «мёртвых» прокси после N ошибок.
- Интеграция в Client: каждый запрос берёт прокси из пула.
- **Критерий**: тест — 3 прокси в пуле, 3 запроса → 3 разных адреса (httptest).

## T1.3. Ретраи с backoff и ротация UA ✅
- В `Client.Get`: обёртка `retry.Do(ctx, n=3, backoff=exp)`.
- Каждый ретрай — новый UA из списка.
- Ретраим только на: 429, 5xx, таймаут, сетевые ошибки. Не ретраим на 404/403.
- **Критерий**: тест — сервер возвращает 500 два раза, потом 200 → успех за 3 попытки.

## T1.4. Модель задач и очередь ✅
- Файл `internal/core/job.go`:
  ```go
  type Job struct {
      ID        int64
      Source    string
      URL       string
      Page      int
      Options   map[string]any
      Status    JobStatus // pending, running, done, failed, blocked
      CreatedAt time.Time
      FinishedAt *time.Time
      Error     string
  }
  ```
- Файл `internal/core/queue.go`:
  - `Queue` на chan + mutex; `Push`, `Pop(ctx)`.
  - Ограничение размера (backpressure).
- **Критерий**: тесты: push/pop, backpressure при полном канале, ctx-отмена.

## T1.5. Персистентность задач в PostgreSQL ✅
- Файл `internal/storage/postgres.go` (задел под этап 2):
  - `JobStore{Push, UpdateStatus, ListPending}`.
  - Таблица `jobs` (DDL в отдельном файле `migrations/001_jobs.sql`).
- Очередь при старте восстанавливает pending-задачи из БД.
- **Критерий**: тест с testcontainers (или skip без PG): push → рестарт → задачи на месте.

## T1.6. Rate-limit per source ✅
- Файл `internal/core/limiter.go`:
  - `SourceLimiter{buckets map[string]*rate.Limiter}` — token bucket на источник.
  - Конфиг: RPS и burst на каждый source (из YAML).
- Планировщик перед выдачей задачи воркеру вызывает `bucket.Wait(ctx)`.
- **Критерий**: тест — лимит 2 RPS, 10 задач → длительность ≥ 4с.

## T1.7. Планировщик и воркеры ✅
- Файл `internal/core/scheduler.go`:
  - `Scheduler{queue, workers int, limiters}`.
  - `Submit(source string, urls []string)` — генерирует Job'ы.
  - Воркер: pop → rate-limit → вызов `parser.Parse` → результат в pipeline (заглушка).
  - `recover()` вокруг Parse: паника → job failed, лог.
  - Контекст с таймаутом на задачу (конфиг, по умолчанию 60с).
- **Критерий**: интеграционный тест: 10 URL, 2 воркера, лимит 5 RPS — все обработаны.

## T1.8. Обработка блокировки (ErrBlocked) ✅
- В `internal/core/errors.go`: `var ErrBlocked = errors.New("blocked")`.
- Парсер возвращает её при CAPTCHA/403/подозрительном ответе.
- Планировщик: job → статус `blocked`, источник на N минут в «карантин» (конфиг).
- **Критерий**: тест — парсер всегда возвращает ErrBlocked → задачи уходят в blocked,
  источник не опрашивается во время карантина.

## T1.9. Тестовый парсер «эхо» ✅
- `parsers/echo/parser.go`:
  - `Name() = "echo"`.
  - `Parse`: GET через httpclient → Item{Source:"echo", Type:"page", ID:hash(url), Fields:{html_len}}.
  - Регистрация в `init()`.
- Импорт `_ "spider-go/parsers/echo"` в main.
- **Критерий**: e2e-тест: поднимать httptest-сервер, запустить scheduler с echo-парсером,
  проверить, что Items получены (pipeline — заглушка-коллектор).

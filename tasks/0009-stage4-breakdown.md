# Этап 4. API — декомпозиция

Цель этапа: единая точка доступа к данным и управлению парсингом + метрики.

## T4.1. Каркас HTTP-сервера ✅
- Файл `internal/api/server.go`:
  - chi (или stdlib + routing): роутер, middleware (logging, recovery, CORS).
  - Порт/адрес из конфига (`api.addr: ":8080"`).
  - Graceful shutdown вместе с main.
- **Критерий**: сервер стартует, `GET /healthz` → 200.

## T4.2. GET /api/v1/items — чтение данных ✅
- Роут: `GET /api/v1/items?source=&type=&since=&until=&cursor=&limit=`.
- Источник данных: ClickHouse (основной) или PG (fallback).
- Пагинация: cursor = (fetched_at, id) — keyset pagination.
- Фильтры по `fields` через JSON-выражения (ограниченный синтаксис: `fields.price>100`).
- Ответ: `{items: [...], next_cursor: "..."}`.
- **Критерий**: тесты (httptest + testcontainers CH): фильтры, пагинация, лимит.

## T4.3. GET /api/v1/sources и статус ✅
- `GET /api/v1/sources` — список источников из PG (имя, расписание, enabled).
- `GET /api/v1/sources/{name}/status`:
  - last_fetched_at, last_job_status, items_total, jobs_failed_recent.
- **Критерий**: тесты на fixture данных в PG.

## T4.4. POST /api/v1/jobs — ручная постановка задачи ✅
- Тело: `{source, url?, page?, options?}`.
- Валидация: source существует, url валиден.
- Создание Job → очередь → 202 с `{job_id}`.
- `GET /api/v1/jobs/{id}` — статус задачи.
- **Критерий**: тест — задача поставлена, прошла воркером (echo-парсер), статус done.

## T4.5. Аутентификация (минимальная) ✅
- API key: заголовок `X-API-Key`, ключ из env/конфига.
- Middleware: проверка на всех роутах кроме /healthz и /metrics.
- Опционально: несколько ключей с ролями (read / admin).
- **Критерий**: тест — без ключа 401, с неверным 401, с верным 200.

## T4.6. Метрики Prometheus ✅
- Файл `internal/api/metrics.go` (или отдельный пакет `internal/obs`):
  - `spider_jobs_total{source, status}` (counter).
  - `spider_parse_errors_total{source}` (counter).
  - `spider_items_total{source, type}` (counter).
  - `spider_parse_duration_seconds{source}` (histogram).
  - `spider_queue_depth` (gauge).
- Роут `/metrics` (без аутентификации или отдельный ключ).
- **Критерий**: после e2e-прогона метрики видны в `/metrics`.

## T4.7. Swagger/документация API (опционально)
- swagger-аннотации или hand-written `docs/api.md` с примерами curl.
- **Критерий**: документация покрывает все роуты.

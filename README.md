# spider-go — парсер интернета на Go

Парсер ресурсов интернета: единое ядро (планировщик, pipeline, хранилища)
+ Go-пакеты парсеров (один пакет на ресурс).

## Архитектура

```
cmd/spider      — главный бинарник (рантайм, планировщик, API)
cmd/smoke       — smoke-проверка полного цикла
internal/core   — ядро: Parser, Item, Scheduler, Pipeline, Quarantine
internal/httpclient — HTTP-клиент (прокси, ретраи, UA)
internal/storage  — PostgreSQL, ClickHouse, S3/MinIO
internal/config   — YAML-конфигурация
parsers/<name>  — парсеры ресурсов (echo, habr, ...)
```

Подробности: `tasks/0002-architecture.md`, решения — `tasks/0003-decisions.md`.

## Быстрый старт

```bash
# Тесты
go test ./...

# Smoke-проверка (реальный сайт + fixture)
go run ./cmd/smoke

# Запуск приложения
go run ./cmd/spider -config configs/spider.yaml
```

## Конфигурация

`configs/spider.yaml`: источники (расписания, rate-limit), HTTP, хранилища.
Секреты — через env: `SPIDER_PG_DSN`, `SPIDER_CH_DSN`, `SPIDER_S3_ENDPOINT`.

## API (этап 4)

- `GET /api/v1/items?source=&type=&since=` — данные из ClickHouse/PG.
- `POST /api/v1/jobs` — ручная постановка задачи.
- `GET /api/v1/sources/{name}/status` — состояние источника.

## Как добавить парсер

1. `mkdir parsers/<name>`; создать `parser.go` (интерфейс `core.Parser`),
   `selectors.go` (CSS-выражения), `init()` с `core.Register(New())`.
2. Написать `Parse`: httpclient → goquery/XPath → `[]core.Item`.
   Для JS-сайтов — browser (playwright-go), для сложной логики — Python.
3. Fixture-тесты: `testdata/*.html`, табличное тестирование полей.
4. Импорт в `cmd/spider/main.go`: `_ "spider-go/parsers/<name>"`.
5. Конфиг источника в `configs/spider.yaml` (schedule, rps, max_pages).
6. `go test ./parsers/<name>/ && go vet ./...`.

Пример — `parsers/habr/README.md`.

## Хранилища

| Что                        | Где         |
|----------------------------|-------------|
| Задачи, источники          | PostgreSQL  |
| Нормализованные данные     | ClickHouse  |
| Сырые HTML-снапшоты        | S3/MinIO    |

## Observability

- `slog` (JSON/Text, уровень из конфига).
- Метрики Prometheus — `/metrics` (этап 4).

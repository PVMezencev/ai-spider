# Этап 7. Эксплуатация — декомпозиция

Цель этапа: `docker compose up` поднимает всю систему; новый парсер добавляется за ~1 час.

## T7.1. Dockerfile (multi-stage)
- Stage 1 (build): golang:1.22 → `go build -o /out/spider ./cmd/spider`.
- Stage 2 (runtime): debian/bookworm + chromium-зависимости + python3 + venv
  с `python/requirements.txt` + бинарник + `configs/` + `python/`.
- Не-root пользователь, HEALTHCHECK (`/healthz`).
- **Критерий**: образ собирается; контейнер стартует, healthz зелёный.

## T7.2. docker-compose
- Сервисы: `spider`, `postgres`, `clickhouse`, `minio` (+ опц. `grafana`, `prometheus`).
- Сети, volumes (pg data, ch data, minio data), зависимости (`depends_on` + healthchecks).
- Переменные окружения для DSN из `.env`.
- **Критерий**: `docker compose up -d` → все сервисы healthy; spider видит БД.

## T7.3. Migrations при старте
- Spider при старте применяет миграции PG (и DDL CH) — автоматом.
- ИЛИ отдельный one-shot сервис `migrate` в compose (выбор: автоматом в spider).
- **Критерий**: свежая PG → после старта spider таблицы на месте.

## T7.4. Observability
- slog: JSON в stdout, уровень из env (`LOG_LEVEL`).
- Prometheus: `/metrics` + `prometheus` сервис в compose + `scrape_configs`.
- Grafana (опц.): dashboard с ключевыми метриками (jobs, errors, items, latency).
- **Критерий**: dashboard показывает живые данные после прогона парсера.

## T7.5. Бэкап и восстановление (минимум)
- PG: pg_dump cron (sidecar или host-скрипт) → volume/S3.
- ClickHouse: бэкап через `clickhouse-backup` (опц.) или документация процедуры.
- **Критерий**: скрипт бэкапа работает; процедура восстановления описана в README.

## T7.6. `parsegen` CLI
- `cmd/parsegen/main.go`:
  - `parsegen new <name>` — создаёт `parsers/<name>/` из шаблона
    (parser.go, selectors.go, README.md, тест с fixture).
  - `parsegen check <name>` — линт: интерфейс реализован, init() есть, тесты проходят.
- Шаблоны — в `cmd/parsegen/templates/` (go:embed).
- **Критерий**: `parsegen new testres` → пакет компилируется, тест зелёный,
  парсер регистрируется.

## T7.7. README и гайд «как добавить парсер»
- Главный README: архитектура (ссылка на tasks/0002), быстрый старт (docker compose),
  API-примеры.
- `docs/add-parser.md`: чек-лист:
  1. `parsegen new <name>`.
  2. Написать Parse (httpclient / browser / python).
  3. Selectors в отдельный файл.
  4. Fixture-тесты.
  5. Импорт в main.
  6. Конфиг источника в YAML.
  7. `parsegen check`.
- **Критерий**: чек-лист воспроизведён на новом парсере без ошибок.

## T7.8. E2E-прогон в Docker
- Сценарий: compose up → POST /api/v1/jobs (echo или реальный парсер) →
  проверка items через API → метрики в Grafana.
- Зафиксировать как Make-цель: `make e2e`.
- **Критерий**: `make e2e` зелёный с нуля.

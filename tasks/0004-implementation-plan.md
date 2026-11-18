# План реализации spider-go

Поэтапный план от каркаса до работающей системы. Каждый этап — законченный
кусочек с критериями готовности.

---

## Этап 0. Каркас проекта (0.5 дня)

- [ ] `go.mod` (module spider-go, Go 1.22+), структура каталогов (см. `0002-architecture.md`).
- [ ] `internal/core`: `Item`, `Request`, `Source`, интерфейс `Parser`, реестр `Register/Get`.
- [ ] `cmd/spider/main.go`: загрузка конфига, инициализация реестра, graceful shutdown.
- [ ] Конфиг: YAML-загрузка (viper или стандартный encoding), env-переменные для секретов.
- **Готовность**: бинарник стартует, логирует зарегистрированные парсеры (пустой список).

## Этап 1. HTTP-клиент и планировщик (1–2 дня)

- [ ] `internal/httpclient`: обёртка `net/http` — прокси-пул, ретраи с backoff,
      ротация User-Agent, таймауты, лимит одновременных запросов.
- [ ] `internal/core/scheduler.go`: очередь `Job` (chan + PostgreSQL для персистентности),
      token-bucket rate-limit per source, ретраи, карантин при `ErrBlocked`.
- [ ] Воркеры: пул горутин, `recover` от паник парсеров, контексты с таймаутом.
- **Готовность**: тестовый парсер «эхо» (возвращает HTML как Item) парсит список URL
      с соблюдением rate-limit и ретраями.

## Этап 2. Pipeline и хранилища (2 дня)

- [ ] `internal/core/pipeline.go`: цепочка `Validate → Normalize → Deduplicate → Store`,
      шаги настраиваются конфигом.
- [ ] `internal/storage/postgres.go`: таблицы `sources`, `jobs`; запись статусов задач.
- [ ] `internal/storage/clickhouse.go`: таблица `items` (ReplacingMergeTree), batch-вставка.
- [ ] Дедупликация: content-hash, upsert по `(source, type, id)`.
- **Готовность**: Items из тестового парсера появляются в ClickHouse, дубликаты
      не создают новых строк (ReplacingMergeTree + проверка на входе).

## Этап 3. Первый реальный парсер (1–2 дня)

- [ ] `parsers/example/` — простой статический сайт (например, список новостей):
      `net/http` + CSS-селекторы (goquery) или XPath (antchfx).
- [ ] Регистрация через `init()`, импорт в main.
- [ ] Конфиг источника: URL списка, расписание, rate-limit.
- **Готовность**: полный цикл «URL → парсинг → pipeline → ClickHouse → API».

## Этап 4. API (1–2 дня)

- [ ] `internal/api`: chi/gin:
      - `GET /api/v1/items?source=&type=&since=&cursor=` (пагинация из ClickHouse/PG).
      - `POST /api/v1/jobs` — ручная постановка задачи.
      - `GET /api/v1/sources`, `/sources/{name}/status`.
- [ ] Прометheus-метрики (`/metrics`): jobs_total, parse_errors, items, latency.
- **Готовность**: данные любого парсера доступны через единый API; мониторинг работает.

## Этап 5. Python-интеграция (2–3 дня)

- [ ] `internal/python`: `Pool` процессов, JSON-RPC по stdin/stdout, таймауты,
      пул N процессов, логирование stderr.
- [ ] `python/rpc_server.py` — runtime для фрагментов: `{"call": "mod.func", "args": {...}}`.
- [ ] Пример: парсер, где разбор цены/текста делается Python-функцией (lxml/bs4).
- [ ] Запуск полноценных скриптов: `python.RunScript(ctx, path, args) → JSON stdout`.
- **Готовность**: парсер с Python-фрагментом и парсер-скрипт работают через пул;
      падение Python не роняет Go-процесс.

## Этап 6. Playwright-браузеры (2–3 дня)

- [ ] `internal/browser`: инкапсуляция playwright-go — пул страниц, Fetch,
      WaitSelector, Evaluate, Screenshot.
- [ ] Пример: парсер SPA-сайта (JS-рендеринг), ожидание селекторов.
- [ ] Антибот: UA/viewport/прокси, задержки; режим «человеческого» поведения.
- [ ] Docker: chromium + зависимости в образе.
- **Готовность**: JS-сайт парсится через браузер; лимит одновременных страниц соблюдается.

## Этап 7. Эксплуатация (1–2 дня)

- [ ] Dockerfile (multi-stage: build → runtime с chromium + python3).
- [ ] docker-compose: spider + postgres + clickhouse + minio.
- [ ] Observability: slog-логи, Prometheus + Grafana (опц.), OTel (опц.).
- [ ] Документация: README — как добавить новый парсер (checklist + шаблон).
- [ ] `parsegen` CLI: генерация каркаса пакета парсера из шаблона.
- **Готовность**: `docker compose up` поднимает всё; новый парсер добавляется за ~1 час.

## Этап 8. Развитие (по мере необходимости)

- [ ] Push-канал: Kafka/NATS-топик `spider.items` для downstream.
- [ ] Прокси-менеджер: ротация, проверка живости, статистика.
- [ ] CAPTCHA-обход: детект → карантин → внешний сервис/ручная обработка.
- [ ] go-python как опция для лёгких фрагментов (без внешнего интерпретатора).
- [ ] Шардирование ClickHouse по source при росте объёмов.

---

## Оценка трудоёмкости

| Этап | Дней |
|------|------|
| 0–2 (ядро) | ~4 |
| 3–4 (парсер + API) | ~4 |
| 5–6 (Python + браузеры) | ~5 |
| 7 (эксплуатация) | ~2 |
| **Итого до рабочей системы** | **~15 дней** |

## Риски и меры

| Риск | Мера |
|------|------|
| Антибот-защита ресурсов | прокси-пул, browser-режим, rate-limit, карантин |
| Падение Python/браузера | subprocess-изоляция, recover, таймауты, рестарт воркера |
| Рост объёмов данных | ClickHouse (columnar), партиционирование по месяцу/source |
| Дрейф схем сайтов | селекторы в отдельных файлах, снапшоты HTML в S3 для отладки |
| Зависимость от playwright/chromium | инкапсуляция в `internal/browser`, fallback на httpclient |

# Архитектура парсера интернета на Go (spider-go)

## 1. Общая картина

```
                        ┌──────────────────────────────┐
                        │        Core (ядро)           │
                        │  - интерфейс Parser          │
                        │  - реестр парсеров           │
                        │  - планировщик/очереди       │
                        │  - HTTP-клиент, прокси       │
                        │  - rate-limit, ретраи        │
                        └──────┬───────────┬───────────┘
                               │           │
              ┌────────────────┼───────────────────────┐
              │                │                       │
   ┌──────────▼──────┐  ┌──────▼────────┐   ┌─────────▼─────────┐
   │ HTTP-парсеры    │  │ Playwright    │   │ Python-парсеры    │
   │ (net/http +     │  │ -браузеры для │   │ go-python /       │
   │  CSS/XPath/JSON)│  │ SPA, JS-сайты │   │ subprocess        │
   └──────────┬──────┘  └──────┬────────┘   └─────────┬─────────┘
              │                 │                      │
              └─────────────────┼──────────────────────┘
                                │  []Item (единый формат)
                     ┌──────────▼──────────┐
                     │  Pipeline (пайплайн)│
                     │ валидация → очистка │
                     │ → дедупликация      │
                     └──────────┬──────────┘
                                │
              ┌─────────────────┼─────────────────┐
              │                 │                 │
     ┌────────▼──────┐  ┌───────▼───────┐  ┌─────▼──────────┐
     │ PostgreSQL    │  │  ClickHouse   │  │  S3/файлы       │
     │ (метаданные,  │  │ (сырые данные,│  │  (HTML-снапшоты)│
     │  задачи,      │  │  аналитика)   │  │                 │
     └───────────────┘  └───────────────┘  └─────────────────┘
```

## 2. Слои проекта (каталоги)

```
spider-go/
├── cmd/
│   ├── spider/            # главный бинарник: рантайм, планировщик, API
│   └── parsegen/          # CLI-утилита: генерация каркаса парсера
├── internal/
│   ├── core/              # ядро (см. ниже)
│   │   ├── parser.go      # интерфейс Parser
│   │   ├── registry.go    # реестр парсеров
│   │   ├── scheduler.go   # планировщик, очереди, rate-limit
│   │   ├── item.go        # тип Item
│   │   └── pipeline.go    # конвейер обработки данных
│   ├── httpclient/        # обёртка net/http: прокси, ретраи, UA
│   ├── browser/           # инкапсуляция playwright-go
│   ├── python/            # запуск Python-фрагментов и скриптов
│   ├── storage/           # PostgreSQL, ClickHouse, S3
│   └── api/               # HTTP API для управления и получения данных
├── parsers/               # ПАРСЕРЫ РЕСУРСОВ (один пакет на ресурс)
│   ├── ozon/
│   │   ├── parser.go      # реализация core.Parser
│   │   └── selectors.go   # CSS/XPath-выражения
│   ├── avito/
│   └── ...
├── python/                # Python-скрипты и фрагменты (в репо, в образе)
│   └── <resource>/script.py
├── configs/               # конфигурация: источники, расписания, прокси
└── go.mod
```

## 3. Ключевой интерфейс парсера

```go
// internal/core/parser.go
package core

type Item struct {
    Source   string                 // имя ресурса (ozon, avito, ...)
    Type     string                 // тип сущности: product, offer, review...
    ID       string                 // уникальный id внутри источника
    URL      string
    Fields   map[string]any         // нормализованные поля
    Raw      []byte                 // опционально: сырой HTML/JSON
    FetchedAt time.Time
}

type Parser interface {
    Name() string                                   // имя ресурса, ключ в реестре
    Parse(ctx context.Context, req Request) ([]Item, error)  // один запрос → элементы
    Sources() []Source                              // откуда брать URL для парсинга
}

// Request — что парсить: конкретный URL или список/страница.
type Request struct {
    URL     string
    Page    int
    Options map[string]any   // параметры конкретного парсера (фильтры, категории)
}

// Source — источник URL-ов для обхода ресурса.
type Source struct {
    Kind  string   // "list" | "sitemap" | "api" | "manual"
    Value string   // URL/endpoint списка
}
```

Парсер сам решает, как получить данные: `httpclient.Get`, `browser.Fetch` или
`python.RunScript`. Ядро не знает об этом — парсер инкапсулирует стратегию.

## 4. Реестр и регистрация

```go
// parsers/ozon/parser.go
func init() {
    core.Register(New())
}
```

- `core.Register(p Parser)` кладёт парсер в реестр `map[string]Parser`.
- Главный бинарник `cmd/spider` импортирует все пакеты `parsers/*` через
  `_ "spider-go/parsers/ozon"` и т.д. — регистрация происходит в `init()`.
- Новый парсер = новый пакет + одна строка импорта (или автообнаружение).

## 5. Планировщик и очереди

- **Очередь задач** (`Job{Source, URL, Page, Options}`) — в памяти (chan) +
  персистентность в PostgreSQL (переживает рестарт).
- **Rate-limit per source**: token bucket на ресурс (конфигурируемый RPS).
- **Ретраи с backoff**, обработка CAPTCHA-сигналов (парсер может вернуть
  специализированную ошибку `ErrBlocked` → задача уходит в «карантин»).
- **Расписания**: cron-выражения на источники (полный обход раз в N дней,
  инкрементальные обновления).

## 6. Pipeline (обработка данных)

```
Parse → Validate → Normalize/Transform → Deduplicate → Store
```

- Каждый шаг — `func(ctx, Item) (Item, error)`; цепочка настраивается конфигом.
- **Дедупликация**: hash по `(Source, Type, ID)` + content-hash для изменений.
- Изменения (upsert vs insert) помечаются в метаданных — удобно для diff-отчётов.

## 7. Хранилища

| Что                          | Где              | Зачем                                  |
|------------------------------|------------------|----------------------------------------|
| Задачи, статусы, метаданные  | PostgreSQL       | управляемость, транзакции, API         |
| Нормализованные данные       | ClickHouse       | аналитика, агрегации, большие объёмы   |
| Сырые HTML/JSON-снапшоты     | S3 (MinIO)      | отладка, воспроизведение парсинга      |

## 8. API для централизованного получения данных

- `GET /api/v1/items?source=ozon&type=product&since=...` — из ClickHouse/PG.
- `POST /api/v1/jobs` — поставить задачу вручную (URL, параметры).
- `GET /api/v1/sources`, `/sources/{name}/status` — состояние источников.
- Опционально: webhook/push на новые данные (Kafka/NATS) для downstream.

## 9. Конфигурация

YAML в `configs/`: список источников, расписания, rate-limit, прокси-пул,
ключи хранилищ. Переменные окружения для секретов. Конфиг парсера (поля,
фильтры) — в его пакете или в YAML.

## 10. Observability

- `log/slog` структурированные логи с `source`, `url`, `duration`.
- Prometheus-метрики: jobs_total, parse_errors, items_per_source, latency.
- Опционально OpenTelemetry трейсы (запрос → парсинг → хранение).

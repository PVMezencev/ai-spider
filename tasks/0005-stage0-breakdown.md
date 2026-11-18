# Этап 0. Каркас проекта — декомпозиция

Цель этапа: бинарник стартует, загружает конфиг, логирует зарегистрированные парсеры.

## T0.1. Инициализация Go-модуля и структура каталогов ✅
- Создать/поправить `go.mod` (module `spider-go`, Go 1.22+).
- Создать каталоги: `cmd/spider`, `internal/core`, `internal/httpclient`,
  `internal/browser`, `internal/python`, `internal/storage`, `internal/api`,
  `parsers/`, `python/`, `configs/`.
- В пустые каталоги положить `.gitkeep` или хотя бы один файл.
- **Критерий**: `go build ./...` проходит без ошибок (пустые пакеты с doc-комментариями).

## T0.2. Базовые типы в `internal/core` ✅
- Файл `internal/core/item.go`:
  ```go
  type Item struct {
      Source    string
      Type      string
      ID        string
      URL       string
      Fields    map[string]any
      Raw       []byte
      FetchedAt time.Time
  }
  ```
- Файл `internal/core/request.go`: `Request{URL, Page, Options}` и `Source{Kind, Value}`.
- **Критерий**: типы компилируются, есть unit-тесты на конструкторы (если добавим).

## T0.3. Интерфейс Parser и реестр ✅
- Файл `internal/core/parser.go`:
  ```go
  type Parser interface {
      Name() string
      Parse(ctx context.Context, req Request) ([]Item, error)
      Sources() []Source
  }
  ```
- Файл `internal/core/registry.go`:
  - `var registry = map[string]Parser{}`
  - `func Register(p Parser)` — паника при дубликате имени.
  - `func Get(name string) (Parser, bool)`
  - `func All() []Parser`
- **Критерий**: unit-тесты: регистрация, получение, дубликат → паника.

## T0.4. Загрузка конфигурации ✅
- Файл `internal/config/config.go`:
  - Структура `Config{Sources []SourceConfig, HTTP HTTPConfig, Storage StorageConfig, ...}`.
  - `Load(path string) (Config, error)` — YAML (gopkg.in/yaml.v3).
  - Секреты — из env (`SPIDER_PG_DSN`, `SPIDER_CH_DSN`, ...).
- Пример `configs/spider.yaml` с одним тестовым источником.
- **Критерий**: тест на загрузку валидного YAML; невалидный → ошибка.

## T0.5. main.go: старт, graceful shutdown ✅
- `cmd/spider/main.go`:
  - Флаг `-config` (по умолчанию `configs/spider.yaml`).
  - Загрузка конфига, логгер `slog` (JSON или Text по env).
  - Инициализация реестра (импорты парсеров — пока пустые).
  - Лог: список зарегистрированных парсеров.
  - Graceful shutdown: SIGINT/SIGTERM → `context.Cancel`.
- **Критерий**: `go run ./cmd/spider -config configs/spider.yaml` стартует,
  печатает «парсеров: 0», останавливается по Ctrl+C.

## T0.6. CI-минимум (опционально) ✅
- GitHub Actions / Gitea Actions: `go vet`, `go test ./...`, `go build`.
- **Критерий**: пайплайн зелёный на пустом каркасе.

# Этап 2. Pipeline и хранилища — декомпозиция

Цель этапа: Items проходят конвейер (валидация → нормализация → дедупликация → запись)
и попадают в PostgreSQL/ClickHouse.

## T2.1. Интерфейс pipeline и цепочка ✅
- Файл `internal/core/pipeline.go`:
  ```go
  type Step func(ctx context.Context, item Item) (Item, error)
  type Pipeline struct { steps []Step }
  func (p *Pipeline) Process(ctx context.Context, items []Item) (stored int, errs []error)
  ```
- Ошибки шага не роняют всю партию: item пропускается, ошибка логируется.
- **Критерий**: тест — pipeline из 2 шагов, один падает на одном item → остальные проходят.

## T2.2. Шаг валидации ✅
- Файл `internal/core/steps/validate.go`:
  - Обязательные поля: Source, Type, ID, URL (конфигируемый список).
  - ID — непустой, URL — валидный.
  - `Raw` — опционально, размер ≤ лимита (конфиг, по умолчанию 1 МБ).
- **Критерий**: тесты на валидные/невалидные Items.

## T2.3. Шаг нормализации ✅
- Файл `internal/core/steps/normalize.go`:
  - Обрезка/trim строк в Fields.
  - Приведение типов (числа как float64, nil → отсутствующий ключ).
  - Опциональные кастомные трансформы на источник (реестр функций в конфиге).
- **Критерий**: тест — мусорные пробелы/типы уходят.

## T2.4. Content-hash и дедупликация ✅
- Файл `internal/core/steps/dedupe.go`:
  - `ContentHash(item)` — sha256 от (Type + sorted Fields).
  - Кэш последних hash'ей в памяти (LRU, размер из конфига) — быстрая проверка.
  - Точная проверка — запрос в ClickHouse/PG по (source, type, id, hash).
  - Результат: `item.Fields["__changed"] = bool`.
- **Критерий**: тест — одинаковый item дважды → второй помечен как не-изменённый.

## T2.5. PostgreSQL: подключение и таблицы ✅
- Файл `internal/storage/postgres.go`:
  - Пул `pgxpool`, DSN из конфига/env.
  - Migrations: `001_sources.sql`, `002_jobs.sql` (applied через golang-migrate или вручную).
  - `SourceStore{Upsert, List, Get}`.
- **Критерий**: тест (testcontainers) — миграции применяются, CRUD sources работает.

## T2.6. PostgreSQL: запись статусов задач ✅
- В `JobStore` (задел из T1.5) — завершить:
  - `UpdateStatus(id, status, error)`.
  - Запись метаданных парсинга (duration, items_count).
- **Критерий**: тест — job проходит pending → running → done с корректными временами.

## T2.7. ClickHouse: подключение и таблица ✅
- Файл `internal/storage/clickhouse.go`:
  - Клиент `clickhouse-go/v2`, DSN из конфига/env.
  - DDL `items` (см. схему в 0003-decisions.md): ReplacingMergeTree, партиции по месяцу.
  - Инициализация схемы при старте (IF NOT EXISTS).
- **Критерий**: тест (testcontainers) — таблица создана, простой INSERT/SELECT.

## T2.8. ClickHouse: batch-вставка Items ✅
- В `clickhouse.go`:
  - `InsertItems(ctx, []Item)` — batch через `Append`/`Write`.
  - Пакеты по N (конфиг, по умолчанию 1000) или по таймауту (5с) — что наступит раньше.
  - Ошибка записи → лог + метрика, item не теряется (повтор через очередь? — решение:
    повтор 3 раза, затем в «мертвый» лог-файл).
- **Критерий**: тест — 10k Items → все в таблице (с учётом ReplacingMergeTree OPTIMIZE).

## T2.9. Шаг записи (Store) в pipeline ✅
- Файл `internal/core/steps/store.go`:
  - Получает `ItemStore` интерфейс (реализации: PG, CH, S3 для Raw).
  - Запись Items + метаданных.
- **Критерий**: интеграционный тест — pipeline с store → данные в БД.

## T2.10. S3/MinIO: снапшоты Raw (опционально) ✅
- Файл `internal/storage/s3.go`:
  - Клиент AWS SDK v2, endpoint из конфига (MinIO).
  - `PutSnapshot(ctx, source, id, fetchedAt, raw []byte)`.
  - Ключ: `snapshots/{source}/{yyyy}/{mm}/{dd}/{id}_{ts}.html`.
  - Включается флагом в конфиге источника.
- **Критерий**: тест (MinIO testcontainer) — снапшот кладётся и читается.

## T2.11. Связка: scheduler → pipeline → storage ✅
- В воркере (T1.7): результат `Parse` → `pipeline.Process` → счётчики.
- Метрики: items_total, items_errors, pipeline_duration.
- **Критерий**: e2e — echo-парсер (T1.9) → данные в ClickHouse и PG.

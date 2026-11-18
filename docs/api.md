# API spider-go

Базовый адрес: `http://host:8080`. Аутентификация — заголовок `X-API-Key`
(ключ из конфига `api.api_key`; если пустой — аутентификация выключена).

## Роуты

### `GET /healthz`
Проверка живости. Без аутентификации.

```bash
curl http://localhost:8080/healthz
# 200 OK
```

### `GET /api/v1/items`
Чтение напарсенных данных (ClickHouse/PostgreSQL).

Параметры:
- `source` — имя ресурса (`ozon`, `habr`, ...).
- `type` — тип сущности (`product`, `article`, ...).
- `since`, `until` — RFC3339 (`2026-11-01T00:00:00Z`).
- `cursor` — курсор пагинации (из `next_cursor` предыдущего ответа).
- `limit` — 1..1000, по умолчанию 100.

```bash
curl -H "X-API-Key: $KEY" \
  "http://localhost:8080/api/v1/items?source=habr&type=article&limit=10"
```

Ответ:
```json
{
  "items": [
    {
      "Source": "habr", "Type": "article", "ID": "1108804",
      "URL": "https://habr.com/ru/articles/1108804/",
      "Fields": {"title": "...", "author": "...", "published_at": "..."},
      "FetchedAt": "2026-11-18T12:00:00Z"
    }
  ],
  "next_cursor": "..."
}
```

### `POST /api/v1/jobs`
Ручная постановка задачи на парсинг.

```bash
curl -X POST -H "X-API-Key: $KEY" -d '{
  "source": "habr",
  "url": "https://habr.com/ru/articles/"
}' http://localhost:8080/api/v1/jobs
# 202 {"status":"accepted"}
```

Коды: `400` — неверное тело/URL, `503` — источник в карантине.

### `GET /api/v1/jobs/{id}`
Статус задачи.

```bash
curl -H "X-API-Key: $KEY" http://localhost:8080/api/v1/jobs/42
# {"ID":42,"Source":"habr","Status":"done",...}
```

### `GET /api/v1/sources`
Список источников.

```bash
curl -H "X-API-Key: $KEY" http://localhost:8080/api/v1/sources
# {"sources":[{"Name":"echo","Schedule":"0 0 4 * * *","Enabled":true},...]}
```

### `GET /api/v1/sources/{name}/status`
Состояние источника: расписание, `last_fetched_at`, статистика задач.

```bash
curl -H "X-API-Key: $KEY" http://localhost:8080/api/v1/sources/habr/status
```

### `GET /metrics`
Метрики Prometheus (без аутентификации):
- `spider_jobs_total{source,status}`
- `spider_parse_errors_total{source}`
- `spider_items_total{source,type}`
- `spider_parse_duration_seconds{source}`
- `spider_queue_depth`

```bash
curl http://localhost:8080/metrics
```

## Ошибки

| Код | Значение |
|-----|----------|
| 400 | неверные параметры/тело |
| 401 | неверный или отсутствующий API key |
| 404 | источник/задача не найдены |
| 405 | неверный метод |
| 503 | источник в карантине |
| 500 | внутренняя ошибка |

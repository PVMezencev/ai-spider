# Парсер Хабра (parsers/habr)

## Что парсим

- **Статьи** (type `article`) со списка `https://habr.com/ru/articles/`.
- Поля: `title`, `url`, `published_at`, `description` (og:description).
- ID — номер статьи из URL (`/ru/articles/1108804/` → `1108804`).

## Структура сайта

### Список (`/ru/articles/`, `/ru/articles/pageN/`)
- Карточки: `a.tm-title__link[data-article-link="true"]` → href `/ru/articles/{id}/`.
- Заголовок: текст внутри `<span>` в этой ссылке.
- Пагинация: ссылки `a.tm-pagination__page` → `/ru/articles/pageN/`;
  «следующая» — `#pagination-next-page[href]`.

### Статья (`/ru/articles/{id}/`)
- Заголовок: `h1.tm-title_h1 span` (или `meta[property=og:title]`).
- Описание: `meta[property=og:description]`.
- Дата: `time[datetime]` (ISO 8601).
- Автор: `a.article-author__name` (текст).

## Запуск

```bash
# вручную через API:
curl -X POST localhost:8080/api/v1/jobs -d '{"source":"habr","url":"https://habr.com/ru/articles/"}'
```

## Ограничения

- Хабр — Vue-SSR: HTML отдаётся серверно, headless-браузер не нужен.
- Антибот: при 403/CAPTCHA парсер возвращает `core.ErrBlocked` → карантин.
- Разбор на goquery (CSS-селекторы).

## Тесты

Fixture-тесты на `testdata/*.html` — работают офлайн, без сети.

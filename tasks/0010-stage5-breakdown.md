# Этап 5. Python-интеграция — декомпозиция

Цель этапа: Go запускает Python-фрагменты и скрипты через пул процессов (JSON-RPC).

## T5.1. Протокол JSON-RPC (stdin/stdout) ✅
- Файл `internal/python/protocol.go`:
  - Запрос: `{"id": 1, "call": "mod.func", "args": {...}}` (JSON Lines, по строке).
  - Ответ: `{"id": 1, "result": ...}` или `{"id": 1, "error": "..."}`.
  - Пустая строка / `{"ping": true}` → heartbeat.
- Кодирование/декодирование, валидация id.
- **Критерий**: unit-тесты на кодирование/декодирование, ошибки формата.

## T5.2. Управление одним процессом ✅
- Файл `internal/python/process.go`:
  - `Process{cmd *exec.Cmd, stdin, stdout, stderr io.Pipe}`.
  - `Start(ctx, pythonPath, scriptPath, env)`.
  - `Call(ctx, req) (resp, error)` — запись в stdin, чтение строки из stdout,
    совпадение id, таймаут.
  - `Stderr` → slog (уровень warn).
  - Детект смерти процесса → ошибка, рестарт по требованию пула.
- **Критерий**: тест — процесс отвечает на ping; убить процесс → Call возвращает ошибку.

## T5.3. Пул процессов
- Файл `internal/python/pool.go`:
  - `Pool{procs []*Process, free chan *Process, size int}`.
  - `Acquire(ctx) (*Process, error)` / `Release(p)`.
  - Автостарт N процессов (конфиг: размер пула, путь к python, env).
  - Рестарт упавшего процесса.
- **Критерий**: тест — N параллельных вызовов распределяются по процессам.

## T5.4. Runtime для фрагментов: `python/rpc_server.py`
- Скрипт читает JSON Lines из stdin, отвечает в stdout:
  ```python
  import sys, json, importlib
  for line in sys.stdin:
      req = json.loads(line)
      mod, _, func = req["call"].partition(".")
      fn = getattr(importlib.import_module(mod), func)
      try:
          resp = {"id": req["id"], "result": fn(**req.get("args", {}))}
      except Exception as e:
          resp = {"id": req["id"], "error": f"{type(e).__name__}: {e}"}
      sys.stdout.write(json.dumps(resp) + "\n"); sys.stdout.flush()
  ```
- `python/requirements.txt` (lxml, beautifulsoup4, ...).
- **Критерий**: ручной тест — echo-функция отвечает корректно.

## T5.5. Go API для парсеров
- Файл `internal/python/api.go`:
  ```go
  func (p *Pool) CallFunc(ctx context.Context, name string, args map[string]any) (any, error)
  func (p *Pool) RunScript(ctx context.Context, script string, args []string) (map[string]any, error)
  ```
- `CallFunc` — через rpc_server.py.
- `RunScript` — отдельный exec (не из пула): `python script.py --json-args '...'`,
  stdout должен быть JSON `{"result": ...}`; таймаут, лимит вывода.
- **Критерий**: тесты: CallFunc на test-функции; RunScript на тестовом скрипте.

## T5.6. Ограничения и безопасность
- Таймаут на вызов (конфиг, по умолчанию 30с) → kill процесса, рестарт.
- Лимит памяти: `ulimit -v` в env процесса или cgroup (в Docker — mem limit).
- Песочница: отдельный пользователь/контейнер для недоверенных скриптов (документировать).
- Лимит размера stdout (10 МБ) → ошибка.
- **Критерий**: тест — зависший скрипт убивается по таймауту, пул восстанавливается.

## T5.7. Пример: парсер с Python-фрагментом
- `parsers/<py_example>/parser.go`:
  - HTML получает через httpclient.
  - Сложный разбор (цена из текста) — `pool.CallFunc("example.parse_price", {"html": ...})`.
- `python/example/__init__.py` + `parse_price(html) -> float`.
- **Критерий**: e2e-тест на fixture — цена извлечена Python-функцией.

## T5.8. Пример: полноценный скрипт
- `parsers/<script_example>/parser.go`:
  - `pool.RunScript("python/script_example/scrape.py", args)` → JSON → Items.
- Скрипт сам делает запросы (requests) и возвращает `{"items": [...]}`.
- **Критерий**: e2e-тест — скрипт отработал, Items в pipeline.

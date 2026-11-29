#!/usr/bin/env python3
"""RPC-сервер spider-go: читает JSON Lines из stdin, отвечает в stdout.

Протокол (JSON Lines, по одной строке):
  Запрос:  {"id": 1, "call": "mod.func", "args": {...}}
  Ответ:   {"id": 1, "result": ...}  или  {"id": 1, "error": "..."}
  Heartbeat: {"id": 1, "ping": true} -> {"id": 1, "pong": true}

Модули ищутся в каталоге python/ (добавляется в sys.path),
поэтому call имеет вид "example.parse_price" для python/example/parse_price.py.
"""
import importlib
import json
import os
import sys
import traceback

# Каталог python/ добавляем в sys.path, чтобы call имел вид "example.parse_price"
# независимо от рабочей директории процесса.
_HERE = os.path.dirname(os.path.abspath(__file__))
if _HERE not in sys.path:
    sys.path.insert(0, _HERE)


def make_result(req):
    call = req.get("call", "")
    args = req.get("args") or {}
    mod_name, _, func_name = call.partition(".")
    if not mod_name or not func_name:
        return {"id": req["id"], "error": f"bad call format: {call!r}"}
    try:
        mod = importlib.import_module(mod_name)
    except ModuleNotFoundError as e:
        if e.name and e.name != mod_name:
            # Модуль импортирован, но не хватает зависимости.
            return {"id": req["id"], "error": f"import {mod_name}: {type(e).__name__}: {e}"}
        return {"id": req["id"], "error": f"module {mod_name} not found"}
    except Exception as e:
        return {"id": req["id"], "error": f"import {mod_name}: {type(e).__name__}: {e}"}
    fn = getattr(mod, func_name, None)
    if fn is None:
        return {"id": req["id"], "error": f"function {call} not found"}
    if not callable(fn):
        # Атрибут модуля (например, sys.version) — возвращаем как есть.
        return {"id": req["id"], "result": fn}
    try:
        result = fn(**args)
    except Exception as e:
        traceback.print_exc(file=sys.stderr)
        return {"id": req["id"], "error": f"{type(e).__name__}: {e}"}
    return {"id": req["id"], "result": result}


def handle(req):
    if req.get("ping"):
        return {"id": req["id"], "pong": True}
    return make_result(req)


def main():
    for line in sys.stdin:
        line = line.strip()
        if not line:
            continue
        try:
            req = json.loads(line)
        except json.JSONDecodeError:
            continue
        try:
            resp = handle(req)
        except Exception as e:
            resp = {"id": req.get("id", 0), "error": f"{type(e).__name__}: {e}"}
        sys.stdout.write(json.dumps(resp, default=str) + "\n")
        sys.stdout.flush()


if __name__ == "__main__":
    main()

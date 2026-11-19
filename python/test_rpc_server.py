#!/usr/bin/env python3
"""Тестовый RPC-сервер: эхо, сложение, паника."""
import sys
import json


def handle(req):
    if req.get("ping"):
        return {"id": req["id"], "pong": True}
    call = req.get("call", "")
    args = req.get("args", {})
    try:
        if call == "echo.echo":
            result = args
        elif call == "math.add":
            result = args["a"] + args["b"]
        elif call == "boom.raise":
            raise ValueError("intentional error")
        else:
            return {"id": req["id"], "error": f"unknown function {call}"}
        return {"id": req["id"], "result": result}
    except Exception as e:
        return {"id": req["id"], "error": f"{type(e).__name__}: {e}"}


def main():
    for line in sys.stdin:
        line = line.strip()
        if not line:
            continue
        try:
            req = json.loads(line)
        except json.JSONDecodeError:
            continue
        resp = handle(req)
        sys.stdout.write(json.dumps(resp) + "\n")
        sys.stdout.flush()


if __name__ == "__main__":
    main()

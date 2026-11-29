#!/usr/bin/env python3
"""Тестовый скрипт для RunScript: читает --json-args, печатает JSON на stdout."""
import json
import sys


def main():
    args = {}
    if "--json-args" in sys.argv:
        i = sys.argv.index("--json-args")
        args = json.loads(sys.argv[i + 1])

    name = args.get("name", "world")
    result = {"greeting": f"hello {name}", "echo": args}
    sys.stdout.write(json.dumps(result) + "\n")


if __name__ == "__main__":
    main()

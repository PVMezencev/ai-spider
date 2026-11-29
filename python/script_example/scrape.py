#!/usr/bin/env python3
"""Пример полноценного скрипта для RunScript.

Скрипт делает HTTP-запросы и возвращает JSON с items.
Принимает --json-args с параметрами.
"""
import json
import sys
from urllib.request import urlopen, Request
from urllib.error import URLError


def fetch(url: str, timeout: int = 10) -> str:
    """Делает GET-запрос и возвращает тело ответа."""
    req = Request(url, headers={"User-Agent": "spider-go/0.1"})
    with urlopen(req, timeout=timeout) as resp:
        return resp.read().decode("utf-8", errors="replace")


def parse_items(html: str) -> list:
    """Простой парсинг: извлекает ссылки <a href>."""
    import re
    links = re.findall(r'<a[^>]+href=["\']([^"\']+)["\']', html, re.IGNORECASE)
    items = []
    for i, link in enumerate(links[:10]):  # первые 10 ссылок
        items.append({
            "id": f"item_{i}",
            "url": link,
            "type": "link",
        })
    return items


def main():
    args = {}
    if "--json-args" in sys.argv:
        i = sys.argv.index("--json-args")
        args = json.loads(sys.argv[i + 1])

    url = args.get("url", "https://example.com")
    timeout = args.get("timeout", 10)

    try:
        html = fetch(url, timeout)
        items = parse_items(html)
        result = {
            "result": {
                "source_url": url,
                "items_count": len(items),
                "items": items,
            }
        }
    except URLError as e:
        result = {"error": f"URL error: {e}"}
    except Exception as e:
        result = {"error": f"{type(e).__name__}: {e}"}

    sys.stdout.write(json.dumps(result) + "\n")


if __name__ == "__main__":
    main()

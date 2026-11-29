#!/usr/bin/env python3
"""Тестовый скрипт: печатает много текста (для проверки лимита вывода)."""
import sys

for _ in range(100_000):
    sys.stdout.write("x" * 1024 + "\n")

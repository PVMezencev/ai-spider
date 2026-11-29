"""Вспомогательные функции для тестов spider-go (не часть RPC API)."""
import time


def sleep(secs=60):
    """Засыпает secs секунд (по умолчанию 60) — для проверки таймаутов."""
    time.sleep(secs)

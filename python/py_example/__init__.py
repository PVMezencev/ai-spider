"""Пример Python-фрагмента для парсера py_example.

Демонстрирует вызов Python-функции из Go через Pool.CallFunc.
"""
import re


def parse_price(html: str) -> float:
    """Извлекает цену из HTML-текста.

    Ищет паттерны вида "1234 ₽", "1 234,56 руб.", "price: 99.99".
    Возвращает float или 0.0 если не найдено.
    """
    if not html:
        return 0.0

    # Паттерн 1: "1234 ₽" или "1 234,56 руб."
    m = re.search(r'([\d\s]+[.,]?\d*)\s*(?:₽|руб)', html)
    if m:
        return _parse_number(m.group(1))

    # Паттерн 2: "price: 99.99" или "цена: 1 234"
    m = re.search(r'(?:price|цена)[:\s]+([\d\s]+[.,]?\d*)', html, re.IGNORECASE)
    if m:
        return _parse_number(m.group(1))

    return 0.0


def _parse_number(s: str) -> float:
    """Разбирает числовое значение из строки."""
    s = s.replace(' ', '').replace('\xa0', '')
    # Заменяем запятую на точку (если это десятичный разделитель)
    if ',' in s and '.' not in s:
        s = s.replace(',', '.')
    try:
        return float(s)
    except ValueError:
        return 0.0


def extract_title(html: str) -> str:
    """Извлекает <title> из HTML."""
    m = re.search(r'<title[^>]*>(.*?)</title>', html, re.IGNORECASE | re.DOTALL)
    if m:
        return m.group(1).strip()
    return ""

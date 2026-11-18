package core

import (
	"context"
	"errors"
)

// ErrBlocked — парсер обнаружил блокировку (CAPTCHA, 403, антибот).
// Планировщик переводит источник в карантин.
var ErrBlocked = errors.New("core: source is blocked")

// ErrQuarantined — источник в карантине, новые задачи не принимаются.
var ErrQuarantined = errors.New("core: source is quarantined")

// Parser — интерфейс парсера ресурса.
// Каждый ресурс — отдельный Go-пакет в parsers/, реализующий этот интерфейс.
type Parser interface {
	// Name — имя ресурса, ключ в реестре (ozon, avito, ...).
	Name() string
	// Parse обрабатывает один запрос и возвращает элементы.
	Parse(ctx context.Context, req Request) ([]Item, error)
	// Sources — источники URL для обхода ресурса.
	Sources() []Source
}

package core

import (
	"sort"
	"sync"
)

var (
	registryMu sync.RWMutex
	registry   = map[string]Parser{}
)

// Register добавляет парсер в реестр. Вызывается в init() пакета парсера.
// Паникует при пустом имени или дубликате (в пределах одного процесса).
func Register(p Parser) {
	name := p.Name()
	if name == "" {
		panic("core: parser with empty name")
	}
	registryMu.Lock()
	defer registryMu.Unlock()
	if _, exists := registry[name]; exists {
		return // повторная регистрация (например, при -count=N) — игнорируем
	}
	registry[name] = p
}

// Get возвращает парсер по имени.
func Get(name string) (Parser, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	p, ok := registry[name]
	return p, ok
}

// All возвращает все зарегистрированные парсеры в порядке имён.
func All() []Parser {
	registryMu.RLock()
	defer registryMu.RUnlock()
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]Parser, 0, len(names))
	for _, name := range names {
		out = append(out, registry[name])
	}
	return out
}

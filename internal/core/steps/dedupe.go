package steps

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"sync"

	"spider-go/internal/core"
)

// ContentHash — sha256 от (Type + отсортированные Fields).
// Стабилен для одинакового содержимого независимо от порядка ключей.
func ContentHash(item core.Item) string {
	keys := make([]string, 0, len(item.Fields))
	for k := range item.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	h := sha256.New()
	h.Write([]byte(item.Type))
	for _, k := range keys {
		v, err := json.Marshal(item.Fields[k])
		if err != nil {
			v = []byte("null")
		}
		h.Write([]byte(k))
		h.Write(v)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// ChangeChecker — проверяет, изменилось ли содержимое элемента.
type ChangeChecker interface {
	// IsChanged возвращает true, если элемент новый или содержимое изменилось.
	IsChanged(ctx context.Context, source, typ, id, hash string) (bool, error)
}

// DedupeOptions — настройки шага дедупликации.
type DedupeOptions struct {
	// Checker — источник правды об изменениях (ClickHouse/PG).
	// nil — дедупликация только по памяти.
	Checker ChangeChecker
	// MemoryCacheSize — размер LRU-кэша hash'ей в памяти, по умолчанию 10000.
	MemoryCacheSize int
}

// Dedupe помечает элементы: item.Fields["__changed"] = true/false.
// Быстрая проверка — LRU-кэш в памяти; точная — ChangeChecker.
func Dedupe(opts DedupeOptions) core.Step {
	cacheSize := opts.MemoryCacheSize
	if cacheSize <= 0 {
		cacheSize = 10000
	}
	cache := newHashCache(cacheSize)

	return func(ctx context.Context, item core.Item) (core.Item, error) {
		hash := ContentHash(item)
		key := item.Source + "/" + item.Type + "/" + item.ID

		// Первый раз элемент виден — всегда «изменён».
		if _, seen := cache.get(key); !seen {
			cache.put(key, hash)
			item.Fields["__changed"] = true
			return item, nil
		}

		// Повторное обращение: спрашиваем источник правды.
		if opts.Checker == nil {
			// Без checker не знаем содержимое — считаем изменённым (безопасный дефолт).
			item.Fields["__changed"] = true
			return item, nil
		}
		c, err := opts.Checker.IsChanged(ctx, item.Source, item.Type, item.ID, hash)
		if err != nil {
			return item, err
		}
		cache.put(key, hash)
		item.Fields["__changed"] = c
		return item, nil
	}
}

// hashCache — простой LRU-кэш ключ → hash.
type hashCache struct {
	mu    sync.Mutex
	items map[string]*listEntry
	head  *listEntry
	tail  *listEntry
	size  int
	cap   int
}

type listEntry struct {
	key   string
	hash  string
	prev  *listEntry
	next  *listEntry
}

func newHashCache(cap int) *hashCache {
	c := &hashCache{items: map[string]*listEntry{}, cap: cap}
	c.head = &listEntry{}
	c.tail = &listEntry{}
	c.head.next = c.tail
	c.tail.prev = c.head
	return c
}

func (c *hashCache) get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.items[key]
	if !ok {
		return "", false
	}
	c.moveToFront(e)
	return e.hash, true
}

func (c *hashCache) put(key, hash string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.items[key]; ok {
		e.hash = hash
		c.moveToFront(e)
		return
	}
	e := &listEntry{key: key, hash: hash}
	c.items[key] = e
	c.addToFront(e)
	if len(c.items) > c.cap {
		old := c.tail.prev
		c.remove(old)
		delete(c.items, old.key)
	}
}

func (c *hashCache) addToFront(e *listEntry) {
	e.prev = c.head
	e.next = c.head.next
	c.head.next.prev = e
	c.head.next = e
}

func (c *hashCache) moveToFront(e *listEntry) {
	c.remove(e)
	c.addToFront(e)
}

func (c *hashCache) remove(e *listEntry) {
	e.prev.next = e.next
	e.next.prev = e.prev
}

package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"

	"spider-go/internal/core"
	"spider-go/internal/core/steps"
)

// CHItemStore — реализация steps.ItemStore поверх ClickHouse.
// Собирает элементы в батчи (по size или по flush-таймауту).
type CHItemStore struct {
	conn     driver.Conn
	mu       sync.Mutex
	pending  []core.Item
	batch    int
	flushDur time.Duration
	logger   interface{ Info(string, ...any) }
}

// NewCHItemStore создаёт store с подключением к ClickHouse.
func NewCHItemStore(ctx context.Context, dsn string) (*CHItemStore, error) {
	host, auth := parseCHDSN(dsn)
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{host},
		Auth: clickhouse.Auth{
			Database: auth.database,
			Username: auth.username,
			Password: auth.password,
		},
		Compression: &clickhouse.Compression{Method: clickhouse.CompressionLZ4},
	})
	if err != nil {
		return nil, fmt.Errorf("storage: ch store connect: %w", err)
	}
	if err := conn.Ping(ctx); err != nil {
		return nil, fmt.Errorf("storage: ch store ping: %w", err)
	}
	if err := conn.Exec(ctx, itemsDDL); err != nil {
		return nil, fmt.Errorf("storage: ch store schema: %w", err)
	}
	return &CHItemStore{
		conn:     conn,
		batch:    1000,
		flushDur: 5 * time.Second,
	}, nil
}

// Store добавляет элементы в батч и при необходимости флешит.
func (s *CHItemStore) Store(ctx context.Context, items []core.Item) error {
	s.mu.Lock()
	s.pending = append(s.pending, items...)
	full := len(s.pending) >= s.batch
	batchItems := s.pending
	s.pending = nil
	s.mu.Unlock()
	if !full && len(batchItems) == 0 {
		return nil
	}
	return s.flush(ctx, batchItems)
}

// Flush принудительно записывает накопленные элементы.
func (s *CHItemStore) Flush(ctx context.Context) error {
	s.mu.Lock()
	batchItems := s.pending
	s.pending = nil
	s.mu.Unlock()
	if len(batchItems) == 0 {
		return nil
	}
	return s.flush(ctx, batchItems)
}

func (s *CHItemStore) flush(ctx context.Context, items []core.Item) error {
	batch, err := s.conn.PrepareBatch(ctx, "INSERT INTO items")
	if err != nil {
		return fmt.Errorf("storage: ch store batch: %w", err)
	}
	for _, it := range items {
		fields := make(map[string]string, len(it.Fields))
		for k, v := range it.Fields {
			b, err := json.Marshal(v)
			if err != nil {
				continue
			}
			fields[k] = string(b)
		}
		if err := batch.Append(
			it.Source, it.Type, it.ID, it.URL, fields, it.FetchedAt, steps.ContentHash(it),
		); err != nil {
			return fmt.Errorf("storage: ch store append: %w", err)
		}
	}
	if err := batch.Send(); err != nil {
		return fmt.Errorf("storage: ch store send: %w", err)
	}
	return nil
}

// Close закрывает соединение.
func (s *CHItemStore) Close() error { return s.conn.Close() }

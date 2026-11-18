package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"

	"spider-go/internal/core"
	"spider-go/internal/core/steps"
)

// itemsDDL — схема таблицы нормализованных данных.
const itemsDDL = `
CREATE TABLE IF NOT EXISTS items (
    source       LowCardinality(String),
    type         LowCardinality(String),
    id           String,
    url          String,
    fields       Map(LowCardinality(String), String),
    fetched_at   DateTime,
    content_hash String
) ENGINE = ReplacingMergeTree(fetched_at)
  PARTITION BY toYYYYMM(fetched_at)
  ORDER BY (source, type, id, fetched_at)
`

// ClickHouse — клиент ClickHouse для нормализованных данных.
type ClickHouse struct {
	conn   driver.Conn
	logger *slog.Logger
}

// NewClickHouse подключается к ClickHouse и создаёт схему.
// dsn — адрес "host:port" (опционально с user/password/db в отдельном аргументе).
func NewClickHouse(ctx context.Context, dsn string, logger *slog.Logger) (*ClickHouse, error) {
	if logger == nil {
		logger = slog.Default()
	}
	host, auth := parseCHDSN(dsn)
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{host},
		Auth: clickhouse.Auth{
			Database: auth.database,
			Username: auth.username,
			Password: auth.password,
		},
		Compression: &clickhouse.Compression{
			Method: clickhouse.CompressionLZ4,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("storage: clickhouse connect: %w", err)
	}
	if err := conn.Ping(ctx); err != nil {
		return nil, fmt.Errorf("storage: clickhouse ping: %w", err)
	}
	ch := &ClickHouse{conn: conn, logger: logger}
	if err := ch.InitSchema(ctx); err != nil {
		return nil, err
	}
	return ch, nil
}

// InitSchema создаёт таблицу items, если её нет.
func (c *ClickHouse) InitSchema(ctx context.Context) error {
	if err := c.conn.Exec(ctx, itemsDDL); err != nil {
		return fmt.Errorf("storage: clickhouse schema: %w", err)
	}
	c.logger.Info("clickhouse schema ready")
	return nil
}

// Close закрывает соединение.
func (c *ClickHouse) Close() error { return c.conn.Close() }

// chAuth — разобранная аутентификация.
type chAuth struct {
	database string
	username string
	password string
}

// parseCHDSN разбирает dsn в форматах:
//   - "host:port"
//   - "clickhouse://user:pass@host:port/db"
func parseCHDSN(dsn string) (string, chAuth) {
	var auth chAuth
	if len(dsn) > len("clickhouse://") && dsn[:len("clickhouse://")] == "clickhouse://" {
		raw := dsn[len("clickhouse://"):]
		if at := indexByte(raw, '@'); at >= 0 {
			cred := raw[:at]
			raw = raw[at+1:]
			if ci := indexByte(cred, ':'); ci >= 0 {
				auth.username = cred[:ci]
				auth.password = cred[ci+1:]
			} else {
				auth.username = cred
			}
		}
		if si := indexByte(raw, '/'); si >= 0 {
			auth.database = raw[si+1:]
			raw = raw[:si]
		}
		return raw, auth
	}
	return dsn, auth
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

// itemRow — строка для вставки в ClickHouse.
type itemRow struct {
	Source      string
	Type        string
	ID          string
	URL         string
	Fields      map[string]string
	FetchedAt   time.Time
	ContentHash string
}

// InsertItems вставляет элементы (batch).
func (c *ClickHouse) InsertItems(ctx context.Context, items []core.Item) error {
	batch, err := c.conn.PrepareBatch(ctx, "INSERT INTO items")
	if err != nil {
		return fmt.Errorf("storage: clickhouse batch: %w", err)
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
		row := itemRow{
			Source:      it.Source,
			Type:        it.Type,
			ID:          it.ID,
			URL:         it.URL,
			Fields:      fields,
			FetchedAt:   it.FetchedAt,
			ContentHash: steps.ContentHash(it),
		}
		if err := batch.Append(
			row.Source, row.Type, row.ID, row.URL, row.Fields, row.FetchedAt, row.ContentHash,
		); err != nil {
			return fmt.Errorf("storage: clickhouse append: %w", err)
		}
	}
	if err := batch.Send(); err != nil {
		return fmt.Errorf("storage: clickhouse send: %w", err)
	}
	return nil
}

// CountItems возвращает число строк для источника (до OPTIMIZE).
func (c *ClickHouse) CountItems(ctx context.Context, source string) (uint64, error) {
	var count uint64
	err := c.conn.QueryRow(ctx, "SELECT count() FROM items WHERE source = ?", source).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("storage: clickhouse count: %w", err)
	}
	return count, nil
}

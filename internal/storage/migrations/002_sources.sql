-- 002_sources.sql — таблица источников.
CREATE TABLE IF NOT EXISTS sources (
    name         TEXT PRIMARY KEY,
    config       JSONB NOT NULL DEFAULT '{}'::jsonb,
    schedule     TEXT,
    enabled      BOOLEAN NOT NULL DEFAULT TRUE,
    last_fetched_at TIMESTAMPTZ
);

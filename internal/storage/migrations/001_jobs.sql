-- 001_jobs.sql — таблица задач планировщика.
CREATE TABLE IF NOT EXISTS jobs (
    id           BIGSERIAL PRIMARY KEY,
    source       TEXT NOT NULL,
    url          TEXT NOT NULL,
    page         INT NOT NULL DEFAULT 0,
    options      JSONB,
    status       TEXT NOT NULL DEFAULT 'pending',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    finished_at  TIMESTAMPTZ,
    error        TEXT
);

CREATE INDEX IF NOT EXISTS idx_jobs_source_status ON jobs (source, status);
CREATE INDEX IF NOT EXISTS idx_jobs_created_at ON jobs (created_at);

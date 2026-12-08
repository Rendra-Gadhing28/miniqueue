-- Migration 002: Membuat tabel `schedules` untuk job berulang (FR-11).
-- TODO (M3): Lengkapi atau sesuaikan jika ada kolom tambahan untuk cron/interval.

CREATE TABLE IF NOT EXISTS schedules (
    id              TEXT PRIMARY KEY,
    queue_name      TEXT NOT NULL,
    payload         JSONB NOT NULL,
    cron_expr       TEXT,
    interval_ms     BIGINT,
    timezone        TEXT NOT NULL DEFAULT 'UTC',
    next_run_at     TIMESTAMPTZ NOT NULL,
    enabled         BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_schedules_next_run
    ON schedules (enabled, next_run_at)
    WHERE enabled = TRUE;

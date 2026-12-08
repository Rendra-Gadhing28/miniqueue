-- Migration 001: Membuat tabel utama `jobs` dan index untuk antrean MiniQueue.
-- TODO (M0): Jalankan file ini di PostgreSQL setelah `docker compose up -d`.

CREATE TABLE IF NOT EXISTS jobs (
    id              TEXT PRIMARY KEY,
    queue_name      TEXT NOT NULL,
    payload         JSONB NOT NULL,
    status          TEXT NOT NULL CHECK (status IN ('waiting', 'delayed', 'active', 'completed', 'dead')),
    priority        INT NOT NULL DEFAULT 5 CHECK (priority BETWEEN 1 AND 10),
    attempt         INT NOT NULL DEFAULT 0,
    max_attempts    INT NOT NULL DEFAULT 5,
    last_error      TEXT,
    error_history   JSONB NOT NULL DEFAULT '[]'::jsonb,
    idempotency_key TEXT,
    run_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    visible_until   TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at    TIMESTAMPTZ
);

-- Index untuk query dequeue atomik (priority tertinggi dulu, lalu FIFO created_at).
CREATE INDEX IF NOT EXISTS idx_jobs_dequeue
    ON jobs (queue_name, status, priority DESC, created_at ASC)
    WHERE status = 'waiting';

-- Index untuk delayed promoter (job delayed yang sudah waktunya dijalankan).
CREATE INDEX IF NOT EXISTS idx_jobs_delayed
    ON jobs (status, run_at)
    WHERE status = 'delayed';

-- Index untuk visibility reaper (job active yang melewati batas waktu).
CREATE INDEX IF NOT EXISTS idx_jobs_active_visible
    ON jobs (status, visible_until)
    WHERE status = 'active';

-- Index unik parsial untuk idempotency key (mencegah duplikasi dalam 24 jam).
CREATE INDEX IF NOT EXISTS idx_jobs_idempotency
    ON jobs (queue_name, idempotency_key, created_at DESC)
    WHERE idempotency_key IS NOT NULL;

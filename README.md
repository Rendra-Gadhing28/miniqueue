# MiniQueue — Job Queue Sederhana dari Nol (Golang + PostgreSQL)

MiniQueue adalah sistem antrean pekerjaan (*job queue*) yang dibangun dari nol menggunakan **Golang** dan **PostgreSQL**, dengan konsep *at-least-once delivery*, *exponential backoff + jitter*, *Dead Letter Queue (DLQ)*, *visibility timeout*, dan *graceful shutdown*.

## Struktur Folder (File per File)

```text
miniqueue/
├── cmd/
│   ├── api/main.go             # Entrypoint REST API server
│   ├── worker/main.go          # Entrypoint Worker + Scheduler
│   └── cli/main.go             # Entrypoint CLI (stats, dead:list, dead:retry, purge)
├── internal/
│   ├── config/config.go        # Load konfigurasi dari environment variables
│   ├── domain/                 # Model data, status, dan sentinel errors
│   │   ├── status.go
│   │   ├── job.go
│   │   ├── schedule.go
│   │   ├── stats.go
│   │   └── errors.go
│   ├── storage/postgres/       # Koneksi DB & query SQL murni (pgx/v5)
│   │   ├── db.go
│   │   ├── job_repo.go
│   │   ├── queue_repo.go
│   │   └── scheduler_repo.go
│   ├── queue/                  # Logika inti antrean (validasi, backoff, enqueue, dequeue, ack/fail, dlq, stats)
│   │   ├── validation.go
│   │   ├── backoff.go
│   │   ├── enqueue.go
│   │   ├── dequeue.go
│   │   ├── ack_fail.go
│   │   ├── dlq.go
│   │   └── stats.go
│   ├── worker/                 # Worker loop & graceful shutdown
│   │   ├── worker.go
│   │   └── shutdown.go
│   ├── scheduler/              # Delayed promoter, visibility reaper, cron scheduler
│   │   ├── delayed_promoter.go
│   │   ├── visibility_reaper.go
│   │   └── cron_scheduler.go
│   ├── api/                    # REST API handlers (chi/v5)
│   │   ├── router.go
│   │   ├── response.go
│   │   ├── job_handler.go
│   │   ├── queue_handler.go
│   │   ├── schedule_handler.go
│   │   └── health_handler.go
│   └── cli/
│       └── commands.go
├── pkg/miniqueue/
│   └── client.go               # Public SDK untuk aplikasi Go lain
├── migrations/                 # Skema SQL PostgreSQL
├── tests/                      # Unit & integration tests
├── examples/                   # Contoh producer & worker
├── docs/adr/                   # Architecture Decision Records
├── docker-compose.yml          # PostgreSQL 16
└── .env.example
```

## Urutan Belajar & Mengerjakan (Step-by-Step)

1. **M0 — Persiapan**: Jalankan `docker compose up -d`, buat `.env`, install dependency (`pgx/v5`, `chi/v5`), jalankan migrasi SQL.
2. **M1 — Pondasi & Inti Antrean**: Isi `internal/domain/` → `internal/config/` → `internal/storage/postgres/db.go` → `validation.go` → `enqueue.go` & `dequeue.go` (`FOR UPDATE SKIP LOCKED`) → `ack_fail.go`.
3. **M2 — Ketahanan**: Isi `backoff.go`, `dlq.go`, `visibility_reaper.go`, `worker.go`.
4. **M3 — Penjadwalan**: Isi `delayed_promoter.go`, prioritas, `cron_scheduler.go`, idempotency key.
5. **M4 — Antarmuka**: Isi `internal/api/`, `internal/cli/`, `pkg/miniqueue/`, dan `examples/`.
6. **M5 — Keandalan & Test**: Isi `shutdown.go`, integration test, chaos test, dan benchmark.

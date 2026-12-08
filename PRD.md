# PRD — MiniQueue: Job Queue Sederhana dari Nol (Golang + PostgreSQL)

| Atribut | Isi |
|---|---|
| Versi dokumen | 1.1 (Disesuaikan ke Golang + PostgreSQL) |
| Tanggal | 8 Desember 2026 |
| Product Owner / Developer | Rendra Gadhing Pamungkas |
| Mentor / Reviewer | Bu Dian Nirmala |
| Status | Approved (Golang + PostgreSQL) |
| Estimasi total | ±58 jam kerja, 6 minggu + 1 minggu persiapan |

---

## 1. Ringkasan

**MiniQueue** adalah sistem antrean pekerjaan (job queue) yang dibangun dari nol menggunakan **Golang** dan **PostgreSQL**, versi sederhana dari tool seperti Sidekiq, BullMQ, atau River/Asynq. Aplikasi mengirim pekerjaan ke antrean (misalnya "kirim email", "buat thumbnail"), lalu worker terpisah mengambil dan menjalankannya di latar belakang dengan jaminan: **tidak ada job yang hilang**, **gagal akan dicoba ulang dengan jeda yang makin lama**, dan **job yang terus gagal dipindah ke Dead Letter Queue (DLQ)**.

### 1.1 Tujuan
1. Menghasilkan job queue yang berfungsi, teruji, dan terdokumentasi sebagai karya portofolio backend Golang.
2. Memahami konsep fundamental backend: atomicity (`FOR UPDATE SKIP LOCKED`), race condition, at-least-once delivery, idempotency, exponential backoff, dan graceful shutdown.
3. Dapat dijalankan sepenuhnya secara lokal dengan Docker Compose (PostgreSQL 16).

### 1.2 Indikator keberhasilan (KPI)
| ID | Indikator | Target | Cara ukur |
|---|---|---|---|
| KPI-1 | Job hilang saat worker di-kill paksa (chaos test) | 0 dari 1.000 job | Skrip chaos test |
| KPI-2 | Throughput enqueue + proses pada laptop developer | Dicatat dan dilaporkan jujur | Benchmark `go test -bench` |
| KPI-3 | Cakupan test pada modul `internal/queue` | ≥ 80% | `go test -cover` |
| KPI-4 | Waktu dari `git clone` sampai berjalan | ≤ 10 menit mengikuti README | Uji oleh orang lain |
| KPI-5 | Semua Must-have selesai dan lolos Definition of Done | 100% | Checklist DoD |

---

## 2. Ruang Lingkup (Scope)

### Must have (MVP wajib):
- Enqueue dan dequeue atomik (`SELECT ... FOR UPDATE SKIP LOCKED`)
- Acknowledge (`completed`) dan fail (`retrying` / `dead`)
- Retry dengan exponential backoff + jitter
- Dead Letter Queue (DLQ)
- Visibility timeout (job `active` dari worker yang mati dikembalikan)
- Delayed job (`delayMs` / `runAt`)
- Statistik antrean
- Graceful shutdown worker (`SIGTERM`/`SIGINT`, grace period 30 detik)
- Test otomatis (`go test`) dan chaos test

### Should have:
- Job berulang (interval / cron)
- Prioritas job (1–10)
- REST API (`chi/v5`)
- Idempotency key (24 jam)
- CLI sederhana (`stats`, `dead:list`, `dead:retry`, `purge`)

### Won't have (v1.0):
- Cluster / multi-node DB sharding
- Jaminan *exactly-once* (sistem ini *at-least-once*)
- Autentikasi multi-tenant
- Workflow berantai (DAG) antar job

---

## 3. Spesifikasi Fungsional & Kontrak

### 3.1 Siklus hidup job
Status: `waiting`, `delayed`, `active`, `completed`, `dead`.
- `enqueue` → `waiting` (atau `delayed` jika ada `delayMs`/`runAt`)
- `dequeue` → `active` (atomik dengan `FOR UPDATE SKIP LOCKED`, set `visible_until`)
- `ack` → `completed`
- `fail` → jika `attempt < maxAttempts` maka `delayed` (dengan backoff), jika habis maka `dead` (DLQ)

### 3.2 Aturan backoff
```text
delay = min(maxDelay, baseDelay * 2^(attempt - 1)) + random(0, jitter)
```
Default: `baseDelay = 1000 ms`, `maxDelay = 1 jam`, `jitter = 20%`, `maxAttempts = 5`.

### 3.3 Kontrak REST API
| Method | Path | Fungsi |
|---|---|---|
| `POST` | `/queues/{name}/jobs` | Enqueue job |
| `GET` | `/jobs/{id}` | Detail job & riwayat error |
| `GET` | `/queues/{name}/stats` | Jumlah job per status |
| `GET` | `/queues/{name}/dead` | Daftar job di DLQ (paginasi) |
| `POST` | `/jobs/{id}/retry` | Kembalikan job dari DLQ ke `waiting` |
| `DELETE` | `/jobs/{id}` | Hapus job (tolak `409` jika `active`) |
| `POST` | `/schedules` | Buat job berulang |
| `GET` | `/healthz` | Health check API + koneksi PostgreSQL |

Format error seragam: `{ "error": { "code": "JOB_NOT_FOUND", "message": "..." } }`.

---

## 4. Spesifikasi Teknis (Golang + PostgreSQL)

| Aspek | Ketentuan |
|---|---|
| Bahasa | Golang (`go 1.25+`) |
| Penyimpanan | PostgreSQL 16 (Docker Compose) |
| Library yang **boleh** | `pgx/v5` (driver PostgreSQL), `chi/v5` (HTTP router), `log/slog` (stdlib), `testing` (stdlib) |
| Library yang **tidak boleh** | River, Asynq, Machinery, Faktory, atau library job queue jadi lainnya |
| Observabilitas | Structured JSON logging (`log/slog`) dengan `jobId`, `queue`, `attempt` |
| Aturan | Tidak memakai ORM; transaksi dan locking ditulis dengan SQL eksplisit |

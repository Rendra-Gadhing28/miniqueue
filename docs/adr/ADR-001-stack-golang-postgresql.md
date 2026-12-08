# ADR-001: Pilihan Stack Golang dan PostgreSQL

- **Status:** Accepted
- **Tanggal:** 2026-12-08
- **Konteks:** PRD awal v1.0 merencanakan Node.js (TypeScript, Fastify, ioredis) dan Redis. Project disesuaikan agar dibangun menggunakan **Golang** dan **PostgreSQL**.

## Keputusan

1. **Bahasa:** Golang (`go 1.25+`), memanfaatkan goroutine untuk worker concurrency, `context.Context` untuk cancellation/timeout, dan `log/slog` untuk structured JSON logging.
2. **Penyimpanan:** PostgreSQL 16 menggantikan Redis sebagai satu-satunya penyimpanan persisten untuk job, status, idempotency key, dan jadwal berulang.
3. **Driver Database:** `github.com/jackc/pgx/v5/pgxpool` dengan SQL murni (tanpa ORM) agar query transaksi dan row-level locking terlihat eksplisit.
4. **HTTP Router:** `github.com/go-chi/chi/v5` sebagai router ringan yang kompatibel penuh dengan `net/http`.

## Konsekuensi

- **Positif:** Data job persisten secara ACID di PostgreSQL tanpa perlu mengelola Redis AOF terpisah; goroutine membuat worker pool sangat ringan.
- **Trade-off:** Throughput polling SQL per detik lebih rendah daripada in-memory Redis Lua script, namun jauh lebih kuat untuk belajar transaksi ACID, indexing, dan `SKIP LOCKED`.

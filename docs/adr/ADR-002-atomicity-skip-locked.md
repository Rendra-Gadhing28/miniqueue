# ADR-002: Atomicity Dequeue Menggunakan `SELECT ... FOR UPDATE SKIP LOCKED`

- **Status:** Accepted
- **Tanggal:** 2026-12-08
- **Konteks:** Banyak worker paralel akan memanggil `dequeue` secara bersamaan. Dua worker tidak boleh mengambil job yang sama (FR-02).

## Keputusan

Perpindahan status `waiting` → `active` dilakukan dalam satu transaksi PostgreSQL menggunakan:

```sql
WITH next_job AS (
    SELECT id
    FROM jobs
    WHERE queue_name = $1
      AND status = 'waiting'
    ORDER BY priority DESC, created_at ASC
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
UPDATE jobs
SET status = 'active',
    visible_until = $2,
    updated_at = NOW()
FROM next_job
WHERE jobs.id = next_job.id
RETURNING jobs.*;
```

## Konsekuensi

- **Positif:** `FOR UPDATE SKIP LOCKED` memastikan baris yang sedang dikunci worker lain langsung dilewati tanpa saling menunggu (*lock contention*), dan perubahan status bersifat atomik.
- **Catatan:** Memerlukan composite index pada `(queue_name, status, priority DESC, created_at ASC)` agar query tetap cepat.

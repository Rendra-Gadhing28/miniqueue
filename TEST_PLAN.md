# TEST_PLAN — Rencana Pengujian MiniQueue

| Atribut | Isi |
|---|---|
| Dokumen induk | `PRD.md` v1.0, `SDK_DESIGN.md` |
| Tujuan | Membuktikan bahwa janji sistem (tidak ada job hilang, tidak ada pengambilan ganda, retry benar) benar-benar terpenuhi |
| Pemilik | Developer; ditinjau mentor di akhir M2 dan M5 |

---

## 1. Strategi

| Level | Fokus | Alat | Porsi | Kapan dijalankan |
|---|---|---|---|---|
| Unit | Fungsi murni: hitung backoff, validasi, parsing cron | Vitest | ±40% | Setiap commit (CI) |
| Integrasi | Logika inti terhadap **Redis asli** (Lua script, perpindahan status) | Vitest + Redis Docker | ±40% | Setiap PR (CI) |
| End-to-end | Producer → API → Worker → hasil | Vitest + proses nyata | ±10% | Setiap PR |
| Chaos | Kegagalan paksa: kill worker, restart Redis | Skrip + Docker | ±5% | Akhir M2 dan M5, sebelum rilis |
| Performa | Throughput dan latensi | Skrip benchmark | ±5% | Akhir M5 |

**Prinsip:**
1. Jangan men-*mock* Redis untuk menguji logika atomik; Lua script hanya terbukti benar di Redis asli.
2. Test tidak boleh bergantung pada `sleep` tetap. Gunakan `clock` yang disuntik atau polling dengan batas waktu.
3. Setiap bug yang ditemukan menghasilkan satu regression test sebelum diperbaiki.
4. Fokus pada skenario **gagal**, bukan hanya jalur sukses.

---

## 2. Lingkungan Pengujian

| Aspek | Ketentuan |
|---|---|
| Redis | `docker compose up -d redis` (Redis 7) |
| Isolasi | Setiap test file memakai `keyPrefix` unik (mis. `test:<random>`); bersihkan hanya key berawalan itu |
| Waktu | `MiniQueue` menerima `clock()`; test mengendalikan waktu tanpa menunggu nyata |
| CI | GitHub Actions dengan service container Redis |
| Data uji | Payload kecil (`{ n: i }`) dan satu payload tepat 64 KB serta satu 64 KB + 1 byte |
| Larangan | Jangan pakai `FLUSHALL`/`FLUSHDB` pada Redis yang bisa dipakai bersama |

### 2.1 Struktur folder

```
tests/
├── unit/
│   ├── backoff.test.ts
│   ├── validation.test.ts
│   └── cron.test.ts
├── integration/
│   ├── enqueue.test.ts
│   ├── dequeue-atomic.test.ts
│   ├── retry-dlq.test.ts
│   ├── visibility-timeout.test.ts
│   ├── delayed-priority.test.ts
│   ├── idempotency.test.ts
│   ├── scheduler.test.ts
│   └── api.test.ts
├── chaos/
│   ├── kill-worker.sh
│   ├── restart-redis.sh
│   └── verify.ts
└── helpers/
    ├── redis.ts        # koneksi + prefix unik + cleanup
    └── clock.ts        # fake clock
```

---

## 3. Kasus Uji

Kolom **Ref** menghubungkan ke PRD. Prioritas: **P1** wajib lulus untuk rilis, **P2** sebaiknya.

### 3.1 Enqueue (FR-01, FR-13)

| ID | Skenario | Hasil yang diharapkan | Ref | Prio |
|---|---|---|---|---|
| T-ENQ-01 | Enqueue payload valid | Mengembalikan `jobId`; status `waiting`; hash job tersimpan | FR-01 | P1 |
| T-ENQ-02 | Payload tepat 64 KB | Diterima | FR-01 | P1 |
| T-ENQ-03 | Payload 64 KB + 1 byte | `ValidationError` | FR-01 | P1 |
| T-ENQ-04 | Nama antrean kosong atau mengandung karakter terlarang | `ValidationError` | FR-01 | P2 |
| T-ENQ-05 | `delayMs` dan `runAt` diberikan bersamaan | `ValidationError` | FR-08 | P2 |
| T-ENQ-06 | Dua enqueue dengan `idempotencyKey` sama | `jobId` sama; `deduplicated: true`; hanya 1 job di antrean | FR-13 | P1 |
| T-ENQ-07 | Enqueue dengan key sama setelah TTL 24 jam lewat (fake clock) | Membuat job baru | FR-13 | P2 |
| T-ENQ-08 | 100 enqueue paralel dengan key sama | Tepat 1 job terbentuk | FR-13 | P1 |

### 3.2 Dequeue dan atomicity (FR-02, FR-03, FR-04)

| ID | Skenario | Hasil yang diharapkan | Ref | Prio |
|---|---|---|---|---|
| T-DEQ-01 | Dequeue dari antrean berisi 1 job | Job diterima; status `active`; masuk daftar `active` dengan batas timeout | FR-02 | P1 |
| T-DEQ-02 | Dequeue dari antrean kosong | Mengembalikan `null` tanpa error | FR-02 | P1 |
| T-DEQ-03 | **10 worker paralel, 1.000 job** | Setiap job diterima tepat 1 kali; total 1.000; tidak ada duplikat | FR-02 | **P1** |
| T-DEQ-04 | Ack job aktif | Status `completed`; hilang dari `active` | FR-03 | P1 |
| T-DEQ-05 | Ack job yang sudah tidak aktif (mis. sudah dikembalikan oleh reaper) | Ditolak aman, tanpa merusak state | FR-03 | P1 |
| T-DEQ-06 | Fail job aktif | `attempt` bertambah; error tersimpan di riwayat | FR-04 | P1 |
| T-DEQ-07 | Urutan FIFO dalam satu prioritas | Job keluar sesuai urutan masuk (worker tunggal) | FR-12 | P1 |

### 3.3 Retry, backoff, DLQ (FR-05, FR-06)

| ID | Skenario | Hasil yang diharapkan | Ref | Prio |
|---|---|---|---|---|
| T-RTY-01 | Fungsi backoff untuk attempt 1..5 tanpa jitter | 1s, 2s, 4s, 8s, 16s | FR-05 | P1 |
| T-RTY-02 | Backoff melewati `maxMs` | Dipotong di `maxMs` | FR-05 | P1 |
| T-RTY-03 | Jitter 20% | Hasil selalu dalam rentang `[delay, delay × 1,2]` (uji 1.000 sampel) | FR-05 | P2 |
| T-RTY-04 | Job gagal 1× lalu sukses | Masuk `delayed` setelah gagal; setelah waktunya kembali `waiting`; akhirnya `completed` | FR-05 | P1 |
| T-RTY-05 | Job gagal terus sampai `maxAttempts` | Pindah ke `dead`; riwayat error lengkap (jumlah = maxAttempts) | FR-06 | P1 |
| T-RTY-06 | `PermanentError` pada attempt 1 | Langsung `dead` tanpa retry | FR-06 | P1 |
| T-RTY-07 | `retryDead` pada job di DLQ | Kembali `waiting`; `attempt` direset | FR-06 | P1 |
| T-RTY-08 | `retryDead` pada job yang tidak di DLQ | Error yang jelas | FR-06 | P2 |

### 3.4 Visibility timeout (FR-07)

| ID | Skenario | Hasil yang diharapkan | Ref | Prio |
|---|---|---|---|---|
| T-VIS-01 | Worker mengambil job lalu tidak ack hingga timeout (fake clock) | Reaper mengembalikan job ke `waiting`; `attempt` +1 | FR-07 | **P1** |
| T-VIS-02 | Job dikembalikan reaper lalu worker pertama baru ack | Ack lama ditolak (T-DEQ-05); job tidak dobel selesai | FR-07 | **P1** |
| T-VIS-03 | Reaper berjalan dua instance bersamaan | Job hanya dikembalikan sekali | FR-07 | P1 |
| T-VIS-04 | Job sampai `maxAttempts` karena terus timeout | Berakhir di `dead` | FR-07 | P1 |

### 3.5 Delayed, prioritas, job berulang (FR-08, FR-11, FR-12)

| ID | Skenario | Hasil yang diharapkan | Ref | Prio |
|---|---|---|---|---|
| T-DLY-01 | Job `delayMs = 5000`; dequeue pada detik ke-4 (fake clock) | Tidak diambil | FR-08 | P1 |
| T-DLY-02 | Dequeue pada detik ke-5 | Diambil | FR-08 | P1 |
| T-DLY-03 | 1.000 job delayed dengan waktu acak | Semua dipromosikan sesuai urutan waktu; tidak ada yang terlewat | FR-08 | P1 |
| T-PRI-01 | Job prioritas 10 dan 1 masuk; prioritas 1 lebih dulu | Prioritas 10 keluar lebih dulu | FR-12 | P1 |
| T-PRI-02 | Prioritas sama | FIFO | FR-12 | P1 |
| T-PRI-03 | Prioritas di luar 1..10 | `ValidationError` | FR-12 | P2 |
| T-SCH-01 | Jadwal `everyMs = 1000`, majukan clock 5 detik | Terbentuk 5 job | FR-11 | P1 |
| T-SCH-02 | **Dua scheduler berjalan bersamaan** | Tidak ada job duplikat per jadwal | FR-11 | **P1** |
| T-SCH-03 | Ekspresi cron tidak valid | `ValidationError` | FR-11 | P2 |
| T-SCH-04 | `unschedule` | Tidak ada job baru terbentuk setelahnya | FR-11 | P2 |
| T-SCH-05 | Scheduler mati lama lalu hidup kembali | Perilaku sesuai keputusan di ADR (melewatkan atau mengejar jadwal) dan didokumentasikan | FR-11 | P2 |

### 3.6 Worker dan graceful shutdown (FR-10)

| ID | Skenario | Hasil yang diharapkan | Ref | Prio |
|---|---|---|---|---|
| T-WRK-01 | `concurrency = 5` dengan 20 job lambat | Maksimal 5 handler berjalan bersamaan | FR-02 | P1 |
| T-WRK-02 | Handler melempar error biasa | Diperlakukan sebagai `RetryableError` | FR-05 | P1 |
| T-WRK-03 | `shutdown()` saat 3 job aktif yang selesai dalam batas grace | Semua selesai dan di-ack; tidak ada job baru diambil; proses berhenti | FR-10 | **P1** |
| T-WRK-04 | `shutdown()` saat job aktif melebihi grace | Job dikembalikan ke antrean; worker berhenti | FR-10 | P1 |
| T-WRK-05 | Redis putus sementara saat worker berjalan | Event `error` dipancarkan; worker reconnect dan melanjutkan; tidak crash | R-05 | P1 |

### 3.7 API dan CLI (FR-14, FR-15)

| ID | Skenario | Hasil yang diharapkan | Ref | Prio |
|---|---|---|---|---|
| T-API-01 | `POST /queues/:name/jobs` valid | `201` + `jobId` | FR-14 | P1 |
| T-API-02 | Body tidak valid | `400` dengan format error seragam | FR-14 | P1 |
| T-API-03 | `GET /jobs/:id` tidak ada | `404` `JOB_NOT_FOUND` | FR-14 | P1 |
| T-API-04 | `DELETE /jobs/:id` pada job aktif | `409` `JOB_ACTIVE` | FR-14 | P2 |
| T-API-05 | `GET /healthz` saat Redis mati | `503` | FR-14 | P1 |
| T-API-06 | Respons error tidak memuat stack trace atau payload | Terverifikasi | Non-fungsional | P1 |
| T-CLI-01 | `mq stats <queue>` | Angka sesuai `stats()` | FR-15 | P2 |
| T-CLI-02 | `mq purge` tanpa `--yes` | Meminta konfirmasi | FR-15 | P2 |

### 3.8 Statistik (FR-09)

| ID | Skenario | Hasil yang diharapkan | Ref | Prio |
|---|---|---|---|---|
| T-STA-01 | Setelah serangkaian operasi campuran | Jumlah per status = jumlah job sebenarnya; total = jumlah enqueue | FR-09 | P1 |
| T-STA-02 | Stats saat 10 worker aktif | Tidak ada nilai negatif; total konsisten | FR-09 | P1 |

---

## 4. Skenario Chaos (KPI-1)

Tujuan: membuktikan **tidak ada job hilang** dan semua job akhirnya selesai atau ada di DLQ.

### 4.1 Persiapan umum

1. Kosongkan hanya prefix `chaos:`.
2. Enqueue **1.000 job**, tiap job menulis `jobId` ke penyimpanan hasil (set Redis `chaos:done`) saat selesai. Handler **idempoten** (set membuat duplikat tidak masalah).
3. Jalankan 3 worker dengan `visibilityTimeoutMs = 3000` agar pemulihan cepat.

### 4.2 Skenario

| ID | Tindakan | Prosedur | Kriteria lulus |
|---|---|---|---|
| C-01 | **Kill worker paksa** | Saat ±30% job selesai, `kill -9` satu worker; ulangi untuk worker kedua; sisakan satu | Semua 1.000 `jobId` ada di `chaos:done`; 0 job `active` yang tertinggal selamanya |
| C-02 | **Restart Redis (graceful)** | `docker compose restart redis` di tengah proses | Worker reconnect; setelah pemulihan, 1.000 job terselesaikan; tidak ada crash tak tertangani |
| C-03 | **Redis dimatikan paksa** | `docker kill redis` lalu `docker compose up -d redis` | Dengan AOF aktif, job yang sudah ter-enqueue tetap ada (batas kehilangan dicatat jujur sesuai `appendfsync`) |
| C-04 | **Kill saat handler berjalan** | Handler lambat (2 detik); kill worker saat sedang memproses | Job kembali via visibility timeout dan selesai di worker lain; `attempt` bertambah |
| C-05 | **Shutdown massal** | `SIGTERM` ke semua worker serentak lalu jalankan worker baru | Tidak ada job hilang; job yang sedang berjalan selesai atau dikembalikan |
| C-06 | **Handler selalu gagal** | 100 job dengan handler yang melempar error | Semuanya berakhir di `dead` setelah `maxAttempts`; tidak ada yang "menggantung" |
| C-07 | **Ledakan enqueue** | Enqueue 10.000 job dalam 5 detik | Semua tercatat di stats; tidak ada error tak tertangani |

### 4.3 Skrip verifikasi (`tests/chaos/verify.ts`)

Setelah menunggu sampai antrean kosong (batas waktu, mis. 120 detik), verifikasi:

```
completed + dead = total enqueue          # tidak ada job hilang
waiting = 0, delayed = 0, active = 0      # tidak ada yang menggantung
|chaos:done| = total - dead               # semua job sukses tercatat
duplicate_executions dilaporkan           # transparan: seberapa sering dobel
```

Laporkan juga **jumlah eksekusi ganda** yang terjadi. Itu bukan kegagalan (at-least-once) tetapi harus dicatat di laporan.

---

## 5. Pengujian Performa (KPI-2)

| Aspek | Ketentuan |
|---|---|
| Skenario A | Enqueue 10.000 job berurutan, ukur job/detik |
| Skenario B | 1 worker, handler kosong, ukur throughput proses end-to-end |
| Skenario C | 1, 2, 4, 8 worker: ukur skala |
| Skenario D | Latensi: waktu dari `enqueue` hingga handler mulai (p50, p95, p99) |
| Metode | 3 kali jalan, laporkan median; buang hasil pemanasan |
| Pelaporan | Simpan di `bench/RESULTS.md` bersama: CPU, RAM, OS, versi Node dan Redis, tanggal |
| Larangan | Tidak membandingkan klaim dengan library lain tanpa pengujian yang setara |

Target awal (300 job/detik) bersifat indikatif. Jika tidak tercapai, catat penyebab dan satu optimasi yang dicoba (mis. pipelining, batching), bukan menyembunyikan hasil.

---

## 6. Kebijakan Kualitas

| Kebijakan | Aturan |
|---|---|
| Cakupan | Modul `core` ≥ 80% baris dan ≥ 70% cabang. Cakupan bukan tujuan utama; skenario gagal di bagian 3 lebih penting |
| Test flaky | Dikarantina maksimal 1 minggu, lalu diperbaiki atau dihapus dengan alasan tertulis. Dilarang di-`retry` otomatis di CI untuk menutupi masalah |
| Regression | Setiap bug → 1 test baru dengan ID `T-REG-xx` |
| Waktu CI | Seluruh test non-chaos selesai ≤ 5 menit |
| Review | PR yang mengubah Lua script wajib menyertakan test paralel (minimal setara T-DEQ-03) |

---

## 7. Kriteria Keluar per Milestone

| Milestone | Test yang harus lulus |
|---|---|
| M1 | T-ENQ-01..06, T-DEQ-01..07 (termasuk T-DEQ-03) |
| M2 | T-RTY-*, T-VIS-*, T-WRK-01..02, chaos C-01 dan C-04 versi awal |
| M3 | T-DLY-*, T-PRI-*, T-SCH-*, T-ENQ-07..08 |
| M4 | T-API-*, T-CLI-*, T-STA-* |
| M5 | T-WRK-03..05, seluruh chaos C-01..C-07, benchmark A–D |
| Rilis v1.0.0 | Seluruh P1 lulus; P2 yang gagal tercatat sebagai known issue dengan alasan |

---

## 8. Matriks Ketertelusuran (Ringkas)

| Kebutuhan | Test utama |
|---|---|
| FR-01 | T-ENQ-01..05 |
| FR-02 | T-DEQ-01..03, T-WRK-01 |
| FR-03, FR-04 | T-DEQ-04..06 |
| FR-05 | T-RTY-01..04, T-WRK-02 |
| FR-06 | T-RTY-05..08, C-06 |
| FR-07 | T-VIS-01..04, C-01, C-04 |
| FR-08 | T-DLY-01..03 |
| FR-09 | T-STA-01..02 |
| FR-10 | T-WRK-03..04, C-05 |
| FR-11 | T-SCH-01..05 |
| FR-12 | T-PRI-01..03, T-DEQ-07 |
| FR-13 | T-ENQ-06..08 |
| FR-14 | T-API-01..06 |
| FR-15 | T-CLI-01..02 |
| KPI-1 | C-01..C-05 |
| KPI-2 | Bagian 5 |

---

## 9. Template Laporan Hasil Uji

```markdown
## Laporan Uji — [Milestone / Tanggal]
- Commit: <hash>
- Lingkungan: OS, Node, Redis, spesifikasi mesin
- Ringkasan: X lulus / Y gagal / Z dilewati
- Kegagalan: ID test, penyebab, issue terkait
- Chaos: skenario yang dijalankan, jumlah eksekusi ganda, job hilang (harus 0)
- Performa: angka median, variasi
- Known issues:
- Keputusan: Lanjut / Perbaiki dulu
```

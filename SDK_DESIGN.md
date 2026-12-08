# SDK_DESIGN — Rancangan Antarmuka MiniQueue

| Atribut | Isi |
|---|---|
| Dokumen induk | `PRD.md` v1.0 (FR-01 s.d. FR-15) |
| Tujuan | Menetapkan bentuk API sebelum coding M1, agar test ditulis lebih dulu terhadap kontrak yang jelas |
| Status | Draft. Setiap perubahan kontrak setelah M1 membutuhkan Change Request |

> Catatan: ini **rancangan antarmuka**, bukan implementasi. Isi fungsinya kamu tulis sendiri.

---

## 1. Prinsip Desain

1. **Sederhana dipakai:** kasus umum cukup 1 panggilan (`enqueue`) dan 1 handler (`process`).
2. **Aman secara default:** retry, backoff, dan visibility timeout aktif tanpa konfigurasi.
3. **Jujur soal jaminan:** at-least-once. Dokumentasi dan contoh selalu memakai handler idempoten.
4. **Error eksplisit:** error punya kelas dan kode, tidak ada kegagalan diam-diam.
5. **Mudah diuji:** waktu dan Redis bisa disuntikkan (dependency injection) agar test tidak bergantung `sleep`.

---

## 2. Contoh Pemakaian

### 2.1 Producer: memasukkan job

```ts
import { MiniQueue } from "miniqueue";

const mq = new MiniQueue({ redisUrl: process.env.REDIS_URL });

// Kasus paling sederhana
const { jobId } = await mq.enqueue("emails", {
  to: "budi@example.com",
  template: "welcome",
});

// Dengan opsi
await mq.enqueue(
  "emails",
  { to: "ani@example.com", template: "invoice", invoiceId: 42 },
  {
    delayMs: 60_000,              // jalankan 1 menit lagi
    priority: 8,                  // 1 (rendah) .. 10 (tinggi), default 5
    maxAttempts: 7,               // timpa default antrean
    idempotencyKey: "invoice-42", // cegah job ganda selama 24 jam
  },
);

await mq.close();
```

### 2.2 Worker: memproses job

```ts
import { Worker } from "miniqueue";

const worker = new Worker(
  "emails",
  async (job) => {
    // job.id, job.payload, job.attempt, job.maxAttempts
    await sendEmail(job.payload); // handler WAJIB idempoten
  },
  {
    redisUrl: process.env.REDIS_URL,
    concurrency: 5,
    visibilityTimeoutMs: 30_000,
  },
);

worker.on("completed", (job) => log.info({ jobId: job.id }, "selesai"));
worker.on("failed", (job, err) =>
  log.warn({ jobId: job.id, attempt: job.attempt, err: err.message }, "gagal"),
);
worker.on("dead", (job, err) =>
  log.error({ jobId: job.id }, "masuk DLQ: " + err.message),
);

worker.start();

// Graceful shutdown (FR-10)
for (const sig of ["SIGTERM", "SIGINT"] as const) {
  process.on(sig, async () => {
    await worker.shutdown({ graceMs: 30_000 });
    process.exit(0);
  });
}
```

### 2.3 Handler idempoten (wajib dibaca)

Karena sistem at-least-once, handler yang sama bisa jalan dua kali. Contoh aman:

```ts
async function handler(job: Job<{ orderId: string }>) {
  const { orderId } = job.payload;

  // Cek dulu: sudah pernah diproses?
  if (await db.emailLog.exists({ orderId, type: "receipt" })) return;

  await sendReceiptEmail(orderId);
  await db.emailLog.insert({ orderId, type: "receipt" });
}
```

Contoh **tidak aman**: menambah saldo atau mengirim notifikasi tanpa pengecekan apa pun.

### 2.4 Mengontrol kegagalan dari handler

```ts
import { RetryableError, PermanentError } from "miniqueue";

async function handler(job: Job) {
  const res = await fetch(job.payload.url);

  if (res.status >= 500) throw new RetryableError("server mitra bermasalah"); // coba lagi
  if (res.status === 400) throw new PermanentError("payload salah");          // langsung DLQ
}
```

Error biasa (bukan kedua kelas di atas) diperlakukan sebagai `RetryableError`.

### 2.5 Job berulang (FR-11)

```ts
await mq.schedule("daily-report", {
  queue: "reports",
  payload: { type: "daily" },
  cron: "0 6 * * *",          // atau: everyMs: 3_600_000
  timezone: "Asia/Jakarta",
});

await mq.unschedule("daily-report");
```

### 2.6 Operasi operator

```ts
const stats = await mq.stats("emails");
// { waiting: 12, delayed: 3, active: 5, completed: 840, dead: 2 }

const dead = await mq.listDead("emails", { limit: 20, cursor: undefined });
await mq.retryDead(dead.items[0].id);
await mq.remove(jobId); // ditolak (JobActiveError) jika job sedang active
```

---

## 3. Definisi Tipe

```ts
export type JobStatus = "waiting" | "delayed" | "active" | "completed" | "dead";

export interface Job<P = unknown> {
  id: string;
  queue: string;
  payload: P;
  status: JobStatus;
  attempt: number;          // percobaan ke-berapa saat ini (mulai 1)
  maxAttempts: number;
  priority: number;         // 1..10
  createdAt: number;        // epoch ms
  runAt: number;            // epoch ms
  lastError?: string;
  errorHistory: Array<{ attempt: number; message: string; at: number }>;
}

export interface MiniQueueOptions {
  redisUrl: string;
  keyPrefix?: string;       // default "mq" — dipakai test untuk isolasi
  clock?: () => number;     // default Date.now — disuntik saat test
}

export interface EnqueueOptions {
  delayMs?: number;         // saling eksklusif dengan runAt
  runAt?: number | Date;
  priority?: number;        // default 5
  maxAttempts?: number;     // default 5
  idempotencyKey?: string;
}

export interface WorkerOptions {
  redisUrl: string;
  concurrency?: number;          // default 1
  visibilityTimeoutMs?: number;  // default 30_000
  backoff?: {
    baseMs?: number;             // default 1_000
    maxMs?: number;              // default 3_600_000
    jitterRatio?: number;        // default 0.2
  };
  pollIntervalMs?: number;       // default 500 (bila tidak memakai blocking pop)
}

export interface EnqueueResult {
  jobId: string;
  deduplicated: boolean;   // true jika idempotencyKey sudah ada
}
```

### 3.1 Antarmuka kelas

```ts
class MiniQueue {
  constructor(opts: MiniQueueOptions);
  enqueue<P>(queue: string, payload: P, opts?: EnqueueOptions): Promise<EnqueueResult>;
  getJob(id: string): Promise<Job | null>;
  stats(queue: string): Promise<Record<JobStatus, number>>;
  listDead(queue: string, page?: { limit?: number; cursor?: string }):
    Promise<{ items: Job[]; nextCursor?: string }>;
  retryDead(jobId: string): Promise<void>;
  remove(jobId: string): Promise<void>;
  schedule(id: string, def: ScheduleDefinition): Promise<void>;
  unschedule(id: string): Promise<void>;
  close(): Promise<void>;
}

class Worker<P = unknown> {
  constructor(queue: string, handler: (job: Job<P>) => Promise<void>, opts: WorkerOptions);
  start(): void;
  shutdown(opts?: { graceMs?: number }): Promise<void>;
  on(event: "completed", cb: (job: Job<P>) => void): this;
  on(event: "failed", cb: (job: Job<P>, err: Error) => void): this;
  on(event: "dead", cb: (job: Job<P>, err: Error) => void): this;
  on(event: "error", cb: (err: Error) => void): this; // error infrastruktur (mis. Redis putus)
}
```

### 3.2 Kelas error

| Kelas | Kode | Kapan |
|---|---|---|
| `ValidationError` | `VALIDATION_FAILED` | Payload > 64 KB, nama antrean tidak valid, opsi bertentangan (`delayMs` dan `runAt` sekaligus) |
| `JobNotFoundError` | `JOB_NOT_FOUND` | ID tidak ada |
| `JobActiveError` | `JOB_ACTIVE` | Mencoba menghapus job yang sedang berjalan |
| `RetryableError` | `RETRYABLE` | Dilempar handler: coba lagi sesuai backoff |
| `PermanentError` | `PERMANENT` | Dilempar handler: langsung ke DLQ |
| `ConnectionError` | `REDIS_UNAVAILABLE` | Redis tidak terjangkau setelah percobaan reconnect |

Semua turunan dari `MiniQueueError` dengan properti `code` dan `message`. Pesan error tidak boleh memuat payload sensitif.

---

## 4. Perilaku yang Dijanjikan (Kontrak)

| # | Janji | Terkait |
|---|---|---|
| K-1 | Satu job hanya diterima satu worker pada satu waktu | FR-02 |
| K-2 | Job yang berhasil `enqueue` tidak hilang walau worker atau proses mati | KPI-1 |
| K-3 | Job bisa dijalankan lebih dari sekali (at-least-once) | s.5.6 PRD |
| K-4 | Urutan: prioritas tinggi lebih dulu, lalu FIFO dalam prioritas sama. **Tidak** ada jaminan urutan antar worker paralel | FR-12 |
| K-5 | Job `delayed` tidak diambil sebelum `runAt`; toleransi keterlambatan ≤ 1 detik | FR-08 |
| K-6 | `attempt` bertambah setiap kali job diambil, termasuk setelah visibility timeout | FR-07 |
| K-7 | `enqueue` dengan `idempotencyKey` sama dalam 24 jam mengembalikan `jobId` lama dan `deduplicated: true` | FR-13 |
| K-8 | `shutdown` menunggu job aktif sampai `graceMs`; sisanya dikembalikan ke antrean | FR-10 |

---

## 5. Antarmuka CLI (FR-15)

```bash
mq stats emails
# waiting=12 delayed=3 active=5 completed=840 dead=2

mq dead:list emails --limit 20
mq dead:retry <jobId>
mq dead:retry --all emails        # meminta konfirmasi
mq purge emails --status completed --older-than 7d
```

Aturan: perintah destruktif meminta konfirmasi kecuali memakai `--yes`; kode keluar `0` sukses, `1` error pengguna, `2` error infrastruktur.

---

## 6. REST API: Contoh Permintaan (FR-14)

```bash
# Enqueue
curl -X POST http://127.0.0.1:3000/queues/emails/jobs \
  -H "Content-Type: application/json" \
  -d '{"payload":{"to":"budi@example.com"},"delayMs":5000,"idempotencyKey":"welcome-budi"}'
# 201 → {"jobId":"01J...","deduplicated":false}

# Statistik
curl http://127.0.0.1:3000/queues/emails/stats
# 200 → {"waiting":12,"delayed":3,"active":5,"completed":840,"dead":2}

# Ulang job dari DLQ
curl -X POST http://127.0.0.1:3000/jobs/01J.../retry
# 200 → {"status":"waiting"}

# Contoh error
# 404 → {"error":{"code":"JOB_NOT_FOUND","message":"Job tidak ditemukan"}}
```

Kode status: `201` dibuat, `200` sukses, `400` validasi gagal, `404` tidak ditemukan, `409` job sedang aktif, `503` Redis tidak tersedia.

---

## 7. Keputusan Terbuka (selesaikan sebelum akhir M1)

| ID | Pertanyaan | Opsi | Keputusan |
|---|---|---|---|
| OQ-1 | Cara worker menunggu job | Blocking pop (`BLMOVE`) vs polling | _(isi lewat ADR-003)_ |
| OQ-2 | Format `jobId` | ULID vs UUID v7 | |
| OQ-3 | Prioritas: satu list per level vs satu ZSET | List per level lebih sederhana; ZSET lebih fleksibel | |
| OQ-4 | Apakah `completed` disimpan selamanya? | TTL (mis. 7 hari) vs hapus langsung | |
| OQ-5 | Apakah event `failed` dipanggil pada tiap percobaan atau hanya saat final? | Tiap percobaan (disarankan) | |

---

## 8. Checklist Kesiapan Sebelum Coding M1

- [ ] Semua contoh di bagian 2 bisa dibayangkan tanpa ambigu
- [ ] OQ-1 sampai OQ-3 sudah diputuskan dan dicatat sebagai ADR
- [ ] Test untuk `enqueue` dan `dequeue` ditulis terhadap kontrak K-1 dan K-2 sebelum implementasi
- [ ] Mentor sudah meninjau dokumen ini sekali

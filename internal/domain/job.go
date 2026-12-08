package domain

import (
	"encoding/json"
	"time"
)

// JobErrorRecord mencatat satu riwayat kegagalan job per percobaan.
type JobErrorRecord struct {
	Attempt int       `json:"attempt"`
	Message string    `json:"message"`
	At      time.Time `json:"at"`
}

// Job merepresentasikan satu pekerjaan di dalam antrean MiniQueue.
// TODO (Langkah 1): Pastikan semua field sesuai dengan kolom pada tabel `jobs` di PostgreSQL.
type Job struct {
	ID             string           `json:"id"`
	QueueName      string           `json:"queueName"`
	Payload        json.RawMessage  `json:"payload"`
	Status         JobStatus        `json:"status"`
	Priority       int              `json:"priority"`
	Attempt        int              `json:"attempt"`
	MaxAttempts    int              `json:"maxAttempts"`
	LastError      *string          `json:"lastError,omitempty"`
	ErrorHistory   []JobErrorRecord `json:"errorHistory"`
	IdempotencyKey *string          `json:"idempotencyKey,omitempty"`
	RunAt          time.Time        `json:"runAt"`
	VisibleUntil   *time.Time       `json:"visibleUntil,omitempty"`
	CreatedAt      time.Time        `json:"createdAt"`
	UpdatedAt      time.Time        `json:"updatedAt"`
	CompletedAt    *time.Time       `json:"completedAt,omitempty"`
}

// EnqueueOptions adalah opsi opsional saat memasukkan job ke antrean.
type EnqueueOptions struct {
	DelayMs        *int64
	RunAt          *time.Time
	Priority       *int
	MaxAttempts    *int
	IdempotencyKey *string
}

// EnqueueResult adalah hasil dari operasi Enqueue.
type EnqueueResult struct {
	JobID        string `json:"jobId"`
	Deduplicated bool   `json:"deduplicated"`
}

package postgres

import (
	"context"
	"time"

	"miniqueue/internal/domain"
)

// JobRepository menangani operasi SQL untuk tabel `jobs`.
type JobRepository struct {
	db *DB
}

// NewJobRepository membuat instance baru JobRepository.
func NewJobRepository(db *DB) *JobRepository {
	return &JobRepository{db: db}
}

// InsertJob menyimpan job baru ke tabel `jobs`.
// TODO (M1): Tulis query INSERT INTO jobs (...) VALUES (...).
func (r *JobRepository) InsertJob(ctx context.Context, job *domain.Job) error {
	panic("TODO: implement JobRepository.InsertJob()")
}

// FindRecentByIdempotencyKey mencari job dengan idempotency_key yang sama dalam 24 jam terakhir.
// TODO (M3): Tulis query SELECT id ... WHERE queue_name = $1 AND idempotency_key = $2 AND created_at > NOW() - INTERVAL '24 hours'.
func (r *JobRepository) FindRecentByIdempotencyKey(ctx context.Context, queueName, key string) (string, error) {
	panic("TODO: implement JobRepository.FindRecentByIdempotencyKey()")
}

// DequeueAtomic mengambil 1 job `waiting` secara atomik menggunakan `SELECT ... FOR UPDATE SKIP LOCKED`
// dan mengubah statusnya menjadi `active` dengan batas `visible_until`.
// TODO (M1): Tulis CTE SQL + UPDATE ... RETURNING di dalam transaksi (lihat ADR-002).
func (r *JobRepository) DequeueAtomic(ctx context.Context, queueName string, visibleUntil time.Time) (*domain.Job, error) {
	panic("TODO: implement JobRepository.DequeueAtomic()")
}

// AckJob menandai job yang sedang `active` menjadi `completed`.
// TODO (M1): Pastikan hanya job berstatus `active` yang bisa di-ack; jika tidak ada baris terubah, return domain.ErrJobNotActive.
func (r *JobRepository) AckJob(ctx context.Context, jobID string, completedAt time.Time) error {
	panic("TODO: implement JobRepository.AckJob()")
}

// FailJob memperbarui attempt, last_error, error_history, serta mengubah status ke `delayed` atau `dead`.
// TODO (M1/M2): Tulis query UPDATE jobs SET attempt = ..., status = ..., run_at = ..., last_error = ..., error_history = ... WHERE id = $1 AND status = 'active'.
func (r *JobRepository) FailJob(ctx context.Context, jobID string, nextStatus domain.JobStatus, nextRunAt time.Time, errMsg string) error {
	panic("TODO: implement JobRepository.FailJob()")
}

// GetJobByID mengambil detail job berdasarkan ID.
// TODO (M1): Tulis query SELECT ... FROM jobs WHERE id = $1. Jika pgx.ErrNoRows, return domain.ErrJobNotFound.
func (r *JobRepository) GetJobByID(ctx context.Context, jobID string) (*domain.Job, error) {
	panic("TODO: implement JobRepository.GetJobByID()")
}

// DeleteJob menghapus job dari database (harus menolak jika status masih `active`).
// TODO (M4): Cek status dulu atau DELETE ... WHERE id = $1 AND status <> 'active'.
func (r *JobRepository) DeleteJob(ctx context.Context, jobID string) error {
	panic("TODO: implement JobRepository.DeleteJob()")
}

package postgres

import (
	"context"
	"time"

	"miniqueue/internal/domain"
)

// QueueRepository menangani operasi statistik, DLQ, dan pembersihan antrean.
type QueueRepository struct {
	db *DB
}

// NewQueueRepository membuat instance baru QueueRepository.
func NewQueueRepository(db *DB) *QueueRepository {
	return &QueueRepository{db: db}
}

// GetStats menghitung jumlah job per status pada suatu queue.
// TODO (M4): Tulis query SELECT status, COUNT(*) FROM jobs WHERE queue_name = $1 GROUP BY status.
func (r *QueueRepository) GetStats(ctx context.Context, queueName string) (*domain.QueueStats, error) {
	panic("TODO: implement QueueRepository.GetStats()")
}

// ListDeadJobs mengambil daftar job di Dead Letter Queue (status = 'dead') dengan paginasi.
// TODO (M2/M4): Tulis query SELECT ... WHERE queue_name = $1 AND status = 'dead' ORDER BY updated_at DESC LIMIT $2 OFFSET $3.
func (r *QueueRepository) ListDeadJobs(ctx context.Context, queueName string, limit, offset int) ([]domain.Job, error) {
	panic("TODO: implement QueueRepository.ListDeadJobs()")
}

// RetryDeadJob mengembalikan job dari status `dead` ke `waiting` dan mereset `attempt = 0`.
// TODO (M2): Tulis query UPDATE jobs SET status = 'waiting', attempt = 0, run_at = NOW() WHERE id = $1 AND status = 'dead'.
func (r *QueueRepository) RetryDeadJob(ctx context.Context, jobID string) error {
	panic("TODO: implement QueueRepository.RetryDeadJob()")
}

// PurgeQueue menghapus job dengan status tertentu yang lebih tua dari batas waktu `olderThan`.
// TODO (M4): Tulis query DELETE FROM jobs WHERE queue_name = $1 AND status = $2 AND updated_at < $3.
func (r *QueueRepository) PurgeQueue(ctx context.Context, queueName string, status domain.JobStatus, olderThan time.Time) (int64, error) {
	panic("TODO: implement QueueRepository.PurgeQueue()")
}

package queue

import (
	"context"
	"encoding/json"

	"miniqueue/internal/domain"
	"miniqueue/internal/storage/postgres"
)

// Service menyediakan operasi inti antrean MiniQueue.
type Service struct {
	jobRepo   *postgres.JobRepository
	queueRepo *postgres.QueueRepository
}

// NewService membuat instance Service baru.
func NewService(jobRepo *postgres.JobRepository, queueRepo *postgres.QueueRepository) *Service {
	return &Service{
		jobRepo:   jobRepo,
		queueRepo: queueRepo,
	}
}

// Enqueue memvalidasi input, memeriksa idempotency key (jika ada), lalu menyimpan job ke PostgreSQL.
// TODO (M1 & M3):
// 1. Panggil ValidateQueueName, ValidatePayload, ValidateEnqueueOptions.
// 2. Cek idempotencyKey di jobRepo.FindRecentByIdempotencyKey (jika ada, return Deduplicated: true).
// 3. Tentukan status awal ('waiting' atau 'delayed' jika ada delayMs/runAt).
// 4. Generate job ID (UUID/ULID), lalu simpan via jobRepo.InsertJob.
func (s *Service) Enqueue(ctx context.Context, queueName string, payload json.RawMessage, opts domain.EnqueueOptions) (*domain.EnqueueResult, error) {
	panic("TODO: implement Service.Enqueue()")
}

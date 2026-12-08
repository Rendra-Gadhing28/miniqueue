package queue

import (
	"context"
	"time"

	"miniqueue/internal/domain"
)

// Dequeue mengambil satu job yang siap dijalankan dari antrean secara atomik.
// TODO (M1):
// 1. Hitung visibleUntil = time.Now().Add(visibilityTimeout).
// 2. Panggil s.jobRepo.DequeueAtomic(ctx, queueName, visibleUntil).
// 3. Kembalikan nil, nil jika tidak ada job yang tersedia.
func (s *Service) Dequeue(ctx context.Context, queueName string, visibilityTimeout time.Duration) (*domain.Job, error) {
	panic("TODO: implement Service.Dequeue()")
}

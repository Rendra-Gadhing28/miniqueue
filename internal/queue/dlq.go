package queue

import (
	"context"

	"miniqueue/internal/domain"
)

// ListDead mengembalikan daftar job di Dead Letter Queue (status `dead`).
// TODO (M2/M4): Panggil s.queueRepo.ListDeadJobs(ctx, queueName, limit, offset).
func (s *Service) ListDead(ctx context.Context, queueName string, limit, offset int) ([]domain.Job, error) {
	panic("TODO: implement Service.ListDead()")
}

// RetryDead mengembalikan job dari DLQ (`dead`) ke `waiting` agar diproses ulang.
// TODO (M2/M4): Panggil s.queueRepo.RetryDeadJob(ctx, jobID).
func (s *Service) RetryDead(ctx context.Context, jobID string) error {
	panic("TODO: implement Service.RetryDead()")
}

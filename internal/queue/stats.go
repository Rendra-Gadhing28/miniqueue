package queue

import (
	"context"

	"miniqueue/internal/domain"
)

// Stats mengambil jumlah job per status untuk satu antrean.
// TODO (M4): Panggil s.queueRepo.GetStats(ctx, queueName).
func (s *Service) Stats(ctx context.Context, queueName string) (*domain.QueueStats, error) {
	panic("TODO: implement Service.Stats()")
}

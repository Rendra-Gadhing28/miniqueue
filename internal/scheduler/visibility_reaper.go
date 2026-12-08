package scheduler

import (
	"context"
	"log/slog"
	"time"

	"miniqueue/internal/storage/postgres"
)

// VisibilityReaper memeriksa job `active` yang melewati `visible_until` (worker mati/macet)
// dan mengembalikannya ke antrean (FR-07).
type VisibilityReaper struct {
	repo     *postgres.SchedulerRepository
	interval time.Duration
	logger   *slog.Logger
}

// NewVisibilityReaper membuat instance VisibilityReaper.
func NewVisibilityReaper(repo *postgres.SchedulerRepository, interval time.Duration, logger *slog.Logger) *VisibilityReaper {
	return &VisibilityReaper{
		repo:     repo,
		interval: interval,
		logger:   logger,
	}
}

// Run menjalankan loop reaper secara periodik hingga ctx dibatalkan.
// TODO (M2): Panggil repo.ReclaimExpiredJobs(ctx, time.Now(), 100) di setiap tick.
func (r *VisibilityReaper) Run(ctx context.Context) error {
	panic("TODO: implement VisibilityReaper.Run()")
}

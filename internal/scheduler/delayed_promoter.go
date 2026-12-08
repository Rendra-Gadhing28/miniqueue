package scheduler

import (
	"context"
	"log/slog"
	"time"

	"miniqueue/internal/storage/postgres"
)

// DelayedPromoter memindahkan job `delayed` yang sudah melewati `run_at` menjadi `waiting` (FR-08).
type DelayedPromoter struct {
	repo     *postgres.SchedulerRepository
	interval time.Duration
	logger   *slog.Logger
}

// NewDelayedPromoter membuat instance DelayedPromoter.
func NewDelayedPromoter(repo *postgres.SchedulerRepository, interval time.Duration, logger *slog.Logger) *DelayedPromoter {
	return &DelayedPromoter{
		repo:     repo,
		interval: interval,
		logger:   logger,
	}
}

// Run menjalankan loop periodik dengan time.NewTicker hingga ctx dibatalkan.
// TODO (M3): Panggil repo.PromoteDelayedJobs(ctx, time.Now(), 100) di setiap tick.
func (p *DelayedPromoter) Run(ctx context.Context) error {
	panic("TODO: implement DelayedPromoter.Run()")
}

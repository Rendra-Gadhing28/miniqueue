package scheduler

import (
	"context"
	"log/slog"
	"time"

	"miniqueue/internal/queue"
	"miniqueue/internal/storage/postgres"
)

// CronScheduler menjalankan jadwal berulang (interval atau cron) tanpa duplikasi antar instance (FR-11).
type CronScheduler struct {
	schedRepo *postgres.SchedulerRepository
	queueSvc  *queue.Service
	interval  time.Duration
	logger    *slog.Logger
}

// NewCronScheduler membuat instance CronScheduler.
func NewCronScheduler(schedRepo *postgres.SchedulerRepository, queueSvc *queue.Service, interval time.Duration, logger *slog.Logger) *CronScheduler {
	return &CronScheduler{
		schedRepo: schedRepo,
		queueSvc:  queueSvc,
		interval:  interval,
		logger:    logger,
	}
}

// Run memeriksa jadwal yang jatuh tempo dan membuat job baru secara atomik.
// TODO (M3): Panggil schedRepo.FetchDueSchedules -> enqueue job -> hitung next_run_at berikutnya.
func (c *CronScheduler) Run(ctx context.Context) error {
	panic("TODO: implement CronScheduler.Run()")
}

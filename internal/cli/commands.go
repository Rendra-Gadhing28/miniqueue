package cli

import (
	"context"

	"miniqueue/internal/queue"
	"miniqueue/internal/storage/postgres"
)

// Runner menjalankan perintah CLI: stats, dead:list, dead:retry, purge.
type Runner struct {
	queueSvc  *queue.Service
	queueRepo *postgres.QueueRepository
}

// NewRunner membuat instance CLI Runner.
func NewRunner(queueSvc *queue.Service, queueRepo *postgres.QueueRepository) *Runner {
	return &Runner{queueSvc: queueSvc, queueRepo: queueRepo}
}

// Execute mem-parsing args dan menjalankan subcommand yang sesuai (FR-15).
// TODO (M4): Tangani subcommand: `stats`, `dead:list`, `dead:retry`, `purge` (dengan konfirmasi --yes untuk aksi destruktif).
func (r *Runner) Execute(ctx context.Context, args []string) error {
	panic("TODO: implement CLI Runner.Execute()")
}

package worker

import (
	"context"
	"log/slog"
	"time"

	"miniqueue/internal/domain"
	"miniqueue/internal/queue"
)

// HandlerFunc adalah fungsi yang dijalankan worker untuk setiap job.
// Handler WAJIB bersifat idempoten (lihat PRD 5.6).
type HandlerFunc func(ctx context.Context, job *domain.Job) error

// Options mengatur konfigurasi worker pool.
type Options struct {
	QueueName         string
	Concurrency       int
	VisibilityTimeout time.Duration
	PollInterval      time.Duration
	Backoff           queue.BackoffConfig
}

// Worker menjalankan loop pengambilan dan eksekusi job secara konkuren.
type Worker struct {
	service *queue.Service
	handler HandlerFunc
	opts    Options
	logger  *slog.Logger
}

// NewWorker membuat instance Worker baru.
func NewWorker(service *queue.Service, handler HandlerFunc, opts Options, logger *slog.Logger) *Worker {
	return &Worker{
		service: service,
		handler: handler,
		opts:    opts,
		logger:  logger,
	}
}

// Start menjalankan goroutine sebanyak opts.Concurrency hingga ctx dibatalkan.
// TODO (M2):
// 1. Buat sync.WaitGroup untuk melacak semua goroutine worker aktif.
// 2. Jalankan loop polling -> service.Dequeue -> panggil handler -> Ack atau Fail.
// 3. Catat log JSON terstruktur (jobId, queue, attempt) memakai w.logger.
func (w *Worker) Start(ctx context.Context) error {
	panic("TODO: implement Worker.Start()")
}

package api

import (
	"net/http"

	"miniqueue/internal/queue"
	"miniqueue/internal/storage/postgres"
)

// NewRouter mendaftarkan seluruh endpoint REST API sesuai kontrak PRD 3.3.
// TODO (M4):
// 1. Jalankan `go get github.com/go-chi/chi/v5`.
// 2. Gunakan `r := chi.NewRouter()` dan pasang middleware logging/recoverer.
// 3. Daftarkan route:
//    - POST   /queues/{name}/jobs
//    - GET    /jobs/{id}
//    - GET    /queues/{name}/stats
//    - GET    /queues/{name}/dead
//    - POST   /jobs/{id}/retry
//    - DELETE /jobs/{id}
//    - POST   /schedules
//    - GET    /healthz
func NewRouter(queueSvc *queue.Service, jobRepo *postgres.JobRepository, schedRepo *postgres.SchedulerRepository, db *postgres.DB) http.Handler {
	panic("TODO: implement NewRouter() using chi/v5")
}

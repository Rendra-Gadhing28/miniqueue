package api

import (
	"net/http"

	"miniqueue/internal/queue"
	"miniqueue/internal/storage/postgres"
)

// JobHandler menangani endpoint terkait resource job.
type JobHandler struct {
	queueSvc *queue.Service
	jobRepo  *postgres.JobRepository
}

// NewJobHandler membuat instance JobHandler.
func NewJobHandler(queueSvc *queue.Service, jobRepo *postgres.JobRepository) *JobHandler {
	return &JobHandler{queueSvc: queueSvc, jobRepo: jobRepo}
}

// Enqueue menangani POST /queues/{name}/jobs.
// TODO (M4): Decode JSON body, panggil queueSvc.Enqueue, kembalikan 201 Created.
func (h *JobHandler) Enqueue(w http.ResponseWriter, r *http.Request) {
	panic("TODO: implement JobHandler.Enqueue()")
}

// GetByID menangani GET /jobs/{id}.
// TODO (M4): Ambil ID dari URL param, panggil jobRepo.GetJobByID, kembalikan 200 atau 404 JOB_NOT_FOUND.
func (h *JobHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	panic("TODO: implement JobHandler.GetByID()")
}

// Retry menangani POST /jobs/{id}/retry.
// TODO (M4): Panggil queueSvc.RetryDead, kembalikan 200 {"status":"waiting"}.
func (h *JobHandler) Retry(w http.ResponseWriter, r *http.Request) {
	panic("TODO: implement JobHandler.Retry()")
}

// Delete menangani DELETE /jobs/{id}.
// TODO (M4): Panggil jobRepo.DeleteJob; kembalikan 409 JOB_ACTIVE jika job sedang berjalan.
func (h *JobHandler) Delete(w http.ResponseWriter, r *http.Request) {
	panic("TODO: implement JobHandler.Delete()")
}

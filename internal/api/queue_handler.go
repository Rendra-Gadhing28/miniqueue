package api

import (
	"net/http"

	"miniqueue/internal/queue"
)

// QueueHandler menangani endpoint statistik dan DLQ per queue.
type QueueHandler struct {
	queueSvc *queue.Service
}

// NewQueueHandler membuat instance QueueHandler.
func NewQueueHandler(queueSvc *queue.Service) *QueueHandler {
	return &QueueHandler{queueSvc: queueSvc}
}

// Stats menangani GET /queues/{name}/stats.
// TODO (M4): Panggil queueSvc.Stats dan kembalikan JSON QueueStats.
func (h *QueueHandler) Stats(w http.ResponseWriter, r *http.Request) {
	panic("TODO: implement QueueHandler.Stats()")
}

// ListDead menangani GET /queues/{name}/dead dengan query param limit & offset.
// TODO (M4): Parse query param paginasi, panggil queueSvc.ListDead.
func (h *QueueHandler) ListDead(w http.ResponseWriter, r *http.Request) {
	panic("TODO: implement QueueHandler.ListDead()")
}

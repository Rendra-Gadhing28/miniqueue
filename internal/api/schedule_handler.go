package api

import (
	"net/http"

	"miniqueue/internal/storage/postgres"
)

// ScheduleHandler menangani endpoint jadwal berulang.
type ScheduleHandler struct {
	schedRepo *postgres.SchedulerRepository
}

// NewScheduleHandler membuat instance ScheduleHandler.
func NewScheduleHandler(schedRepo *postgres.SchedulerRepository) *ScheduleHandler {
	return &ScheduleHandler{schedRepo: schedRepo}
}

// Create menangani POST /schedules.
// TODO (M4): Validasi cron/interval & simpan ke schedRepo.SaveSchedule.
func (h *ScheduleHandler) Create(w http.ResponseWriter, r *http.Request) {
	panic("TODO: implement ScheduleHandler.Create()")
}

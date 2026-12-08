package api

import (
	"net/http"

	"miniqueue/internal/storage/postgres"
)

// HealthHandler menangani pengecekan kesehatan API dan PostgreSQL.
type HealthHandler struct {
	db *postgres.DB
}

// NewHealthHandler membuat instance HealthHandler.
func NewHealthHandler(db *postgres.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

// Check menangani GET /healthz.
// TODO (M4): Panggil h.db.Ping(r.Context()); jika error kembalikan 503, jika sehat kembalikan 200 {"status":"ok"}.
func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	panic("TODO: implement HealthHandler.Check()")
}

package postgres

import (
	"context"
	"time"

	"miniqueue/internal/domain"
)

// SchedulerRepository menangani operasi SQL untuk delayed promoter, visibility reaper, dan tabel `schedules`.
type SchedulerRepository struct {
	db *DB
}

// NewSchedulerRepository membuat instance baru SchedulerRepository.
func NewSchedulerRepository(db *DB) *SchedulerRepository {
	return &SchedulerRepository{db: db}
}

// PromoteDelayedJobs memindahkan job `delayed` yang `run_at <= now` ke status `waiting`.
// TODO (M3): Tulis query UPDATE jobs SET status = 'waiting', updated_at = NOW() WHERE status = 'delayed' AND run_at <= $1.
func (r *SchedulerRepository) PromoteDelayedJobs(ctx context.Context, now time.Time, batchSize int) (int64, error) {
	panic("TODO: implement SchedulerRepository.PromoteDelayedJobs()")
}

// ReclaimExpiredJobs mengembalikan job `active` yang `visible_until < now` ke `waiting`
// (atau ke `dead` jika attempt sudah mencapai max_attempts).
// TODO (M2): Tulis transaksi UPDATE untuk mengembalikan job macet secara aman tanpa race condition.
func (r *SchedulerRepository) ReclaimExpiredJobs(ctx context.Context, now time.Time, batchSize int) (int64, error) {
	panic("TODO: implement SchedulerRepository.ReclaimExpiredJobs()")
}

// SaveSchedule menyimpan definisi job berulang baru ke tabel `schedules`.
// TODO (M3): Tulis query INSERT INTO schedules (...).
func (r *SchedulerRepository) SaveSchedule(ctx context.Context, s *domain.Schedule) error {
	panic("TODO: implement SchedulerRepository.SaveSchedule()")
}

// DeleteSchedule menghapus jadwal berulang berdasarkan ID.
// TODO (M3): Tulis query DELETE FROM schedules WHERE id = $1.
func (r *SchedulerRepository) DeleteSchedule(ctx context.Context, scheduleID string) error {
	panic("TODO: implement SchedulerRepository.DeleteSchedule()")
}

// FetchDueSchedules mengambil jadwal yang `enabled = TRUE` dan `next_run_at <= now` dengan `FOR UPDATE SKIP LOCKED`.
// TODO (M3): Gunakan `FOR UPDATE SKIP LOCKED` agar dua scheduler paralel tidak membuat job ganda (T-SCH-02).
func (r *SchedulerRepository) FetchDueSchedules(ctx context.Context, now time.Time) ([]domain.Schedule, error) {
	panic("TODO: implement SchedulerRepository.FetchDueSchedules()")
}

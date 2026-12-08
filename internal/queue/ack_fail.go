package queue

import (
	"context"
	"time"
)

// Ack menandai job yang sedang aktif sebagai selesai (`completed`).
// TODO (M1): Panggil s.jobRepo.AckJob(ctx, jobID, time.Now()).
func (s *Service) Ack(ctx context.Context, jobID string) error {
	panic("TODO: implement Service.Ack()")
}

// Fail menangani kegagalan eksekusi job.
// TODO (M1 & M2):
// 1. Ambil detail job dari s.jobRepo.GetJobByID(ctx, jobID).
// 2. Cek apakah error bersifat PermanentError atau attempt >= maxAttempts.
//    - Jika ya -> pindahkan status ke domain.StatusDead (DLQ).
//    - Jika belum -> hitung delay dengan CalculateBackoff, set status ke domain.StatusDelayed dan nextRunAt.
// 3. Simpan perubahan lewat s.jobRepo.FailJob(...).
func (s *Service) Fail(ctx context.Context, jobID string, err error, backoffCfg BackoffConfig) error {
	panic("TODO: implement Service.Fail()")
}

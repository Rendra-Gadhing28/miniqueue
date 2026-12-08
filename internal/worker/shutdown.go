package worker

import (
	"context"
	"time"
)

// WaitForShutdown menunggu worker menyelesaikan job aktif saat sinyal SIGTERM/SIGINT diterima,
// dengan batas maksimal gracePeriod (default 30 detik, FR-10).
// TODO (M5):
// 1. Tangkap os.Signal (syscall.SIGINT, syscall.SIGTERM) dengan signal.NotifyContext.
// 2. Batalkan context utama agar worker berhenti mengambil job baru.
// 3. Tunggu done channel sampai selesai atau timeout gracePeriod.
func WaitForShutdown(ctx context.Context, gracePeriod time.Duration, stopFn func(context.Context) error) error {
	panic("TODO: implement WaitForShutdown()")
}

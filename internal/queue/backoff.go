package queue

import "time"

// BackoffConfig menyimpan parameter perhitungan exponential backoff + jitter.
type BackoffConfig struct {
	BaseDelay   time.Duration // default 1000ms
	MaxDelay    time.Duration // default 1 jam
	JitterRatio float64       // default 0.2 (20%)
}

// CalculateBackoff menghitung jeda retry berdasarkan rumus PRD 3.2:
// delay = min(MaxDelay, BaseDelay * 2^(attempt-1)) + random(0, jitter).
// TODO (M2): Implementasikan rumus exponential backoff + jitter.
func CalculateBackoff(attempt int, cfg BackoffConfig) time.Duration {
	panic("TODO: implement CalculateBackoff()")
}

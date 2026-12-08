package unit

import "testing"

// TODO (M2): Tulis unit test untuk queue.CalculateBackoff:
// - T-RTY-01: attempt 1..5 tanpa jitter -> 1s, 2s, 4s, 8s, 16s
// - T-RTY-02: backoff melewati maxDelay -> dipotong di maxDelay
// - T-RTY-03: jitter 20% -> hasil selalu dalam rentang [delay, delay * 1.2]
func TestCalculateBackoff(t *testing.T) {
	t.Skip("TODO: implement TestCalculateBackoff")
}

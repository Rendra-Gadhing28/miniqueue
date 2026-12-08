package queue

import "miniqueue/internal/domain"

const (
	// MaxPayloadBytes adalah batas maksimal ukuran payload JSON (64 KB).
	MaxPayloadBytes = 64 * 1024
)

// ValidateQueueName memastikan nama antrean tidak kosong dan hanya mengandung karakter aman.
// TODO (M1): Implementasikan validasi nama queue (return domain.ErrValidation jika tidak valid).
func ValidateQueueName(name string) error {
	panic("TODO: implement ValidateQueueName()")
}

// ValidatePayload memastikan payload berupa JSON valid dan ukurannya <= 64 KB.
// TODO (M1): Implementasikan pengecekan ukuran len(payload) > MaxPayloadBytes -> domain.ErrPayloadTooLarge.
func ValidatePayload(payload []byte) error {
	panic("TODO: implement ValidatePayload()")
}

// ValidateEnqueueOptions memastikan opsi enqueue tidak bertentangan (mis. delayMs & runAt sekaligus, priority 1..10).
// TODO (M1): Implementasikan validasi EnqueueOptions.
func ValidateEnqueueOptions(opts domain.EnqueueOptions) error {
	panic("TODO: implement ValidateEnqueueOptions()")
}

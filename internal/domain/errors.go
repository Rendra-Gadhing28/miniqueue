package domain

import "errors"

// Sentinel errors untuk domain MiniQueue (lihat SDK_DESIGN.md bagian 3.2).
// TODO (Langkah 1): Tambahkan tipe error terstruktur (Code + Message) jika dibutuhkan untuk REST API.
var (
	ErrValidation     = errors.New("VALIDATION_FAILED")
	ErrPayloadTooLarge = errors.New("PAYLOAD_TOO_LARGE")
	ErrJobNotFound    = errors.New("JOB_NOT_FOUND")
	ErrJobActive      = errors.New("JOB_ACTIVE")
	ErrJobNotActive   = errors.New("JOB_NOT_ACTIVE")
	ErrRetryable      = errors.New("RETRYABLE")
	ErrPermanent      = errors.New("PERMANENT")
	ErrDBUnavailable  = errors.New("DB_UNAVAILABLE")
)

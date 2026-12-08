package config

import "time"

// Config menyimpan seluruh konfigurasi aplikasi dari environment variables.
type Config struct {
	DatabaseURL              string
	APIHost                  string
	APIPort                  string
	LogLevel                 string
	DefaultMaxAttempts       int
	DefaultVisibilityTimeout time.Duration
}

// Load membaca environment variables dan mengembalikan Config dengan nilai default yang aman.
// TODO (Langkah 1): Implementasikan pembacaan os.Getenv dan validasi DatabaseURL.
func Load() (*Config, error) {
	panic("TODO: implement Load()")
}

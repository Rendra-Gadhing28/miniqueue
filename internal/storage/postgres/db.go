package postgres

import "context"

// DB membungkus koneksi pool PostgreSQL.
// TODO (M0/M1): Jalankan `go get github.com/jackc/pgx/v5/pgxpool`, lalu ganti field `Pool` menjadi `*pgxpool.Pool`.
type DB struct {
	// Pool *pgxpool.Pool
}

// NewDB membuat koneksi pool ke PostgreSQL dan memverifikasi koneksi dengan Ping.
// TODO (M1): Implementasikan pgxpool.New(ctx, databaseURL) dan pool.Ping(ctx).
func NewDB(ctx context.Context, databaseURL string) (*DB, error) {
	panic("TODO: implement NewDB()")
}

// Close menutup koneksi pool PostgreSQL secara rapi.
// TODO (M1): Implementasikan db.Pool.Close().
func (db *DB) Close() {
	panic("TODO: implement DB.Close()")
}

// Ping memeriksa apakah koneksi ke PostgreSQL sehat (dipakai oleh /healthz).
// TODO (M1): Implementasikan db.Pool.Ping(ctx).
func (db *DB) Ping(ctx context.Context) error {
	panic("TODO: implement DB.Ping()")
}

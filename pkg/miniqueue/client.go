package miniqueue

import (
	"context"
	"encoding/json"

	"miniqueue/internal/domain"
	"miniqueue/internal/queue"
	"miniqueue/internal/storage/postgres"
)

// Client adalah public SDK MiniQueue yang bisa dipakai oleh aplikasi Go lain (FR-01, SDK_DESIGN.md).
type Client struct {
	db      *postgres.DB
	service *queue.Service
}

// NewClient membuka koneksi ke PostgreSQL dan menginisialisasi SDK MiniQueue.
// TODO (M4): Hubungkan postgres.NewDB + repositories + queue.NewService.
func NewClient(ctx context.Context, databaseURL string) (*Client, error) {
	panic("TODO: implement miniqueue.NewClient()")
}

// Enqueue memasukkan job baru ke antrean.
// TODO (M4): Delegasikan ke c.service.Enqueue.
func (c *Client) Enqueue(ctx context.Context, queueName string, payload json.RawMessage, opts domain.EnqueueOptions) (*domain.EnqueueResult, error) {
	panic("TODO: implement Client.Enqueue()")
}

// Close menutup koneksi database dengan rapi.
// TODO (M4): Panggil c.db.Close().
func (c *Client) Close() {
	panic("TODO: implement Client.Close()")
}

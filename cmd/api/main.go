package main

import (
	"fmt"
	"os"
)

// Entrypoint untuk menjalankan REST API server MiniQueue.
// TODO (M4):
// 1. Load config (config.Load()).
// 2. Setup slog JSON logger.
// 3. Hubungkan PostgreSQL (postgres.NewDB).
// 4. Inisialisasi repositories & queue.Service.
// 5. Jalankan HTTP server dengan api.NewRouter(...).
// 6. Tangani graceful shutdown server saat SIGINT/SIGTERM.
func main() {
	fmt.Println("TODO: implement cmd/api/main.go")
	os.Exit(0)
}

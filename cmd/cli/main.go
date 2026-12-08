package main

import (
	"fmt"
	"os"
)

// Entrypoint untuk CLI MiniQueue (`stats`, `dead:list`, `dead:retry`, `purge`).
// TODO (M4):
// 1. Load config & hubungkan PostgreSQL.
// 2. Jalankan cli.NewRunner(...).Execute(ctx, os.Args[1:]).
func main() {
	fmt.Println("TODO: implement cmd/cli/main.go")
	os.Exit(0)
}

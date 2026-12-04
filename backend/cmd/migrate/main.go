package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"lumen/backend/internal/database"
)

func main() {
	url := flag.String("database-url", os.Getenv("DATABASE_URL"), "PostgreSQL connection URL")
	dir := flag.String("dir", "migrations", "migration directory")
	flag.Parse()
	if *url == "" {
		slog.Error("DATABASE_URL is required")
		os.Exit(2)
	}
	if err := database.Migrate(context.Background(), *url, *dir); err != nil {
		slog.Error("migration failed", "err", err)
		os.Exit(1)
	}
}

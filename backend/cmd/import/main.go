// Command import copies the legacy CLI data (template, products, source photos) into Lumen:
//
//	go run ./cmd/import --dir ../legacy
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"lumen/backend/internal/config"
	"lumen/backend/internal/database"
	"lumen/backend/internal/legacy"
	"lumen/backend/internal/media"
	repository "lumen/backend/internal/repository/generated"
)

func main() {
	dir := flag.String("dir", "../legacy", "legacy CLI folder")
	wsSlug := flag.String("workspace", "tran-vang", "workspace slug")
	flag.Parse()
	if err := run(*dir, *wsSlug); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(dir, wsSlug string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.R2 == nil {
		return fmt.Errorf("R2 chưa cấu hình: cần R2_* trong môi trường để upload ảnh gốc")
	}
	ctx := context.Background()
	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	st, err := media.NewStorage(*cfg.R2)
	if err != nil {
		return err
	}
	q := repository.New(pool)
	ws, err := q.GetWorkspaceBySlug(ctx, wsSlug)
	if err != nil {
		return fmt.Errorf("workspace %q: %w", wsSlug, err)
	}
	rep, err := legacy.Import(ctx, q, st, ws.ID, dir, cfg.MaxUpload)
	for _, l := range rep.Lines {
		fmt.Println(l)
	}
	return err
}

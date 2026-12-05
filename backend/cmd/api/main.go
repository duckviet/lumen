package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"lumen/backend/internal/auth"
	"lumen/backend/internal/config"
	"lumen/backend/internal/database"
	"lumen/backend/internal/handlers"
	"lumen/backend/internal/imagegen"
	"lumen/backend/internal/media"
	repository "lumen/backend/internal/repository/generated"
	"lumen/backend/internal/server"
	"lumen/backend/internal/suggest"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		log.Error("invalid configuration", "err", err)
		os.Exit(1)
	}
	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	var storage *media.Storage
	if cfg.R2 != nil {
		if storage, err = media.NewStorage(*cfg.R2); err != nil {
			log.Error("R2", "err", err)
			os.Exit(1)
		}
	} else {
		log.Warn("R2 not configured: uploads are disabled")
	}

	q := repository.New(pool)
	providers := map[string]imagegen.Provider{}
	if key := os.Getenv("OPENAI_API_KEY"); key != "" {
		providers["openai"] = imagegen.NewOpenAI(key)
	}
	if os.Getenv("IMAGE_PROVIDER_FAKE") == "1" && !cfg.Production { // local UI testing without spending money
		providers["openai"] = &imagegen.Fake{}
		log.Warn("IMAGE_PROVIDER_FAKE=1: images are solid placeholders, nothing is billed")
	}
	var suggester suggest.Suggester
	var stylist suggest.Stylist
	if key := os.Getenv("OPENAI_API_KEY"); key != "" {
		o := suggest.NewOpenAI(key, os.Getenv("SUGGEST_MODEL"))
		suggester, stylist = o, o
	}
	worker := &imagegen.Worker{Q: q, Storage: storage, Providers: providers, Log: log, Slots: 10, Poll: 2 * time.Second}
	workerDone := make(chan struct{})
	go func() { defer close(workerDone); worker.Run(ctx) }()

	log.Info("API listening", "addr", cfg.Addr)
	err = server.Run(ctx, cfg.Addr, server.Router(server.Deps{Pool: pool, Log: log, API: &handlers.API{
		Q:              q,
		Limiter:        auth.NewLoginLimiter(10, 15*time.Minute),
		SecureCookie:   cfg.Production,
		Storage:        storage,
		MaxUploadBytes: cfg.MaxUpload,
		Providers:      providers,
		Wake:           worker.Wake,
		Render:         worker.Render,
		Suggester:      suggester,
		Stylist:        stylist,
	}}))
	stop()
	<-workerDone // in-flight images finish or stay 'running' and are requeued on the next start
	if err != nil {
		log.Error("API stopped with an error", "err", err)
		os.Exit(1)
	}
}

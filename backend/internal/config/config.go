// Package config reads process configuration from the environment.
package config

import (
	"errors"
	"os"
	"strconv"

	"lumen/backend/internal/media"
)

type Config struct {
	Addr        string // HTTP listen address
	DatabaseURL string
	Production  bool
	R2          *media.StorageConfig // nil when R2_ENDPOINT is unset
	MaxUpload   int64
}

func Load() (Config, error) {
	c := Config{
		Addr:        env("ADDR", "127.0.0.1:8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Production:  os.Getenv("APP_ENV") == "production",
	}
	if os.Getenv("R2_ENDPOINT") != "" {
		c.R2 = &media.StorageConfig{
			Endpoint: os.Getenv("R2_ENDPOINT"), Bucket: os.Getenv("R2_BUCKET"),
			AccessKeyID: os.Getenv("R2_ACCESS_KEY_ID"), SecretAccessKey: os.Getenv("R2_SECRET_ACCESS_KEY"),
			PublicOrigin: os.Getenv("CDN_BASE_URL"),
		}
	}
	max, err := strconv.ParseInt(env("MAX_IMAGE_SIZE_BYTES", "20971520"), 10, 64)
	if err != nil || max <= 0 {
		return Config{}, errors.New("MAX_IMAGE_SIZE_BYTES must be a positive integer")
	}
	c.MaxUpload = max
	if c.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	return c, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

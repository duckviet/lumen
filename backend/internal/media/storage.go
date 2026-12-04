// Package media stores objects in Cloudflare R2 (S3 API) and validates uploaded images.
package media

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type StorageConfig struct {
	Endpoint, Bucket, AccessKeyID, SecretAccessKey, PublicOrigin string
}

type Storage struct {
	Client         *s3.Client
	Bucket, origin string
}

// NewStorage is adapted from daohaisan internal/media/storage.go.
func NewStorage(cfg StorageConfig) (*Storage, error) {
	for _, raw := range []string{cfg.Endpoint, cfg.PublicOrigin} {
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
			return nil, errors.New("invalid R2 endpoint or public origin")
		}
	}
	if cfg.Bucket == "" || cfg.AccessKeyID == "" || cfg.SecretAccessKey == "" {
		return nil, errors.New("R2 bucket and credentials are required")
	}
	client := s3.NewFromConfig(aws.Config{
		Region:           "auto",
		Credentials:      credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		HTTPClient:       &http.Client{Timeout: 60 * time.Second},
		RetryMaxAttempts: 3,
	}, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(cfg.Endpoint)
		o.UsePathStyle = true
	})
	return &Storage{Client: client, Bucket: cfg.Bucket, origin: strings.TrimRight(cfg.PublicOrigin, "/")}, nil
}

func (s *Storage) PublicURL(key string) string { return s.origin + "/" + key }

// Put stores an immutable object: keys always carry a content hash, so caching forever is safe.
func (s *Storage) Put(ctx context.Context, key string, body []byte, mime string) error {
	return s.put(ctx, key, body, mime, "public,max-age=31536000,immutable")
}

// PutMutable stores an object under a fixed name that may be overwritten (exports).
func (s *Storage) PutMutable(ctx context.Context, key string, body []byte, mime string) error {
	return s.put(ctx, key, body, mime, "public,max-age=300")
}

func (s *Storage) Delete(ctx context.Context, key string) error {
	if _, err := s.Client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(s.Bucket), Key: aws.String(key)}); err != nil {
		return fmt.Errorf("delete %s: %w", key, err)
	}
	return nil
}

func (s *Storage) put(ctx context.Context, key string, body []byte, mime, cache string) error {
	_, err := s.Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(s.Bucket), Key: aws.String(key), Body: bytes.NewReader(body),
		ContentLength: aws.Int64(int64(len(body))), ContentType: aws.String(mime), CacheControl: aws.String(cache),
	})
	if err != nil {
		return fmt.Errorf("store %s: %w", key, err)
	}
	return nil
}

func (s *Storage) Get(ctx context.Context, key string) ([]byte, error) {
	out, err := s.Client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(s.Bucket), Key: aws.String(key)})
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", key, err)
	}
	defer out.Body.Close()
	return io.ReadAll(out.Body)
}

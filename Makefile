SQLC_VERSION := v1.30.0
DEV_DB := postgres://lumen:lumen@127.0.0.1:5433/lumen?sslmode=disable
TEST_DB := postgres://lumen:lumen@127.0.0.1:5434/lumen_test?sslmode=disable

.PHONY: test-image import-legacy test-render r2-check infra-up migrate dev-backend dev-frontend sqlc generate test test-backend test-integration build

infra-up:            ## start local Postgres
	docker compose up -d --wait postgres

migrate:             ## apply migrations to the dev database
	cd backend && go run ./cmd/migrate -database-url "$(DEV_DB)"

dev-backend: infra-up migrate
	cd backend && set -a && . ../.env && set +a && DATABASE_URL="$(DEV_DB)" go run ./cmd/api

dev-frontend:
	cd frontend && bun run dev

sqlc:                ## regenerate Go DB code from migrations + queries
	cd backend && go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) generate

generate: sqlc       ## regenerate everything derived from the schema and OpenAPI
	cd frontend && bun run api:generate

test: test-backend
	cd frontend && bun run typecheck

test-backend:
	cd backend && go vet ./... && go test ./...

test-image:          ## Go + cwebp + Chromium, built once and cached
	docker build -q -t lumen-test-go -f backend/Dockerfile.test backend >/dev/null

test-integration: test-image  ## all Go tests against throwaway Postgres + MinIO, with cwebp + Chromium (like production)
	docker compose -f compose.test.yaml up -d --wait
	cd backend && go run ./cmd/migrate -database-url "$(TEST_DB)"
	docker run --rm --network host -v "$(CURDIR)/backend:/src" -v "$(HOME)/go/pkg/mod:/go/pkg/mod" -w /src \
	  -e TEST_DATABASE_URL="$(TEST_DB)" -e TEST_S3_ENDPOINT=http://127.0.0.1:9100 lumen-test-go \
	  go test -count=1 -tags integration ./...; \
	  status=$$?; docker compose -f compose.test.yaml down; exit $$status

build:
	cd backend && CGO_ENABLED=0 go build -trimpath -o bin/ ./cmd/...
	cd frontend && bun run build

r2-check:            ## verify the R2 credentials in .env can read and write the bucket
	cd backend && set -a && . ../.env && set +a && go test -tags live -count=1 -run R2 -v ./internal/media

test-render: test-image  ## render + overlay tests with cwebp and Chromium
	docker run --rm -v "$(CURDIR)/backend:/src" -v "$(HOME)/go/pkg/mod:/go/pkg/mod" -w /src lumen-test-go \
	  go test -count=1 ./internal/render/ ./internal/overlay/

import-legacy:       ## copy legacy/ template, products and source photos into the dev DB + R2 (safe to re-run)
	cd backend && set -a && . ../.env && set +a && DATABASE_URL="$(DEV_DB)" go run ./cmd/import --dir ../legacy

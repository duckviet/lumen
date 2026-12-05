# Production image (Render). WebP encoding shells out to cwebp, which a native Go runtime lacks.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags '-s -w' -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -ldflags '-s -w' -o /out/migrate ./cmd/migrate

FROM alpine:3.22
RUN apk add --no-cache libwebp-tools ca-certificates tzdata
ENV APP_ENV=production
WORKDIR /app
COPY --from=build /out/api /out/migrate ./
COPY migrations ./migrations
# Render injects PORT; migrations run on every boot (pre-deploy hooks are paid-only).
CMD ["sh", "-c", "./migrate && ADDR=0.0.0.0:${PORT:-8080} exec ./api"]

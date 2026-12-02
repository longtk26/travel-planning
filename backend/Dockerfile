# syntax=docker/dockerfile:1

# ---- build: the API and the CLI (jobs, seeds) as static binaries ----
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/cli ./cmd/cli

# golang-migrate CLI (static binary) to apply migrations/ from inside the image.
FROM migrate/migrate:v4.18.3 AS migrate

# ---- runtime ----
FROM alpine:3.22
RUN apk add --no-cache ca-certificates && adduser -D -H -u 10001 app
WORKDIR /app
COPY --from=build /out/api /out/cli ./
COPY --from=migrate /usr/local/bin/migrate /usr/local/bin/migrate
COPY migrations ./migrations
COPY seeds ./seeds
COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint
RUN chmod +x /usr/local/bin/docker-entrypoint

ENV ENV=production \
    GIN_MODE=release \
    PORT=8080
USER app
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=20s --retries=3 \
    CMD wget -qO- "http://127.0.0.1:${PORT}/healthz" >/dev/null || exit 1

ENTRYPOINT ["docker-entrypoint"]
CMD ["api"]

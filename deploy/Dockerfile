# syntax=docker/dockerfile:1
# Build context = repo root (docker build . / compose context: ..),
# this file lives in deploy/. .dockerignore stays at the context root.
# Hardening: rootless USER, root-owned binaries, multi-stage,
# minimal pinned base, one EXPOSE, no secrets in image, COPY not ADD,
# .dockerignore + layer order, LABEL metadata, HEALTHCHECK.

ARG GO_VERSION=1.26
ARG ALPINE_VERSION=3.20
ARG VERSION=dev

# ---------- builder: build tools only, excluded from final image ----------
FROM golang:${GO_VERSION}-alpine AS builder
# ARGs before the first FROM are invisible in stages — repeat (else VERSION is empty).
ARG VERSION=dev
WORKDIR /src

# go.mod/go.sum first — layer stays cached until dependencies change.
COPY backend/go.mod backend/go.sum ./
RUN go mod download && go mod verify

COPY backend/cmd ./cmd
COPY backend/internal ./internal
# -trimpath + -s -w: reproducible build and smaller binary.
# VERSION: immutable release id (Factor 5), served at GET /api/version.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /app/server ./cmd/server

# ---------- runtime: minimal pinned official image ----------
FROM alpine:${ALPINE_VERSION}

LABEL org.opencontainers.image.title="MemPalace" \
      org.opencontainers.image.description="MemPalace memory-training service" \
      org.opencontainers.image.licenses="MIT"

WORKDIR /app

# Single RUN — fewer layers.
# ca-certificates + tzdata: minimum for TLS and time; no compilers or extra shell.
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -u 10001 appuser

# COPY, not ADD — predictable, no URL unpacking.
# Files stay root-owned and read/execute-only:
# the container stays immutable and runs under any UID.
COPY --from=builder /app/server ./server
COPY backend/appsettings.json ./appsettings.json
COPY frontend/web ./web
COPY backend/migrations ./migrations
RUN chmod 755 ./server \
 && chmod -R a=rX ./web ./migrations \
 && chmod 644 ./appsettings.json

# Only the actually needed port, documentary (EXPOSE does not publish).
EXPOSE 8080

# Non-secret defaults only; secrets (DATABASE_URL etc.) come via env/secrets at run time.
# Game rules and limits live in appsettings.json (baked in), overrides via env.
ENV PORT=8080 WEB_DIR=web

# Docker/Swarm check; on Kubernetes use a livenessProbe on /healthz.
# busybox wget ships with alpine, nothing to install.
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz | grep -q '"ok":true' || exit 1

# Run as non-root by default; orchestrator may override via -u / runAsUser.
USER 10001

ENTRYPOINT ["./server"]

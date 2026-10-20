# syntax=docker/dockerfile:1
# https://habr.com/ru/companies/domclick/articles/546922/

ARG GO_VERSION=1.26
ARG ALPINE_VERSION=3.20
ARG VERSION=dev

FROM golang:${GO_VERSION}-alpine AS builder
# ARGs before the first FROM are invisible in stages — repeat (else VERSION is empty).
ARG VERSION=dev
WORKDIR /src

COPY backend/go.mod backend/go.sum ./
RUN go mod download && go mod verify

COPY backend/cmd ./cmd
COPY backend/internal ./internal
# VERSION lands in the binary and is served at GET /api/version.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /app/server ./cmd/server

FROM alpine:${ALPINE_VERSION}

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -u 10001 appuser

COPY --from=builder /app/server ./server
COPY backend/appsettings.json ./appsettings.json
COPY frontend/web ./web
COPY backend/migrations ./migrations
RUN chmod 755 ./server \
 && chmod -R a=rX ./web ./migrations \
 && chmod 644 ./appsettings.json

EXPOSE 8080 9090

# Defaults only — secrets arrive via env at run time.
ENV PORT=8080 METRICS_PORT=9090 WEB_DIR=web

USER 10001

ENTRYPOINT ["./server"]

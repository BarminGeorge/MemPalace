# syntax=docker/dockerfile:1
# Build context = repo root (docker build . / compose context: ..),
# this file lives in deploy/. .dockerignore stays at the context root.
# Отрефакторено по гайду "20 лучших практик по работе с Dockerfile":
# https://habr.com/ru/companies/domclick/articles/546922/
# Применено: №1 rootless USER, №3 root владеет бинарями, №4 multi-stage,
# №5 минимальный базовый образ, №6 проверенные пины версий, №8 только нужный EXPOSE,
# №9 без секретов в образе, №10 COPY вместо ADD, №11 .dockerignore + порядок слоёв №12,
# №13 LABEL-метаданные, №20 HEALTHCHECK.

ARG GO_VERSION=1.26
ARG ALPINE_VERSION=3.20
ARG VERSION=dev

# ---------- builder: только инструменты сборки, в финал не попадёт (п.4) ----------
FROM golang:${GO_VERSION}-alpine AS builder
# ARG до первого FROM в стейджах не виден — повторяем (иначе VERSION пуст).
ARG VERSION=dev
WORKDIR /src

# Сначала только go.mod/go.sum — слой кешируется, пока не меняются зависимости (п.12)
COPY backend/go.mod backend/go.sum ./
RUN go mod download && go mod verify

COPY backend/cmd ./cmd
COPY backend/internal ./internal
# -trimpath + -s -w: воспроизводимая сборка и меньший бинарь.
# VERSION: неизменяемый id релиза (Ф5), виден в GET /api/version.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /app/server ./cmd/server

# ---------- runtime: минимальный официальный образ с пином версии (п.5, п.6, п.7) ----------
FROM alpine:${ALPINE_VERSION}

LABEL org.opencontainers.image.title="MemPalace" \
      org.opencontainers.image.description="MemPalace memory-training service" \
      org.opencontainers.image.source="https://habr.com/ru/companies/domclick/articles/546922/" \
      org.opencontainers.image.licenses="MIT"

WORKDIR /app

# Один RUN вместо нескольких — меньше слоёв (п.12).
# ca-certificates + tzdata: минимум для TLS и времени; без компиляторов и shell-лишнего (п.4, п.5).
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -u 10001 appuser

# COPY, а не ADD — предсказуемо, без распаковок по URL (п.10).
# Файлы остаются владельцем root и только на чтение/исполнение (п.3):
# так контейнер остаётся неизменяемым и работает под любым UID (п.2).
COPY --from=builder /app/server ./server
COPY backend/appsettings.json ./appsettings.json
COPY frontend/web ./web
COPY backend/migrations ./migrations
RUN chmod 755 ./server \
 && chmod -R a=rX ./web ./migrations \
 && chmod 644 ./appsettings.json

# Только реально нужный порт, носит документирующий характер (п.8)
EXPOSE 8080

# Только несекретные дефолты; секреты (DATABASE_URL и т.п.) — только через env/secrets при запуске (п.9).
# Игровые правила и лимиты — в appsettings.json (в образе), оверрайды — через env.
ENV PORT=8080 WEB_DIR=web

# Проверка для Docker/Swarm; в Kubernetes использовать livenessProbe на /healthz (п.20).
# busybox wget уже есть в alpine, ставить ничего не надо.
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz | grep -q '"ok":true' || exit 1

# Запуск от non-root по умолчанию; оркестратор может переопределить через -u/ runAsUser (п.1, п.2, п.19)
USER 10001

ENTRYPOINT ["./server"]

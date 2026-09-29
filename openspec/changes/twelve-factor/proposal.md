---
name: twelve-factor
type: ops
status: shipped 2026-09-29
schema_version: 1
---

# Feature: twelve-factor — привести MemPalace к 12 факторам

## Problem

Аудит кодовой базы против 12 факторов (код от 2026-09-26) показал:
комплаентны 1 (один репозиторий), 2 (go.mod+go.sum пины, `go mod verify`),
7 (self-contained HTTP на `PORT`), 11 (slog в stdout, без файлов).
Нарушения, которые надо исправить:

- **Ф3 Config:** первичный источник — `backend/appsettings.json`, запечённый
  в образ и live-смонтированный в compose
  (`deploy/docker-compose.yml:34-36`). Строгий 12-factor требует env
  как источник истины для prod; файл — только dev-дефолты.
- **Ф4 Backing services + Ф6 Processes + Ф10 Parity (одна связка):**
  пустой `DATABASE_URL` включает in-memory `MemoryStore`
  (`backend/cmd/server/main.go:61-67`, `backend/internal/infra/memory.go`) —
  другой сервис, состояние в RAM процесса, dev без PG против prod с PG.
- **Ф5 Build/release/run:** `docker compose up --build` собирает на деплое,
  релиз без неизменяемого ID; live-mount `appsettings.json` мутирует релиз
  на стадии run; миграции выполняются внутри web-процесса на старте
  (`main.go:50 runMigrations`) вместо отдельной стадии.
- **Ф9 Disposability:** нет graceful shutdown — блокирующий
  `server.ListenAndServe()` (`main.go:80`), нет `signal.NotifyContext` +
  `Shutdown(timeout)`; janitor на `context.Background()` не отменяется
  (`main.go:59`, `infra/janitor.go:11-15`).
- **Ф12 Admin processes:** миграции — часть старта web, а не one-off процесс
  с тем же образом/конфигом (`main.go:106-133`).
- **Ф8 Concurrency (замечание):** один тип процесса `web`; janitor — goroutine
  внутри каждого веб-процесса, при `replicas: N` будет N чистильщиков
  (идемпотентно, но шумно и не задокументировано).

## Proposed solution

Минимальный ops-чендж без смены слоёв (`api → service → domain`,
`docs/architecture.md` §4) и без v2-фич:

1. **Ф3:** env — источник истины для prod; `appsettings.json` — только
   dev-дефолты. Убрать live-mount файла из prod-определения compose
   (оставить для dev-override или убрать вовсе — решит гриллинг);
   секреты только через env (как сейчас `SESSION_SECRET`), в файле их нет.
2. **Ф4/Ф6/Ф10:** канонический dev и prod — через compose с PG 16-alpine
   (паритет). `MemoryStore` оставить только для `go test`
   (unit/integration), из `go run`/prod-пути убрать fallback
   (prod без `DATABASE_URL` при `ENV=prod` — fail fast; решит гриллинг:
   строго fail или явный `STORE=memory` для офлайна).
3. **Ф5:** разделить стадии: Dockerfile собирает неизменяемый артефакт
   с `VERSION` (ldflags) + `GET /api/version` (или расширение `/healthz`);
   теги образов по `${VERSION}`; миграции вынести из старта web
   в one-off `server migrate` (тот же образ+env) + compose-сервис `migrate`.
4. **Ф9:** `signal.NotifyContext(SIGINT/SIGTERM)` + `server.Shutdown(timeout)`
   (`SHUTDOWN_TIMEOUT`, дефолт 10s); janitor на cancellable-контексте,
   отмена при shutdown.
5. **Ф12:** миграции как `docker compose run --rm app ./server migrate`;
   `app.depends_on: migrate completed` (или `MIGRATE_ON_START` только для dev —
   решит гриллинг).
6. **Ф8:** задокументировать модель процессов (`web` only, масштаб —
   репликами, состояние только в PG); janitor идемпотентен; опциональный
   флаг `JANITOR_ENABLED` для leader-only (решит гриллинг).
7. **Ф1/Ф2/Ф7/Ф11:** без кода — зафиксировать комплаентность тестами/доками
   (PORT-override, stdout-логи, `go mod verify`).

## Success criteria

- `ENV=prod` без `DATABASE_URL` — сервер не стартует (fail fast),
  с `DATABASE_URL` — работает только на PG, состояния в RAM нет.
- `docker compose up --build` поднимает `db (PG16) + migrate (one-off) + app`;
  повторный `up` без нового билда не меняет релиз; `VERSION` виден
  в образе и по API.
- `docker stop` завершает in-flight запросы в пределах `SHUTDOWN_TIMEOUT`
  (SIGTERM → graceful, без потерь уже закоммиченных данных).
- `docker compose run --rm app ./server migrate` накатывает миграции
  тем же образом и env, что и web; старт web без флага не мигрирует
  (или только в dev — по решению гриллинга).
- `go -C backend vet ./...` + `go test ./...` зелёные; слои
  `api → service → domain` не нарушены (миграции и shutdown — `cmd`+`infra`).

## Out of scope

- Redis/очереди/worker-процессы, cron-типы, K8s-манифесты, CI/CD-пайплайн,
  centralized log-stack (Loki/ELK), Vault/SOPS для секретов.
- Вендоринг Go-зависимостей, переименование `ENV`, смена gin на net/http,
  переписывание фронта, e2e-тесты.
- v2: users/history/stats/i18n (слои те же, чендж отдельный).

## Decisions log (grilling R1–R2, frontier closed 2026-09-26)

- G1 scope: нарушения + доки (Ф1/Ф2/Ф7/Ф11 без кода).
- G2 live-mount: убрать из основного compose; dev-override —
  коммиченный `deploy/docker-compose.override.yml`.
- G3 MemoryStore: удалить fallback; memory только для `go test`;
  без `DATABASE_URL` — fail fast с понятной ошибкой.
- G4 migrate: `server migrate` + compose-сервис `migrate`, без авто-DDL в web.
- G5 версия: отдельный `GET /api/version` + ldflags `VERSION` + теги образов.
- G6 shutdown: `signal.NotifyContext` + `Shutdown`, `SHUTDOWN_TIMEOUT=10s`,
  janitor на cancellable-контексте + `JANITOR_ENABLED` (default true).
- R2-Q1 rerun: one-shot без `IF NOT EXISTS`, задокументировать non-rerunnable.
- R2-Q2 dev без Docker: канон `make up`, понятная ошибка из `go run`.
- R2-Q3 доки: `docs/architecture.md` §8 + `.env.example` + override-файл.

# Design: twelve-factor

## Architecture (delta, слои не меняются)

```
Build:  docker build (args GO_VERSION/ALPINE_VERSION pinned)
          → immutable image mempalace:${VERSION} (VERSION via ldflags)
Release: image ${VERSION} + env (prod источник истины)
Run:     compose: db (PG16 healthy) → migrate (one-off, same image+env)
          → app ×N replicas (web only, stateless, shared PG)
```

- `backend/cmd/server`: wiring only (как сейчас) + два подрежима:
  `server serve` (default) и `server migrate` (one-off, Ф12).
  Никакой бизнес-логики в `cmd`; правила — по-прежнему `domain.Limits`.
- `infra/config.go`: добавить `VERSION` (из ldflags, fallback `dev`),
  `SHUTDOWN_TIMEOUT` (default 10s), `JANITOR_ENABLED` (default true),
  строгое требование `DATABASE_URL` при `ENV=prod` (fail fast).
  Precedence не меняется: defaults < `appsettings.json` < env.
- `infra/janitor.go`: принимать `context.Context` от сервера
  (отмена при shutdown), пропуск работы при `JANITOR_ENABLED=false`.
- `deploy/Dockerfile`: `ARG VERSION=dev` → `ldflags -X main.version=${VERSION}`;
  без секретов (как сейчас), без live-config внутри образа сверх дефолтов.
- `deploy/docker-compose.yml`: сервисы `db` (без изменений),
  `migrate` (one-off, тот же `image:`/`build:`, `command: ["./server","migrate"]`,
  `depends_on: db healthy`), `app` (`depends_on: migrate completed` +
  `db healthy`; убрать live-mount `appsettings.json` из prod-пути —
  точную форму решит гриллинг: убрать вовсе vs dev-override файл).
- `api`: `GET /api/version → {version, ...}` (или расширение `/healthz`;
  решит гриллинг) + graceful shutdown в `cmd` (не в `api`).

## Process model (Ф8)

- Типы процессов MVP: только `web`. Масштаб — горизонтально репликами `app`
  (stateless: раунды/сессии только в PG, `MemoryStore` — лишь для тестов).
- Janitor — in-process goroutine MVP-осознанно (не отдельный worker):
  `DELETE` идемпотентен, при N репликах дубли безопасны, но шумны;
  `JANITOR_ENABLED=false` на всех репликах кроме одной (leader-only)
  как опция без нового контейнера.

## Startup / shutdown (Ф9)

```
SIGINT/SIGTERM → signal.NotifyContext → server.Shutdown(SHUTDOWN_TIMEOUT)
  → janitor ctx cancelled → in-flight requests drain → exit 0
```

- OIDC-discovery (`buildProviders`) остаётся non-fatal per-provider (warn),
  чтобы не замедлять старт; таймауты уже есть на миграциях (30s).
- `/healthz` остаётся readiness с DB-ping; liveness для K8s — тот же
  endpoint (как сейчас в HEALTHCHECK Dockerfile).

## Dev/prod parity (Ф10)

- Канон: `docker compose up --build` и для dev, и для prod
  (один `db: postgres:16-alpine`, один образ `app`).
- `cd backend && go run ./cmd/server` без PG — только офлайн-экстренка
  (если гриллинг оставит `STORE=memory` escape hatch с варнингом),
  по умолчанию требует `DATABASE_URL` ( compose файл даёт его из коробки).
- `MemoryStore` остаётся в `infra/memory.go` как test-adapter
  (unit/integration), из prod-пути `main.go` fallback удаляется.

## Backing services (Ф4) / Config (Ф3)

- Единственный backing service MVP: PG через `DATABASE_URL`
  (подмена через env, без смены кода — как сейчас).
- `appsettings.json`: dev-дефолты (диапазоны, палитра, `webDir` для
  `go run`); prod-конфиг — env. Секреты (`SESSION_SECRET`,
  `*_CLIENT_SECRET`, `DATABASE_URL`) никогда в файле (проверяется ревью).

## Admin processes (Ф12)

```
docker compose run --rm app ./server migrate   # тот же образ + env
```

- `migrate` читает `MIGRATIONS_DIR`, применяет `0001..0003` с таймаутом,
  идемпотентна (чистый SQL без `IF NOT EXISTS` уже идемпотентен
  повторным применением? — нет: `CREATE TABLE` упадёт; гриллинг решит:
  оставить как есть (migrate — one-shot после `depends_on`) или добавить
  `CREATE TABLE IF NOT EXISTS`/версионирование. Склоняемся к минимуму:
  one-shot + документировать non-rerunnable).

## Alternatives considered

- Отдельный `cmd/migrate` бинарь: отвергнут — второй артефакт
  противоречит single-binary (Ф5) и layered monolith.
- `MIGRATE_ON_START=true` вместо one-off: отвергнут как дефолт
  (нарушает Ф5/Ф12), возможен как dev-only удобство — решит гриллинг.
- Отдельный worker-контейнер для janitor: оверкилл MVP (Ф8);
  оставлен in-process + флаг.
- Vault/SOPS/CI: out of scope (см. proposal).

## Risks

- Удаление memory-fallback сломает текущий `go run` без Docker у
  разработчика → митигация: `make up` как дефолт + doc + понятная ошибка
  `DATABASE_URL is required when ENV=prod`.
- Ручные инсталляции, правившие `appsettings.json` на сервере, после
  удаления live-mount потеряют оверрайды → митигация: CHANGELOG-заметка
  «перенесите дельту в env» + пример в `.env.example`.
- Graceful shutdown в gin: `Shutdown()` уже поддерживается `http.Server`;
  риск минимален, покрывается integration-тестом с SIGTERM? —
  тестируем `Shutdown` семантику unit-уровня (контекст/таймаут),
  не реальный SIGTERM в CI.

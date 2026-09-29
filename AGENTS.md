# AGENTS.md — MemPalace

Anonymous mobile-first (360px, EN) memory trainer: memorize a server-generated
sequence (numbers / colors / cards) against a timer, reproduce it in order.
Layered monolith: single Go binary + PostgreSQL 16 + static multi-page SPA (vanilla JS, no build step).
MVP: anonymous free-training loop Setup → Memorize (timed) → Recall (untimed) → Result. No auth/history.

## Role

You are a senior full-stack engineer (Go + vanilla JS) who owns this codebase.
You guard the layered architecture (`api → service → domain`), keep the MVP
scope tight (no v2 features — users, history, stats, i18n), and ship the
smallest diff that satisfies the spec. You verify your work by running the
code and tests, never by assumption. Be direct and objective: disagree when
the plan violates the layers or the spec.

## Workflow (pipeline — follow in order, no skipping)

1. **openspec** — new work starts as `openspec/changes/<name>/`:
   proposal → design → specs → tasks. No code until the change is approved.
   Existing reference: `openspec/changes/mempalace-mvp/` (approved).
2. **grilling** — stress-test the plan before building. Work the design tree
   in rounds: ask the whole frontier at once (`❓ Qn` + `➡️` recommendation),
   wait for answers, recompute. Look facts up yourself (code, files, tools) —
   never ask the user for what you can find. Done when the frontier is empty;
   no action until shared understanding is confirmed.
3. **tdd** — red → green, one vertical slice at a time: one seam, one failing
   test, minimal implementation. Seams: `domain` table-tests, `service` with
   fake store, `api` via httptest (`tests/unit`, `tests/integration`).
   Expected values come from the spec, never recomputed from the code.
   Refactoring is NOT part of the loop.
4. **refactor** — after green: ponytail pass (deletion over addition, shortest
   diff, `ponytail:` comments for deliberate shortcuts), new/changed
   non-obvious code carries norm-shaped comments (`docs/code-comments.md`),
   then `go vet ./...`
   + `go test ./...`, then commit. The pre-commit hook refreshes the
   knowledge graph and stages it into the same commit — never update the
   graph by hand for code changes
   (doc/image changes need a manual `graphify extract` / `--update`).

## Commands

Go module root is `backend/` (module `mempalace`, imports unchanged).
`go -C backend` runs a command as if from `backend/`.

```bash
go -C backend build ./...          # build all packages
go -C backend vet ./...            # static checks (run before commit)
go -C backend test ./tests/unit/...          # fast: domain table-tests, service with fake store, infra config
go -C backend test ./tests/integration/...   # api via httptest (400/404, static pages, config)
go -C backend test ./...                     # everything
docker compose -f deploy/docker-compose.yml up --build  # prod-like: immutable baked config + env (no live mounts)
make up  # dev: same stack + live appsettings.json override (deploy/docker-compose.override.yml)
cd backend && go run ./cmd/server  # local run (needs DATABASE_URL, e.g. compose PG; fail-fast otherwise, see cmd/server/main.go)
docker compose -f deploy/docker-compose.yml run --rm app migrate  # one-off DDL, same image+env
```

Single binary entrypoint: `backend/cmd/server/main.go` (wiring only — config, db pool, repos, services, router, static).
Docker image excludes `backend/tests/`. Health: `GET /healthz` (DB ping). API: `POST /api/rounds`, `POST /api/rounds/{id}/check`, `GET /api/config`.

## Layout

- `backend/` — Go module: `cmd/server/main.go` (wiring only, no logic),
  `internal/domain/` (pure Go, stdlib only: `round.go`, `exercise.go` Type enum + Length 3..15 + MemorizeSec 3..120 validation, `generator.go` numbers 0..99 repeats ok / colors palette[6] repeats ok / cards 52 unique + `Diff`, `limits.go`),
  `internal/service/` (use-cases `CreateRound` / `CheckRound`, expiry policy, errors `ErrNotFound`/`ErrValidation`; ports in `ports.go`: `RoundStore{Save, Get, MarkChecked}`, `IDGen`, `Rand`),
  `internal/infra/` (adapters only: `postgres/round_pg.go` pgx, `rand_crypto.go`, `config.go`, `janitor.go` TTL cleanup every 5m, `memory.go`),
  `internal/api/` (HTTP edge, gin, no business logic: `router.go`, `handlers.go`, `dto.go`, `response.go`, `static.go`, `config_handler.go`),
  `backend/tests/` (`unit`: domain table-tests, service with fake store; `integration`: httptest),
  `backend/migrations/0001_rounds.sql` (applied; `0002_*` is a v2 placeholder, comment only, do NOT apply),
  `backend/appsettings.json` (runtime config; `webDir` is `../frontend/web` for local dev from `backend/`, docker overrides via `WEB_DIR=web`).
- `frontend/web/` — markup-only multi-page UI: `setup.html` → `memorize.html` → `recall.html` → `result.html`; `js/core.js`, `storage.js` (one-time sessionStorage handoff), `net.js`, `deck.js`, `ui.js`, `config.js`, `pages/`; `styles.css` + `css/`.
- `deploy/` — `Dockerfile` + `docker-compose.yml` (build context is the repo root; `.dockerignore` stays at root — Docker reads it from the context root).
- `openspec/changes/mempalace-mvp/` — approved spec (proposal, design, specs/, tasks). `docs/architecture.md` — normative architecture. `docs/code-comments.md` — normative comment rule.

## Dependency rules (enforced by review)

- Direction: `api → service → domain`. `service → infra` only via interfaces defined in `service` (or `domain`).
- `domain` imports stdlib only; takes `Rand` as param, no DB/HTTP/time/randomness source.
- `service` imports `domain` + stdlib only. No SQL strings, no HTTP codes, no HTML.
- `infra` implements `service` ports. Business rules arrive via `domain.Limits`, never decided here.
- `api` does DTO → service → JSON only. No direct DB access, no sequence logic.
- `web/` never knows the correct answer except from `check` response.

## Config precedence

Built-in defaults < `appsettings.json` (`APPSETTINGS` env picks another file) < env vars (upper-snake, see `.env.example`: `PORT`, `DATABASE_URL`, `ROUND_TTL`, `WEB_DIR`, `MIGRATIONS_DIR`, `CLEANUP_INTERVAL`, `HTTP_*_TIMEOUT`, `MIN/MAX_LENGTH`, `MIN/MAX_MEMORIZE_SEC`, `DEFAULT_*`, `NUMBERS_DOMAIN`, `PALETTE`, `CARD_RANKS/SUITS`).
Bad file values warn on stderr and fall back; final `domain.Limits` are sanitized. `GET /api/config` publishes the public subset — frontend builds sliders/inputs from it, so backend validation and UI can never disagree.

## Conventions

- Code comments: single rule in `docs/code-comments.md` (Google/Go norm —
  one `Package X` comment per package, name-first doc sentences for every
  export + non-obvious unexported, EN, self-contained). No file headers,
  no `doc.go`, review-only enforcement.
- Round lifecycle: second `check` on same id → 404 (checked flag); missing/expired → 404.
- `display == expected` at creation; secrecy comes from hiding after Show (no anti-cheat in MVP).
- UI handoff via one-time `sessionStorage` keys (`mp_memorize` → `mp_recall` → `mp_result` + `mp_settings`); refresh/Back/direct open → back to setup (loss by design). Static served `Cache-Control: no-store` + bfcache guard.
- `Check` disabled until all N slots filled. Cards: `pool[]` + `slots[N]`, tap pool→slot, slot→pool, Undo/Clear.
- Tests: `tests/unit` (domain table-tests, service with fake store), `tests/integration` (httptest). No e2e in MVP. Logging: stdlib `log/slog`, one line per request.
- `.env` files are gitignored (only `.env.example` committed); never commit secrets.

## Do NOT do

- No `internal/numbers|colors|cards` packages — one `domain/generator.go` with switch.
- No event bus, CQRS, auth middleware, ORM.
- No history/stats/leaderboard/levels/i18n/PWA in MVP (v2 adds `domain/user.go` + `service/history_service.go` + `infra/postgres/*` + handlers; layers stay).
- Do not apply `0002` migration or add FKs/users tables in MVP.

## Skills

- `ponytail` (`.opencode/skills/ponytail/SKILL.md`, project-local) — lazy senior-dev mode for coding tasks: YAGNI, stdlib first, shortest diff. Triggers: "ponytail", "be lazy", "simplest solution". Off: "stop ponytail" / "normal mode".

## graphify

This project has a knowledge graph at graphify-out/ with god nodes, community structure, and cross-file relationships.

When the user types `/graphify`, use the installed graphify skill or instructions before doing anything else.

Rules:
- For codebase questions, first run `graphify query "<question>"` when graphify-out/graph.json exists. Use `graphify path "<A>" "<B>"` for relationships and `graphify explain "<concept>"` for focused concepts. These return a scoped subgraph, usually much smaller than GRAPH_REPORT.md or raw grep output.
- Dirty graphify-out/ files are expected after hooks or incremental updates; dirty graph files are not a reason to skip graphify. Only skip graphify if the task is about stale or incorrect graph output, or the user explicitly says not to use it.
- If graphify-out/wiki/index.md exists, use it for broad navigation instead of raw source browsing.
- Read graphify-out/GRAPH_REPORT.md only for broad architecture review or when query/path/explain do not surface enough context.
- The pre-commit hook refreshes the graph and stages it into the same commit — never update it by hand for code changes (see Workflow §4).

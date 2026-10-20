# MemPalace — Architecture (MVP)

Style: **layered monolith** (single Go binary + PostgreSQL + static SPA).
Explicitly NOT modular monolith: no per-type modules, no internal boundaries between numbers/colors/cards.

## 0. Auth (mempalace-auth delta)

- Entry point is `login.html` (Google OIDC + GitHub OAuth2-only, direct RP
  via `coreos/go-oidc/v3` + `golang.org/x/oauth2`, PKCE S256, state+nonce,
  no passwords). Anonymous loop removed.
- New tables `users(id, provider, provider_sub UNIQUE, email, name,
  avatar_url, created_at, last_login_at)` + `sessions(token_hash=sha256,
  user_id, expires_at, absolute_expires_at)`; `rounds.user_id NOT NULL`.
- Opaque sessions in PG (cookie `mp_session`, `HttpOnly; SameSite=Lax`,
  `Secure` in prod), TTL 7d / sliding 1d / absolute 30d; janitor also
  sweeps expired sessions. New layers: `domain/user.go`,
  `service/auth_service.go` (+ `UserStore`/`SessionStore` ports),
  `infra/postgres/{user_pg,session_pg}.go`, `infra/oauth/{google,github}.go`,
  `api/auth.go` (`RequireSession`, login/callback/me/logout, per-IP limit).
- `POST /api/rounds*` require session (401); foreign/checked/expired id → 404.

## 1. Goals / constraints

- Anonymous free-training loop: Setup → Show (timed) → Recall (untimed) → Result → Next/Exit.
- 3 exercise types, one generation + check pipeline with per-type rules.
- Mobile-first 360px, EN, minimalism, vanilla JS, no auth/history in MVP.
- PostgreSQL used now (`rounds`), ready for `users`/`attempts` in v2 without relayout.
- Strict dependency direction: `api → service → domain`, `service → infra` only via interfaces defined in `service` (or `domain`).

## 2. Runtime view

```
[ Browser ] --HTTP :80--> [ Caddy ] --HTTP--> [ Go :8080 ] --SQL--> [ PostgreSQL 16 ]
  frontend/web/ (SPA)             backend/cmd/server (1 binary)
                                    ├─ static files
                                    ├─ POST /api/rounds
                                    ├─ POST /api/rounds/{id}/check
                                    └─ GET /healthz
```

Single deployable. No background jobs except in-process TTL janitor (1 goroutine, every 5 min:
`DELETE FROM rounds WHERE created_at < now() - INTERVAL '1 hour'`).

## 3. Code layout

```
backend/                         # Go module (module mempalace)
├── cmd/server/main.go           # thin entrypoint: signal context -> app.Run
├── internal/
│   ├── app/                     # composition root: config, pool, repos, services, router
│   │   ├── app.go               # Run(ctx, args, version): load config + dispatch serve|migrate
│   │   ├── serve.go             # http.Server lifecycle, OAuth providers, graceful shutdown
│   │   └── migrate.go           # one-off DDL apply
│   ├── domain/                  # pure Go, no imports from service/infra/api
│   │   ├── round.go             # Round{ID, Type, Length, MemorizeSec, Expected, CreatedAt, CheckedAt}
│   │   ├── exercise.go          # Type enum + Length(3..15) + MemorizeSec(3..120) validation
│   │   └── generator.go         # pure rules: numbers 0..99 repeats ok,
│   │                             #          colors palette[6] repeats ok,
│   │                             #          cards 52 unique; Diff(expected, actual) []bool
│   ├── service/                 # application logic, defines ports
│   │   ├── round_service.go     # CreateRound(type,length,memSec) / CheckRound(id, answer)
│   │   └── ports.go             # RoundStore{Save, Get, MarkChecked}, IDGen, Rand interfaces
│   ├── infra/                   # adapters
│   │   ├── postgres/round_pg.go # implements RoundStore (pgx/stdlib)
│   │   ├── rand_crypto.go       # implements Rand via crypto/rand
│   │   ├── config.go            # env: PORT, DATABASE_URL, TTL, timeouts, game rules
│   │   └── janitor.go           # TTL cleanup loop
│   └── api/                     # HTTP edge, no business logic (gin)
│       ├── router.go            # gin engine, routes, static mount
│       ├── handlers.go          # thin handlers: DTO → service → JSON
│       ├── dto.go               # request structs + binding validation
│       ├── response.go          # JSON/error mapping (400/404/500)
│       └── static.go            # serves frontend/web/
├── tests/                       # excluded from the Docker image
│   ├── unit/                    # domain table-tests, service with fake store
│   └── integration/             # api httptest (400/404, static pages)
├── migrations/
│   ├── 0001_rounds.sql
│   └── 0002_users_attempts_placeholder.sql  # v2, NOT applied (comment only)
└── appsettings.json             # runtime config (webDir ../frontend/web for local dev)
frontend/web/                    # UI layer (no build step, multi-page, markup-only HTML)
│   ├── setup.html             # step 1: tabs + sliders + Start (hands settings on)
│   ├── memorize.html          # step 2: creates round, countdown, I'm ready
│   ├── recall.html            # step 3: per-type inputs + Check
│   ├── result.html            # step 4: Success/Try again + diff + Next/Settings/Exit
│   ├── js/
│   │   ├── core.js            # MP namespace, $, bfcache guard, navigation
│   │   ├── storage.js         # one-time sessionStorage handoff (save/take/clear)
│   │   ├── net.js             # postJSON fetch wrapper
│   │   ├── deck.js            # palette, card codes, fullDeck
│   │   ├── ui.js              # chip renderer, fmtTime (m:ss)
│   │   ├── config.js          # GET /api/config -> live ranges/palette/deck
│   │   └── pages/             # one module per page (setup, memorize, result)
│   │       ├── recall.js          # recall orchestration (mount builder + submit)
│   │       ├── recall-numbers.js  # numeric inputs builder
│   │       ├── recall-colors.js   # palette slots builder
│   │       └── recall-cards.js    # deck pool/slots builder
│   ├── styles.css             # @import bundle for the /styles.css URL
│   └── css/                   # base, steps, controls, board
deploy/
├── Caddyfile                     # edge (local profile): :80 → app:8080, no TLS
├── Dockerfile                   # build context is the repo root
├── docker-compose.yml           # prod base: db + migrate (one-off) + app (private) + caddy (:80)
└── docker-compose.override.yml  # dev only: live appsettings.json mount
docs/architecture.md             # this file
```

## 4. Layer responsibilities

| Layer | Owns | Must NOT |
|---|---|---|
| `domain` | Entities, value validation, generation rules, diff algorithm | DB, HTTP, time, randomness source (takes `Rand` as param) |
| `service` | Use-cases Create/Check, orchestration, expiry policy, errors `ErrNotFound/ErrValidation` | SQL strings, HTTP codes, HTML |
| `infra` | SQL, migrations, crypto/rand, env config, janitor | Business decisions (game rules arrive via domain.Limits) |
| `api` | JSON DTO, query/path parsing, status codes, EN error messages | Direct DB access, sequence logic |
| `ui (web/)` | Phases, countdown, slot inputs (cells/color buttons/deck pool), diff highlight | Correct answer knowledge (only from `check` response) |

Dependency rule: `api → service → domain`; `infra → service.ports` (implements).
`domain` imports stdlib only. `service` imports `domain` + stdlib.
Enforced by review (no import cycle check needed at this size).

## 5. Flows

### 5.1 Create round

```
UI [Start] → POST /api/rounds {type,length,memorize_sec}
 → api: validate DTO shape → service.CreateRound
 → domain: Validate() → Generate(rand)
 → infra RoundStore.Save(expected) → {id, display}
 → UI: SHOW with countdown memorize_sec, round_id in memory
```

`display == expected` at creation (no secret yet — secrecy comes from hiding after Show,
per MVP spec; no anti-cheat).

### 5.2 Check round

```
UI [Check] → POST /api/rounds/{id}/check {answer}
 → api: parse UUID + array → service.CheckRound
 → store.Get(id): 404 if missing/expired/checked
 → domain.Diff(expected, actual): success = all equal
 → store.MarkChecked(id) → {success, expected, actual, diff}
 → UI: RESULT (green/red per position) + Next/Settings/Exit
```

Second check on same id → 404 (checked flag).

## 6. Data

See `design.md` § Data. One table in MVP:

`rounds(id UUID PK, type TEXT, length INT, memorize_sec INT, expected JSONB, created_at, checked_at)`.

No FKs, no users. v2 adds `users` + `attempts(user_id, round_id, success, ms)` without
touching this table (only adds columns/indexes + service methods).

## 7. UI flow (vanilla JS, separate pages)

```
setup.html --Start--> memorize.html --(countdown 0 | I'm ready)--> recall.html --Check--> result.html
   ^                         |                                                     |
   |--Exit/Settings----------|                       |--Next (same settings, new round)
                                                     |--Settings/Exit (back to setup)
```

- Each step is its own page with a step header (Setup → Memorize → Recall → Result).
- Handoff via one-time `sessionStorage` keys (`mp_memorize` → `mp_recall` →
  `mp_result` + `mp_settings`); each page consumes its key on load, so reload /
  Back / direct open lands back on setup (refresh = loss, by design).
- The memorize sequence lives only in `memorize.html` memory and never touches
  storage; `recall.html` receives only `roundId` + type + length, so nothing can
  be copied after the timer. HTML is served `Cache-Control: no-store` + bfcache
  guard against Back-button restores.

- `Check` disabled until all N slots filled (cells / color slots / card slots).
- Cards: `pool[]` + `slots[N]`; tap pool→slot, tap slot→pool; Undo/Clear helpers.
- Refresh = loss (no persistence), by design for anonymous MVP.

## 8. Config / ops (12-factor)

- Config source is `backend/appsettings.json` (baked into the Docker image;
  dev-only live override in `deploy/docker-compose.override.yml`, never in
  the prod base file). `APPSETTINGS` points at another file;
  without any file the built-in defaults apply (`Source` is logged at startup).
- Precedence: built-in defaults < `appsettings.json` < env vars (see
  `.env.example` for the override names, incl. `SHUTDOWN_TIMEOUT`,
  `JANITOR_ENABLED`). Bad file values warn on stderr and
  fall back; final `domain.Limits` are sanitized, so the service never breaks.
- Releases are immutable and identified: Dockerfile `ARG VERSION`
  (ldflags `-X main.version`) → `image: mempalace:${VERSION:-dev}` →
  `GET /api/version`. Prod runs the base compose file only.
- DDL is a one-off admin process with the same image+env:
  `docker compose run --rm app migrate`
  (compose `migrate` service, `app` waits for `completed_successfully`);
  `server serve` (default) never migrates. One-shot, non-rerunnable by design.
- Disposability: `SIGINT/SIGTERM` → drain in-flight requests within
  `SHUTDOWN_TIMEOUT` (default 10s), janitor context cancelled, exit 0.
- Process model: `web` only; scale = replicas (stateless, all state in PG).
  Janitor is an in-process goroutine (idempotent DELETEs); `JANITOR_ENABLED=false`
  on non-leader replicas.
- Dev/prod parity: canonical dev is `make up` (PG 16-alpine, same image);
  `MemoryStore` is a test-only adapter (`tests/`), the server fail-fasts
  without `DATABASE_URL`.
- Tunables: length/memorize ranges, setup defaults, `NUMBERS_DOMAIN`,
  `PALETTE`, `CARD_RANKS/SUITS`, plus ops (`PORT`, `METRICS_PORT`,
  `DATABASE_URL`, `ROUND_TTL`, `CLEANUP_INTERVAL`, `HTTP_READ/WRITE_TIMEOUT`,
  `WEB_DIR`, `MIGRATIONS_DIR`).
- Rules live in `domain.Limits` (constructed in `infra.Load`, sanitized);
  `service` validates/generates against it, `GET /api/config` publishes the
  public subset, and the frontend builds sliders/inputs from it — backend
  validation and UI can never disagree.
- `GET /healthz` checks DB ping.
- Metrics: `client_golang` on a separate listener (`METRICS_PORT`, default
  9090); PostgreSQL metrics come from a `postgres_exporter` sidecar. See
  `docs/metrics.md`.
- Logging: stdlib `log/slog`, one line per request (method, path, ms, status).
- Tests live in `backend/tests/` (excluded from the Docker image): `unit`
  (`domain` table-tests, `service` with fake store) and `integration`
  (`api` httptest for 400/404, static pages); no e2e in MVP.

## 9. What we deliberately DON'T do (to stay layered, not modular)

- No `internal/numbers|colors|cards` packages — one `domain/generator.go` with switch.
- No event bus, no CQRS, no auth middleware, no ORM.
- When v2 (users/history) arrives: add `domain/user.go` + `service/history_service.go` +
  `infra/postgres/*` + new handlers — layers stay, no re-modularization needed.

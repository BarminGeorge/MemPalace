# MemPalace — Architecture (MVP)

Status: draft (aligned with `openspec/changes/mempalace-mvp`, status approved by owner 2026-09-22).
Style: **layered monolith** (single Go binary + PostgreSQL + static SPA).
Explicitly NOT modular monolith: no per-type modules, no internal boundaries between numbers/colors/cards.

## 1. Goals / constraints

- Anonymous free-training loop: Setup → Show (timed) → Recall (untimed) → Result → Next/Exit.
- 3 exercise types, one generation + check pipeline with per-type rules.
- Mobile-first 360px, EN, minimalism, vanilla JS, no auth/history in MVP.
- PostgreSQL used now (`rounds`), ready for `users`/`attempts` in v2 without relayout.
- Strict dependency direction: `api → service → domain`, `service → infra` only via interfaces defined in `service` (or `domain`).

## 2. Runtime view

```
[ Mobile browser ] --HTTPS/JSON--> [ Go :8080 ] --SQL--> [ PostgreSQL 16 ]
  web/ (SPA)                        cmd/server (1 binary)
                                    ├─ static files
                                    ├─ POST /api/rounds
                                    ├─ POST /api/rounds/{id}/check
                                    └─ GET /healthz
```

Single deployable. No background jobs except in-process TTL janitor (1 goroutine, every 5 min:
`DELETE FROM rounds WHERE created_at < now() - INTERVAL '1 hour'`).

## 3. Code layout

```
.
├── cmd/server/main.go            # wiring only: config, db pool, repos, services, router, static
├── internal/
│   ├── domain/                   # pure Go, no imports from service/infra/api
│   │   ├── round.go              # Round{ID, Type, Length, MemorizeSec, Expected, CreatedAt, CheckedAt}
│   │   ├── exercise.go           # Type enum + Length(3..15) + MemorizeSec(3..120) validation
│   │   └── generator.go          # pure rules: numbers 0..99 repeats ok,
│   │                             #          colors palette[6] repeats ok,
│   │                             #          cards 52 unique; Diff(expected, actual) []bool
│   ├── service/                  # application logic, defines ports
│   │   ├── round_service.go      # CreateRound(type,length,memSec) / CheckRound(id, answer)
│   │   └── ports.go              # RoundStore{Save, Get, MarkChecked}, IDGen, Rand interfaces
│   ├── infra/                    # adapters
│   │   ├── postgres/round_pg.go  # implements RoundStore (pgx/stdlib)
│   │   ├── rand_crypto.go        # implements Rand via crypto/rand
│   │   ├── config.go             # env: DATABASE_URL, PORT, TTL
│   │   └── janitor.go            # TTL cleanup loop
│   └── api/                      # HTTP edge, no business logic (gin)
│       ├── router.go             # gin engine, routes, static mount
│       ├── handlers.go           # thin handlers: DTO → service → JSON
│       ├── dto.go                # request structs + binding validation
│       ├── response.go           # JSON/error mapping (400/404/500)
│       └── static.go             # serves web/
├── web/                          # UI layer (no build step, multi-page, markup-only HTML)
│   ├── setup.html              # step 1: tabs + sliders + Start (hands settings on)
│   ├── memorize.html           # step 2: creates round, countdown, I'm ready
│   ├── recall.html             # step 3: per-type inputs + Check
│   ├── result.html             # step 4: Success/Try again + diff + Next/Settings/Exit
│   ├── js/
│   │   ├── core.js             # MP namespace, $, bfcache guard, navigation
│   │   ├── storage.js          # one-time sessionStorage handoff (save/take/clear)
│   │   ├── net.js              # postJSON fetch wrapper
│   │   ├── deck.js             # palette, card codes, fullDeck
│   │   ├── ui.js               # chip renderer, fmtTime
│   │   └── pages/              # one module per page (setup, memorize, result)
│   │       ├── recall.js           # recall orchestration (mount builder + submit)
│   │       ├── recall-numbers.js   # numeric inputs builder
│   │       ├── recall-colors.js    # palette slots builder
│   │       └── recall-cards.js     # deck pool/slots builder
│   ├── styles.css              # @import bundle for the /styles.css URL
│   └── css/                    # base, steps, controls, board
├── migrations/
│   ├── 0001_rounds.sql
│   └── 0002_users_attempts_placeholder.sql  # v2, NOT applied (comment only)
└── docs/architecture.md          # this file
```

## 4. Layer responsibilities

| Layer | Owns | Must NOT |
|---|---|---|
| `domain` | Entities, value validation, generation rules, diff algorithm | DB, HTTP, time, randomness source (takes `Rand` as param) |
| `service` | Use-cases Create/Check, orchestration, expiry policy, errors `ErrNotFound/ErrValidation` | SQL strings, HTTP codes, HTML |
| `infra` | SQL, migrations, crypto/rand, env config, janitor | Business decisions (length ranges live in domain) |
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

## 8. Config / ops

- Env: `PORT=8080`, `DATABASE_URL=postgres://...`, `ROUND_TTL=1h`.
- `GET /healthz` checks DB ping.
- Logging: stdlib `log/slog`, one line per request (method, path, ms, status).
- Tests live in `tests/` (excluded from the Docker image): `tests/unit`
  (`domain` table-tests, `service` with fake store) and `tests/integration`
  (`api` httptest for 400/404, static pages); no e2e in MVP.

## 9. What we deliberately DON'T do (to stay layered, not modular)

- No `internal/numbers|colors|cards` packages — one `domain/generator.go` with switch.
- No event bus, no CQRS, no auth middleware, no ORM.
- When v2 (users/history) arrives: add `domain/user.go` + `service/history_service.go` +
  `infra/postgres/*` + new handlers — layers stay, no re-modularization needed.

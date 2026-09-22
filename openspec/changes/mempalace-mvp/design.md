# Design: mempalace-mvp

## Architecture

```
[ Mobile browser 360px ] ⇄ [ Go net/http ] ⇄ [ PostgreSQL 16 ]
  SPA (index.html,       REST JSON API      table: rounds
  vanilla JS+CSS)        + static files     (TTL cleanup)
```

- No framework (minimalism, fast mobile load). Single `index.html` + `app.js` + `styles.css`.
- Go serves `/` (static) and `/api/*` (JSON). No SSR, no cookies, no auth.
- Random generation server-side with `crypto/rand`. Answer never sent to client
  on create; only `round_id` + display payload. Full sequence stored in `rounds`
  row until `check`, then marked `checked` (kept for TTL, not shown as history).
- Anonymous concurrency: `round_id` (UUIDv7) kept in JS memory only.

## API

### POST /api/rounds

Request:

```json
{ "type": "numbers|colors|cards", "length": 5, "memorize_sec": 10 }
```

Validation: `type` in enum, `length` 3..15 int, `memorize_sec` 3..120 int.
Errors → `400 { "error": "length must be 3..15" }`.

Response `201`:

```json
{
  "id": "0193...",
  "type": "numbers",
  "length": 5,
  "memorize_sec": 10,
  "display": ["7", "42", "3", "18", "0"]
}
```

- `display` by type:
  - numbers: strings `"0".."99"` (mixed 1- and 2-digit), repeats allowed.
  - colors: tokens from fixed palette `["red","blue","green","yellow","purple","orange"]`, repeats allowed.
  - cards: codes `"AS","10H","KD"...` (`rank 2..10,J,Q,K,A` + `suit S,H,D,C`), unique within round.

### POST /api/rounds/{id}/check

Request: `{ "answer": [...] }` — same shape/length as display.
Response `200`:

```json
{
  "success": false,
  "expected": ["7","42","3","18","0"],
  "actual": ["7","42","8","18","0"],
  "diff": [false, false, true, false, false]
}
```

- `success = (diff all false)`. Strict 100%.
- Unknown/expired/already-checked `id` → `404 { "error": "round not found or expired" }`.
- Length mismatch → `400`.

### Other

- `GET /healthz` → `200 {"ok":true}`.
- Static: `GET /` → SPA. All copy EN.

## Data (PostgreSQL)

```sql
CREATE TABLE rounds (
  id UUID PRIMARY KEY,
  type TEXT NOT NULL CHECK (type IN ('numbers','colors','cards')),
  length INT NOT NULL CHECK (length BETWEEN 3 AND 15),
  memorize_sec INT NOT NULL CHECK (memorize_sec BETWEEN 3 AND 120),
  expected JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  checked_at TIMESTAMPTZ NULL
);
CREATE INDEX ON rounds (created_at);
-- TTL cleanup: DELETE FROM rounds WHERE created_at < now() - INTERVAL '1 hour';
-- v2 placeholder (migration file only, NOT implemented): users, attempts.
```

No `users`/`attempts` tables in MVP code. Migration dir reserves
`0002_users_attempts_placeholder.sql` with comment `v2 — not applied`.

## UI (mobile-first, EN, minimal)

- Layout 360px vertical, one column, tabs on top: `[ Numbers | Colors | Cards ]`.
- Setup block: two sliders with live values:
  `Length: 5 (3..15)`, `Time to memorize: 10s (3..120s)`, `[ Start ]`.
- Show: large centered sequence (numbers as chips, colors as tiles, cards as text tiles
  e.g. `7♠ K♥`), progress bar + `0:07`, `[ I'm ready ]`.
- Recall:
  - numbers: N inputs (numeric, 0..99), one per position.
  - colors: N empty slots + 6 color buttons (tap fills next slot), `[Undo] [Clear]`.
  - cards: deck pool (remaining cards as buttons) + N ordered slots
    (tap pool → fills next slot; tap slot → returns to pool), `[Undo] [Clear]`.
  - `[ Check ]` disabled until all slots filled.
- Result: `Success 🎉` or `Try again`, correct answer row, per-position
  green/red highlight, user answer row. `[ Next ] [ Settings ] [ Exit ]`.
- `Next` = new round same settings. `Settings`/`Exit` = back to setup.
- Copy EN only: `Start`, `I'm ready`, `Check`, `Next`, `Settings`, `Exit`,
  `Undo`, `Clear`, `Time to memorize`, `Length`, `Success`, `Try again`,
  `Correct answer`.

## Edge cases

- Timer at 0 during Show → auto POST already done; frontend just switches view.
- Refresh mid-round → `round_id` lost → user restarts from Setup (no recovery).
- Double `check` → second returns 404 (idempotent fail-safe).
- Empty slots on Check → client blocks; server also 400.
- Non-numeric / out-of-palette / duplicate-card answers → 400 with message.
- Slow network on create → disable Start, show `Loading...`.

## Non-goals

No auth, no persistence of results, no analytics, no tests for v2 tables.
Unit tests only for generator + checker + validators.

# MemPalace — Database (PostgreSQL 16)

Source of truth is DDL: `backend/migrations/*.sql`. Migrations apply as a
one-off admin process (`docker compose run --rm app migrate`); `server serve`
never migrates. Repos live in `backend/internal/infra/postgres/`; the test-only
`MemoryStore` (`backend/internal/infra/memory/`) mirrors the same semantics.

## Overview

```mermaid
erDiagram
    users ||--o{ sessions : has
    users ||--o{ rounds : owns

    users {
        UUID id PK
        TEXT provider
        TEXT provider_sub
        TEXT email
        TEXT name
        TEXT avatar_url
        TIMESTAMPTZ created_at
        TIMESTAMPTZ last_login_at
    }
    sessions {
        TEXT token_hash PK
        UUID user_id FK
        TIMESTAMPTZ created_at
        TIMESTAMPTZ expires_at
        TIMESTAMPTZ absolute_expires_at
    }
    rounds {
        UUID id PK
        UUID user_id FK
        TEXT type
        INT length
        INT memorize_sec
        JSONB expected
        TIMESTAMPTZ created_at
        TIMESTAMPTZ checked_at
    }
```

Three tables, no other FKs. `sessions.user_id` cascades on user delete;
`rounds.user_id` is nullable with no cascade. `rounds` and `sessions` are
ephemeral (TTL-swept by the janitor); `users` is the only long-lived table.

## users

One row per OAuth identity. Identity key is `(provider, provider_sub)`;
email is informational only and never links accounts across providers
(anti-takeover). From `0002_users.sql`.

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `id` | UUID | PRIMARY KEY | Minted by `service.IDGen` at login |
| `provider` | TEXT | NOT NULL, `IN ('google','github')` | Mirrors `domain.Provider` |
| `provider_sub` | TEXT | NOT NULL | Google OIDC `sub` / GitHub numeric `id` |
| `email` | TEXT | NOT NULL | Verified (Google `email_verified`, GitHub verified primary) |
| `name` | TEXT | NOT NULL DEFAULT `''` | Falls back to GitHub `login` |
| `avatar_url` | TEXT | NOT NULL DEFAULT `''` | Google `picture` / GitHub `avatar_url` |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT `now()` | First login |
| `last_login_at` | TIMESTAMPTZ | NOT NULL DEFAULT `now()` | Refreshed on every login |
| | | UNIQUE `(provider, provider_sub)` | Login lookup key |

Login is an upsert (`UserRepo.Upsert`): a single
`INSERT ... ON CONFLICT (provider, provider_sub) DO UPDATE ... RETURNING`
refreshes `email, name, avatar_url, last_login_at` and keeps the same `id`;
new pairs insert. This stays correct when two replicas race on a first login
(the loser updates instead of hitting a unique violation). No other unique
keys — the same email may exist under both providers as two unrelated rows.

## sessions

Opaque server-side sessions. Only `sha256(raw_token)` is stored; the raw
token lives in the `mp_session` cookie, so a DB leak yields no usable cookies.
From `0003_sessions_rounds_owner.sql`.

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `token_hash` | TEXT | PRIMARY KEY | `sha256` hex of the cookie value |
| `user_id` | UUID | NOT NULL, REFERENCES `users(id)` ON DELETE CASCADE | Deleting a user kills its sessions |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT `now()` | |
| `expires_at` | TIMESTAMPTZ | NOT NULL | Sliding: 7d, extended on access (`TouchSession`), capped by absolute |
| `absolute_expires_at` | TIMESTAMPTZ | NOT NULL | Hard cap: 30d, re-login required |

Indexes: `idx_sessions_user_exp (user_id, expires_at)`. Lookup is by PK
(`GetSession`); a missing row is `service.ErrNotFound` → HTTP 401. Logout is a
plain idempotent `DELETE`; a driver failure is propagated (HTTP 500), not
swallowed. Rows past either deadline are purged by the janitor.

## rounds

One memorization attempt with its generated sequence. Single-use: the first
check stamps `checked_at`, and checked rows read as not-found. From
`0001_rounds.sql` plus the owner column from `0003_sessions_rounds_owner.sql`.

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `id` | UUID | PRIMARY KEY | Minted by `service.IDGen` at creation |
| `user_id` | UUID | NULLABLE, REFERENCES `users(id)` | Owner; always set by the app (creation requires session), nullable in DDL because the column was added after the table existed |
| `type` | TEXT | NOT NULL, `IN ('numbers','colors','cards')` | Mirrors `domain/game.Type` |
| `length` | INT | NOT NULL, `BETWEEN 3 AND 15` | Static DDL guard, see caveat below |
| `memorize_sec` | INT | NOT NULL, `BETWEEN 3 AND 120` | Static DDL guard, see caveat below |
| `expected` | JSONB | NOT NULL | Generated sequence (`display == expected` at creation) |
| `created_at` | TIMESTAMPTZ | NOT NULL DEFAULT `now()` | Start of the round TTL (`ROUND_TTL`) |
| `checked_at` | TIMESTAMPTZ | NULL | Set once by `MarkChecked` (`UPDATE ... WHERE checked_at IS NULL`); second check affects 0 rows → 404 |

Indexes: `idx_rounds_created_at (created_at)`, `idx_rounds_user_created
(user_id, created_at)`. `Get` hides missing, expired (`now - created_at >
ROUND_TTL`), checked, and foreign-owner rows behind `service.ErrNotFound` →
HTTP 404. `user_id` is read with `COALESCE(user_id::text, '')` because the
column is nullable in DDL. The janitor deletes rows with
`created_at < now() - ROUND_TTL`.

## Lifecycle / cleanup

- Janitor (`infra.StartJanitor`, every `CLEANUP_INTERVAL`, default 5m):
  `DELETE FROM rounds WHERE created_at < now() - ROUND_TTL` and
  `DELETE FROM sessions WHERE expires_at < now() OR absolute_expires_at < now()`.
  `JANITOR_ENABLED=false` on non-leader replicas.
- `users` rows are never deleted by the app (only cascade target for sessions).

## Caveats

- The `CHECK`s on `rounds.length` / `rounds.memorize_sec` are static
  (`3..15` / `3..120`), while the app validates against tunable runtime
  `domain/game.Limits`. Widening the limits via env without a matching DDL change
  still fails the insert; `MapStoreError` turns `23514` into a generic HTTP 400
  (constraint name only in the log), so range changes need both sides or the
  app will silently reject valid requests.
- A malformed UUID reaches Postgres as `22P02`; `MapStoreError` maps it to
  `service.ErrNotFound`, so the API keeps the single round 404 instead of a 500.
  Driver connect failures map to `service.ErrUnavailable` (HTTP 503).
- Same for the `type` / `provider` `CHECK`s: adding an exercise type or
  provider needs a migration alongside the `domain` constants.

# Code comments rule (normative for this repo)

Single source of truth for how Go code is documented. `AGENTS.md`
(Conventions, Workflow §4) points here; code itself stays
self-contained and never links back.

## Norm (Google/Go, open sources)

1. `https://go.dev/doc/comment` — doc comments sit immediately before
   top-level declarations; one package comment per package.
2. `https://go.dev/doc/effective_go#commentary` — every package gets a
   package comment; every exported name gets a doc comment; full
   sentences starting with the declared name.
3. `https://google.github.io/styleguide/go/decisions.html`
   (Commentary, Doc comments, Package comments) — first sentence
   `Package X ...` (binary name, capitalized, for `main`); `doc.go`
   only with no obvious primary file; maintainer notes go after
   imports; wrap ~80–100 cols; no star banners.

## Rule

- Exactly one package comment per package, immediately above the
  `package` clause, no blank line. Body: what the package owns, its key
  invariant (paraphrased, no links), what is deliberately NOT here.
- Every exported symbol: full EN sentence(s), starting with the name,
  ending with a period.
- Unexported symbols: comment only when behavior is non-obvious, same
  name-first style. Trivial helpers: no comment.
- Maintainer notes about a whole file go after the imports (never
  confused with the package comment).
- EN only. No file-header banners, no `doc.go` (each package below has
  an obvious primary file), no links/HTML/tables in doc comments.

## Placement (primary files)

| Package | File |
|---|---|
| `main` | `backend/cmd/server/main.go` |
| `api` | `backend/internal/api/router.go` |
| `domain` | `backend/internal/domain/exercise.go` |
| `service` | `backend/internal/service/round_service.go` |
| `infra` | `backend/internal/infra/config.go` |
| `postgres` | `backend/internal/infra/postgres/round_pg.go` |
| `oauth` | `backend/internal/infra/oauth/provider.go` |

## Examples

Package comment:

```go
// Package domain holds pure game rules: exercise types, tunable limits,
// sequence generation, and answer checking. It depends on the standard
// library only; randomness arrives as a Rand parameter, and it never
// touches storage, time, or HTTP.
package domain
```

Symbol doc:

```go
// Generate builds a random sequence for the exercise type within the limits.
func (l Limits) Generate(typ Type, length int, rand Rand) ([]string, error) {
```

Maintainer note (after imports, not Godoc-surfaced):

```go
import (
	"time"
)

// Retry budget: upstream allows 3 attempts per minute per IP.
```

## Enforcement

Review only. No CI check, no hook. Workflow §4 refactor checklist:
new or changed non-obvious code carries norm-shaped comments.

# Code comments rule (normative for this repo)

Single source of truth for how Go code is documented in this repo.
`AGENTS.md` points here; code itself stays self-contained and never links
back.

## Norm

Document packages, not symbols.

- Exactly one package comment per package, written as `doc.go` in the
  package directory. `cmd/server` is the exception: it keeps its package
  comment in `main.go`.
- Body: what the package owns, its key invariants, and what is
  deliberately NOT here. Full EN sentences, no links, HTML, tables, or
  banners.
- The package comment is the home for non-obvious rules. An invariant that
  would otherwise sit above a function belongs here instead.
- Symbol comments (functions, methods, types, constants, fields) are
  omitted by default. Add a short manual comment above a symbol only when
  its behavior is genuinely non-obvious and does not fit the package doc;
  name-first, one line.
- Deliberate simplifications and maintainer notes live in the package doc
  (for example the `ponytail:` marker), never above the symbol.
- No file-header banners.

Rationale: this is an application, not a public library, so `go doc` for
the symbol surface is not a goal. Keeping all rules in one place per
package prevents drift between a symbol comment and the package it lives
in.

## Trade-off

The Go style guides (`https://go.dev/doc/comment`,
`https://go.dev/doc/effective_go#commentary`, the Google Go style guide)
recommend a doc comment on every exported name. We deliberately depart
from that: `gopls`/`golint`/`revive` may hint
`exported X should have comment`. That is accepted. `go build` and
`go vet` do not inspect comments, so nothing breaks.

## Placement (doc.go per package)

| Package | File |
|---|---|
| `main` | `backend/cmd/server/main.go` |
| `app` | `backend/internal/app/doc.go` |
| `api` | `backend/internal/api/doc.go` |
| `domain` | `backend/internal/domain/doc.go` |
| `service` | `backend/internal/service/doc.go` |
| `infra` | `backend/internal/infra/doc.go` |
| `metrics` | `backend/internal/infra/metrics/doc.go` |
| `postgres` | `backend/internal/infra/postgres/doc.go` |
| `oauth` | `backend/internal/infra/oauth/doc.go` |

## Example

Package comment:

```go
// Package domain holds pure game rules: exercise types, tunable limits,
// sequence generation, and answer checking. It depends on the standard
// library only; randomness arrives as a Rand parameter, and it never
// touches storage, time, or HTTP.
//
// Limits holds everything tunable without recompiling. NumbersDomain is the
// exclusive upper bound (values 0..NumbersDomain-1), and Sanitized replaces
// an invalid value with its built-in default.
package domain
```

Rare symbol comment (only when the package doc cannot carry the rule):

```go
// Intn returns a value in [0, n); non-positive n yields 0.
func (CryptoRand) Intn(n int) int {
```

## Enforcement

Review only. No CI check, no hook. `make build` and `make vet` must stay
green; neither inspects comments.

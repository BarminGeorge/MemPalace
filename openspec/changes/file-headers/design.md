# Design: file-headers

Normative sources (open):
- `https://go.dev/doc/comment` — doc comments precede top-level
  declarations; package comment only in one file per package.
- `https://go.dev/doc/effective_go#commentary` — every package needs a
  package comment; every exported name needs a doc comment; full
  sentences starting with the name.
- `https://google.github.io/styleguide/go/decisions.html` (Commentary,
  Doc comments, Package comments) — `Package X ...` first sentence;
  `doc.go` only when no obvious primary file; maintainer file notes go
  after imports (not Godoc-surfaced); wrap ~80–100 cols; no banners.

## Package comments (7, one per package, no new files)

| Package | File | First sentence |
|---|---|---|
| `main` | `backend/cmd/server/main.go` | `The server command wires ...` |
| `api` | `backend/internal/api/router.go` | `Package api is the HTTP edge ...` |
| `domain` | `backend/internal/domain/exercise.go` | `Package domain ...` |
| `service` | `backend/internal/service/round_service.go` | `Package service ...` |
| `infra` | `backend/internal/infra/config.go` | `Package infra ...` |
| `postgres` | `backend/internal/infra/postgres/round_pg.go` | `Package postgres ...` |
| `oauth` | `backend/internal/infra/oauth/provider.go` | `Package oauth ...` |

Each body: 2–4 sentences — what the package owns, key invariant from
`docs/architecture.md` §4 (paraphrased, no link), what is deliberately
NOT here. EN, full sentences.

## Symbol doc comments

- All exported (`Round`, `Type`, `Limits`, `Generate`, `Diff`,
  `Service`, `CreateRound`, `CheckRound`, `RoundStore`, `RoundRepo`,
  handlers, `Load`, `StartJanitor`, oauth providers, ...): one full
  sentence minimum, starts with the name. Keep existing accurate notes
  (`Generate`, `FullDeck`, `CreateRoundRequest.Bind`) and normalize them
  to the norm (name-first, period).
- Unexported with non-obvious behavior (e.g. `decodeStrict`,
  `joinList`, `cardPattern`, janitor loop internals): same style.
- Obvious unexported helpers: no comment required (reviewer decides).

## Rules file + pipeline hook

- `docs/code-comments.md`: the full rule (norm summary + per-package
  placement table + symbol rule + 3 examples: package comment, symbol
  doc, maintainer note after imports).
- `AGENTS.md`: `## Conventions` gains a "Code comments" block pointing
  at `docs/code-comments.md`; `## Workflow §4 refactor` gains a
  checklist line: new/changed non-obvious code carries norm-shaped
  comments. No CI, no hooks (Q5).

## Verification (no TDD — comments only, no behavior)

- `go -C backend build ./...` + `vet ./...` + `test ./...` green.
- `go -C backend doc ./internal/...` renders 7 package paragraphs.
- Review diff is comments-only (`git diff --stat` shows `.go`/`.md`
  only, no logic lines).

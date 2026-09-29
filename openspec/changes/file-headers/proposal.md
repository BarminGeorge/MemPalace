---
name: file-headers
type: docs
status: shipped 2026-09-29
schema_version: 1
---

# Docs: file-headers — Go package/symbol comments per Google norm

## Problem

The codebase has zero package comments (0/7 packages) and dozens of
exported symbols without doc comments (e.g. `RoundRepo`,
`Service.CreateRound/CheckRound`, `Diff/AllEqual`). A developer opening
any file blind cannot answer "what is this package for and what must not
be broken here" without reading the whole file. There is also no written
rule for how code is documented, so coverage will never converge.

Grilling (R1–R3) established: Go documents **packages and symbols, not
files** (Google/Go norm); frontend JS is out of scope for now; EN;
self-contained comments (no links into `docs/architecture.md` from code);
review-only enforcement (no CI checks); rules live in `docs/` with a
reference from `AGENTS.md`.

## Proposed solution

1. Add exactly one `Package X ...` comment per Go package (7 packages),
   placed in the primary file of each package (no new `doc.go` files).
2. Add full-sentence doc comments (starting with the declared name) to
   all exported symbols, plus unexported ones with non-obvious behavior.
3. Write the durable rule as `docs/code-comments.md` (single source of
   truth, cites the 3 open sources).
4. Reference the rule from `AGENTS.md`: a `Conventions` block + a
   checklist item in `Workflow §4 refactor`.
5. One docs-only commit; verify with `go build/vet/test` (no behavior
   change) and `go doc` rendering.

## Success criteria

- `go doc ./...` shows a `Package ...` paragraph for all 7 packages.
- Every exported symbol has a doc comment starting with its name.
- `docs/code-comments.md` exists; `AGENTS.md` points at it in both
  `Conventions` and `Workflow §4`.
- `go -C backend build ./...`, `vet ./...`, `test ./...` all green.

## Out of scope

- Frontend JS file headers (deferred; separate change if needed).
- Godoc examples in `_test.go`; no runnable examples added.
- CI lint of comment presence/format (explicitly rejected in Q5).
- Any behavior or API change; comments only.

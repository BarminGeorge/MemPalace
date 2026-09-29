# Spec: code-comments

## MUST

- Each of the 7 Go packages (`main`, `api`, `domain`, `service`,
  `infra`, `postgres`, `oauth`) has exactly one package comment placed
  immediately above its `package` clause with no blank line, per the
  placement table in `design.md`. First sentence starts with
  `Package X` (or the binary name for `main`, capitalized).
- Every exported Go symbol has a doc comment: full EN sentence(s),
  starting with the declared name, ending with a period.
- Unexported symbols with non-obvious behavior have doc comments in the
  same name-first style; trivial helpers need none.
- Comments are self-contained: they paraphrase invariants, never link to
  `docs/architecture.md` or openspec changes from code.
- `docs/code-comments.md` is the single source of truth for the rule and
  cites the 3 normative sources.
- `AGENTS.md` references `docs/code-comments.md` in `## Conventions`
  and adds a comment-checklist line to `## Workflow §4 refactor`.

## MUST NOT

- No per-file header banners in Go (`// File: ...`, star boxes).
- No `doc.go` files (every package has an obvious primary file).
- No links, no HTML, no markdown tables inside doc comments.
- No behavior, API, or test changes in this change (comments + rule
  docs only).
- No frontend JS changes.
- No CI/hook enforcement of comment presence or format.

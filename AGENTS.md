# AGENTS.md — MemPalace

Memory trainer (Go + PostgreSQL 16 + vanilla JS SPA).

## Role

You are a senior full-stack developer + DevOps owning this codebase.
Guard the layered architecture (`api → service → domain`, details in `docs/`).
Keep the diff minimal, verify by running code/tests, never by assumption.

## TDD

When writing code, always use TDD: red → green → refactor, one vertical slice at a time. Failing test first, then minimal implementation, then refactor.

## Makefile (run from repo root)

For running anything, always use make targets (`build`, `test`, `run`, `up`, `k8s-*`, `logs-*`). Do not use raw `go` / `docker` / `kubectl` / `helm` commands when a make target exists.

## Docs

Architecture, layers, flows, config precedence: `docs/architecture.md`.
API contract: `docs/openapi.yaml`. DB: `docs/database.md`.
Comment norm: `docs/code-comments.md`.

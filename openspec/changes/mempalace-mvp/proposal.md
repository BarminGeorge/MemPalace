---
name: mempalace-mvp
type: feature
status: shipped (superseded by mempalace-auth 2026-09-23)
schema_version: 1
---

# Feature: mempalace-mvp — Anonymous memory training (numbers, colors, cards)

## Problem

There is no minimal mobile-first trainer where an anonymous user can memorize a sequence
(numbers / colors / playing cards) against a timer and reproduce it in order.
Existing solutions require registration or mix in different mechanics (pairs, levels).

## Proposed solution

Single-page web app (EN, minimalism, mobile-first 360px) with free-training loop:

1. Setup screen: choose type (`numbers` | `colors` | `cards`), `length` slider 3..15,
   `memorize_sec` slider 3..120 (step 1, default 10). No auth.
2. Show phase: server-generated sequence is displayed with visible countdown.
   Auto-transitions to Recall at 0. `I'm ready` button finishes early.
3. Recall phase: no timer. Input per type (cells / color buttons / deck tap-to-place).
4. Result phase: strict 100% match = Success, else Fail with correct answer
   and per-position mismatch highlight. Actions: `Next` (same settings, new round),
   `Settings`, `Exit` (back to setup).
5. Loop repeats until user exits. Only current result is shown; no history in MVP.

Stack: Go (REST API + static SPA), PostgreSQL (rounds table + migrations ready for
future `users`/`attempts`), vanilla JS (no framework).

## Success criteria

- Anonymous user completes a full loop Setup → Show → Recall → Result → Next without registration on a 360px viewport.
- All three types generate server-side with correct domains (numbers 0..99 mixed, colors from fixed palette of 6, cards unique from 52-deck).
- Memorize timer counts down visibly, auto-advances at 0, and `I'm ready` advances early.
- Check returns binary Success/Fail with per-position diff on fail.
- `POST /api/rounds` + `POST /api/rounds/{id}/check` work statelessly; rounds expire via TTL cleanup.

## Out of scope (v2)

- Registration, login, sessions, history, statistics, graphs, leaderboard.
- Levels / campaign / auto-progression, difficulty presets per type.
- Mixed-type rounds, memory-pairs grid, audio sequences, two-digit-only variant split.
- i18n (RU), desktop-rich layout, PWA/offline, admin exercise constructor.
- `users`, `attempts`, analytics tables (only migrations placeholder, no implementation).

## Decisions log (grilling R1–R3)

- Q1/Q8/Q9/Q10: types = numbers (mixed 0..99) + colors (fixed palette 6) + cards (52-deck, no duplicates).
- Q2/Q11/Q18: memorize timer configurable via slider, countdown visible, auto-transition + early Ready; recall untimed.
- Q3/Q13: anonymous only; PG keeps `rounds` table now, `users`/`attempts` as future-proof migrations only.
- Q4/Q20: free training only (user picks length/time), no levels in MVP.
- Q5: no history, only current result.
- Q12: fail shows correct answer + mismatch highlight.
- Q14: SPA with tabs, one primary action, EN copy, 360px vertical.
- Q15: numbers = mixed 1- and 2-digit (0..99) in cells, length unified 3..15.
- Q16: cards input = deck pool + ordered slots (tap-to-place) + Undo/Clear, no duplicates.
- Q17: generation + check server-side (Go).
- Q19: Go serves API + static; anonymous `round_id` in memory (no cookie/auth).

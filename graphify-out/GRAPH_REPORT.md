# Graph Report - MemPalace  (2026-09-23)

## Corpus Check
- 56 files · ~16,082 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 330 nodes · 492 edges · 38 communities (24 shown, 14 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 68 edges (avg confidence: 0.79)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `1f0c4af5`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Load
- newMuxWith
- Round
- NewMux
- DefaultLimits
- Service
- round_service_test.go
- Limits
- main
- .Bind
- serveStatic
- memorize.js
- recall.js
- setup.js
- CryptoRand
- config.js
- deck.js
- storage.js
- core.js
- recall-numbers.js
- result.js
- ui.js
- net.js
- mempalace
- Ponytail
- graphify.js
- Context
- Pool
- Limits
- Context
- Limits
- HandlerFunc
- Limits

## God Nodes (most connected - your core abstractions)
1. `DefaultLimits()` - 22 edges
2. `Load()` - 15 edges
3. `NewMux()` - 13 edges
4. `Round` - 13 edges
5. `newMuxWith()` - 13 edges
6. `Limits` - 12 edges
7. `Service` - 12 edges
8. `AGENTS.md — MemPalace` - 11 edges
9. `MemPalace — Architecture (MVP)` - 10 edges
10. `handleCreate()` - 9 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `NewMux()`  [INFERRED]
  backend/cmd/server/main.go → backend/internal/api/router.go
- `main()` --calls--> `Load()`  [INFERRED]
  backend/cmd/server/main.go → backend/internal/infra/config.go
- `main()` --calls--> `NewMemoryStore()`  [INFERRED]
  backend/cmd/server/main.go → backend/internal/infra/memory.go
- `handleCreate()` --calls--> `Type`  [INFERRED]
  backend/internal/api/handlers.go → backend/internal/domain/exercise.go
- `NewMux()` --calls--> `serveRoot()`  [INFERRED]
  backend/internal/api/router.go → backend/internal/api/static.go

## Import Cycles
- None detected.

## Communities (38 total, 14 thin omitted)

### Community 0 - "Load"
Cohesion: 0.17
Nodes (25): applyEnv(), env(), envDuration(), envInt(), envList(), Duration, Limits, Load() (+17 more)

### Community 1 - "newMuxWith"
Cohesion: 0.13
Nodes (22): T, TestApiConfigDefaults(), TestCustomLimitsEndToEnd(), doRequest(), Handler, T, TestCheckValidation400(), TestCreateAndCheckStrictDiff() (+14 more)

### Community 2 - "Round"
Cohesion: 0.09
Nodes (14): Time, Duration, Time, NewMemoryStore(), Context, Duration, Pool, New() (+6 more)

### Community 3 - "NewMux"
Cohesion: 0.18
Nodes (10): API, Architecture, Data (PostgreSQL), Design: mempalace-mvp, Edge cases, Non-goals, Other, POST /api/rounds (+2 more)

### Community 4 - "DefaultLimits"
Cohesion: 0.13
Nodes (26): DefaultLimits(), T, TestLimitsSanitized(), TestValidateLength(), TestValidateMemorizeSec(), TestValidateRoundParams(), TestValidateType(), T (+18 more)

### Community 5 - "Service"
Cohesion: 0.17
Nodes (12): AllEqual(), Diff(), Limits, joinList(), Limits, Time, New(), Rand (+4 more)

### Community 6 - "round_service_test.go"
Cohesion: 0.17
Nodes (11): AGENTS.md — MemPalace, Commands, Config precedence, Conventions, Dependency rules (enforced by review), Do NOT do, graphify, Layout (+3 more)

### Community 7 - "Limits"
Cohesion: 0.19
Nodes (3): clamp(), Limits, Regexp

### Community 8 - "main"
Cohesion: 0.20
Nodes (9): Context, Pool, main(), runMigrations(), Context, Duration, Pool, StartJanitor() (+1 more)

### Community 9 - ".Bind"
Cohesion: 0.39
Nodes (5): CheckRequest, CreateRoundRequest, decodeStrict(), Context, Limits

### Community 10 - "serveStatic"
Cohesion: 0.29
Nodes (6): Decisions log (grilling R1–R3), Feature: mempalace-mvp — Anonymous memory training (numbers, colors, cards), Out of scope (v2), Problem, Proposed solution, Success criteria

### Community 11 - "memorize.js"
Cohesion: 0.16
Nodes (18): HandlerFunc, Limits, handleConfig(), HandlerFunc, Limits, handleCheck(), handleCreate(), handleHealth() (+10 more)

### Community 12 - "recall.js"
Cohesion: 0.15
Nodes (12): 1. Goals / constraints, 2. Runtime view, 3. Code layout, 4. Layer responsibilities, 5.1 Create round, 5.2 Check round, 5. Flows, 6. Data (+4 more)

### Community 13 - "setup.js"
Cohesion: 0.46
Nodes (7): allowedAsset(), Context, HandlerFunc, resolveDir(), servePage(), serveRoot(), serveStatic()

### Community 15 - "config.js"
Cohesion: 0.60
Nodes (5): init(), leaveToRecall(), showError(), showSequence(), startCountdown()

### Community 16 - "deck.js"
Cohesion: 0.67
Nodes (5): answer(), bindActions(), mountBuilder(), refreshCheck(), submit()

### Community 17 - "storage.js"
Cohesion: 0.60
Nodes (5): applyConfig(), bindSliders(), bindStart(), bindTabs(), init()

### Community 26 - "Ponytail"
Cohesion: 0.22
Nodes (8): Boundaries, Intensity, Output, Persistence, Ponytail, Rules, The ladder, When NOT to be lazy

### Community 31 - "Context"
Cohesion: 0.50
Nodes (3): plugin, $schema, .opencode/plugins/graphify.js

## Knowledge Gaps
- **49 isolated node(s):** `$schema`, `.opencode/plugins/graphify.js`, `mempalace`, `Persistence`, `The ladder` (+44 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **14 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `DefaultLimits()` connect `DefaultLimits` to `Load`, `newMuxWith`, `Limits`?**
  _High betweenness centrality (0.135) - this node is a cross-community bridge._
- **Why does `Type` connect `Round` to `Load`, `Service`, `Limits`, `.Bind`, `memorize.js`?**
  _High betweenness centrality (0.121) - this node is a cross-community bridge._
- **Why does `Load()` connect `Load` to `main`, `DefaultLimits`?**
  _High betweenness centrality (0.092) - this node is a cross-community bridge._
- **Are the 19 inferred relationships involving `DefaultLimits()` (e.g. with `Load()` and `TestApiConfigDefaults()`) actually correct?**
  _`DefaultLimits()` has 19 INFERRED edges - model-reasoned connections that need verification._
- **Are the 9 inferred relationships involving `Load()` (e.g. with `main()` and `DefaultLimits()`) actually correct?**
  _`Load()` has 9 INFERRED edges - model-reasoned connections that need verification._
- **Are the 8 inferred relationships involving `NewMux()` (e.g. with `main()` and `handleConfig()`) actually correct?**
  _`NewMux()` has 8 INFERRED edges - model-reasoned connections that need verification._
- **Are the 5 inferred relationships involving `Type` (e.g. with `.Bind()` and `handleCreate()`) actually correct?**
  _`Type` has 5 INFERRED edges - model-reasoned connections that need verification._
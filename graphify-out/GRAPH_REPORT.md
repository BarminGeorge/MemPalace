# Graph Report - MemPalace  (2026-09-22)

## Corpus Check
- 56 files · ~15,948 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 283 nodes · 455 edges · 28 communities (20 shown, 8 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 68 edges (avg confidence: 0.79)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `6313bf49`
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
- core.js
- recall-cards.js
- recall-colors.js
- recall-numbers.js
- mempalace
- Ponytail
- graphify.js

## God Nodes (most connected - your core abstractions)
1. `DefaultLimits()` - 22 edges
2. `Load()` - 15 edges
3. `NewMux()` - 13 edges
4. `Round` - 13 edges
5. `newMuxWith()` - 13 edges
6. `Limits` - 12 edges
7. `Service` - 12 edges
8. `AGENTS.md — MemPalace` - 11 edges
9. `handleCreate()` - 9 edges
10. `applyEnv()` - 9 edges

## Surprising Connections (you probably didn't know these)
- `main()` --calls--> `NewMux()`  [INFERRED]
  cmd/server/main.go → internal/api/router.go
- `main()` --calls--> `Load()`  [INFERRED]
  cmd/server/main.go → internal/infra/config.go
- `main()` --calls--> `NewMemoryStore()`  [INFERRED]
  cmd/server/main.go → internal/infra/memory.go
- `newMuxWithLimits()` --calls--> `NewMux()`  [INFERRED]
  tests/integration/support_test.go → internal/api/router.go
- `TestDiff()` --calls--> `Diff()`  [INFERRED]
  tests/unit/domain/generator_test.go → internal/domain/generator.go

## Import Cycles
- None detected.

## Communities (28 total, 8 thin omitted)

### Community 0 - "Load"
Cohesion: 0.17
Nodes (25): Config, configFile, limitsFile, applyEnv(), env(), envDuration(), envInt(), envList() (+17 more)

### Community 1 - "newMuxWith"
Cohesion: 0.13
Nodes (22): fakeIDs, fakeRand, ResponseRecorder, T, TestApiConfigDefaults(), TestCustomLimitsEndToEnd(), doRequest(), Handler (+14 more)

### Community 2 - "Round"
Cohesion: 0.10
Nodes (13): Round, MemoryStore, Time, Duration, Time, NewMemoryStore(), Context, Duration (+5 more)

### Community 3 - "NewMux"
Cohesion: 0.16
Nodes (18): HandlerFunc, Limits, handleConfig(), HandlerFunc, Limits, handleCheck(), handleCreate(), handleHealth() (+10 more)

### Community 4 - "DefaultLimits"
Cohesion: 0.13
Nodes (26): fakeRand, DefaultLimits(), fakeIDs, fakeRand, T, TestLimitsSanitized(), TestValidateLength(), TestValidateMemorizeSec() (+18 more)

### Community 5 - "Service"
Cohesion: 0.24
Nodes (10): Rand, AllEqual(), Diff(), Limits, Time, New(), CheckResult, IDGen (+2 more)

### Community 6 - "round_service_test.go"
Cohesion: 0.17
Nodes (11): AGENTS.md — MemPalace, Commands, Config precedence, Conventions, Dependency rules (enforced by review), Do NOT do, graphify, Layout (+3 more)

### Community 7 - "Limits"
Cohesion: 0.12
Nodes (6): Type, Limits, joinList(), clamp(), Limits, Regexp

### Community 8 - "main"
Cohesion: 0.20
Nodes (9): Context, Pool, main(), runMigrations(), Context, Duration, Pool, StartJanitor() (+1 more)

### Community 9 - ".Bind"
Cohesion: 0.39
Nodes (5): CheckRequest, CreateRoundRequest, decodeStrict(), Context, Limits

### Community 10 - "serveStatic"
Cohesion: 0.46
Nodes (7): allowedAsset(), Context, HandlerFunc, resolveDir(), servePage(), serveRoot(), serveStatic()

### Community 11 - "memorize.js"
Cohesion: 0.60
Nodes (5): init(), leaveToRecall(), showError(), showSequence(), startCountdown()

### Community 12 - "recall.js"
Cohesion: 0.67
Nodes (5): answer(), bindActions(), mountBuilder(), refreshCheck(), submit()

### Community 13 - "setup.js"
Cohesion: 0.60
Nodes (5): applyConfig(), bindSliders(), bindStart(), bindTabs(), init()

### Community 26 - "Ponytail"
Cohesion: 0.22
Nodes (8): Boundaries, Intensity, Output, Persistence, Ponytail, Rules, The ladder, When NOT to be lazy

## Knowledge Gaps
- **18 isolated node(s):** `Persistence`, `The ladder`, `Rules`, `Output`, `Intensity` (+13 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **8 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `DefaultLimits()` connect `DefaultLimits` to `Load`, `newMuxWith`, `Limits`?**
  _High betweenness centrality (0.184) - this node is a cross-community bridge._
- **Why does `Type` connect `Limits` to `Load`, `.Bind`, `Round`, `NewMux`?**
  _High betweenness centrality (0.165) - this node is a cross-community bridge._
- **Why does `Load()` connect `Load` to `main`, `DefaultLimits`?**
  _High betweenness centrality (0.125) - this node is a cross-community bridge._
- **Are the 19 inferred relationships involving `DefaultLimits()` (e.g. with `Load()` and `TestApiConfigDefaults()`) actually correct?**
  _`DefaultLimits()` has 19 INFERRED edges - model-reasoned connections that need verification._
- **Are the 9 inferred relationships involving `Load()` (e.g. with `main()` and `DefaultLimits()`) actually correct?**
  _`Load()` has 9 INFERRED edges - model-reasoned connections that need verification._
- **Are the 8 inferred relationships involving `NewMux()` (e.g. with `main()` and `handleConfig()`) actually correct?**
  _`NewMux()` has 8 INFERRED edges - model-reasoned connections that need verification._
- **Are the 5 inferred relationships involving `Type` (e.g. with `.Bind()` and `.apply()`) actually correct?**
  _`Type` has 5 INFERRED edges - model-reasoned connections that need verification._
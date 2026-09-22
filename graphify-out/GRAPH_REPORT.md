# Graph Report - .  (2026-09-22)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 259 nodes · 434 edges · 26 communities (19 shown, 7 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 68 edges (avg confidence: 0.79)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `2a2bd0b0`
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

## God Nodes (most connected - your core abstractions)
1. `DefaultLimits()` - 22 edges
2. `Load()` - 15 edges
3. `NewMux()` - 13 edges
4. `Round` - 13 edges
5. `newMuxWith()` - 13 edges
6. `Limits` - 12 edges
7. `Service` - 12 edges
8. `handleCreate()` - 9 edges
9. `applyEnv()` - 9 edges
10. `MemoryStore` - 9 edges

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

## Communities (26 total, 7 thin omitted)

### Community 0 - "Load"
Cohesion: 0.17
Nodes (25): Config, configFile, limitsFile, applyEnv(), env(), envDuration(), envInt(), envList() (+17 more)

### Community 1 - "newMuxWith"
Cohesion: 0.13
Nodes (22): fakeIDs, fakeRand, ResponseRecorder, T, TestApiConfigDefaults(), TestCustomLimitsEndToEnd(), doRequest(), Handler (+14 more)

### Community 2 - "Round"
Cohesion: 0.10
Nodes (13): Round, Type, MemoryStore, Time, Duration, Time, NewMemoryStore(), Context (+5 more)

### Community 3 - "NewMux"
Cohesion: 0.16
Nodes (18): HandlerFunc, Limits, handleConfig(), HandlerFunc, Limits, handleCheck(), handleCreate(), handleHealth() (+10 more)

### Community 4 - "DefaultLimits"
Cohesion: 0.20
Nodes (17): fakeRand, DefaultLimits(), T, TestLimitsSanitized(), TestValidateLength(), TestValidateMemorizeSec(), TestValidateRoundParams(), TestValidateType() (+9 more)

### Community 5 - "Service"
Cohesion: 0.17
Nodes (12): Rand, AllEqual(), Diff(), Limits, joinList(), Limits, Time, New() (+4 more)

### Community 6 - "round_service_test.go"
Cohesion: 0.22
Nodes (10): fakeIDs, fakeRand, fakeStore, T, newFakeStore(), TestCheckRound_LengthMismatch(), TestCheckRound_NotFound(), TestCheckRound_SuccessAndDiff() (+2 more)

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

## Knowledge Gaps
- **1 isolated node(s):** `mempalace`
  These have ≤1 connection - possible missing edges or undocumented components.
- **7 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `DefaultLimits()` connect `DefaultLimits` to `Load`, `newMuxWith`, `round_service_test.go`, `Limits`?**
  _High betweenness centrality (0.219) - this node is a cross-community bridge._
- **Why does `Type` connect `Round` to `Load`, `NewMux`, `Service`, `Limits`, `.Bind`?**
  _High betweenness centrality (0.197) - this node is a cross-community bridge._
- **Why does `Load()` connect `Load` to `main`, `DefaultLimits`?**
  _High betweenness centrality (0.150) - this node is a cross-community bridge._
- **Are the 19 inferred relationships involving `DefaultLimits()` (e.g. with `Load()` and `TestApiConfigDefaults()`) actually correct?**
  _`DefaultLimits()` has 19 INFERRED edges - model-reasoned connections that need verification._
- **Are the 9 inferred relationships involving `Load()` (e.g. with `main()` and `DefaultLimits()`) actually correct?**
  _`Load()` has 9 INFERRED edges - model-reasoned connections that need verification._
- **Are the 8 inferred relationships involving `NewMux()` (e.g. with `main()` and `handleConfig()`) actually correct?**
  _`NewMux()` has 8 INFERRED edges - model-reasoned connections that need verification._
- **Are the 5 inferred relationships involving `Type` (e.g. with `.Bind()` and `.apply()`) actually correct?**
  _`Type` has 5 INFERRED edges - model-reasoned connections that need verification._
# Graph Report - MemPalace  (2026-09-29)

## Corpus Check
- 86 files · ~32,410 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 608 nodes · 1017 edges · 61 communities (45 shown, 16 thin omitted)
- Extraction: 87% EXTRACTED · 13% INFERRED · 0% AMBIGUOUS · INFERRED: 135 edges (avg confidence: 0.8)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `116474b9`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Load
- newMuxWith
- Round
- NewMux
- DefaultLimits
- Limits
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
- Design: mempalace-auth
- NewAuth
- SessionRepo
- Feature: mempalace-auth — OIDC-вход (Google + GitHub), сессии, конец анонимки
- Spec: auth
- tasks.md
- Spec: twelve-factor
- tasks.md
- SessionRepo
- .Bind
- Code comments rule (normative for this repo)
- Design: file-headers
- Docs: file-headers — Go package/symbol comments per Google norm
- Spec: code-comments
- tasks.md
- User
- MemoryStore
- Round
- RoundRepo
- MemPalace — Database (PostgreSQL 16)
- UserRepo
- TestProviderValidate

## God Nodes (most connected - your core abstractions)
1. `NewMux()` - 25 edges
2. `DefaultLimits()` - 25 edges
3. `Load()` - 20 edges
4. `MemoryStore` - 18 edges
5. `Config` - 16 edges
6. `AuthService` - 16 edges
7. `newAuthedSetup()` - 16 edges
8. `User` - 15 edges
9. `runServe()` - 13 edges
10. `Round` - 13 edges

## Surprising Connections (you probably didn't know these)
- `handleLogin()` --calls--> `NewState()`  [INFERRED]
  backend/internal/api/auth.go → backend/internal/infra/oauth/provider.go
- `handleLogin()` --calls--> `NewVerifier()`  [INFERRED]
  backend/internal/api/auth.go → backend/internal/infra/oauth/provider.go
- `main()` --calls--> `Load()`  [INFERRED]
  backend/cmd/server/main.go → backend/internal/infra/config.go
- `runServe()` --calls--> `NewSession()`  [INFERRED]
  backend/cmd/server/main.go → backend/internal/infra/postgres/session_pg.go
- `runServe()` --calls--> `NewUser()`  [INFERRED]
  backend/cmd/server/main.go → backend/internal/infra/postgres/user_pg.go

## Import Cycles
- None detected.

## Communities (61 total, 16 thin omitted)

### Community 0 - "Load"
Cohesion: 0.13
Nodes (31): applyEnv(), env(), envBool(), envDuration(), envInt(), envList(), Duration, Limits (+23 more)

### Community 1 - "newMuxWith"
Cohesion: 0.10
Nodes (39): T, TestConfigHasAuthProviders(), TestLoginDisabledProvider404(), TestMeAndLogout(), T, TestApiConfigDefaults(), TestCustomLimitsEndToEnd(), authed() (+31 more)

### Community 2 - "Round"
Cohesion: 0.13
Nodes (13): typeNames(), AllEqual(), Diff(), Limits, joinList(), Limits, Time, New() (+5 more)

### Community 3 - "NewMux"
Cohesion: 0.18
Nodes (10): API, Architecture, Data (PostgreSQL), Design: mempalace-mvp, Edge cases, Non-goals, Other, POST /api/rounds (+2 more)

### Community 4 - "DefaultLimits"
Cohesion: 0.13
Nodes (28): DefaultLimits(), T, TestLimitsSanitized(), TestValidateLength(), TestValidateMemorizeSec(), TestValidateRoundParams(), TestValidateType(), T (+20 more)

### Community 5 - "Limits"
Cohesion: 0.18
Nodes (5): clamp(), Limits, sanitizeDefault(), sanitizeRange(), Regexp

### Community 6 - "round_service_test.go"
Cohesion: 0.17
Nodes (11): AGENTS.md — MemPalace, Commands, Config precedence, Conventions, Dependency rules (enforced by review), Do NOT do, graphify, Layout (+3 more)

### Community 7 - "Limits"
Cohesion: 0.17
Nodes (5): Time, Mutex, Time, Session, fakeSessions

### Community 8 - "main"
Cohesion: 0.06
Nodes (46): awaitShutdown(), buildMux(), buildProviders(), Context, Duration, Handler, Logger, Pool (+38 more)

### Community 9 - ".Bind"
Cohesion: 0.20
Nodes (9): Admin processes (Ф12), Alternatives considered, Architecture (delta, слои не меняются), Backing services (Ф4) / Config (Ф3), Design: twelve-factor, Dev/prod parity (Ф10), Process model (Ф8), Risks (+1 more)

### Community 10 - "serveStatic"
Cohesion: 0.29
Nodes (6): Decisions log (grilling R1–R3), Feature: mempalace-mvp — Anonymous memory training (numbers, colors, cards), Out of scope (v2), Problem, Proposed solution, Success criteria

### Community 11 - "memorize.js"
Cohesion: 0.10
Nodes (38): AuthConfig, rateLimit, clearSessionCookie(), currentUser(), Context, Duration, HandlerFunc, Mutex (+30 more)

### Community 12 - "recall.js"
Cohesion: 0.14
Nodes (13): 0. Auth (mempalace-auth delta), 1. Goals / constraints, 2. Runtime view, 3. Code layout, 4. Layer responsibilities, 5.1 Create round, 5.2 Check round, 5. Flows (+5 more)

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

### Community 21 - "recall-numbers.js"
Cohesion: 0.60
Nodes (5): goToLogin(), goToSetup(), guardBfcache(), mountAuthBar(), requireAuth()

### Community 26 - "Ponytail"
Cohesion: 0.22
Nodes (8): Boundaries, Intensity, Output, Persistence, Ponytail, Rules, The ladder, When NOT to be lazy

### Community 31 - "Context"
Cohesion: 0.50
Nodes (3): plugin, $schema, .opencode/plugins/graphify.js

### Community 38 - "Design: mempalace-auth"
Cohesion: 0.13
Nodes (14): API, Architecture, Config / ops, Data (PostgreSQL), Design: mempalace-auth, Edge cases, GET /api/auth/callback/{provider}?code=&state=, GET /api/auth/login/{google|github} (+6 more)

### Community 39 - "NewAuth"
Cohesion: 0.17
Nodes (21): Context, DefaultSessionTTL(), Duration, Time, HashToken(), NewAuth(), newRawToken(), T (+13 more)

### Community 40 - "SessionRepo"
Cohesion: 0.29
Nodes (6): Decisions log (grilling R1–R2, frontier closed 2026-09-26), Feature: twelve-factor — привести MemPalace к 12 факторам, Out of scope, Problem, Proposed solution, Success criteria

### Community 41 - "Feature: mempalace-auth — OIDC-вход (Google + GitHub), сессии, конец анонимки"
Cohesion: 0.29
Nodes (6): Decisions log (grilling R1–R2), Feature: mempalace-auth — OIDC-вход (Google + GitHub), сессии, конец анонимки, Out of scope, Problem, Proposed solution, Success criteria

### Community 42 - "Spec: auth"
Cohesion: 0.50
Nodes (3): MUST, MUST NOT, Spec: auth

### Community 45 - "Spec: twelve-factor"
Cohesion: 0.50
Nodes (3): MUST, MUST NOT, Spec: twelve-factor

### Community 47 - "SessionRepo"
Cohesion: 0.36
Nodes (4): Pool, Time, NewSession(), SessionRepo

### Community 48 - ".Bind"
Cohesion: 0.39
Nodes (5): CheckRequest, CreateRoundRequest, decodeStrict(), Context, Limits

### Community 49 - "Code comments rule (normative for this repo)"
Cohesion: 0.29
Nodes (6): Code comments rule (normative for this repo), Enforcement, Examples, Norm (Google/Go, open sources), Placement (primary files), Rule

### Community 50 - "Design: file-headers"
Cohesion: 0.33
Nodes (5): Design: file-headers, Package comments (7, one per package, no new files), Rules file + pipeline hook, Symbol doc comments, Verification (no TDD — comments only, no behavior)

### Community 51 - "Docs: file-headers — Go package/symbol comments per Google norm"
Cohesion: 0.33
Nodes (5): Docs: file-headers — Go package/symbol comments per Google norm, Out of scope, Problem, Proposed solution, Success criteria

### Community 52 - "Spec: code-comments"
Cohesion: 0.50
Nodes (3): MUST, MUST NOT, Spec: code-comments

### Community 54 - "User"
Cohesion: 0.27
Nodes (4): providerNames(), Provider, User, fakeUsers

### Community 55 - "MemoryStore"
Cohesion: 0.24
Nodes (6): Duration, Mutex, Time, NewMemoryStore(), subKey(), MemoryStore

### Community 56 - "Round"
Cohesion: 0.22
Nodes (3): Time, Round, fakeStore

### Community 57 - "RoundRepo"
Cohesion: 0.36
Nodes (5): Context, Duration, Pool, New(), RoundRepo

### Community 58 - "MemPalace — Database (PostgreSQL 16)"
Cohesion: 0.25
Nodes (7): Caveats, Lifecycle / cleanup, MemPalace — Database (PostgreSQL 16), Overview, rounds, sessions, users

### Community 59 - "UserRepo"
Cohesion: 0.83
Nodes (3): Pool, NewUser(), UserRepo

### Community 60 - "TestProviderValidate"
Cohesion: 0.67
Nodes (3): T, TestProviderValidate(), TestSessionExpired()

## Knowledge Gaps
- **108 isolated node(s):** `$schema`, `.opencode/plugins/graphify.js`, `mempalace`, `Persistence`, `The ladder` (+103 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **16 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `DefaultLimits()` connect `DefaultLimits` to `Load`, `newMuxWith`, `Limits`?**
  _High betweenness centrality (0.093) - this node is a cross-community bridge._
- **Why does `Type` connect `Round` to `Load`, `Limits`, `memorize.js`, `.Bind`, `Round`?**
  _High betweenness centrality (0.084) - this node is a cross-community bridge._
- **Why does `NewMux()` connect `memorize.js` to `newMuxWith`, `Round`, `NewAuth`, `main`, `setup.js`?**
  _High betweenness centrality (0.080) - this node is a cross-community bridge._
- **Are the 16 inferred relationships involving `NewMux()` (e.g. with `buildMux()` and `handleCallback()`) actually correct?**
  _`NewMux()` has 16 INFERRED edges - model-reasoned connections that need verification._
- **Are the 22 inferred relationships involving `DefaultLimits()` (e.g. with `Load()` and `TestApiConfigDefaults()`) actually correct?**
  _`DefaultLimits()` has 22 INFERRED edges - model-reasoned connections that need verification._
- **Are the 14 inferred relationships involving `Load()` (e.g. with `main()` and `DefaultLimits()`) actually correct?**
  _`Load()` has 14 INFERRED edges - model-reasoned connections that need verification._
- **What connects `$schema`, `.opencode/plugins/graphify.js`, `mempalace` to the rest of the system?**
  _108 weakly-connected nodes found - possible documentation gaps or missing edges._
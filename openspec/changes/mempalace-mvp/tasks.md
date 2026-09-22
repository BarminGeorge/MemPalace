---
schema_version: 1
items:
  - title: "DB migrations + rounds repo (Go + PostgreSQL)"
    sync_state: pending
    depends_on: []
    parallel: false
    effort_hours: 4
  - title: "API POST /api/rounds (generate numbers/colors/cards)"
    sync_state: pending
    depends_on: ["DB migrations + rounds repo (Go + PostgreSQL)"]
    parallel: false
    effort_hours: 5
  - title: "API POST /api/rounds/{id}/check (strict 100% + diff)"
    sync_state: pending
    depends_on: ["API POST /api/rounds (generate numbers/colors/cards)"]
    parallel: false
    effort_hours: 4
  - title: "SPA setup + show phase (tabs, sliders, countdown, Ready)"
    sync_state: pending
    depends_on: ["API POST /api/rounds (generate numbers/colors/cards)"]
    parallel: true
    effort_hours: 6
  - title: "SPA recall + result (3 inputs, check, mismatch highlight, loop)"
    sync_state: pending
    depends_on: ["SPA setup + show phase (tabs, sliders, countdown, Ready)", "API POST /api/rounds/{id}/check (strict 100% + diff)"]
    parallel: false
    effort_hours: 8
  - title: "Static serving + healthz + TTL cleanup + minimal tests"
    sync_state: pending
    depends_on: ["SPA recall + result (3 inputs, check, mismatch highlight, loop)"]
    parallel: false
    effort_hours: 3
---

# Tasks

- [ ] DB migrations + rounds repo (Go + PostgreSQL)
- [ ] API POST /api/rounds (generate numbers/colors/cards)
- [ ] API POST /api/rounds/{id}/check (strict 100% + diff)
- [ ] SPA setup + show phase (tabs, sliders, countdown, Ready)
- [ ] SPA recall + result (3 inputs, check, mismatch highlight, loop)
- [ ] Static serving + healthz + TTL cleanup + minimal tests

---
schema_version: 1
items:
  - title: "Миграции users+sessions+rounds.user_id, закрыть mempalace-mvp"
    sync_state: pending
    depends_on: []
    parallel: false
    effort_hours: 3
  - title: "domain/user + service/auth (upsert/me/logout, owner-check) с фейками"
    sync_state: pending
    depends_on: ["Миграции users+sessions+rounds.user_id, закрыть mempalace-mvp"]
    parallel: false
    effort_hours: 5
  - title: "infra/postgres user+sessions + infra/oauth RP (google OIDC, github OAuth2)"
    sync_state: pending
    depends_on: ["domain/user + service/auth (upsert/me/logout, owner-check) с фейками"]
    parallel: false
    effort_hours: 6
  - title: "api auth routes+middleware + rounds за сессией (401/404 owner)"
    sync_state: pending
    depends_on: ["infra/postgres user+sessions + infra/oauth RP (google OIDC, github OAuth2)"]
    parallel: false
    effort_hours: 5
  - title: "login.html + guard + net.js credentials + шапка logout + config authProviders"
    sync_state: pending
    depends_on: ["api auth routes+middleware + rounds за сессией (401/404 owner)"]
    parallel: true
    effort_hours: 5
  - title: "config/env/session TTL/rate-limit + docs+architecture обновление"
    sync_state: pending
    depends_on: ["login.html + guard + net.js credentials + шапка logout + config authProviders"]
    parallel: false
    effort_hours: 3
---

# Tasks

- [ ] Миграции users+sessions+rounds.user_id, закрыть mempalace-mvp
- [ ] domain/user + service/auth (upsert/me/logout, owner-check) с фейками
- [ ] infra/postgres user+sessions + infra/oauth RP (google OIDC, github OAuth2)
- [ ] api auth routes+middleware + rounds за сессией (401/404 owner)
- [ ] login.html + guard + net.js credentials + шапка logout + config authProviders
- [ ] config/env/session TTL/rate-limit + docs+architecture обновление

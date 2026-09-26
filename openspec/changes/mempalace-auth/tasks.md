---
schema_version: 1
items:
  - title: "Миграции users+sessions+rounds.user_id, закрыть mempalace-mvp"
    sync_state: completed
    depends_on: []
    parallel: false
    effort_hours: 3
  - title: "domain/user + service/auth (upsert/me/logout, owner-check) с фейками"
    sync_state: completed
    depends_on: ["Миграции users+sessions+rounds.user_id, закрыть mempalace-mvp"]
    parallel: false
    effort_hours: 5
  - title: "infra/postgres user+sessions + infra/oauth RP (google OIDC, github OAuth2)"
    sync_state: completed
    depends_on: ["domain/user + service/auth (upsert/me/logout, owner-check) с фейками"]
    parallel: false
    effort_hours: 6
  - title: "api auth routes+middleware + rounds за сессией (401/404 owner)"
    sync_state: completed
    depends_on: ["infra/postgres user+sessions + infra/oauth RP (google OIDC, github OAuth2)"]
    parallel: false
    effort_hours: 5
  - title: "login.html + guard + net.js credentials + шапка logout + config authProviders"
    sync_state: completed
    depends_on: ["api auth routes+middleware + rounds за сессией (401/404 owner)"]
    parallel: true
    effort_hours: 5
  - title: "config/env/session TTL/rate-limit + docs+architecture обновление"
    sync_state: completed
    depends_on: ["login.html + guard + net.js credentials + шапка logout + config authProviders"]
    parallel: false
    effort_hours: 3
---

# Tasks

- [x] Миграции users+sessions+rounds.user_id, закрыть mempalace-mvp
- [x] domain/user + service/auth (upsert/me/logout, owner-check) с фейками
- [x] infra/postgres user+sessions + infra/oauth RP (google OIDC, github OAuth2)
- [x] api auth routes+middleware + rounds за сессией (401/404 owner)
- [x] login.html + guard + net.js credentials + шапка logout + config authProviders
- [x] config/env/session TTL/rate-limit + docs+architecture обновление

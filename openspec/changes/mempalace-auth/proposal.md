---
name: mempalace-auth
type: feature
status: shipped
schema_version: 1
---

# Feature: mempalace-auth — OIDC-вход (Google + GitHub), сессии, конец анонимки

## Problem

MVP был анонимным: любой открывал `setup.html`, `round_id` жил в памяти,
истории и привязки к человеку нет. Для истории/статистики (следующий чендж)
нужен пользователь. Писать свою криптографию/пароли с нуля не хотим —
нужен готовый лёгкий OIDC-вход через Google и GitHub с быстрым setup
на localhost без HTTPS-костылей.

## Proposed solution

Прямой OIDC Relying Party в Go-монолите, без новых контейнеров:

- `coreos/go-oidc/v3` (discovery + verify ID token, Google) +
  `golang.org/x/oauth2` (code exchange, PKCE S256, state/nonce).
- GitHub — OAuth2-only (нет ID token): `POST /login/oauth/access_token` →
  `GET /user` + `GET /user/emails`.
- Таблицы `users` (минимум, без паролей) + `sessions` (opaque, `sha256`
  в БД, raw только в `HttpOnly` куке). Никакого JWT-stateless.
- `rounds.user_id NOT NULL REFERENCES users(id)`; все `/api/rounds*`
  требуют сессии; чужая `id` → 404 как expired/checked.
- Вход — самая первая страница `login.html` (`Sign in with Google/GitHub`,
  302 на `/setup.html` после callback). Анонимный loop удаляется.
- Локалка: `http://localhost:8080/api/auth/callback/{google,github}`
  регистрируется у обоих провайдеров (Google разрешает `http://localhost`
  без HTTPS; GitHub — до 10 callback URI, loopback ок).

TinyAuth (`tinyauthapp/tinyauth:v5`) — запасной план-брокер
(один OIDC-клиент вместо двух), не входит в скоуп: потребовал бы HTTPS
issuer + volume `/data` + лишний контейнер ради той же пары кнопок.

## Success criteria

- Новый пользователь жмёт `Sign in with Google/GitHub` на 360px,
  проходит consent, попадает на Setup уже залогиненным.
- Повторный вход той же учётки не плодит `users` (upsert по
  `(provider, provider_sub)`), обновляет `last_login_at`.
- Без куки: `POST /api/rounds` → `401 {error: unauthorized}`,
  прямой заход на `setup.html` → редирект на `login.html`.
- `GET /api/auth/me` отдаёт `{id, provider, email, name, avatar_url}`.
- `POST /api/auth/logout` роняет сессию (повторный `me` → 401).
- Чужой `round_id` в `check` → 404. Второй `check` → 404 (как было).
- `go -C backend vet ./...` + `go test ./...` зелёные.

## Out of scope

- Пароли, email-verify/reset, TOTP/passkeys — отдельный чендж.
- Admin-CRUD пользователей, `attempts`, история/статистика/лидерборд —
  следующий чендж (там и будет CRUD).
- TinyAuth/forward-auth/Caddy-интеграция, Redis, JWT access/refresh,
  RBAC/роли, i18n.

## Decisions log (grilling R1–R2)

- Q1/Q8: прямой RP в Go вместо TinyAuth-брокера (0 контейнеров, быстрый localhost).
- Q2/Q13: CRUD откладывается в историю/статистику; сейчас только auth+users.
- Q3: без почты и паролей в этой спеке.
- Q4/Q12: opaque-сессии в PG (`sessions(token_hash, user_id, expires_at)`),
  кука `HttpOnly; Secure; SameSite=Lax`, TTL 7d / sliding 1d / absolute 30d.
- Q5/Q10/Q11: анонимку убираем; `login.html` первая; `rounds.user_id NOT NULL`;
  middleware `RequireSession`; API 401 + guard в `core.js`.
- Q6: localhost-редиректы регистрируются у Google/GitHub без HTTPS.
- Q7: `mempalace-mvp` закрываем (shipped), открываем `mempalace-auth`.
- Ресерч: Pocket ID отклонён (только passkey, нет Google/GitHub);
  Authentik/Keycloak/Logto — оверкилл; managed SaaS противоречит single-binary.

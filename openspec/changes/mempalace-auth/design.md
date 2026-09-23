# Design: mempalace-auth

## Architecture

```
[ Mobile browser 360px ] ⇄ [ Go gin :8080 ] ⇄ [ PostgreSQL 16 ]
  login.html → setup…        ├─ GET /api/auth/login/{p}     tables: users,
  (vanilla JS, no build)     ├─ GET /api/auth/callback/{p}         sessions,
                             ├─ POST /api/auth/logout              rounds(+user_id)
                             ├─ GET /api/auth/me
                             ├─ POST /api/rounds (auth only)
                             └─ POST /api/rounds/:id/check (owner)
                                         ↕ code+PKCE
                                   [Google OIDC] [GitHub OAuth2]
```

- Слои как были: `api → service → domain`, `service → infra` только через
  порты из `service`. Новое: `domain/user.go` (чистые типы+валидация),
  `service/auth_service.go` (upsert/login/session), порты
  `UserStore{Upsert, GetByID}`, `SessionStore{Create, Get, Delete}`,
  `infra/postgres/{user_pg,sessions_pg}.go`, `api/{auth_handlers,auth_middleware}.go`.
- `domain` — stdlib only. Никаких `go-oidc`/`oauth2` типов в `domain`/`service`;
  обмен кода и verify живут в `infra/oauth/` (адаптер за интерфейсом
  `service.OAuthProvider{AuthURL, Exchange}`), так `service` тестируется
  с фейком без сети.
- Google — OIDC (`openid profile email`, verify `iss/aud/exp/nonce`);
  GitHub — OAuth2 (`read:user user:email`, `GET /user`, `GET /user/emails`,
  берём primary verified email, иначе 401 без создания юзера).
- Анти-takeover: линковка только по `(provider, provider_sub)`.
  Совпадение email у другого провайдера новую связь не создаёт —
  это два разных `users` ряда (слияние — в будущем, отдельным ченджем).
  `email_verified=false` у Google → отказ.

## API

### GET /api/auth/login/{google|github}

302 на провайдера (`state`+`nonce`+PKCE S256, `state` в одноразовой
HttpOnly куке 10 мин + server-side запись для replay-защиты).
Неизвестный provider → 404.

### GET /api/auth/callback/{provider}?code=&state=

Проверяет state/nonce/PKCE, забирает профиль, `users.Upsert`,
`Sessions.Create`, ставит сессионную куку, 302 на `/setup.html`.
Ошибка/несовпадение → 302 на `/login.html?error=auth_failed`
(без деталей — anti-enumeration).

### GET /api/auth/me (auth)

`200 {id, provider, email, name, avatar_url}`. Без куки → 401.

### POST /api/auth/logout (auth)

Удаляет сессию, чистит куку, `200 {ok:true}`.

### POST /api/rounds / POST /api/rounds/:id/check (auth, owner)

Как в MVP + `RequireSession`: user из контекста → `service.CreateRound(userID, …)`.
`CheckRound(userID, id, answer)`: чужой/expired/checked → 404.
Ответы/коды MVP без изменений, плюс `401 {error: unauthorized}`.

### Other

- `GET /healthz`, `GET /api/config` — без изменений (config публичный,
  секретов не отдаёт). Закрывать `/api/config` не стали (фронт строит
  слайдеры до логина? нет — после логина; оставляем публичным ради простоты).
- Сессионная кука: имя `mp_session`, `HttpOnly`, `Secure` (в prod;
  `Secure=false` разрешён только при `ENV=dev` на localhost),
  `SameSite=Lax`, `Path=/`, TTL 7d / sliding 1d / absolute 30d.

## Data (PostgreSQL)

```sql
CREATE TABLE users (
  id UUID PRIMARY KEY,
  provider TEXT NOT NULL CHECK (provider IN ('google','github')),
  provider_sub TEXT NOT NULL,
  email TEXT NOT NULL,
  name TEXT NOT NULL DEFAULT '',
  avatar_url TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_login_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (provider, provider_sub)
);
CREATE TABLE sessions (
  token_hash TEXT PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ NOT NULL,
  absolute_expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX ON sessions (user_id, expires_at);
ALTER TABLE rounds ADD COLUMN user_id UUID REFERENCES users(id);
-- backfill для dev: DELETE FROM rounds прежде чем ставить NOT NULL,
-- в проде MVP данных нет: сразу NOT NULL.
ALTER TABLE rounds ALTER COLUMN user_id SET NOT NULL;
CREATE INDEX ON rounds (user_id, created_at);
-- janitor: + DELETE FROM sessions WHERE expires_at < now();
```

Миграции: `0002_users.sql`, `0003_sessions_rounds_owner.sql`
(старый `0002_*_placeholder.sql` удаляется/заменяется — он был comment-only).
`password_hash` колонки нет по решению Q9.

## UI (mobile-first, EN, minimal)

- Новая `login.html` — первая страница: заголовок MemPalace,
  две кнопки `[ Continue with Google ] [ Continue with GitHub ]`,
  `?error=auth_failed` → строка `Sign-in failed, try again`.
  Залогиненного (`/api/auth/me` 200) сразу 302 на `/setup.html`.
- Guard в `js/core.js`: на каждой странице кроме `login.html`
  `GET /me` → 401 перекидывает на `login.html`. `Cache-Control: no-store`
  как было.
- Шапка Setup (и остальных): `avatar + name + [Logout]`; Logout →
  `POST /logout` → `login.html`, чистим `sessionStorage` как было.
- Остальной flow Setup → Memorize → Recall → Result без изменений,
  только все `fetch` шлют куку (`credentials: same-origin` в `net.js`).
- Refresh = как было (sessionStorage handoff теряется), но сессия
  переживает refresh — пользователь остаётся залогиненным, начинает
  новый раунд с Setup.

## Config / ops

Новые env (плюс в `.env.example`, дефолты — пусто = провайдер выключен,
кнопка на логине прячется):

```
GOOGLE_CLIENT_ID / GOOGLE_CLIENT_SECRET
GITHUB_CLIENT_ID / GITHUB_CLIENT_SECRET
OAUTH_BASE_URL (e.g. http://localhost:8080)
SESSION_SECRET (≥32B, required; без него сервер не стартует)
SESSION_TTL=168h / SESSION_SLIDING=24h / SESSION_ABSOLUTE=720h
ENV=dev|prod (в dev кука Secure=false для http://localhost)
```

Плохие значения → warn в stderr + fallback/выключение провайдера,
как принято в `infra/config.go`. `GET /api/config` отдаёт только
`{authProviders: ["google","github"]}`-флаги, секретов нет.

## Edge cases

- Повторный callback с тем же `code` → single-use → `login.html?error`.
- GitHub без verified primary email → отказ без создания юзера.
- Два провайдера с одинаковым email → два `users` ряда, без слияния.
- `SESSION_SECRET` < 32B или пуст → fatal на старте.
- Провайдер выключен (нет ID/Secret) → `/login/{p}` 404, кнопки нет.
- Rate-limit на `/login/*` и `/callback/*` (простой in-memory per-IP,
  30/мин) — без Redis в скоупе.
- Clock-skew verify ID token: ±2 мин.

## Non-goals

См. proposal § Out of scope. Явно: никакого `password_hash`,
никаких `attempts`/истории, никакого TinyAuth-контейнера в compose.

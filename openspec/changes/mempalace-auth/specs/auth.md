# Spec: auth

## MUST

- `GET /api/auth/login/google` отвечает 302 на `accounts.google.com`
  с `client_id`, `redirect_uri={OAUTH_BASE_URL}/api/auth/callback/google`,
  `scope=openid profile email`, `code_challenge=S256`, `state`, `nonce`.
- `GET /api/auth/login/github` отвечает 302 на `github.com/login/oauth/authorize`
  с `scope=read:user user:email`, `code_challenge=S256`, `state`
  (без `nonce` — у GitHub нет ID token).
- Неизвестный provider (`/login/apple`) → `404 {error: not found}`.
- `GET /api/auth/callback/{provider}` при валидных `code+state`:
  создаёт/обновляет `users` по `(provider, provider_sub)`, создаёт сессию,
  ставит куку `mp_session`, отвечает 302 на `/setup.html`.
- Невалидный `state`/повторный `code`/ошибка провайдера →
  302 на `/login.html?error=auth_failed` без деталей.
- `GET /api/auth/me` с валидной кукой → 200 с
  `{id, provider, email, name, avatar_url}`; без куки/протухшая → 401.
- `POST /api/auth/logout` удаляет сессию из БД, чистит куку,
  следующий `GET /me` → 401.
- `POST /api/rounds` и `POST /api/rounds/{id}/check` без куки → 401.
- `CheckRound` чужого `round_id` → 404 (как expired/checked).
- Повторный вход тем же `(provider, provider_sub)` не создаёт второй ряд
  `users`; обновляет `last_login_at`.
- GitHub-профиль без verified primary email → отказ (302 `auth_failed`),
  ряд `users` не создаётся.
- Одинаковый email у google и github → два разных ряда, без слияния.
- Сессия хранится как `sha256(raw)` в `sessions.token_hash`; raw в БД
  отсутствует. Кука `HttpOnly; SameSite=Lax; Path=/`
  (`Secure` в prod, в `ENV=dev` разрешён `Secure=false`).
- Протухшая сессия (`expires_at < now`) → 401 + удаление ряда.
- `SESSION_SECRET` короче 32 байт или пуст → сервер не стартует (fatal).
- Провайдер без `CLIENT_ID/SECRET` считается выключенным:
  `/login/{p}` → 404, кнопка на `login.html` скрыта,
  `GET /api/config` не включает его в `authProviders`.
- `login.html` — entrypoint: неаутентифицированный на `setup.html` →
  редирект на `login.html`; аутентифицированный на `login.html` →
  редирект на `setup.html`.

## MUST NOT

- Не хранить пароли/`password_hash` и не отдавать email-verify/reset
  в этом чендже.
- Не создавать `attempts`/историю/статистику и не отдавать CRUD
  (`GET /admin/users`, списки юзеров) — это следующий чендж.
- Не принимать `rounds` без `user_id`; не отдавать чужой раунд
  (никакого 403-различения — всегда 404, как в MVP с expired).
- Не класть секреты (`CLIENT_SECRET`, `SESSION_SECRET`) в `/api/config`,
  логи (`slog` только method/path/ms/status) или фронт-JS.
- Не доверять `email` без `email_verified` (Google) как ключу линковки.
- Не добавлять контейнеры (TinyAuth/Redis) в `deploy/docker-compose.yml`.

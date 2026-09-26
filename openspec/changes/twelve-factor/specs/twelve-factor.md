# Spec: twelve-factor

## MUST

- Prod-конфиг из env — источник истины: любой ключ `appsettings.json`
  перекрывается одноимённым UPPER_SNAKE env; секреты (`SESSION_SECRET`,
  `GOOGLE/GITHUB_CLIENT_SECRET`, `DATABASE_URL`) в файле отсутствуют.
- `ENV=prod` без `DATABASE_URL` → сервер не стартует (fail fast,
  понятная ошибка в stderr, ненулевой exit). `SESSION_SECRET < 32 байт` →
  по-прежнему fatal (как сейчас).
- Прод-запуск без live-мутации релиза: изменение `appsettings.json`
  на хосте после `docker build` не меняет поведение уже собранного
  prod-релиза (live-mount убран из prod-пути; dev-override — отдельным
  механизмом, см. гриллинг).
- Релиз неизменяем и идентифицируем: образ содержит `VERSION`
  (ldflags, fallback `dev`); API отдаёт версию
  (`GET /api/version → {version}` или поле в `/healthz` — решит гриллинг);
  compose тегирует образ `${VERSION:-dev}`.
- Миграции — one-off процесс тем же образом и env:
  `docker compose run --rm app ./server migrate` применяет
  `0001..0003` из `MIGRATIONS_DIR` с таймаутом; старт `app`
  зависит от успешного `migrate` (`depends_on: completed`).
- Старт web по умолчанию не выполняет DDL-миграции
  (или только при dev-флаге — решит гриллинг).
- SIGTERM/SIGINT → graceful shutdown: in-flight `POST /api/rounds*`
  завершаются в пределах `SHUTDOWN_TIMEOUT` (default 10s, env),
  janitor-контекст отменяется, процесс выходит 0; уже закоммиченные
  раунды/сессии в PG не теряются.
- Stateless web: при `DATABASE_URL` set всё состояние (rounds, users,
  sessions) только в PG; перезапуск `app` без потери данных;
  N реплик `app` обслуживают трафик без sticky sessions.
- `MemoryStore` используется только тестами (`tests/unit`, `tests/integration`);
  prod/dev-путь `cmd/server` его не выбирает по пустому `DATABASE_URL`
  (кроме явного офлайн-режима, если гриллинг его оставит).
- `/healthz` остаётся DB-ping readiness (`200 {"ok":true}` + версия,
  если гриллинг выберет расширение вместо `/api/version`).
- `PORT` из env определяет bind (`:PORT`); дефолт 8080; EXPOSE документирует.
- Логи — только stdout/stderr (`slog`, одна строка на запрос
  method/path/status/ms); записи в файлы и управления лог-файлами
  у приложения нет.
- Зависимости воспроизводимы: `go.mod`+`go.sum` закоммичены,
  сборка через `go mod download && go mod verify`; базовые образы
  пинятся (`GO_VERSION`, `ALPINE_VERSION`).
- Один репозиторий — одно приложение; `.env` (секреты) в git отсутствует
  (gitignored, только `.env.example`).

## MUST NOT

- Не монтировать `../backend/appsettings.json` live в prod-`app`
  (мутация релиза на стадии run).
- Не собирать релиз на проде (`go run`/`go build` на сервере вместо образа).
- Не выполнять DDL из старта web по умолчанию (нарушение Ф5/Ф12).
- Не хранить состояние раундов/сессий в RAM или на локальном диске `app`
  при работе с PG; не писать логи в файлы внутри контейнера.
- Не добавлять новые контейнеры (worker/Redis/Vault), ORM, event bus,
  K8s-манифесты, CI-пайплайн в этом чендже.
- Не класть секреты в образ, `appsettings.json`, `/api/config`,
  `/api/version`, логи или фронт-JS.
- Не менять слои (`api → service → domain`): shutdown и migrate —
  `cmd` + `infra`; бизнес-правила — только `domain.Limits`.
- Не применять `0002_*`-плейсхолдер v2 и не добавлять users-таблицы
  сверх уже существующих миграций `0001..0003`.

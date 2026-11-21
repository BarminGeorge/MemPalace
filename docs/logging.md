# MemPalace — Логирование

Стек: приложение пишет JSON в stdout → Kubernetes складывает это в файлы →
агент на каждой ноде отправляет всё в VictoriaLogs → смотрим через браузер.

## Архитектура

```mermaid
flowchart LR
    APP["Go app<br/>(slog JSON → stdout)"] --> KUBELET["kubelet<br/>/var/log/pods"]
    KUBELET --> AGENT["victoria-logs-collector<br/>(DaemonSet, по поду на ноду)"]
    AGENT -- "remoteWrite :9428" --> VLS[("VictoriaLogs single-node<br/>retention 7d, PVC 5Gi")]
    VLS --> UI["браузер<br/>logs.mempalace.local"]
```

весь стек логирования — отдельно в `logging`. Падение/пересоздание приложения
логи не трогает: они уже уехали в хранилище.

## Жизнь одной строки лога

```mermaid
sequenceDiagram
    participant App as Go app (stdout)
    participant Node as /var/log/pods на ноде
    participant Agent as collector (vlagent)
    participant VLS as VictoriaLogs
    participant You as Вы (UI)
    App->>Node: {"timestamp":...,"level":"info","message":"...","service.name":"mempalace"}
    Node->>Agent: чтение новых строк (tail)
    Agent->>VLS: remoteWrite → vls-victoria-logs-single-server:9428
    You->>VLS: запрос (LogsQL) через logs.mempalace.local
    VLS-->>You: строки логов
```

Что важно: формат строки задаёт приложение (`backend/internal/infra/logging/log.go` —
ключи `timestamp/level/message` + `service.name`), всё остальное (сбор, хранение,
поиск) — задача стека в кластере.

## Логи приложения: формат, уровни, где пишутся

Куда: только stdout, одна JSON-строка на событие. Логгер собирается в
`internal/app/logger.go` (`newLoggerTo` → `logging.JSONHandler` + тег
`"service.name": "mempalace"`, ставится как `slog.Default()`). Уровень-фильтр
не настроен — действует дефолт slog, то есть пишутся `info` и выше, `debug`
отсекается (его и нет в прод-коде).

Формат строки (`backend/internal/infra/logging/log.go` — переименованные дефолтные
ключи slog):

```json
{"timestamp":"2026-10-13T12:00:01.123456789Z","level":"info","message":"request","service.name":"mempalace","method":"POST","path":"/api/rounds","controller":"rounds.create","status":200,"ms":12}
```

- `timestamp` — UTC, RFC3339Nano; `level` — lowercase (`info/warn/error`);
  `message` — короткое имя события; дальше — атрибуты события.
- Всегда есть `service.name: mempalace` — по нему фильтровать в UI.

```mermaid
flowchart TB
    subgraph APP["Приложение (stdout)"]
        direction LR
        LIFE["lifecycle<br/>старт/стоп"] --- REQ["requestLogger<br/>1 строка на запрос"] --- OPS["операционные<br/>janitor/panic"]
    end
    APP --> VLS[("VictoriaLogs")]
```

Что пишется, по уровням:

- **info** — штатная жизнь: `config loaded` (`source`), `migrations applied`,
  `using postgres store`, `listening` (`port`), `janitor cleanup`
  (`deleted`, `sessions`), каждый успешный запрос (`message: request`, 2xx).
- **warn** — деградация без падения: `config warning` (`detail` — какое значение
  откатилось на дефолт), `google OIDC disabled: discovery failed` (`err`),
  отклонённый OAuth-вход (`auth flow failed`, `reason` — `provider_disabled`,
  `invalid_state`, `flow_expired`, `provider_rejected`, `profile_rejected`),
  каждый клиентский сбой (`message: request`, 4xx).
- **error** — требует действий: `invalid runtime config`, `db connect failed`,
  `migrations failed`, `SESSION_SECRET must be at least 32 bytes`,
  `server failed`, `graceful shutdown failed`, `janitor cleanup failed`
  (`err`), `janitor sessions cleanup failed`, `auth flow failed` с
  инфраструктурной причиной (`provider_unavailable`, `login_failed`),
  `storage constraint violation` (`constraint`, `err`), `panic`
  (`method`, `path`, `controller`, `panic`), каждый серверный сбой
  (`message: request`, 5xx).

Запросы (`backend/internal/api/middleware/middleware.go`, `RequestLogger`):

- Один JSON на запрос: `method`, `path`, `controller`, `status`, `ms`
  (длительность), плюс `user_id`, если есть сессия, и `reason`, если сервис
  отличил причину 404 (для раунда: `missing`/`expired`/`checked`/`foreign`),
  при этом клиент по-прежнему видит один `round not found or expired`.
- `controller` — корзина по маршруту: `rounds.create`, `rounds.check`,
  `auth.login`, `auth.callback`, `auth.me`, `auth.logout`, `config.get`,
  всё остальное — `static`.
- Тихие пробы не пишутся вообще: `/healthz`, `/livez`, `/readyz`, `/api/version`
  (`skipLog`).
- Уровень по статусу: 2xx → info, 4xx → warn, 5xx → error.
- Паники gin превращаются в `error`-строку `panic` (со стеком) и JSON-ответ
  500 `{"error":"internal error"}` (`recoveryLogger`), в stderr ничего не
  печатается.

Чего в логах **никогда нет** (специально): сами последовательности
(`display`/`expected`/`answer`), токены сессий, OAuth-коды. Поэтому логи
безопасно отдавать в общее хранилище.

Примеры запросов в UI (LogsQL):

- всё приложение: `{service.name="mempalace"}`
- только ошибки: `{service.name="mempalace", level="error"}`
- медленные проверки раундов: `{controller="rounds.check"} AND ms:>500`
- запросы конкретного пользователя: `{user_id="..."}`

## Файлы и команды

```mermaid
flowchart TB
    subgraph CMD["make logs-up"]
        direction TB
        N["deploy/k8s/logging/namespace.yaml<br/>создаёт ns logging"]
        V["deploy/k8s/logging/vls-values.yaml<br/>retention 7d, PVC 5Gi"]
        C["deploy/k8s/logging/collector-values.yaml<br/>куда слать: VLS :9428"]
        I["deploy/k8s/logging/ingress.yaml<br/>хост logs.mempalace.local"]
    end
    N --> VLS_SVC[("VictoriaLogs<br/>helm: vm/victoria-logs-single")]
    V --> VLS_SVC
    C --> AGT["Collector<br/>helm: vm/victoria-logs-collector"]
    I --> VLS_SVC
```

| Файл | Зачем | Что будет без него |
|---|---|---|
| `namespace.yaml` | Отдельный неймспейс `logging` | Пришлось бы класть всё в неймспейс приложения |
| `vls-values.yaml` | retention 7д + диск 5Gi (не дефолты чарта) | Дефолтное хранение, риск потерять логи при рестарте пода |
| `collector-values.yaml` | Адрес хранилища (`remoteWrite.url`) | Агенту некуда отправлять — обязательный параметр |
| `ingress.yaml` | Доступ к UI из браузера | Только `kubectl port-forward` (см. ниже) |

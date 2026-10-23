# MemPalace — Метрики

Работают технические метрики приложения, бизнес-метрики доменной области
(см. § «Бизнес-метрики») и `postgres_exporter`.

Модель — **pull**: приложение само ничего не отправляет, его скрапит vmagent.

```mermaid
flowchart LR
    subgraph APP["Pod app"]
        A["HTTP :8080"]
        M["/metrics :9090"]
        A -.->|тот же процесс| M
    end
    subgraph PG["Pod postgres"]
        P[("PostgreSQL :5432")]
        E["postgres_exporter :9187"]
        E --> P
    end
    subgraph MON["monitoring"]
        VMA["vmagent"]
        VMS[("VictoriaMetrics")]
        UI["Grafana / VMUI"]
    end
    VMA -->|scrape| M
    VMA -->|scrape| E
    VMA -->|remote write| VMS
    UI -->|MetricsQL| VMS
```

Приложение остаётся stateless: метрики живут в процессе и в VictoriaMetrics,
а не в PostgreSQL.

## Как приложение собирает метрики

`prometheus/client_golang` — стандартная in-process библиотека. Внешний
экспортер не подходит: он не видит события внутри приложения.

Код: `backend/internal/infra/metrics` (registry + handler),
`backend/internal/api/middleware/middleware.go`,
`backend/internal/app/serve.go` (второй listener).

```mermaid
flowchart LR
    RT["Go runtime + process<br/>collectors"] --> REG["prometheus.Registry"]
    HTTP["Gin middleware"] --> REG
    BIZ["service layer"] -->|"RoundCreated / RoundChecked / LoginAttempt"| IF["Metrics interface"]
    IF --> PROM["Prometheus adapter"]
    PROM -.-> REG
    REG --> H["promhttp<br/>/metrics :9090"]
```

Что регистрируется в `metrics.New()`:

| Метрика | Тип | Labels |
|---|---|---|
| `go_*` | GoCollector | — |
| `process_*` | ProcessCollector | — |
| `mempalace_http_requests_total` | counter | `method`, `route`, `status` |
| `mempalace_http_request_duration_seconds` | histogram | `method`, `route`, `status` |
| `mempalace_http_requests_in_flight` | gauge | — |

Плюс бизнес-метрики из таблицы § «Бизнес-метрики» — они регистрируются в
том же `metrics.New()` и отдаются тем же `/metrics`.

Registry отдельный, не `prometheus.DefaultRegisterer`: тесты не конфликтуют
регистрациями, состав метрик задан явно.

## Бизнес-метрики

Цель — видеть продукт, а не только транспорт: сколько тренировок начинают,
как часто угадывают, сколько времени тратят, насколько точны и сколько
авторизаций проходит. Метрики считаются в `service` (там, где живёт
бизнес-операция), а не в HTTP-обработчиках.

### Каталог

| Метрика | Тип | Labels | Бизнес-смысл | Точка записи |
|---|---|---|---|---|
| `mempalace_rounds_created_total` | counter | `type` | Начатые тренировки — успешно созданные раунды | `rounds.Service.CreateRound` после `Save` |
| `mempalace_round_checks_total` | counter | `type`, `result` (`success`/`failure`) | Завершённые проверки; `failure` — валидный, но неверный ответ | `rounds.Service.CheckRound` после `MarkChecked` |
| `mempalace_round_check_duration_seconds` | histogram | `type` | Время от создания раунда до проверки (Show + Recall) | `CheckRound`: `s.now() - round.CreatedAt` |
| `mempalace_round_accuracy_ratio` | histogram | `type` | Доля верных позиций в ответе, `[0..1]` | `CheckRound`: `correct / len(diff)` |
| `mempalace_auth_logins_total` | counter | `provider`, `result` (`success`/`failure`) | Входы после принятия OAuth-профиля | `auth.AuthService.Login` |

Бакеты:

- duration — `1, 2, 5, 10, 15, 30, 60, 120, 300` секунд (покрывает
  `memorize_sec` + неограниченный Recall);
- accuracy — `prometheus.LinearBuckets(0, 0.1, 11)` → `0, 0.1, …, 1.0`.

Кардинальность ограничена доменными значениями: `type` — 3, `result` — 2,
`provider` — 2 (+ `unknown`). Итого меньше 30 серий. `user_id`, `round_id`
и e-mail в labels не попадают (кардинальность + PII).

### Что именно считаем

- Только **завершённые** операции: `created` — после успешного `INSERT`,
  `checked` — после успешного `UPDATE`. Ошибки валидации, 400/401/404/503
  в бизнес-метрики не попадают — их видно в `mempalace_http_*` и логах.
  Иначе ретраи и сканеры раздували бы «начатые тренировки».
- `failure` — это валидный ответ, не совпавший с эталоном. `expired`,
  `foreign`, `checked` — не ошибка ответа, а отсутствие операции: не
  считаются ни в `success`, ни в `failure`.
- `duration` считается по часам сервиса (`s.now()`), а не по `now()` из
  `MarkChecked`: результат воспроизводим в тестах, расхождение — миллисекунды.
- `login failure` — профиль отклонён (`ErrAuthFailed`) либо не удалось
  создать пользователя/сессию. Сбои OAuth до вызова `Login` (state, exchange)
  остаются в логах и HTTP-метриках; отдельная метрика — в § «Расширение».

### Слои и проводка

Правило зависимостей сохраняется: `service` не импортирует Prometheus.
Порт объявлен рядом с use-case, адаптер — в `infra/metrics`, проводка — в
`app/serve.go`.

```mermaid
flowchart LR
    S["service/rounds<br/>service/auth"] -->|"узкий интерфейс Metrics"| A["infra/metrics<br/>Prometheus adapter"]
    A --> R["prometheus.Registry"]
    W["app/serve.go<br/>composition root"] -->|"New(..., appMetrics)"| S
    W --> A
```

Порты:

```go
// service/rounds
type Metrics interface {
    RoundCreated(typ game.Type)
    RoundChecked(typ game.Type, success bool, seconds, accuracy float64)
}

// service/auth
type Metrics interface {
    LoginAttempt(provider identity.Provider, success bool)
}
```

`nil` допустим: конструктор подставляет no-op реализацию, поэтому unit-тесты
могут не знать о метриках.

Адаптер (`infra/metrics`):

```go
func (m *Metrics) RoundCreated(typ game.Type) {
    m.roundsCreated.WithLabelValues(string(typ)).Inc()
}

func (m *Metrics) RoundChecked(typ game.Type, success bool, seconds, accuracy float64) {
    result := "failure"
    if success {
        result = "success"
    }
    m.roundChecks.WithLabelValues(string(typ), result).Inc()
    m.roundDuration.WithLabelValues(string(typ)).Observe(seconds)
    m.roundAccuracy.WithLabelValues(string(typ)).Observe(accuracy)
}

func (m *Metrics) LoginAttempt(p identity.Provider, success bool) {
    provider := string(p)
    if p.Validate() != nil {
        provider = "unknown"
    }
    result := "failure"
    if success {
        result = "success"
    }
    m.authLogins.WithLabelValues(provider, result).Inc()
}
```

Точки записи в сервисах:

```go
// rounds.Service.CreateRound — после успешного Save
s.metrics.RoundCreated(typ)

// rounds.Service.CheckRound — после успешного MarkChecked
correct := 0
for _, ok := range diff {
    if ok {
        correct++
    }
}
s.metrics.RoundChecked(round.Type, result.Success,
    s.now().Sub(round.CreatedAt).Seconds(),
    float64(correct)/float64(len(diff)))

// auth.AuthService.Login — один defer на все ветки
func (a *AuthService) Login(...) (user identity.User, raw string, err error) {
    defer func() { a.metrics.LoginAttempt(profile.Provider, err == nil) }()
    // ...
}
```

`app/serve.go` создаёт `appMetrics := metrics.New()` **до** сервисов и
передаёт его в `roundsvc.New(...)` и `authsvc.New(...)`; тот же объект
уходит в `api.Deps.Metrics` для HTTP-middleware. Один registry — один
`/metrics`, без дублей и второго listener.

### PromQL: что показываем в Grafana

```promql
# темп начатых тренировок по типам
sum by (type) (rate(mempalace_rounds_created_total[5m]))

# доля дошедших до проверки (отвал между Show и Check)
sum(rate(mempalace_round_checks_total[1h]))
  / sum(rate(mempalace_rounds_created_total[1h]))

# success rate и средняя точность по типам
sum by (type) (rate(mempalace_round_checks_total{result="success"}[1h]))
  / sum by (type) (rate(mempalace_round_checks_total[1h]))

sum by (type) (rate(mempalace_round_accuracy_ratio_sum[1h]))
  / sum by (type) (rate(mempalace_round_accuracy_ratio_count[1h]))

# p95 времени до ответа
histogram_quantile(0.95,
  sum by (le, type) (rate(mempalace_round_check_duration_seconds_bucket[5m])))

# доля неуспешных логинов по провайдерам
sum by (provider) (rate(mempalace_auth_logins_total{result="failure"}[1h]))
  / sum by (provider) (rate(mempalace_auth_logins_total[1h]))
```

Панели дашборда: «Тренировки» (created/check rate), «Качество» (success
rate + avg accuracy), «Скорость» (p95 duration), «Авторизация» (logins по
провайдерам и result).

### Тесты (TDD)

1. **Red** — unit-тест сервиса с fake-метриками: `CreateRound` вызвал
   `RoundCreated` с нужным типом; `CheckRound` передал success/failure,
   длительность и точность; при ошибке `Save`/`MarkChecked` записи нет.
2. **Green** — порт + no-op + вызовы в сервисе.
3. **Refactor** — адаптер в `infra/metrics`; тест адаптера через
   `prometheus/testutil` (`ToFloat64`, `CollectAndCompare`) проверяет полное
   имя (`mempalace_rounds_created_total`), labels и границы бакетов.
4. Проводка покрывается существующими тестами `app`/интеграционными: сервис
   с `nil` метриками обязан работать как раньше.

### Осознанные ограничения

- Счётчики сбрасываются при рестарте пода — в запросах используем `rate` /
  `increase`, а не абсолютные значения.
- Нет gauge «активные сессии»: в multi-replica он бы расходился, а честный
  вариант — custom collector с `SELECT count(*) FROM sessions` (нагрузка на
  PG). Добавим только при реальной потребности.
- Нет `user_id` в labels: active users считаем через PG/логи, не через
  кардинальный Prometheus.
- HTTP-метрики не подменяют бизнес-метрики: 302 на `/api/auth/callback`
  ничего не говорит о том, создалась ли сессия.

### Расширение

- `mempalace_auth_oauth_failures_total{provider,stage}` на HTTP-крае
  (`state`, `exchange`, `provider_disabled`) — если понадобится видеть
  отказы до `Login`; порт тогда объявляется в `api/auth`, адаптер тот же.
- `mempalace_rounds_abandoned_total` — janitor удаляет истёкшие
  непроверенные раунды через `DELETE ... RETURNING`, счётчик добавляется.
- Гистограмма `mempalace_round_memorize_seconds` не нужна: `memorize_sec`
  задаётся клиентом и уже виден в `rounds_created_total`, а фактическое
  время до проверки даёт duration.

## Путь одного HTTP-запроса

```mermaid
sequenceDiagram
    participant C as client
    participant G as Gin engine
    participant MW as metricsMiddleware
    participant A as handler
    participant R as Registry

    C->>G: request
    G->>MW: c.Next()
    MW->>R: in_flight++
    MW->>A: handler
    A-->>MW: status, duration
    MW->>R: requests_total++, duration.observe, in_flight--
    G-->>C: response
```

Middleware стоит первым в цепочке (`router.go:39`), поэтому считает и 404, и
panic-recovery. Route берётся из `c.FullPath()` — шаблон Gin
(`/api/rounds/:id/check`), иначе каждый UUID создавал бы новый ряд. Для
несовпавших путей route = `static`.

## Границы слоёв

`api` зависит не от Prometheus, а от узкого интерфейса:

```go
type HTTPMetrics interface {
    RequestStarted()
    RequestFinished(method, route, status string, seconds float64)
}
```

Реализация — `infra/metrics`. Направление зависимостей
`api → service → domain` сохраняется. Бизнес-метрики устроены так же:
интерфейсы `rounds.Metrics` / `auth.Metrics` в `service`, Prometheus-адаптер
в `infra/metrics` (см. § «Бизнес-метрики»).

## Отдельный порт

`/metrics` слушает `METRICS_PORT` (по умолчанию `9090`) — свой `http.Server`
в `serve.go:52`. В Service и Ingress этот порт не входит, поэтому наружу
через `mempalace.local` не публикуется; доступ ограничен сетью кластера и
авторизация не нужна.

`METRICS_PORT` обязан отличаться от `PORT` — иначе приложение падает на
валидации конфигурации (`app/logger.go:27`).

OpenMetrics включается `EnableOpenMetrics: true` в `promhttp`: vmagent
получает OpenMetrics, если попросил, иначе обычный Prometheus-текст.

## Service discovery

Аннотации ставятся в **pod template**, не в metadata Deployment:

```yaml
spec:
  template:
    metadata:
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "9090"   # postgres: 9187
        prometheus.io/path: "/metrics"
```

```mermaid
flowchart TB
    D["Deployment / StatefulSet<br/>pod template"] --> P["Pod metadata<br/>prometheus.io/*"]
    P --> S["VMPodScrape<br/>relabel"]
    S --> T["target podIP:port"]
    T --> G["GET /metrics"]
```

Одних аннотаций мало: нужен `VMPodScrape`, который фильтрует по
`scrape="true"`, берёт порт и путь из аннотаций, и `VMAgent`, который этот
объект выбирает. Используется pod-based discovery, потому что `9187` не
входит в Service `postgres` и `VMServiceScrape` его не найдёт.

Манифесты: `deploy/k8s/monitoring/vmpodscrape.yaml`, установка —
`make metrics-up` (Helm-чарт `victoria-metrics-k8s-stack`, namespace
`MONITORING_NS`).

## PostgreSQL

`postgres_exporter` — sidecar в поде PostgreSQL
(`deploy/k8s/base/postgres-statefulset.yaml`), ходит на `localhost:5432` и
отдаёт `pg_*`: `pg_up`, `pg_stat_database_*`, `pg_stat_activity_count`,
`pg_locks_count`, `pg_database_size_bytes`.

Подключение задаётся `DATA_SOURCE_URI/USER/PASS`, а не `DATA_SOURCE_NAME` —
чтобы не кодировать спецсимволы пароля в URL. Для production лучше отдельный
пользователь с ролью `pg_monitor`.
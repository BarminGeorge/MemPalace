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
| `mempalace_auth_logins_total` | counter | `provider`, `result` (`success`/`failure`) | Результаты попыток OAuth-входа | `auth.AuthService.Login`; ошибки до `Login` — в `api/auth` |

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
- `login failure` — профиль отклонён (`ErrAuthFailed`), не удалось создать
  пользователя/сессию, либо OAuth-вход завершился ошибкой до вызова `Login`
  (провайдер отключён, неверный state, истёкший flow, ошибка exchange).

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

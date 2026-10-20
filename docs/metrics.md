# MemPalace — Метрики

Сейчас работают технические метрики приложения и `postgres_exporter`.
Бизнес-метрики — следующий шаг.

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
    BIZ["service layer"] -.->|"позже"| IF["Metrics interface"]
    IF -.-> PROM["Prometheus adapter"]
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

Registry отдельный, не `prometheus.DefaultRegisterer`: тесты не конфликтуют
регистрациями, состав метрик задан явно.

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
`api → service → domain` сохраняется. Бизнес-метрики появятся так же:
интерфейс в `service`, Prometheus-адаптер в `infra/metrics`.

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
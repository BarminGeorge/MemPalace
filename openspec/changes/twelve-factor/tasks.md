---
schema_version: 1
items:
  - title: "Ф3 config: env-истина prod, убрать live-mount appsettings из prod-пути"
    sync_state: pending
    depends_on: []
    parallel: false
    effort_hours: 2
  - title: "Ф4/Ф6/Ф10 parity: compose PG как канон, memory только для тестов"
    sync_state: pending
    depends_on: ["Ф3 config: env-истина prod, убрать live-mount appsettings из prod-пути"]
    parallel: false
    effort_hours: 3
  - title: "Ф5 release: VERSION ldflags + /api/version + теги образов"
    sync_state: pending
    depends_on: ["Ф4/Ф6/Ф10 parity: compose PG как канон, memory только для тестов"]
    parallel: true
    effort_hours: 2
  - title: "Ф12 admin: server migrate one-off + compose migrate-сервис"
    sync_state: pending
    depends_on: ["Ф4/Ф6/Ф10 parity: compose PG как канон, memory только для тестов"]
    parallel: false
    effort_hours: 3
  - title: "Ф9 disposability: graceful shutdown SIGTERM + janitor cancel"
    sync_state: pending
    depends_on: ["Ф12 admin: server migrate one-off + compose migrate-сервис"]
    parallel: false
    effort_hours: 3
  - title: "Ф8 processes + доки: модель web-only, JANITOR_ENABLED, architecture/docs"
    sync_state: pending
    depends_on: ["Ф9 disposability: graceful shutdown SIGTERM + janitor cancel", "Ф5 release: VERSION ldflags + /api/version + теги образов"]
    parallel: false
    effort_hours: 2
---

# Tasks

- [ ] Ф3 config: env-истина prod, убрать live-mount appsettings из prod-пути
- [ ] Ф4/Ф6/Ф10 parity: compose PG как канон, memory только для тестов
- [ ] Ф5 release: VERSION ldflags + /api/version + теги образов
- [ ] Ф12 admin: server migrate one-off + compose migrate-сервис
- [ ] Ф9 disposability: graceful shutdown SIGTERM + janitor cancel
- [ ] Ф8 processes + доки: модель web-only, JANITOR_ENABLED, architecture/docs

Гриллинг R1–R2 закрыт 2026-09-26 (все рекомендации приняты):
G1 нарушения+доки, G2 override-файл, G3 memory только тесты,
G4 server migrate без авто, G5 /api/version, G6 10s+флаг,
R2-Q1 one-shot, R2-Q2 compose+ошибка, R2-Q3 architecture+env+override.
Frontier пуст — чендж готов к аппруву, код после аппрува (TDD по слайсам).

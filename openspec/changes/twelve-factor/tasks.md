---
schema_version: 1
items:
  - title: "Ф3 config: env-истина prod, убрать live-mount appsettings из prod-пути"
    sync_state: completed
    depends_on: []
    parallel: false
    effort_hours: 2
  - title: "Ф4/Ф6/Ф10 parity: compose PG как канон, memory только для тестов"
    sync_state: completed
    depends_on: ["Ф3 config: env-истина prod, убрать live-mount appsettings из prod-пути"]
    parallel: false
    effort_hours: 3
  - title: "Ф5 release: VERSION ldflags + /api/version + теги образов"
    sync_state: completed
    depends_on: ["Ф4/Ф6/Ф10 parity: compose PG как канон, memory только для тестов"]
    parallel: true
    effort_hours: 2
  - title: "Ф12 admin: server migrate one-off + compose migrate-сервис"
    sync_state: completed
    depends_on: ["Ф4/Ф6/Ф10 parity: compose PG как канон, memory только для тестов"]
    parallel: false
    effort_hours: 3
  - title: "Ф9 disposability: graceful shutdown SIGTERM + janitor cancel"
    sync_state: completed
    depends_on: ["Ф12 admin: server migrate one-off + compose migrate-сервис"]
    parallel: false
    effort_hours: 3
  - title: "Ф8 processes + доки: модель web-only, JANITOR_ENABLED, architecture/docs"
    sync_state: completed
    depends_on: ["Ф9 disposability: graceful shutdown SIGTERM + janitor cancel", "Ф5 release: VERSION ldflags + /api/version + теги образов"]
    parallel: false
    effort_hours: 2
---

# Tasks

- [x] Ф3 config: env-истина prod, убрать live-mount appsettings из prod-пути
- [x] Ф4/Ф6/Ф10 parity: compose PG как канон, memory только для тестов
- [x] Ф5 release: VERSION ldflags + /api/version + теги образов
- [x] Ф12 admin: server migrate one-off + compose migrate-сервис
- [x] Ф9 disposability: graceful shutdown SIGTERM + janitor cancel
- [x] Ф8 processes + доки: модель web-only, JANITOR_ENABLED, architecture/docs

Гриллинг R1–R2 закрыт 2026-09-26 (все рекомендации приняты):
G1 нарушения+доки, G2 override-файл, G3 memory только тесты,
G4 server migrate без авто, G5 /api/version, G6 10s+флаг,
R2-Q1 one-shot, R2-Q2 compose+ошибка, R2-Q3 architecture+env+override.
Frontier пуст — чендж готов к аппруву, код после аппрува (TDD по слайсам).

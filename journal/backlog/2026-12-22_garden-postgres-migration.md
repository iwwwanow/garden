---
status: open
topics: [garden, server, sqlite, postgres]
---
# 2026-12-22 — garden: будущий переезд SQLite → Postgres

Первый деплой — SQLite (`/srv/garden/data/garden.db`) из-за нехватки RAM на `ru-timeweb` (доступно ~490 MiB). Переезд на Postgres — отдельной задачей, когда появится ресурс: `nl-timeweb` (свободнее), апгрейд VPS или managed Timeweb. SQL изолирован в `apps/server/internal/infrastructure/repositories/` за портами `application/repositories` — замена БД не задевает application. При переезде: миграции переписать/портировать (SQLite-типы → Postgres), бэкап переключить с `backup_source_sqlite` на `pg_dump`/cron, перенести данные. См. `journal/plans/2026-12-20_garden-web-server-deploy.md` (решения), `apps/server/AGENTS.md` (отступление Temporary storage).

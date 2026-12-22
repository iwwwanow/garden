---
status: done
topics: [garden, server, circle]
---
# 2026-12-20 — Ревизия circle и server

Закрыто 2026-12-21/22: сервер перенесён с `origin/feat/web-client` на SQLite (профиль `service`), блокеры закрыты (`APP_ENV` fail-closed, транзакции Plant/Share/Tick, идемпотентный тик с догоном дней, единый UTC, `/healthz`, redaction), добавлены недостающие эндпоинты и миграция `00005`; клиент переписан на React + Kumo. `origin/feat/server = 17560b31` и `origin/feat/web-client = 70b74e3c` оставлены без изменений; `master` влит fast-forward, релиз `v1.0.0`, затем `v1.0.1`/`v1.0.2`. См. `journal/diary/2026-12-21_circle-react-kumo-deploy.md`, `journal/diary/2026-12-22_garden-deploy-and-starter-seed.md`.

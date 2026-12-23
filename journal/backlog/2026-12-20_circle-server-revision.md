---
status: open
topics: [garden, server, circle]
---
# 2026-12-20 — Ревизия circle и server

Спецификации и реализация server/circle лежат только на не влитых ветках `origin/feat/server` и `origin/feat/web-client` (обе есть на remote `origin`); в `master` под `apps/server.cube` и `apps/client.circle` — только скелеты. Сервер покрывает ~85–90% спецификации фазы 1, но имеет блокеры: `APP_ENV=development` по умолчанию открывает `/api/dev/token` и `/api/dev/reset`, а `Plant`/`Share`/`Tick` работают без транзакций, тик не идемпотентен. Клиент circle — прототип: `app.css` пуст, дизайн-система не применена, `svelte-check` падает, часть действий — заглушки. Отдельно нужно решить конфликт стека: ветка сделана на SvelteKit + pnpm, а `journal/planning.md` требует Svelte + Vite + Bun. Заниматься позже; ветки на remote должны остаться.

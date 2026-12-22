---
status: open
topics: [garden, circle, tma, ssr, playwright, feed, sphere]
---
# 2026-12-21 — circle: отложенные TMA SDK, SSR, Playwright, Feed и 3D

Владелец 2026-12-21 подтвердил, что эти пункты вне работы по плану `journal/plans/2026-12-20_garden-web-server-deploy.md` (React + Kumo клиент, сервер на SQLite, CI/CD и деплой) и возвращается к ним позже. Feed — зарезервированный в `docs/ui-spec.md` раздел `/feed` (лента событий/активности): не реализуется до появления backend-поддержки, таб оставлен в бэклоге. SSR — серверный рендер публичных страниц (пометки `/leaderboard` и `/auth` в `docs/ui-spec.md`); в текущей работе клиент — SPA/CSR (JWT в localStorage), так что это отдельная задача. Playwright e2e — сквозные браузерные тесты клиента; сейчас есть только unit-тесты, typecheck, lint и сборка. TMA SDK — Telegram Mini App SDK и новая авторизация (passkeys/Telegram, включая вход/привязку `telegram_id`) выделены в мастер-план `journal/plans/2026-12-22.master.circle-kumo-telegram-auth.md` (решения владельца 2026-12-22: `@telegram-apps/sdk@3.11.8` + `@telegram-apps/sdk-react@3.3.9`, passkey-first + Telegram Mini App/Login OIDC); 3D-клиент — отдельный трек `apps/sphere` на raylib. Каждый пункт заводится отдельной задачей при возврате.

Статус на 2026-12-22: прод задеплоен (`https://circle.garden.iwwwanow.ru`, `v1.1.0`), отложенные пункты остаются в силе; TMA SDK и новая авторизация вынесены в мастер-план.

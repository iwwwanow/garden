# Planning — Garden of the Goddess of Flowers

> Логика игры: `docs/game-logic.md`  
> UI-спецификация: `docs/ui-spec.md`  
> План React + Kumo, SQLite, CI/CD и деплоя: `journal/plans/2026-12-20_garden-web-server-deploy.md` (done)  
> Дневники: `journal/diary/2026-12-21_circle-react-kumo-deploy.md`, `journal/diary/2026-12-22_garden-deploy-and-starter-seed.md`, `journal/diary/2026-12-22_garden-openapi-phases2-5.md`  
> 3D клиент tech validation: `journal/plans/2026-04-23_3d-client-phase-0.md`

---

## Фаза 0 — Инфраструктура ✅

- [x] `apps/server/` — Go 1.26.2, chi v5, `modernc.org/sqlite`, goose v3 (embedded-миграции `00001`–`00005`)
- [x] `apps/circle/` — React 19 + `@cloudflare/kumo` 2.22.0 + Tailwind v4 + Vite 8 SPA, Bun, точные пины
- [x] `apps/sphere/` — отдельный трек (C++23 + raylib, см. `journal/plans/2026-12-15_cpp-gpu-track.md`)
- [x] `docker-compose.yml` — dev-стек server (air) + circle (Vite), SQLite в `./apps/server/data`
- [x] `.env.example` — `APP_ENV`, `HOST`, `PORT`, `DB_PATH`, `JWT_SECRET`
- [x] `Makefile` — `dev`, `server`, `circle`, `typecheck`, `lint`, `test`, `build`, `image-*`
- [x] `Dockerfile` — стадии `test`, `server-runtime`, `circle-runtime` (два образа: `garden-server`, `garden-circle`)

---

## Фаза 1 — Go-сервер ✅

**Цель:** полностью рабочий REST API на SQLite, слои профиля `service`, тесты и curl-smoke.

- [x] Структура: `cmd/server`, `internal/{domain,application/{ports,repositories,use-cases,shared},infrastructure/{db,repositories,adapters,presentation,shared},composition}`, `config/config.go`, `assets/flowers/` (`go:embed`)
- [x] SQLite (`modernc.org/sqlite` v1.64.0, `CGO_ENABLED=0`), WAL, `busy_timeout=5000`, `foreign_keys=ON`, `SetMaxOpenConns(1)`; миграции goose на старте из embedded-ФС
- [x] Закрытые блокеры: `APP_ENV` fail-closed (dev-роуты только в development), `JWT_SECRET` обязателен, транзакции Plant/Share/Tick, идемпотентный тик с догоном дней, единый UTC (`clock` порт), `/healthz`, slog с redaction, graceful shutdown
- [x] Новые фичи API (миграция `00005`): `GET /api/herbarium/:id`, `PATCH /api/herbarium/:id/visibility`, `dried_at`, `is_hidden`, `total_fd`; `POST /api/flowers/:id/request-watering` (антиспам 1/сутки); `POST /api/seeds/request`; `GET /api/leaderboard?tab=fd|streak|seeds`; 6 типов уведомлений
- [x] Стартовое семя: при регистрации выдаётся 1 семя rose (flower_id=1) в той же транзакции — новый пользователь может посадить цветок в production без dev-роутов
- [x] Тесты: юнит-тесты use-cases, репозиториев на реальной SQLite, HTTP-интеграция production/development (`go vet`, `go test ./...` — зелёные)
- [x] Статика цветов сжата (`daisy` 171K, `rose` 57K, `tulip` 141K), отдаётся `/flowers/*`
- [x] `docs/game-logic.md`, `docs/curl-tests.md` обновлены

---

## Фаза 2 — Web-клиент ✅

**Цель:** рабочий web-SPA по `docs/ui-spec.md`.

**Стек:** React 19.3.1 + `@cloudflare/kumo` 2.22.0 + Tailwind 4.3.5 + Vite 8.4.4 + react-router 8.5.5 + TypeScript 6.0.3, Bun.

### Экраны (10, все реализованы)

- [x] `/auth` — регистрация / вход
- [x] `/home`, `/garden/:id` — Hero 100vh, посадить/полить, семена preview, гербарий preview
- [x] `/seeds`, `/seeds/:id` — семена, посадить, поделиться, «Запросить семена»
- [x] `/flower/:id` — живой цветок, полив, «Запросить полив», даты, `total_fd`
- [x] `/herbarium`, `/herbarium/:id` — витрина, «Скрытые», «Скрыть/Выставить», «Умер» из `dried_at`
- [x] `/leaderboard` — табы `FD` | `Дней подряд` | `Семена`, подсветка себя
- [x] `/profile` — профиль, редактирование имени, выход, версия `APP_VERSION`
- [x] `/notifications` — лента, непрочитанные, отметить прочитанными, тексты 6 типов
- [x] BottomNav 101px, дефолты Kumo (токены/компоненты), Kumo granular imports
- [x] DevPanel только в dev-сборке (`+24h` tick, пользователи, seeds, reset)

### Dev-панель и тесты

- [x] `bun run typecheck`, `bun run lint`, `bun run test` (28 тестов), `bun run build` — зелёные
- [x] Исправлена клиентская ошибка на `/home` (`TypeError: e is not iterable` в `GardenMapper.split`): сервер отдаёт `[]` для пустых списков, клиент валидирует ответы zod-схемами (`v1.1.0`, `journal/diary/2026-12-22_garden-openapi-phases2-5.md`)
- [ ] TMA SDK, SSR, Playwright e2e, Feed — отложено (`journal/backlog/2026-12-21_circle-deferred-items.md`)
- [ ] Support React/Go в `@iwwwanow/eslint-config`/плейбуке — заметка в `iwwwanow_architecture/docs/backlog/2026-12-22_react-go-lint-support.md`
- [ ] Circle: переезд на Kumo (`kumo-ui.com`, дефолты Kumo), Telegram SDK и новая авторизация (passkey-first + Telegram) — мастер-план: `journal/plans/2026-12-22.master.circle-kumo-telegram-auth.md` (3 крупных пункта; решения владельца 2026-12-22 влиты; план пункта 1: `journal/plans/2026-12-22_circle-kumo-migration.md`; сервер — отдельный трек; план пункта 2: journal/plans/2026-12-22_circle-telegram-sdk.md)
- [x] Circle: дизайн-полировка UI (палитра/тема, типографика, сетка и отступы, иконки Phosphor, BottomNav, правила кнопок/переходов) — мастер-план: `journal/plans/2026-12-24.master.circle-design-polish.md` (2 крупных пункта; пункт 1 — дизайн-фундамент с утверждением владельцем; пункт 2 — миграция 11 страниц; выполнено 2026-12-25: `journal/backlog/2026-12-25_circle-design-foundation-run.md`, `journal/backlog/2026-12-25_circle-design-pages-run.md`)

---

## Фаза 3 — 3D-клиент (singleplayer)

**Цель:** нативный клиент для своей фермы.

**Стек:** C++23 + raylib 6.2; UI — RmlUi (RML/RCSS, C++17, MIT, адаптер `Rml::RenderInterface` → `rlgl`), решение 2026-12-24 — `journal/backlog/2026-12-24_sphere-ui-platform.md`

- [x] Sphere: мастер-план `journal/plans/2026-12-20.master.sphere-raylib-game.md` — пункты 1–12 закрыты, мастер-план выполнен; пункт 13 (native CI/CD, установщики и публикация) перенесён в бэклог решением владельца 2026-12-25 (`journal/backlog/2026-12-24_sphere-native-cicd-installers.md`). Пункты 10–11: `journal/backlog/2026-12-24_sphere-context-menu-close.md`, `journal/backlog/2026-12-24_sphere-textures-lighting-close.md`; 2026-12-25 растровые текстуры заменены плоскими гранями и общей 6-тоновой палитрой uiu (подтверждена и согласована владельцем) — `journal/diary/2026-12-25_sphere-gnome-flat-palette.md`

---

## CI/CD и деплой ✅

- [x] GitHub Actions `.github/workflows/release.yml`: `test` на любую ветку, semantic-release на `master`, сборка и публикация двух образов GHCR (`garden-server`, `garden-circle`)
- [x] Релизы: `v1.0.0` (первый), `v1.0.1` (фикс `cap_net_bind_service` в circle-образе), `v1.0.2` (стартовое семя rose), `v1.0.3` (внутренний Caddy матчит любой Host + `bind 127.0.0.1`), `v1.1.0` (OpenAPI 3.0, TS-типы и zod-валидация клиента, `[]` вместо `null` для пустых списков)
- [x] Инфраструктура `iwwwanow_infrastructure`: DNS `circle.garden.iwwwanow.ru` → `ru-timeweb` (`tofu apply`), Caddy-маршрутизация, стек `garden` (теги в compose, SOPS `JWT_SECRET`, `/srv/garden/data` uid 1000), doco-cd, Renovate (автомерж обновлений образов), путь бэкапа SQLite в `backup_source_sqlite`; текущие теги в `compose.yml` — `1.1.0` (коммит `c54fbb6`)
- [x] Прод-деплой: `https://circle.garden.iwwwanow.ru` — API-smoke пройден, dev-роуты 404, `/healthz` ok, данные и сессия переживают рестарт, откат тегов на 1.0.1 и возврат проверены, бэкап-архив с согласованным снимком `garden.db` и восстановление проверены; HTML/JS/CSS отдаются; smoke `v1.1.0` проверяет тела ответов (`/healthz`, `/`, `/home`) и `flowers: []` у нового пользователя
- [x] Документация: `CLAUDE.md`, `README.md`, `docs/*`, журнал, статусы бэклога, план
- [ ] Будущий переезд SQLite → Postgres — отдельный бэклог (`journal/backlog/2026-12-22_garden-postgres-migration.md`)
- [x] OpenAPI-контракт Go-сервера (swag v1.16.6 + swagger2openapi) и типизация/валидация клиента (openapi-typescript + zod 4.6.5) — план: `journal/plans/2026-12-22_garden-openapi-typing-2.md` (done), дневник: `journal/diary/2026-12-22_garden-openapi-phases2-5.md`

---

## Текущий приоритет

- [ ] Серверный мультиплеер и WebSocket (WS-основа, единый общий сад, минимальные клиенты circle и sphere, логика подключения и просадки FPS) — мастер-план: `journal/plans/2026-12-25.master.server-multiplayer.md` (4 пункта; решения владельца 2026-12-25 влиты); пункт 1: `journal/plans/2026-12-25_server-multiplayer-ws.md`

```
✅ Фаза 0 → ✅ Фаза 1 (Go-сервер, SQLite) → ✅ Фаза 2 (React + Kumo SPA) → 🔄 Фаза 3 (3D, отдельный трек)
```

---

## Личный трек — C++ и GPU

Старт с простых примитивов на C++, чтобы познакомиться с платформой; стек `sphere` может быть пересмотрен ближе к делу.

План: `journal/plans/2026-12-15_cpp-gpu-track.md`  
Бэклог: `journal/backlog/2026-12-15_cpp-gpu-track.md`

# Planning — Garden of the Goddess of Flowers

> Логика игры: `docs/game-logic.md`  
> 3D клиент tech validation: `journal/plans/2026-04-23_3d-client-phase-0.md`

---

## Фаза 0 — Инфраструктура ✅

**Цель:** все три сервиса запускаются локально одной командой.

- [x] Удалить старый `server/` (Node/Express/Drizzle)
- [x] Удалить старый `client/` (React/Svelte — всё)
- [x] Создать `apps/server.cube/` — Go 1.26.2, chi v5.2.5, pgx v5.9.2, goose v3.27.0, golang-jwt v5.3.1
- [x] Создать `apps/client.circle/` (2D, переименован из `apps/client/`) — Svelte + TypeScript + Bun (по аналогии с `xtc-toaster`), переезд со скелета SvelteKit/pnpm впереди
- [x] Создать `apps/client.sphere/` (3D, переименован из `apps/client-3d/`) — Zig 0.16.0 stub, компилируется; стек будет пересмотр
- [x] `docker-compose.yml` — postgres:17.9, golang:1.26.2, node:22.16.0-alpine
- [x] Hot-reload: Go → `air v1.62.0`; Svelte → Vite HMR
- [x] `.env.example` — DATABASE_URL, JWT_SECRET, PORT, POSTGRES_*
- [x] `Makefile` — `make dev`, `make server`, `make circle`, `make migrate-up/down`
- [x] Миграция `00001_init.sql` — все таблицы схемы

---

## Фаза 1 — Go-сервер

**Цель:** полностью рабочий REST API, покрытый тестами, проверенный curl-ами.

### 1.1 Основа

- [x] Структура: `cmd/server/`, `internal/handler/`, `internal/service/`, `internal/repo/`, `internal/model/`, `config/`, `migrations/`
- [x] HTTP-роутер: chi v5.2.5
- [x] PostgreSQL: pgx v5.9.2 (без ORM, сырые запросы)
- [x] Миграции: goose v3.27.0, SQL-файлы в `migrations/`
- [x] Конфиг: `config/config.go`, читает из `.env` / env vars
- [ ] DB-пул: инициализация `pgxpool` в `main.go`, передача в handlers
- [ ] JWT middleware: `internal/middleware/auth.go`

### 1.2 Схема БД ✅

Реализована в `migrations/00001_init.sql`:
- `users`, `flowers`, `user_flowers`, `waterings`, `seeds`, `notifications`

### 1.3 Эндпоинты

| Метод | Путь                     | Реализован | Тесты |
|-------|--------------------------|-----------|-------|
| POST  | /api/auth/register       | [ ]       | [ ]   |
| POST  | /api/auth/login          | [ ]       | [ ]   |
| GET   | /api/me                  | [ ]       | [ ]   |
| POST  | /api/flowers/:id/water   | [ ]       | [ ]   |
| GET   | /api/flowers/user/:id    | [ ]       | [ ]   |
| POST  | /api/flowers/plant       | [ ]       | [ ]   |
| GET   | /api/leaderboard         | [ ]       | [ ]   |
| GET   | /api/seeds               | [ ]       | [ ]   |
| POST  | /api/seeds/share         | [ ]       | [ ]   |
| GET   | /api/notifications       | [ ]       | [ ]   |

### 1.4 Dev-эндпоинты (только при `APP_ENV=development`)

| Метод | Путь           | Описание                                      |
|-------|----------------|-----------------------------------------------|
| POST  | /api/dev/tick  | Запустить ежедневный тик вручную (+24h)        |
| GET   | /api/dev/users | Список всех пользователей для смены профиля   |

### 1.5 Бизнес-логика

- [ ] Репозиторный слой (`internal/repo/`) — CRUD для каждой таблицы
- [ ] Сервисный слой (`internal/service/`) — бизнес-правила, изолирован от БД
- [ ] Ежедневный тик: cron-планировщик, проверка поливов, начисление FD, семена, уведомления
- [ ] Лимит 64 активных цветков на пользователя
- [ ] Один полив на цветок в день от одного пользователя (UNIQUE constraint + проверка)

### 1.6 Тестирование

- [ ] Unit-тесты сервисного слоя (моки репозитория через интерфейсы)
- [ ] Integration-тесты с реальной БД (`testcontainers-go`)
- [ ] `docs/curl-tests.md` — сценарий: регистрация → логин → посадить → полить → лидерборд

---

## Фаза 2 — Web-клиент

**Цель:** полностью рабочий web-app / TMA.

**Стек:** Svelte + TypeScript + Bun + ui-kit (`iwwwanow.github.io/ui-kit/`), по аналогии с `xtc-toaster`

**UI-kit:** компоненты из кита — основа. Недостающие добавлять консистентно (токены, стиль, поведение).

### Dev-панель (только в dev-режиме)

Плавающее окно поверх интерфейса для тестирования:
- [ ] Перемещается по экрану (drag), сворачивается
- [ ] `+24h` — сдвигает серверное время на сутки вперёд (вызывает ежедневный тик вручную)
- [ ] `Change user` — переключение между тестовыми профилями без выхода/входа
- [ ] Рендерится только в dev-сборке Vite (не попадает в prod-сборку)

### Задачи

- [x] Scaffold SvelteKit, adapter-node, vite proxy `/api → localhost:8080`
- [ ] Перевести `apps/client.circle/` на Svelte + Vite + Bun (без SvelteKit)
- [ ] Подключить ui-kit
- [ ] `src/lib/api.ts` — типизированный fetch-wrapper с JWT
- [ ] TMA: `@twa-dev/sdk`, опциональная привязка Telegram
- [ ] Dev-панель (`src/lib/components/DevPanel.svelte`)

### Экраны

- [ ] Auth — регистрация / вход
- [ ] Home — свои цветки, полив, день/FD
- [ ] Garden — профиль друга, полить чужой цветок
- [ ] Leaderboard — топ по FD
- [ ] Seeds — инвентарь, поделиться, посадить
- [ ] Herbarium — пересохшие цветки
- [ ] Notifications — лента событий
- [ ] Profile — username, FD-баланс

---

## Фаза 3 — 3D-клиент (singleplayer)

**Цель:** нативный клиент для своей фермы.

**Стек:** C++23 + raylib (см. `journal/plans/2026-12-20.master.sphere-raylib-game.md`)

- [x] Scaffold `apps/client.sphere/` — C++/CMake проект, собирается
- [ ] Tech validation: WASM-сборка sphere — по `journal/plans/2026-12-22_sphere-wasm-early-check.md` (пункт 3 мастер-плана; Emscripten 7.0.5 установлен 2026-12-22)
- [ ] Singleplayer: HTTP-клиент → Go API, цветок, полив, семена, полка
- [ ] Multiplayer: визиты, полив чужих цветков
- [ ] Платформа для кастомных игр (отдельный разговор)

---

## Текущий приоритет

```
✅ Фаза 0 → 🔄 Фаза 1 (Go-сервер) → Фаза 2 (Web-клиент) → Фаза 3 (3D)
```

---

## 3D-клиент sphere — персонаж и полив на raylib

Активный план: `journal/plans/2026-12-20.master.sphere-raylib-game.md` (мастер-план; заменил `journal/plans/2026-12-15_cpp-gpu-track.md`, шаги 1–2 старого трека остаются в истории). Пункт 3 (ранняя WASM-проверка) закрыт: `journal/plans/2026-12-22_sphere-wasm-early-check.md`. Пункт 4 (гном glTF с анимациями idle/run) закрыт: `journal/plans/2026-12-23_sphere-gnome-model.md`, дневник `journal/diary/2026-12-23_sphere-gnome-model-and-click-marker.md`. Также сделаны разделение native/web (`sphere_native`/`sphere_web`), метка точки назначения (`click_marker.glb`) и заметки `journal/backlog/2026-12-23_sphere-model-shadows.md`, `journal/backlog/2026-12-23_sphere-click-marker-overlap.md`. Перекрытие метки исправлено: `journal/diary/2026-12-23_sphere-click-marker-depth-fix.md`. Пункт 5 (цветы-заглушки и полив) закрыт: `journal/plans/2026-12-23_sphere-flowers-watering.md`, дневник `journal/diary/2026-12-23_sphere-flowers-watering.md`. Пункт 6 (клавиатура, геймпад и тач) закрыт: `journal/plans/2026-12-23_sphere-input-ports.md`, дневник `journal/diary/2026-12-23_sphere-input-ports.md`; GUI-геймпад для тача и переключение схем — отдельные задачи (`journal/backlog/2026-12-23_sphere-touch-gamepad.md`). Следующий пункт мастер-плана — 7 (мир, препятствия и коллизии), затем 8–9; в конец мастер-плана добавлены пункты 10 (контекстное меню по ЛКМ), 11 (текстуры и освещение всех объектов) и 12 (анимация полива гнома, `journal/backlog/2026-12-23_sphere-watering-animation.md`).

Бэклог старого трека: `journal/backlog/2026-12-15_cpp-gpu-track.md`

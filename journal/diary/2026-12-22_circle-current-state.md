---
status: open
topics: [garden, circle, server, sqlite, react, kumo, ci-cd, deploy]
---
# 2026-12-22 — garden: текущее состояние после деплоя

Продолжение `journal/diary/2026-12-21_circle-react-kumo-deploy.md`, `journal/diary/2026-12-22_garden-deploy-and-starter-seed.md` и `journal/diary/2026-12-22_circle-host-routing-fix.md`. Прод — `https://circle.garden.iwwwanow.ru` на `ru-timeweb`, инфраструктура в `iwwwanow_infrastructure` (`stacks/ru-timeweb/garden/compose.yml`, коммит `d407ae6`), текущие теги образов `ghcr.io/iwwwanow/garden-server:1.0.3` и `ghcr.io/iwwwanow/garden-circle:1.0.3`, оба контейнера healthy, CI GitHub Actions зелёный.

### Сделано

- Релизы: `v1.0.0`; `v1.0.1` — снят `cap_net_bind_service` с `/usr/bin/caddy` в circle-образе (иначе EPERM при `cap_drop: [ALL]` + `no-new-privileges`); `v1.0.2` — при регистрации выдаётся одно стартовое семя rose (`flower_id=1`) в транзакции с созданием пользователя; `v1.0.3` — `deploy/circle/Caddyfile` матчит любой Host (`http://:{$CIRCLE_PORT:8099}` + `bind 127.0.0.1`), `Dockerfile` ENV `CIRCLE_PORT=8099`, в инфре `CIRCLE_PORT: "8099"`; до фикса внешний Caddy с исходным Host отдавал пустой 200.
- Прод-проверки: `https://circle.garden.iwwwanow.ru/` → 200 `text/html` 691 B; `/home` 691 B; JS `/assets/index-*.js` 200 477224 B; CSS 200 182884 B; `/api/flowers` 401; `/healthz` 200; `/flowers/season1_rose.png` 200 57522 B; `netstat` хоста — `127.0.0.1:8099`; `docker stats` в лимитах (server ~6–13 MiB/128m, circle ~13–22 MiB/64m), swap ~45–60 MiB, диск ~7.4G свободно.
- API-smoke прода пройден: регистрация/логин/профиль, стартовое семя, посадка (201/422), полив (200/409), запрос полива (200/409), share/request семян, профили, гербарий живого цветка (видимость 422/403), 3 таба рейтинга (streak=1), 4 типа уведомлений (`flower_watered`, `seeds_received`, `watering_requested`, `seeds_requested`) + read, все `/api/dev/*` → 404. Smoke-аккаунты из прод-SQLite удалены (в БД 3 шаблона цветов, `integrity_check` ok).
- Рестарт `garden-server`: данные/сессия целы, миграции идемпотентны (goose версия 5), логи без секретов.
- Откат тегов на `1.0.1` и возврат на `1.0.2` проверены через doco-cd (healthy); Renovate сам смержил PR #26/#27 на `1.0.2`.
- Бэкап: `backup-export` на хосте содержит согласованный `.backup`-снимок `srv/garden/data/garden.db`; `PRAGMA integrity_check` ok; восстановление в тестовую БД проверено. `ansible-pull-run --full` обновил `backup-export` (обычный cron с `--only-if-changed` не применяет изменения: обёртка делает `git reset --hard FETCH_HEAD`, `ansible-pull` видит `changed: false` и выходит).
- Документация закоммичена в `master`: `AGENTS.md` (плейбук v1.12.0, профили `web`/`service`), `apps/*/AGENTS.md` (отступления), `CLAUDE.md`, `README.md` (миграции, бэкап/восстановление), `docs/game-logic.md`, `docs/curl-tests.md`, `journal/planning.md`, план `journal/plans/2026-12-20_garden-web-server-deploy.md` (status: done), бэклог-заметки (done: `2026-12-20_circle-react-kumo.md`, `2026-12-20_circle-ui-kits.md`, `2026-12-20_circle-server-revision.md`; open: `2026-12-21_circle-deferred-items.md`, `2026-12-22_garden-postgres-migration.md`, `2026-12-22_circle-client-runtime-error.md`), дневники 2026-12-21/22. В `iwwwanow_architecture/docs/backlog/2026-12-22_react-go-lint-support.md` — заметка про React/Go линтер.
- Очистка: worktree `/home/iwwwanow/Projects/iwwwanow_garden-circle` удалён, ветка `feat/circle-react-kumo` удалена локально и на remote (влита в `master`), локальный `master` = `origin/master`; старые ветки `origin/feat/server = 17560b31`, `origin/feat/web-client = 70b74e3c` не тронуты; основной checkout `iwwwanow_garden` на `feat/sphere-gpu-lab` с dirty sphere-файлами не трогали.

### Решения

- Стартовое семя rose при регистрации (см. `journal/diary/2026-12-22_garden-deploy-and-starter-seed.md`).
- Circle-образ снимает `cap_net_bind_service` с caddy; `cap_drop: [ALL]` + `no-new-privileges` сохранены.
- `deploy/circle/Caddyfile` матчит любой Host, слушает только `bind 127.0.0.1` (см. `journal/diary/2026-12-22_circle-host-routing-fix.md`).
- Smoke-аккаунты и их данные удалены из прод-SQLite после проверки.

### Проверка

- Прод-проверки и API-smoke — см. раздел «Сделано» выше.
- Рестарт `garden-server`, откат/возврат тегов и восстановление бэкапа в тестовую БД проверены.

### Подводные камни

- Обычный cron `ansible-pull-run` с `--only-if-changed` не применяет изменения: обёртка делает `git reset --hard FETCH_HEAD`, и `ansible-pull` видит `changed: false` и выходит; применить можно `ansible-pull-run --full`.
- Smoke прода проверял только коды ответа (`200`), не тело — из-за этого баг с пустым 200 прошёл (см. `journal/diary/2026-12-22_circle-host-routing-fix.md`).

### Остаток

- Открытая клиентская ошибка: в Chrome на `/home` белый экран, `Uncaught TypeError: e is not iterable` в `GardenMapper.split` — API отдаёт `null` вместо `[]` для пустых списков; подробности и план фикса — `journal/backlog/2026-12-22_circle-client-runtime-error.md`. Владелец вернётся позже; не исправлено.
- В тот же день на проде без тика не проверены: пересохший цветок/`dried_at`, скрытие в гербарии, уведомления `flower_dried`/`seed_earned` — покрыто Go-тестами и локальным dev-прогоном; следующий тик/restic-бэкап подхватят автоматически.
- Отложенные пункты (TMA SDK, SSR, Playwright e2e, Feed, 3D) — `journal/backlog/2026-12-21_circle-deferred-items.md`; Postgres — `journal/backlog/2026-12-22_garden-postgres-migration.md`.

## Промпт для продолжения

```text
Продолжаем garden: исправить клиентскую ошибку на https://circle.garden.iwwwanow.ru/home.

Контекст:
- Репо: /home/iwwwanow/Projects/iwwwanow_garden (master; основной checkout сейчас на feat/sphere-gpu-lab с dirty sphere-файлами — для работы создать worktree от master или переключиться после сохранения sphere-правок; старый worktree iwwwanow_garden-circle удалён)
- Дневники: journal/diary/2026-12-22_circle-current-state.md, 2026-12-22_circle-host-routing-fix.md, 2026-12-22_garden-deploy-and-starter-seed.md
- Бэклог: journal/backlog/2026-12-22_circle-client-runtime-error.md
- Прод: circle.garden.iwwwanow.ru, образы garden-server/garden-circle :1.0.3, инфра iwwwanow_infrastructure master d407ae6

Сделано: деплой 1.0.3 (Caddy Host-фикс), стартовое семя rose 1.0.2, strip cap 1.0.1, smoke API пройден, бэкап/откат проверены, документация и журнал обновлены, ветка/worktree удалены.
Остаток: белый экран на /home из-за `TypeError: e is not iterable` в `GardenMapper.split` — сервер отдаёт JSON null вместо [] для пустых списков; исправить на сервере (инициализировать срезы) и/или нормализовать на клиенте, добавить тесты; затем релиз 1.0.4 и обновление тегов в инфре.

Следующий шаг: воспроизвести ошибку локально (новый пользователь на /home), исправить пустые списки в API (`/api/me`, `/api/flowers/user/:id` и др.) + клиентскую защиту `?? []`, прогнать go test и bun typecheck/lint/test/build, выпустить релиз и задеплоить.
```

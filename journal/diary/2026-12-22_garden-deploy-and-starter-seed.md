---
status: done
topics: [garden, circle, server, sqlite, react, kumo, ci-cd, infrastructure, deploy]
---
# 2026-12-22 — garden: деплой на ru-timeweb, фиксы 1.0.1/1.0.2, smoke и закрытие

Продолжение `journal/diary/2026-12-21_circle-react-kumo-deploy.md` по плану `journal/plans/2026-12-20_garden-web-server-deploy.md`; работа шла в `/home/iwwwanow/Projects/iwwwanow_garden-circle` (ветка `feat/circle-react-kumo`, `master`), основной checkout не трогали. Инфраструктура — `/home/iwwwanow/Projects/iwwwanow_infrastructure` (`master`).

### Сделано

- Инфра `master` актуализирован (`git merge --ff-only origin/master`, влит Renovate-коммит owo 1.12.2), локальные изменения фазы 7 закоммичены и запушены: `bd9c0c0` (DNS `circle.garden`, Caddy-блок `circle.garden.iwwwanow.ru`, стек `garden` с `1.0.0`, SOPS `JWT_SECRET`, doco-cd, `backup_source_sqlite`, state). Перед деплоем: `rbw unlock` владельцем, `/srv/garden/data` создан с `chown 1000:1000` на `ru-timeweb`, `cd terraform && ./tofu.sh plan/apply` — создана одна A-запись `iwwwanow.ru/circle.garden` (`89.169.47.224`). Проверено: `docker compose config`, `caddy adapt`, расшифровка `secrets.sops.env` ключом хоста.
- Первый раскат doco-cd: `garden-server:1.0.0` healthy, `caddy` перезапущен с новым Caddyfile, но `garden-circle:1.0.0` в рестарт-лупе: `exec /usr/bin/caddy: operation not permitted`. Причина: upstream-бинарь caddy несёт file capability `cap_net_bind_service=ep`, а compose с `cap_drop: [ALL]` + `no-new-privileges` не может выполнить файл с capability (воспроизведено локально). Фикс `v1.0.1` (коммит `9801d3fc`, `fix(deploy): strip cap_net_bind_service from caddy in circle image`): в стадии `circle-runtime` добавлен `RUN setcap -r /usr/bin/caddy` (контейнер слушает непривилегированный 127.0.0.1:8099). Проверено локально под теми же ограничениями (200 на `/` и `/home`), затем инфра обновлена на `1.0.1` (`e47c1f1`), оба контейнера healthy.
- Smoke прода выявил продуктовый блокер: новый пользователь в production получает 0 семян (dev-выдача `/api/dev/seeds` закрыта 404), посадка требует семя → играть невозможно. Решение владельца: одно стартовое семя rose (flower_id=1) при регистрации. Реализовано в `RegisterUseCase` (транзакция: `users.Create` + `seeds.Upsert(1, 1)`, `ErrConflict` → `ErrUsernameTaken`), тесты в `use-cases` и HTTP-интеграции, `docs/game-logic.md` и `docs/curl-tests.md` обновлены; релиз `v1.0.2` (коммит `3c77da58`, `fix(server): grant one starter rose seed on registration`), инфра обновлена до `1.0.2` (`789670b`); Renovate сам смержил PR #26/#27 на `1.0.2`.
- На `ru-timeweb` обновлён `backup-export`: `ansible-pull-run --full` (изменён только `backup_source_sqlite` → + `/srv/garden/data/garden.db`, changed=1). Важно: обычный cron `ansible-pull-run` с `--only-if-changed` не применяет изменения — обёртка сама делает `git reset --hard FETCH_HEAD`, и `ansible-pull` видит `changed: false` и выходит («Repository has not changed, quitting»); применить можно `ansible-pull-run --full`.
- Smoke прода (`https://circle.garden.iwwwanow.ru`, 3 пользователя + 2 цветка, полный вывод — в сессии): `/healthz` 200, `/` `/home` `/leaderboard` `/auth` 200, `/flowers/season1_rose.png` 200 (57522 B), `/api/me` без токена 401; регистрация 201/дубль 409/неверный пароль 401; стартовое семя 1; посадка 201, повтор в тот же день 422, чужой шаблон без семени 422; полив 200/повтор 409; запрос полива 200/повтор 409; share 200/недостаточно 422; seeds/request 200/у себя 422; `/api/users/*` 200/404; `/api/flowers/user/:id`; `/api/herbarium/:id` (живой: видимость владельцу 422, чужому 403); `/api/leaderboard` `fd`/`streak`/`seeds` 200 (streak=1 у поливших сегодня, tie-break по user_id), неверный таб 400; уведомления 4 типов (`flower_watered`, `seeds_received`, `watering_requested`, `seeds_requested`) + read; все `/api/dev/*` 404.
- Рестарт `garden-server`: сессия/данные целы (`/api/me` 200 после рестарта), миграции на старте идемпотентны (версия goose 5), логи — только info запросов/старта без секретов; `docker stats`: server ~6–13 MiB/128m, circle ~13–22 MiB/64m; swap 45–60 MiB, диск ~7.4G свободно.
- Откат: infra-коммит `7e5663c` с тегами `1.0.1` → doco-cd раскатал healthy-пару `1.0.1`, возврат на `1.0.2` (PR Renovate #26/#27) → снова healthy.
- Бэкап: `/usr/local/sbin/backup-export` на хосте содержит `srv/garden/data/garden.db` (согласованный `.backup`-снимок) и сертификат `circle.garden.iwwwanow.ru`; `PRAGMA integrity_check` = ok; восстановление в тестовую БД и запросы — ок (8 пользователей/2 цветка/11 уведомлений до очистки smoke-данных).
- Smoke-аккаунты и их данные удалены из прод-SQLite после проверки (в БД остались 3 шаблона цветов, `PRAGMA integrity_check` = ok).

### Решения

- **Стартовое семя rose при регистрации** (одно, flower_id=1) — решение владельца 2026-12-22; шаблона poppy в проекте нет (в БД/ассетах только rose/tulip/daisy), уточнено и выбрано rose. Выдача атомарна с созданием пользователя.
- **Circle-образ снимает `cap_net_bind_service`** с caddy — контейнер слушает 127.0.0.1:8099 и не нуждается в capability; `cap_drop: [ALL]` + `no-new-privileges` сохранены.
- **Стартовые smoke-данные в прод-БД не оставляем** — удалены после проверки.

### Остаток

- Отложенные пункты (TMA SDK, SSR, Playwright e2e, Feed, 3D) — `journal/backlog/2026-12-21_circle-deferred-items.md`; Postgres — `journal/backlog/2026-12-22_garden-postgres-migration.md`; заметка про React/Go линтер — `iwwwanow_architecture/docs/backlog/2026-12-22_react-go-lint-support.md` (не закоммичена).
- На проде в один день не проверить без тика: пересохший цветок/`dried_at`, скрытие в гербарии, уведомления `flower_dried`/`seed_earned` — покрыты Go-тестами и локальным dev-прогоном; проверить утренним тиком (00:00 UTC) или после 24 ч эволюции.
- Restic на desktop-hyper заберёт `garden.db` в ближайший ночной прогон (03:00); в локальном тесте проверен тот же `backup-export`-архив.
- `journal/diary/2026-12-21_circle-react-kumo-deploy.md`, бэклог-заметки и план перенесены/актуализированы в worktree и закоммичены в `master`; основной checkout `iwwwanow_garden` на `feat/sphere-gpu-lab` не трогали (в нём остались untracked-копии плана/заметок).

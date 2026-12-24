# Garden of the Goddess of Flowers

Социальная веб-игра: пользователи сажают виртуальные цветы, поливают их каждый день, получают FD (Flowering Days), собирают семена и заходят в чужие сады.

- Правила игры и API — `docs/game-logic.md`
- UI-спецификация — `docs/ui-spec.md`
- Сценарий curl — `docs/curl-tests.md`
- План и дневники — `journal/`
- Прод: `https://circle.garden.iwwwanow.ru` и `https://sphere.garden.iwwwanow.ru` (`ru-timeweb`, инфраструктура — репозиторий `iwwwanow_infrastructure`)

## Структура

```
apps/server/   Go REST API: chi, SQLite (modernc.org/sqlite), goose-миграции (embedded), статика /flowers/*
apps/circle/   React 19 + @cloudflare/kumo + Tailwind v4 SPA (Vite, Bun)
apps/client.sphere/  3D-клиент: C++23 + raylib 6.2 (native и WASM)
docs/          логика игры, UI-спецификация, curl-тесты
journal/       планирование, дневники, бэклог, планы
```

## Разработка

```bash
make dev          # docker compose: server (air) + circle (Vite dev)
make server       # Go hot-reload (air) в apps/server
make circle       # Vite dev в apps/circle
make sphere       # сборка и запуск sphere_native
make sphere-web   # сборка sphere_web (WASM)
make test         # go vet + go test ./... и circle typecheck/lint/test
make build        # go build ./... и bun run build
```

Нужен `NODE_AUTH_TOKEN` с `read:packages` (GitHub Packages для `@iwwwanow/eslint-config`). Точные версии пакетов и образов обязательны: без `latest`, `^`, `~`.

Конфиг сервера: `APP_ENV` (`development|production`, обязателен), `HOST`, `PORT`, `DB_PATH`, `JWT_SECRET` (обязателен; в production ≥32 байт). Dev-роуты `/api/dev/*` доступны только при `APP_ENV=development`.

## Миграции

SQLite-миграции goose лежат в `apps/server/internal/infrastructure/db/migrations/` и встроены в бинарь (`embed.FS`); сервер применяет их сам при старте (идемпотентно). Новая миграция — файл `NNNNN_name.sql` с `-- +goose Up` / `-- +goose Down`. Локальная БД по умолчанию — `apps/server/data/garden.db` (WAL).

## Образы и релиз

```bash
NODE_AUTH_TOKEN=$(gh auth token) docker build --secret id=npm_token,env=NODE_AUTH_TOKEN --target test .
make image-server image-circle image-sphere
```

Conventional Commits; semantic-release на `master` создаёт тег/GitHub Release и публикует `ghcr.io/iwwwanow/garden-server:<version>`, `ghcr.io/iwwwanow/garden-circle:<version>` и `ghcr.io/iwwwanow/garden-sphere:<version>`. Прод пинит точный тег в `iwwwanow_infrastructure/stacks/ru-timeweb/garden/compose.yml`; обновления приходят PR-ами Renovate, откат — предыдущий рабочий тег.

## Бэкап и восстановление SQLite (прод)

На `ru-timeweb` база — `/srv/garden/data/garden.db` (в контейнере `/data/garden.db`, uid 1000). Путь указан в `backup_source_sqlite` в `iwwwanow_infrastructure/ansible/host_vars/ru-timeweb/main.yml`: `backup-export` снимает согласованную копию через `sqlite3 ... ".backup"` и упаковывает в tar, который desktop-hyper ежедневно сохраняет в restic (`/var/backups/restic`).

Проверить снимок в архиве на хосте:

```bash
ssh ru-timeweb '/usr/local/sbin/backup-export' > /tmp/ru-timeweb.tar
tar -xf /tmp/ru-timeweb.tar -C /tmp/restore srv/garden/data/garden.db
sqlite3 /tmp/restore/srv/garden/data/garden.db "PRAGMA integrity_check;"
```

Восстановить `garden.db` из restic (на desktop-hyper):

```bash
restic -r /var/backups/restic --password-file ~/.config/restic/password \
  dump --host ru-timeweb latest /ru-timeweb.tar > /tmp/ru-timeweb.tar
tar -xf /tmp/ru-timeweb.tar -C /tmp/restore srv/garden/data/garden.db
sqlite3 /tmp/restore/srv/garden/data/garden.db "PRAGMA integrity_check;"
ssh ru-timeweb 'docker stop garden-server'
scp /tmp/restore/srv/garden/data/garden.db ru-timeweb:/srv/garden/data/garden.db
ssh ru-timeweb 'rm -f /srv/garden/data/garden.db-wal /srv/garden/data/garden.db-shm; chown 1000:1000 /srv/garden/data/garden.db; docker start garden-server'
```

После запуска проверить `curl -fsS https://circle.garden.iwwwanow.ru/healthz`.

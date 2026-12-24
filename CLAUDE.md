# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**Garden of the Goddess of Flowers** — social web game where users grow virtual flowers.
Players water flowers daily, earn FD (Flowering Days), collect seeds, and visit each other's gardens.

Full game logic: `docs/game-logic.md`
UI spec: `docs/ui-spec.md`
Development plan: `journal/planning.md`
Architecture playbook: `iwwwanow/architecture` v1.12.0 (`AGENTS.md`; per-package deviations in `apps/*/AGENTS.md`)

## Project Structure

```
apps/server/     # Go REST API (chi, SQLite via modernc.org/sqlite, embedded goose migrations)
apps/circle/     # React 19 + @cloudflare/kumo + Tailwind v4 SPA (Vite, Bun)
apps/client.sphere/  # 3D client (C++23 + raylib 6.2, native + WASM)
deploy/circle/   # Caddyfile for the static circle image
deploy/sphere/   # Caddyfile for the static sphere WASM image
docs/            # reference: game logic, UI spec, curl tests
journal/         # chronology: planning.md, diary/, backlog/, plans/
Dockerfile       # stages: web-deps, web-build, server-build, test, sphere-build, server-runtime, circle-runtime, sphere-runtime
```

| Service  | Stack |
|----------|-------|
| server   | Go 1.26.2, chi v5, modernc.org/sqlite, goose v3 (embedded), golang-jwt, air (dev hot-reload) |
| circle   | React 19.3.1, @cloudflare/kumo 2.22.0, Tailwind 4.3.5, Vite 8.4.4, react-router 8.5.5, TypeScript 6.0.3, Bun |
| sphere   | C++23 + raylib 6.2 (pinned source build, commit `02566453880e06bec97f5b8160fa6fe1e98397ca`), CMake/Ninja, Emscripten 7.0.5 for WASM |
| database | SQLite file `/data/garden.db` (dev `./data/garden.db`) |
| images   | `ghcr.io/iwwwanow/garden-server:<version>`, `ghcr.io/iwwwanow/garden-circle:<version>`, `ghcr.io/iwwwanow/garden-sphere:<version>` |

## Versioning Rules

**Always pin exact versions everywhere — no `latest`, no `^`, no `~`.**

- Dockerfile and docker-compose images: exact tags
- Go modules: exact versions in `go.mod`
- Bun packages: exact versions (`bunfig.toml` `exact = true`, committed `bun.lock`)
- Releases: Conventional Commits; semantic-release on `master` creates tags/GitHub Release and GHCR images with the same version (`APP_VERSION`)

## Common Commands

```bash
make dev                  # docker compose: server (air) + circle (Vite dev)
make server               # Go hot-reload via air in apps/server
make circle               # Bun Vite dev server in apps/circle
make test                 # go vet + go test ./... and circle typecheck/lint/test
make build                # go build ./... and circle bun run build
make image-test           # docker build --target test (needs NODE_AUTH_TOKEN for GitHub Packages)
make image-server         # server-runtime image
make image-circle         # circle-runtime image
make sphere               # build and run sphere_native (native raylib source build first: make -C apps/client.sphere native-raylib)
make sphere-web           # build sphere_web WASM (web-raylib first: make -C apps/client.sphere web-raylib)
make image-sphere         # sphere-runtime image

cd apps/server && go vet ./... && go test ./...
cd apps/circle && bun run typecheck && bun run lint && bun run test && bun run build
```

- `NODE_AUTH_TOKEN` (with `read:packages`) is required for `bun install` / Docker builds (`--secret id=npm_token,env=NODE_AUTH_TOKEN`): `@iwwwanow/eslint-config` comes from GitHub Packages.
- Sphere: game logic in `apps/client.sphere/src/game/` has no raylib; input, rendering and asset loading are raylib adapters in `src/`; platform split in `src/infrastructure/platform/` (`SPHERE_PLATFORM=native|web`); pinned raylib 6.2 builds into `apps/client.sphere/.cache/raylib-6.2/` via `scripts/build-raylib.sh`; WASM builds to `build-web/sphere_web.{html,js,wasm,data}` with preloaded assets; details in `apps/client.sphere/AGENTS.md`.
- Server config: `APP_ENV` (`development|production`, required), `HOST`, `PORT`, `DB_PATH`, `JWT_SECRET` (required; production ≥32 bytes). `APP_ENV=development` only enables `/api/dev/*`: their absence in production is covered by tests and smoke.
- Auth: `POST /api/auth/register` creates the user and grants one starter rose seed (`flower_id=1`) in one transaction; `POST /api/auth/login` returns JWT (30d); other routes require `Authorization: Bearer <token>`.
- Daily tick is idempotent per UTC date and catches up missed days; it dries unwatered flowers, awards FD, seeds every 7 days and writes notifications.
- Migrations are embedded (`internal/infrastructure/db/migrations`) and applied automatically on server start; add a new numbered `NNNNN_name.sql` with goose `-- +goose Up/Down`.
- Local curl scenario for all endpoints: `docs/curl-tests.md`.

## Deployment

- Production: `https://circle.garden.iwwwanow.ru` on `ru-timeweb`, defined in the separate repo `iwwwanow_infrastructure` (`stacks/ru-timeweb/garden/compose.yml`, `stacks/ru-timeweb/caddy/Caddyfile`, `terraform/dns.tf`, doco-cd entry in `stacks/.doco-cd.ru-timeweb.yml`).
- Caddy routes `/api/*`, `/flowers/*`, `/healthz` → `garden-server` (`127.0.0.1:8098`), everything else → `garden-circle` (`127.0.0.1:8099`); `sphere.garden.iwwwanow.ru` → `garden-sphere` (`127.0.0.1:8100`, static `build-web` via Caddy); one origin, no CORS.
- `garden-server` runs as uid 1000 with SQLite at `/srv/garden/data/garden.db` (container `/data`); `JWT_SECRET` comes from SOPS `stacks/ru-timeweb/garden/secrets.sops.env` (doco-cd decrypts with host age key). Images are updated by Renovate PRs or by changing tags in `compose.yml`; rollback = previous working tags (e.g. `1.0.1`) via commit, then return to current.
- Backup: `ansible/host_vars/ru-timeweb/main.yml` lists `/srv/garden/data/garden.db` in `backup_source_sqlite`; `backup-export` on the host makes a consistent `sqlite3 .backup` snapshot into the tar that restic stores daily from desktop-hyper (`/var/backups/restic`).
- Restore `garden.db` from restic (on desktop-hyper):
  ```bash
  restic -r /var/backups/restic --password-file ~/.config/restic/password \
    dump --host ru-timeweb latest /ru-timeweb.tar > /tmp/ru-timeweb.tar
  tar -xf /tmp/ru-timeweb.tar -C /tmp/restore srv/garden/data/garden.db
  sqlite3 /tmp/restore/srv/garden/data/garden.db "PRAGMA integrity_check;"
  ssh ru-timeweb 'docker stop garden-server'
  scp /tmp/restore/srv/garden/data/garden.db ru-timeweb:/srv/garden/data/garden.db
  ssh ru-timeweb 'rm -f /srv/garden/data/garden.db-wal /srv/garden/data/garden.db-shm; chown 1000:1000 /srv/garden/data/garden.db; docker start garden-server'
  ```

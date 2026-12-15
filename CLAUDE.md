# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**Garden of the Goddess of Flowers** — social web game + Telegram Mini App where users grow virtual flowers.
Players water flowers daily, earn FD (Flowering Days) currency, collect seeds, and visit each other's gardens.

Full game logic: `docs/game-logic.md`  
Development plan: `journal/planning.md`

## Project Structure

```
apps/server/     # Go REST API
apps/circle/     # Svelte web app + Telegram Mini App (2D client)
apps/sphere/     # 3D client (стек будет пересмотр: Zig + raylib + Sciter)
docs/            # reference: game logic, plans
journal/         # chronology: planning.md
```

## Stack

| Service   | Stack                                          |
|-----------|------------------------------------------------|
| server    | Go, chi, pgx, goose, golang-jwt, air (hot-reload) |
| circle    | Svelte + TypeScript + Bun, ui-kit              |
| sphere    | Zig 0.13.0 + raylib 5.x + Sciter (будет пересмотр) |
| database  | PostgreSQL                                     |

## Versioning Rules

**Always pin exact versions everywhere — no `latest`, no `^`, no `~`.**

- Dockerfile base images: `golang:1.24.2-alpine`, `postgres:17.4`, etc.
- docker-compose service images: same — exact tag
- Go modules: exact versions in `go.mod` (default behaviour)
- Bun packages: exact versions — `bunfig.toml` contains `exact = true`
- Always use the latest stable version available at the time of writing, then pin it

## Common Commands

```bash
# Start everything (dev)
make dev

# Go server (hot-reload via air)
cd apps/server && air

# 2D client (circle)
cd apps/circle && bun run dev

# DB migrations
cd apps/server && goose up
```

## Go Server Architecture (`apps/server/`)

```
cmd/server/       # main.go — entry point
internal/
  handler/        # HTTP handlers (chi router)
  service/        # business logic
  repo/           # database queries (pgx, raw SQL)
  model/          # domain types
migrations/       # SQL migration files (goose)
```

- Auth: `POST /auth/register`, `POST /auth/login` → JWT (30d)
- All other routes require `Authorization: Bearer <token>`
- Daily tick: cron at midnight — dries unwatered flowers, awards FD, gives seeds, writes notifications

## Svelte Client Architecture (`apps/circle/`)

```
src/
  routes/         # file-based routing
  lib/
    api.ts        # typed fetch wrapper, JWT management
    components/   # UI components (from ui-kit + custom)
```

- UI-kit: `iwwwanow.github.io/ui-kit/` — use as primary component source
- Missing components: add new ones consistent with existing kit (tokens, style, behaviour)
- TMA: `@twa-dev/sdk` — optional Telegram integration
- API proxy: `/api/*` → `localhost:8080` in dev (vite config)

## 3D Client (`apps/sphere/`)

> Стек будет пересмотрен ближе к делу; текущее направление — C++ с простых примитивов (`journal/plans/2026-12-15_cpp-gpu-track.md`).

- Zig 0.13.0 + raylib 5.x + Sciter (C API via `@cImport`) — будет пересмотр
- Desktop native + WASM (Sciter replaced by DOM overlay in WASM build) — будет пересмотр
- Phase 0 plan: `journal/plans/2026-04-23_3d-client-phase-0.md` (стек будет пересмотр)

## Database Schema

Tables: `users`, `flowers`, `user_flowers`, `waterings`, `seeds`, `notifications`  
Details: `docs/game-logic.md`

## Game Rules (summary)

- FD formula: `FD(day) = day` (linear, infinite growth)
- Flower dies if not watered by anyone in a day
- One watering per flower per user per day; unlimited flowers can be watered per day
- Seeds: +1 every 7 days per flower
- Max 64 active flowers per user

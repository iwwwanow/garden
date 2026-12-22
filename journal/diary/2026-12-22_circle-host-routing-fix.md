---
status: done
topics: [garden, circle, deploy, caddy]
---
# 2026-12-22 — circle.garden: пустая страница из-за Host во внутреннем Caddy

Продолжение `journal/diary/2026-12-22_garden-deploy-and-starter-seed.md`. Владелец сообщил, что `https://circle.garden.iwwwanow.ru` не открывается: на самом деле сайт отвечал `200`, но с пустым телом (`content-length: 0`) для `/` и всех ассетов.

### Причина

`garden-circle` — Caddy со статикой; его site address был `http://{$CIRCLE_ADDR:127.0.0.1:8099}`, то есть сайт матчился только на `Host: 127.0.0.1:8099`. Внешний Caddy на `ru-timeweb` проксирует с исходным `Host: circle.garden.iwwwanow.ru`, внутренний Caddy не находил сайт под этот Host и отдавал пустой `200` (без `Content-Type`/`Content-Length`). Локальные проверки curl-ом шли на `http://127.0.0.1:8099/`, поэтому матчились, а smoke прода проверял только коды ответа (`200`), не тело — баг прошёл.

### Фикс

- `deploy/circle/Caddyfile`: `http://:{$CIRCLE_PORT:8099}` (wildcard-адрес по порту, матчит любой Host) + `bind 127.0.0.1` (слушает только loopback, как требует `netstat`: `127.0.0.1:8099`, не `:::8099`).
- `Dockerfile`: `ENV CIRCLE_ADDR=127.0.0.1:8099` → `ENV CIRCLE_PORT=8099`; healthcheck прежний (`http://127.0.0.1:8099/`).
- Инфраструктура: `stacks/ru-timeweb/garden/compose.yml` — `CIRCLE_ADDR` → `CIRCLE_PORT: "8099"`, теги образов `1.0.3` (коммит `d407ae6`; Renovate-обновления следят за тегами).
- Релиз `v1.0.3` (коммит `4df4d9c7`, `fix(deploy): match any Host in circle Caddyfile`), CI зелёный, образы опубликованы.

### Проверка

- Локально под ограничениями compose (`cap_drop: ALL`, `no-new-privileges`, `read_only`, 64m): `curl -H 'Host: circle.garden.iwwwanow.ru' http://127.0.0.1:18099/` → 691 байт HTML, `/home` → SPA, слушает `127.0.0.1:18099`.
- Прод после doco-cd: `garden-circle`/`garden-server` `1.0.3` healthy; `netstat` на хосте — `127.0.0.1:8099`. `https://circle.garden.iwwwanow.ru/` → 200, `content-type: text/html`, `content-length: 691`; `/home` 691; JS-бандл `/assets/index-*.js` 200 477224 B; CSS 200 182884 B; `/api/flowers` 401 (проксируется в server); `/healthz` 200; `/flowers/season1_rose.png` 200 57522 B.
- Урок для smoke: проверять не только статус, но и содержимое/размер тела (HTML, бандл, API).

### Остаток

- Отложенное из прошлой записи без изменений (TMA/SSR/Playwright/Feed/3D, Postgres, React/Go-линтер).

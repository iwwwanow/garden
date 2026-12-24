---
status: done
topics: [sphere, wasm, hosting, ci-cd, infrastructure]
---
# 2026-12-24 — Sphere: хостинг WASM-клиента закрыт (пункт 9 мастера)

Пункт 9 мастер-плана выполнен: `https://sphere.garden.iwwwanow.ru` работает за Caddy, образ `ghcr.io/iwwwanow/garden-sphere:1.4.0`, CI и релиз `v1.4.0`, DNS/инфра — коммит `7e7370e`.

Проверено: прод healthy, HTTPS smoke desktop/mobile, клик-полив `cast start action=1..3`, ошибок 0, сертификат Let's Encrypt выпущен, другие сайты ru-timeweb отвечают.

Ограничения: живой revert-откат на проде и удаление DNS не применялись; профиль sphere в корневом `AGENTS.md` остаётся открытым.

Пункт 9 закрыт, владелец подтвердил работу сайта («сайт открывается, все работает»); точка продолжения — пункты 10–11 после решения по UI-платформе, пункт 13 отдельно. Подробности — `journal/diary/2026-12-24_sphere-wasm-hosting.md`; план — `journal/plans/2026-12-24_sphere-wasm-hosting.md`, мастер — `journal/plans/2026-12-20.master.sphere-raylib-game.md`, запуск — `journal/runs/2026-12-24_sphere-wasm-hosting.md`, идея разделения сборок образов — `journal/backlog/2026-12-24_garden-image-builds-split.md`.

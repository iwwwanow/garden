---
status: running
mode: force
topics: [sphere, wasm, hosting, cpp, raylib, ci-cd, infrastructure]
started_at: 2026-12-24T19:39:00+03:00
deadline: 2026-12-24T23:30:00+03:00
---
# 2026-12-24 — запуск: хостинг WASM-клиента Sphere (пункт 9 мастера)

Мастер-план: journal/plans/2026-12-20.master.sphere-raylib-game.md (пункт 9)
Активный план: journal/plans/2026-12-24_sphere-wasm-hosting.md (пункт 9)

## Согласования владельца (2026-12-24, интерактивная форма)

- Объём: пункт 9 мастер-плана полностью — хостинг WASM-клиента. Пункты 10–11 не входят: выбор UI-платформы отложен владельцем (`journal/backlog/2026-12-24_sphere-ui-platform.md`).
- Домен и раздача: `sphere.garden.iwwwanow.ru`, loopback-порт `8100`, сервис `garden-sphere` (статический Caddy-образ, лимит 64m) в существующем стеке `stacks/ru-timeweb/garden`, образ `ghcr.io/iwwwanow/garden-sphere`.
- Время: оптимистично ~1 ч 50 мин – 2 ч 10 мин, ожидаемо ~2 ч 30 мин – 3 ч 15 мин; предельный дедлайн `2026-12-24T23:30:00+03:00` (Europe/Moscow).
- Режим: `force` — решения в пределах объёма и границ принимает агент с фиксацией причин, альтернатив, рисков и способа проверки/отката.
- Журнал: запись запуска, детальный план пункта 9, решения, дневник, итоговая заметка и обновление чекбоксов мастера разрешены.
- Локальные тесты, сборки и локальный стенд: разрешены в изоляции (make/cmake, docker build, локальный HTTP-сервер на 127.0.0.1); установка пакетов не согласована.
- Код и конфиги: разрешены в границах пункта 9 (`apps/client.sphere`, корневые `Dockerfile`, `.github/workflows/release.yml`, `deploy/`, `Makefile`, `.gitignore`, `CLAUDE.md`, `README`).
- Создание инструментов исследования: разрешено.
- Нагрузочные проверки/бенчмарки: не требуются и запрещены.
- Локальные коммиты: разрешены.
- Push и merge: разрешены push ветки `feat/sphere-gpu-lab`, после зелёных test-джобов merge в `master` и push `master` (semantic-release и публикация образов в GHCR).
- Инфраструктура: разрешены правки `~/Projects/iwwwanow_infrastructure` (compose `garden`, Caddyfile, DNS Terraform, при необходимости Renovate), `tofu plan/apply` для A-записи и push в `master` infra для doco-cd.
- Прод `ru-timeweb`: разрешены ssh, `docker ps/logs`, деплой через doco-cd, HTTPS smoke desktop+mobile и проверка отката.
- Вне области: пункты 10–11 мастера, выбор UI-платформы, multiplayer/интеграция с Go API, изменения остальных стеков инфраструктуры.

## Состояние на старте

- `~/Projects/iwwwanow_garden`: ветка `feat/sphere-gpu-lab`, HEAD `958581cb419a1596a139a8ff0d9b0c7a264c55b9`, рабочее дерево чистое; `master` = `cc211c694452eaa1db950217939f6a8040a708c0` (отставание 34 коммита, опережение 43).
- `master` уже содержит circle-конвейер: root `Dockerfile` (цели `test`, `server-runtime`, `circle-runtime`), `.github/workflows/release.yml` (semantic-release + GHCR), `deploy/circle/Caddyfile`; приложение сервера — `apps/server`, circle — `apps/circle`.
- `~/Projects/iwwwanow_infrastructure`: ветка `master`, HEAD `c54fbb66c4b42fecae390f8ec4d91486acc0fcdc`, рабочее дерево чистое; стек `stacks/ru-timeweb/garden/compose.yml` с `garden-server:1.1.0` (127.0.0.1:8098) и `garden-circle:1.1.0` (127.0.0.1:8099); Caddyfile и `terraform/dns.tf` содержат `circle.garden.iwwwanow.ru`.
- Worktree `iwwwanow_garden-wt-kumo`, `-wt-master`, `-wt-telegram-sdk` чистые; активных запусков и процессов сборки Sphere нет.
- Точка продолжения прошлого запуска (`journal/runs/2026-12-24_sphere-stabilize-and-animation.md`): пункты 9–11 мастера.

## Прогресс

- 19:39 — согласованы объём, домен/порт/раздача, дедлайн и границы; создана запись запуска.
- 19:44–19:46 — собран пакет фактов, создан дочерний план пункта 9 `journal/plans/2026-12-24_sphere-wasm-hosting.md`, ссылка добавлена в мастер-план; запущен раунд 1 ревью `plan-reviewer`.
- 19:46 — проверено: `emscripten/emsdk:7.0.5` тянет `emcc 7.0.5 (8a4769663e53a3b44b1da03809cb079b45e032a4)` (тот же коммит, что локальный Arch `7.0.5-git`, без суффикса `-git`). Замечено: другой сеанс добавил в мастер-план пункт 13 и backlog-заметку `2026-12-24_sphere-native-cicd-installers.md`; правки сохраняем, пункт 13 не трогаем.
- 19:50–19:53 — раунд 1 ревью: «готов с правками»; приняты замечания про порядок Caddyfile/`.dockerignore`, `emcmake` в Docker, `setup-buildx`/без `load`, коммит журналов до push/merge, digest вместо «неизменяемости», фактические числа коммитов, комментарий compose, ACME/прочие сайты, безопасный revert-revert; вопросы отката первого релиза и мобильного smoke решены агентом в force-режиме и записаны в план. Правки влиты; запущен раунд 2.
- 19:55 — раунд 2 ревью: «готов с правками»; приняты правки про `make image-sphere` после фазы 6, shell-HEALTHCHECK с `${SPHERE_PORT}`, пин cmake 4.5.2/ninja 1.13.2 (в образе emsdk Ubuntu 24.04: cmake 3.28.3, ninja нет, git 2.43.0), `.gitignore` sphere в фазе 1, журнал в worktree master, пути `apps/sphere/` в docs, негативный тест `emcc`; вердикт «готов к исполнению». Начинаю фазу 1 (merge master).
- 19:43 — по просьбе владельца в конец мастер-плана добавлен пункт 13 (CI/CD native-сборок под Linux/Windows/macOS, установщики, публикация ресурсов/релизов на GitHub, возможно yay, попутное тестирование `.exe`); бэклог-заметка `journal/backlog/2026-12-24_sphere-native-cicd-installers.md`. К объёму пункта 9 не относится.

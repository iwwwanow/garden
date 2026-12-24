---
status: done
mode: force
topics: [sphere, wasm, hosting, cpp, raylib, ci-cd, infrastructure]
started_at: 2026-12-24T19:39:00+03:00
deadline: 2026-12-24T23:30:00+03:00
finished_at: 2026-12-24T20:17:14+03:00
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
- 19:55–19:56 — фаза 1: закоммичены журналы (`9b0455a0`), влит `origin/master` (merge `abd6cc09`): сохранены `apps/circle`, `apps/server`, `apps/client.sphere`; удалены устаревшие `apps/client.circle`/`apps/server.cube`; root-файлы и журналы circle/OpenAPI взяты из master, добавлены sphere-цели Makefile, `.gitignore`/`.dockerignore`; `git diff origin/master -- apps/circle apps/server` пуст; `make -C apps/client.sphere native` — no work to do.
- 19:56–19:57 — фаза 2: `scripts/build-raylib.sh` проверяет `7.0.5(-git)? (8a476966...)`; негативный stub `emcc` отклонён (exit 1), `make -C apps/client.sphere web-raylib web` зелёный.
- 19:57–19:59 — фаза 3–4: добавлены `deploy/sphere/Caddyfile` и стадии `sphere-build`/`sphere-runtime` (Emscripten 7.0.5, cmake 4.5.2 и ninja 1.13.2 из официальных релизов с sha256, raylib 6.2); `docker build --target sphere-runtime -t garden-sphere:local .` зелёный; `/srv` содержит только `sphere_web.{html,js,wasm,data}`, uid 65534, healthcheck healthy. Локальный smoke (`SPHERE_PORT=18100`, read_only/cap_drop/64m/host network): `/` 200 text/html, `.wasm` 200 application/wasm, `.data` 200; headless Chromium desktop и mobile-emulation (SwiftShader) — WebGL2, `[model] loaded clips: idle=38 run=26 cast=61`, ошибок приложения 0 (скриншоты `/tmp/opencode/sphere-local-{desktop,mobile}.png`).
- 19:43 — по просьбе владельца в конец мастер-плана добавлен пункт 13 (CI/CD native-сборок под Linux/Windows/macOS, установщики, публикация ресурсов/релизов на GitHub, возможно yay, попутное тестирование `.exe`); бэклог-заметка `journal/backlog/2026-12-24_sphere-native-cicd-installers.md`. К объёму пункта 9 не относится.
- 20:00–20:02 — фазы 5–6: `.github/workflows/release.yml` — `docker/setup-buildx-action@v4` и сборка `sphere-runtime` в test-job (без `load`, GHA-кэш scope sphere), публикация `garden-sphere` в docker-job; YAML валиден, `make image-sphere` зелёный; корневые `CLAUDE.md`/`README.md`/`Makefile`/`.gitignore`/`.dockerignore` актуализированы, `apps/sphere` в docs заменены.
- 20:00–20:07 — фаза 7: ветка запушена `7c16a661..4c5b566c`, test-job `51629998629` зелёный (3 м 18 с, включая Sphere WASM build); ветка влита fast-forward в `master` (`cc211c69..4c5b566c`) и запушена; run `51630669814` успешен: test 3 м 4 с, semantic-release 1 м 14 с → тег/релиз `v1.4.0`, docker-job 2 м 18 с → `garden-server:1.4.0`, `garden-circle:1.4.0`, `garden-sphere:1.4.0`; пакет `garden-sphere` публичный (анонимный манифест 200), digest индекса `sha256:4a9961d10b3d495f8eb75459925ef24f837fd497756bb21445659c525e2f2f68`, amd64 `sha256:1ffc64c7fe18e4e88a436c5e70570bc5e8931a0fb8fce01f2b566b7e0affe05f`.
- 20:01–20:12 — фаза 8: владелец разблокировал rbw; `tofu.sh plan` — 1 add, `apply` создал A-запись `iwwwanow.ru/sphere.garden` → `89.169.47.224` (id `100184055`), повторный plan — No changes; infra коммит `7e7370e` (compose с `garden-sphere:1.4.0`, Caddy-блок `sphere.garden.iwwwanow.ru` → 127.0.0.1:8100, `dns.tf`, state) запушен в `iwwwanow_infrastructure` master; doco-cd поднял `garden-sphere` healthy; Renovate automerge перевёл `garden-server`/`garden-circle` на 1.4.0 (`f24b63e`, `e3d05de`). Проверено: образ 1.4.0, user `65534:65534`, mem 64m, read_only, cap_drop ALL, no-new-privileges; память 13.77MiB/64MiB; Caddy выпустил Let's Encrypt сертификат; другие сайты (`circle.garden/healthz`, `vw`, `hs`) 200.
- 20:12–20:16 — фаза 9: `https://sphere.garden.iwwwanow.ru/` 200 `text/html`, `sphere_web.wasm` 200 `application/wasm` (868681 B); headless Chromium desktop (1280x720) и mobile-эмуляция (390x844/UA/touch): WebGL2, `[model] loaded clips: idle=38 run=26 cast=61`, 0 ошибок (`/tmp/opencode/sphere-prod-{desktop,mobile}.png`); клик по 4 неполитым цветкам — `cast start action=1/2/3`, `cast end`, 0 ошибок (`/tmp/opencode/sphere-prod-click.png`); владелец подтвердил: «сайт открывается, все работает». Живой откат на проде не выполнялся (по просьбе владельца завершить): проверены digest, прошлые теги `garden-server`/`garden-circle` 1.3.0 и локальный `git revert --no-commit 7e7370e` (чисто отменяет compose/Caddyfile; не пушился, локальная инфра сброшена на `origin/master e3d05de`); удаление A-записи DNS не применялось.
- 20:16–20:17 — по просьбе владельца зафиксирована идея разделить сборку образов по приложениям (`journal/backlog/2026-12-24_garden-image-builds-split.md`); фаза 10: обновлены план пункта 9, мастер-план (пункт 9 `[x]`), запись запуска, дневник `journal/diary/2026-12-24_sphere-wasm-hosting.md` и итоговая заметка `journal/backlog/2026-12-24_sphere-wasm-hosting-close.md`; коммит и push master.

## Итог

- Результат: пункт 9 мастера выполнен — `https://sphere.garden.iwwwanow.ru` отдаёт WASM-клиент `sphere_web` за Caddy (образ `ghcr.io/iwwwanow/garden-sphere:1.4.0`), CI-сборка с pinned Emscripten 7.0.5 / cmake 4.5.2 / ninja 1.13.2 / raylib 6.2, релиз `v1.4.0`, инфра `7e7370e`. Итоговая заметка: `journal/backlog/2026-12-24_sphere-wasm-hosting-close.md`; дневник: `journal/diary/2026-12-24_sphere-wasm-hosting.md`; идея разделения сборок: `journal/backlog/2026-12-24_garden-image-builds-split.md`.
- Ограничения: живой откат на проде и удаление A-записи DNS не применялись (проверены digest, прошлые теги и локальный revert-дифф); мобильный smoke — эмуляция плюс подтверждение владельца; профиль sphere в корневом `AGENTS.md` (playbook v1.12.0 знает только `apps/circle`/`apps/server`) остаётся открытым вопросом для отдельного разбора.
- Причина остановки: согласованный объём пункта 9 выполнен, владелец подтвердил работу сайта и попросил завершить с актуализацией журнала; бюджет не исчерпан (~40 мин из ~231 мин до дедлайна). Push выполнен в `garden` master и `iwwwanow_infrastructure` master.
- Точка продолжения: пункты 10–11 мастера после решения владельца по UI-платформе (`journal/backlog/2026-12-24_sphere-ui-platform.md`); пункт 13 (CI/CD native-сборок и установщики) — после отдельного `log-work-plan`; вопрос профиля sphere в `AGENTS.md` и идею разделения сборок образов обработать отдельно.

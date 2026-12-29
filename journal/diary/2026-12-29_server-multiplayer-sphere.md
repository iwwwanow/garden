---
status: done
topics: [garden, sphere, multiplayer, websocket, native, wasm, cpp]
---
# 2026-12-29 — серверный мультиплеер: итог клиента sphere (пункт 3 мастера)

### Сделанное
- Пункт 3 мастер-плана `journal/plans/2026-12-25.master.server-multiplayer.md` завершён (3/4); дочерний план `journal/plans/2026-12-28_server-multiplayer-sphere.md` — 11/11, `status: done`. Запись запуска — `journal/runs/2026-12-28_server-multiplayer-sphere.md` (2026-12-28 16:50–18:24 MSK, бюджет 6 ч, дедлайн 22:50 MSK), итоговая заметка — `journal/backlog/2026-12-28_server-multiplayer-sphere-run.md`; предыдущая запись — `journal/diary/2026-12-28_server-multiplayer-sphere.md`.
- Реализация в `apps/client.sphere` в worktree `/home/iwwwanow/Projects/iwwwanow_garden-wt-server-multiplayer-sphere`, ветка `feat/server-multiplayer-sphere` от `master` `f0c23fa0`, локальный коммит `df741122` (`feat(sphere): add WebSocket client for shared world`, 42 файла); worktree чистый, push/PR нет. В основном checkout `/home/iwwwanow/Projects/iwwwanow_garden` `master` остаётся `f0c23fa0` (ahead of `origin/master` на 1); журнальные изменения не закоммичены: модифицирован `journal/plans/2026-12-25.master.server-multiplayer.md`, untracked — `journal/plans/2026-12-28_server-multiplayer-sphere.md`, `journal/runs/2026-12-28_server-multiplayer-sphere.md`, `journal/backlog/2026-12-28_server-multiplayer-sphere-run.md`, `journal/diary/2026-12-28_server-multiplayer-sphere.md`; прежний untracked `journal/diary/2026-12-28_garden-worktrees-cleanup.md` сохранён.
- Сборка и зависимости: пинуемый `nlohmann/json` v3.12.0 с проверкой SHA256 через `scripts/fetch-json.sh`; пинуемый libwebsockets v4.5.8 (коммит `fbb0baf6`, статика с OpenSSL/системным CA) через `scripts/build-libwebsockets.sh`; цели Make `fetch-json`, `native-libwebsockets`, `native-test`; стадия `sphere-build` в `Dockerfile` выполняет `fetch-json.sh`; `.gitignore` покрывает кеши и `world-config.json`.
- Транспорт и конфигурация: native/libwebsockets и web/Emscripten WebSocket-транспорты, парсер `world_url`; native-конфиг из env `SPHERE_WS_URL`/`SPHERE_WS_TOKEN`, web — асинхронный same-origin `world-config.json` с офлайн-фолбэком.
- Ядро `src/game/network/` (контракт, порт, чистая синхронизация): ревизия меньше игнорируется, равная идемпотентна; снапшот заменяет цветы/позиции/состояния/`user_flower_id`, пустой `flowers: []` авторитетен; сброс закрывает меню; онлайн-полив ставится в очередь без локальной мутации, один запрос в полёте снимается при политом/умершем/исчезнувшем целевом цветке, любой серверной ошибке и закрытии/повторе; офлайн-локальный полив сохранён.
- Протокол и адаптер `src/infrastructure/adapters/network/`: строгая валидация по AsyncAPI; auth — первым текстовым сообщением после открытия, `ready` — после первого снапшота; поколение игнорирует события устаревшего сокета; protocol errors не закрывают живой сокет; `auth_failed` — только `unauthorized`/`auth_timeout`, невалидное сообщение на этапе авторизации или закрытие 1008 с этими причинами; явный Stop переводит в offline.
- Интеграция: игровой цикл и композиция (`game_main.cpp`, `src/composition/network.{h,cpp}`) опрашивают сеть и отправляют полив; debug-логи без токена; RmlUi HUD `assets/ui/world_status.{rml,rcss}` — connecting, скрыт при ready/offline, ошибка соединения с «Повторить», стойкая auth-ошибка без повтора, protocol error при живом соединении без повтора (очищается снапшотом или через 5 с), клики HUD не уходят в мир; web-ассеты подключены в preload/`LINK_DEPENDS`.
- Тесты `tests/world_sync_test.cpp`, `world_protocol_test.cpp` (сверка с `docs/asyncapi.json`), `world_url_test.cpp`; обновлены раздел «3D-клиент (sphere)» в `docs/game-logic.md` и `apps/client.sphere/README.md` (в ветке).

### Решения
- Пинуемые исходные сборки в `.cache` вместо системных пакетов, `FetchContent` и заголовков в репозитории.
- Native — неблокирующий polling libwebsockets в игровом цикле без фоновых потоков; web — браузерный WebSocket.
- Временная конфигурация вне репозитория: native env, web same-origin `world-config.json` с офлайн-фолбэком; токен не пишется в логи.
- Один запрос полива в полёте: у серверной ошибки нет `user_flower_id`, коррелировать несколько запросов нечем.
- Полные reconnect/backoff/heartbeat/дебаунс/FPS — отдельный пункт 4 мастера (начинается с исследования и вопросов владельцу); продакшн-доставка `world-config.json`/JWT для `sphere.garden.iwwwanow.ru` вне пункта 3 — развёрнутый статический образ остаётся офлайн до отдельного решения. Сервер, контракт, circle и auth не изменялись.

### Проверки
- `make -C apps/client.sphere native-test` — 3/3; `make -C apps/client.sphere native` и `web` — зелёные без предупреждений; `rg -n 'raylib|rlgl' apps/client.sphere/src/game` пуст; `git diff --check` чистый; diff от `f0c23fa0` по `apps/server`, `docs/asyncapi.json`, `docs/openapi.json`, `apps/circle` пуст.
- `docker build --target sphere-runtime -t garden-sphere:local .` успешно собран дважды (финально без предупреждений); `fetch-json` (SHA256) и `native-libwebsockets` идемпотентны; ревью `code-reviewer` — без блокеров.
- Native- и web-smoke в изоляции пройдены: снапшот отображается; клиентский полив виден второму WS-клиенту; второй запрос не создаётся, пока первый в полёте (проверено при `SIGSTOP` сервера); внешний полив и сброс обновляют UI без перезагрузки; disconnect-HUD и повтор после рестарта сервера восстанавливают снапшот; web без конфига уходит в офлайн по 404; токена/JWT/секрета в логах нет; временные файлы и процессы убраны. Интерактивная часть native-smoke выполнена в изолированном headless sway+Xwayland из-за `swaylock` на реальном дисплее (начальный кадр также снят с реального Xwayland-окна).

### Подводные камни
- libwebsockets 4.5.8 игнорирует неотрицательный таймаут в `lws_service` и опрашивает до 23 дней; неблокирующий polling требует `lws_service(context, -1)`.
- Emscripten 7 отклоняет `EMSCRIPTEN_FETCH_SYNCHRONOUS` на главном браузерном потоке; web-конфиг грузится асинхронно (`StartWorldConfigLoad`/`PollWorldConfig`/`PollNetworkStartup`).
- `.cache` у каждого worktree свой и не шарится.
- Protocol errors приходят без нового снапшота: сообщение живёт до следующего снапшота или 5 с.
- Сброс мира создаёт новые `user_flower_id` и закрывает открытое меню.
- Залоченный `swaylock` дисплей через 600+ с выключает экран — smoke нужен изолированный headless-композитор.
- `world-config.json` нельзя коммитить; он также в `.gitignore`.

### Остаток
- Ветка `feat/server-multiplayer-sphere` (`df741122`) ждёт ревью и влития в `master` владельцем (локальный merge; push/PR — только с отдельного согласия); worktree удаляется после влития. Журнальные обновления в основном checkout остаются незакоммиченными.
- Пункт 4 мастера открыт; у него уже есть активный worktree `/home/iwwwanow/Projects/iwwwanow_garden-wt-server-multiplayer-connection-fps` (ветка `feat/server-multiplayer-connection-fps`, коммит `dc970fe8`) другой сессии — не дублировать и не трогать без координации/решения владельца.
- Runtime-образ намеренно не поставляет продакшн-`world-config.json` (вне объёма пункта 3); частичный `lws_write` остаётся ошибкой по паттерну upstream test-client.

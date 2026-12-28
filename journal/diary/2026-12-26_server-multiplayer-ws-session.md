---
status: done
topics: [garden, server, multiplayer, websocket, world, sqlite, asyncapi]
---
# 2026-12-26 — серверный мультиплеер и WebSocket: итоги сессии

Завершение пункта 1 мастер-плана `journal/plans/2026-12-25.master.server-multiplayer.md` и дочернего плана `journal/plans/2026-12-25_server-multiplayer-ws.md` (выполнен 10/10, `status: done`); запуск — `journal/runs/2026-12-26_server-multiplayer-ws.md`, итоговая заметка — `journal/backlog/2026-12-26_server-multiplayer-ws-run.md`, подробный дневник реализации в ветке — `journal/diary/2026-12-26_server-multiplayer-ws.md`.

### Сделанное
- Реализация в worktree `/home/iwwwanow/Projects/iwwwanow_garden-wt-server-multiplayer-ws`, ветка `feat/server-multiplayer-ws` от локального `master` `8a2777df2493b7ae4830d1dcbd6725e106164f0e`; локальный коммит `78ee8f69` (`feat(server): add WebSocket foundation and shared world state`), без push/PR; основной checkout `/home/iwwwanow/Projects/iwwwanow_garden` остаётся чистым на `master` `8a2777df`, `iwwwanow_infrastructure` не изменялась.
- В `apps/server`: `WORLD_DB_PATH` (production `/data/world.db`, development `./data/world.db`), отдельный `world.db` с embedded goose-миграцией `worldmigrations/00001_init.sql` (`world_flowers`, `world_meta`), `WorldRepository` (WAL/busy_timeout/foreign_keys/одно соединение), `composition.App.WorldDB`; `test-user` с временным паролем `test-user` и неизменяемым существующим аккаунтом; `ResetUserGarden` с порядком удаления `watering_requests` → `waterings` → `notifications` → `seeds` → `user_flowers` для одного пользователя; стартовая сверка `world_flowers` ↔ `user_flowers` (удаление сирот, детерминированные fallback-позиции, начиная с начальных ячеек sphere; начальный мир из 6 цветков: позиции (-3,-2),(0,-2),(3,-2),(-3,2),(0,2),(3,2), шаблоны 1,2,3,1,2,3; (0,-2) полит, (0,2) пересох, остальные активны и не политы); `ResetWorldUseCase` используется и открытым `POST /api/world/reset` (ответ `{status:"ok",revision:N}`, swag-аннотация, OpenAPI без security), и стартовой инициализацией; все world-записи сброса в одной транзакции, идемпотентность по нормализованному состоянию, сохранение аккаунтов/других пользователей/`tick_runs`.
- WebSocket `GET /api/ws` под полной цепочкой `Logging` (снаружи) и `Recoverer` (внутри); зависимость `github.com/coder/websocket v1.8.17`; Origin allowlist `https://circle.garden.iwwwanow.ru`, `https://sphere.garden.iwwwanow.ru`, localhost/127.0.0.1 в development, без Origin для нативных клиентов; JWT первым сообщением `{"type":"auth","token":"..."}` за 5 с с проверкой `TokenService.Verify` и существования пользователя в `users`; лимиты: 64 соединения (65-е до upgrade → HTTP 503), сообщение 4096 байт, latest-wins канал снапшота, write timeout 5 с → закрытие кодом 1013; shutdown закрывает соединения hub и ждёт хендлеры до закрытия БД; JSON-контракт v1 `docs/asyncapi.json` (AsyncAPI 3.0.0, `info.version v1`, receive auth/water, send snapshot/error, JSON Schema payloads), meta-schema закреплена в `apps/server/tests/testdata/asyncapi-3.0.0.json` из asyncapi/spec-json-schemas v6.11.1, коммит `e609fc2341007395d75df5756fc6fccf662c2087`, валидатор `github.com/santhosh-tekuri/jsonschema/v6 v6.0.3`.
- Snapshot: `revision`, `owner: "test-user"`, `flowers[]` с `user_flower_id`, `flower_id` (шаблон), `image_path`, `day`, `state` (unwatered/watered/dead), `is_dried`, `dried_at`, `last_watered_at`, `total_fd`, `position_x`, `position_z`; фильтрация скрытого гербария для не-владельца; `WorldCoordinator` сериализует water REST+WS, plant, tick (dev и ежедневный), visibility, reset, сборку снапшота, инкремент `revision` в `world_meta` и рассылку после коммита; WS-полив вызывает существующий `WaterUseCase` с актором из JWT.
- Middleware: `statusRecorder` реализует `Unwrap`, `http.Hijacker`, `http.Flusher` и `Hijacked()`; `Logging` логирует upgrade один раз со статусом 101 и `duration_ms` до hijack, не пишет query; `Recoverer` при панике после hijack не пишет JSON, обычная паника даёт 500 и request-лог; токены/секреты в логи не попадают.
- Обновлены `docs/game-logic.md` и `docs/curl-tests.md`; перегенерированы `docs/openapi.json` и `apps/circle/src/infrastructure/generated/openapi.types.ts` (добавлен только `POST /api/world/reset`; `/api/dev/*` и `/api/ws` в OpenAPI не добавлялись); `/api/dev/reset` не изменён.

### Решения
- Собственный allowlist Origin до upgrade + `AcceptOptions.InsecureSkipVerify: true`, потому что sphere ходит cross-origin на домен circle, а нативные клиенты без Origin.
- Hub in-memory в одном процессе + персистентный `world.db` (переживает пересоздание контейнера).
- Единый `WorldCoordinator` для порядка ревизий/целостных снапшотов/гонки reset vs water/tick.
- Начальные цветки создаются на текущий UTC-день, чтобы стартовый догоняющий тик за вчера не высушил их.
- Исходный `/api/dev/reset` не меняли, стартовая сверка чинит world.db после него.

### Проверки
- `cd apps/server && CGO_ENABLED=0 go vet ./...` и `CGO_ENABLED=0 go test ./...` зелёные (тесты ~12 с); `CGO_ENABLED=1 go test -race ./...` зелёный без data race.
- Ручной smoke на временной БД через собранный сервер: login `test-user` → WS auth/snapshot 6 цветков → WS-полив → snapshot → `POST /api/world/reset` → snapshot, повторный сброс с ростом revision, `/api/dev/reset` возвращает прежний ответ; в логе сервера нет `eyJ`/токена/секрета.
- Перед генерацией в чистом worktree выполнен `NODE_AUTH_TOKEN=$(gh auth token) bun install --frozen-lockfile`; повторный запуск `./scripts/generate-openapi.sh` и `(cd apps/circle && bun run generate:api)` не меняет файлы (`git diff --exit-code` чист).

### Подводные камни
- `POST /api/world/reset` открыт по решению владельца — риск до продакшена; временная имитация `test-user`/JWT до настоящей авторизации; `world.db` не входит в бэкап `iwwwanow_infrastructure` (отдельное согласие); `/api/dev/reset` не чистит `watering_requests` и `world.db` (в smoke вызывать до сценария с request-watering; после рестарта сверка чинит); начальные 6 цветков создаются сегодня и учитываются лимитом 1 посадки в сутки для `test-user` до следующего UTC-дня.
- Goose-миграции используют глобальные настройки — применять последовательно и не параллелить тесты; тест auth timeout ждёт 5 с, поэтому пакет тестов ~12 с; в race-тесте короткие серверные таймауты потребовали подписывать тестовый JWT напрямую (bcrypt-логин не успевал); при write timeout closeWithCode делает graceful close с fallback CloseNow через 500 мс; `/api/dev/*` остаются только в development.

### Остаток
- Push/PR не выполнялись; ветка и worktree готовы к ревью/влитию владельцем. Пункты 2 (клиент circle), 3 (клиент sphere), 4 (логика подключения/FPS) мастера открыты и требуют отдельных планов.
- Точка продолжения: ревью диффа ветки `feat/server-multiplayer-ws` против `master` (например, субагентом `code-reviewer`), исправление замечаний при наличии, затем локальное влитие в `master` по согласию владельца; после этого `log-work-plan` для пункта 2 мастера.

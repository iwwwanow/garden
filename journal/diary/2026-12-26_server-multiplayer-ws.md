---
status: done
topics: [garden, server, multiplayer, websocket, world, sqlite, asyncapi]
---
# 2026-12-26 — серверный мультиплеер: WS-фундамент и мир (пункт 1 мастера)

Выполнение пункта 1 мастер-плана `journal/plans/2026-12-25.master.server-multiplayer.md` по дочернему плану `journal/plans/2026-12-25_server-multiplayer-ws.md`; запуск — `journal/runs/2026-12-26_server-multiplayer-ws.md`, итог — `journal/backlog/2026-12-26_server-multiplayer-ws-run.md`.

### Сделанное
- `world.db`: `WORLD_DB_PATH` (production `/data/world.db`, development `./data/world.db`), embedded goose-миграция `00001_init.sql` (`world_flowers`, `world_meta`), `WorldRepository` на WAL/busy_timeout/FK/одном соединении; `composition.App` хранит и закрывает `WorldDB`.
- `test-user` создаётся на старте с временным паролем `test-user` (существующий аккаунт не изменяется); стартовая сверка `world_flowers ↔ user_flowers` удаляет сирот, назначает детерминированные fallback-позиции (сначала начальные ячейки sphere) и чинит рассогласование после `/api/dev/reset`, краша между коммитами или восстановления старой `garden.db`; начальный мир — 6 цветков на позициях sphere с состояниями `(0,-2)` полит, `(0,2)` пересох.
- `ResetUserGarden` очищает данные только `test-user` (`watering_requests`, `waterings`, `notifications`, `seeds`, `user_flowers`), сохраняя аккаунт/других/`tick_runs`; `POST /api/world/reset` открыт, идемпотентен, возвращает `{status,revision}` и рассылает снапшот; `ResetWorldUseCase` используется и сбросом, и стартовой инициализацией; все world-записи сброса идут одной транзакцией.
- `GET /api/ws` под полной цепочкой `Logging`/`Recoverer`: coder/websocket v1.8.17, Origin allowlist (circle/sphere, localhost в development, без Origin для нативных), JWT первым сообщением за 5 с с проверкой существования пользователя, max 64 соединения (65-е до upgrade → 503), лимит сообщения 4096 байт, JSON `auth`/`water` → `snapshot`/`error`, latest-wins канал снапшота, write timeout → закрытие 1013, shutdown закрывает соединения и ждёт хендлеры.
- Middleware: `statusRecorder` реализует `Unwrap`/`Hijack`/`Flush` и отслеживает hijack; `Logging` логирует upgrade один раз со статусом 101 и длительностью до hijack; порядок `Logging` снаружи `Recoverer`; паника после hijack не пишет JSON, обычная паника даёт 500 и request-лог; токены/секреты в логи не попадают.
- Снапшоты и рассылка: `GetWorldSnapshotUseCase` отдаёт `revision`, `owner`, `flowers` с `user_flower_id`, шаблоном/`image_path`, `day`, `state` (unwatered/watered/dead), `is_dried`, `dried_at`, `last_watered_at`, `total_fd`, позицией x/z и фильтрует скрытый гербарий для не-владельца; `WorldCoordinator` сериализует water/plant/tick/visibility/reset, синхронизирует раскладку, инкрементит ревизию и рассылает снапшот после коммита; WS-полив вызывает `WaterUseCase` с актором из JWT.
- Контракт `docs/asyncapi.json` (AsyncAPI 3.0.0, `info.version v1`, операции receive для auth/water и send для snapshot/error) + пиновый meta-schema v6.11.1 (`e609fc2341007395d75df5756fc6fccf662c2087`) в `apps/server/tests/testdata/asyncapi-3.0.0.json`; Go-тесты валидируют документ, payload-схемы и настоящие WS-сообщения.
- Обновлены `docs/game-logic.md`, `docs/curl-tests.md`, `docs/openapi.json` и `apps/circle/src/infrastructure/generated/openapi.types.ts` (новый маршрут сброса; `/api/dev/*` и WS не попали в OpenAPI); `/api/dev/reset` не изменён.

### Решения
- Origin проверяется собственным allowlist до upgrade (плюс `InsecureSkipVerify: true` в `Accept`), потому что клиент sphere ходит cross-origin на домен circle, а нативные клиенты не шлют Origin.
- Единый `WorldCoordinator` вместо точечных блокировок: даёт порядок ревизий, целостные снапшоты и сериализацию reset против in-flight water/tick/plant/visibility в одном процессе.
- Hub только in-memory (один инстанс контейнера); ревизия и мир персистятся в `world.db`, чтобы переживать пересоздание контейнера.

### Проверки
- `cd apps/server && CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...` — зелёные (включая интеграционные тесты WS через полный роутер, middleware-паники после hijack, лимит 65-го соединения/503, latest-wins, 1013, короткие серверные таймауты, shutdown, отсутствие токенов/секретов в логах, сброс/идемпотентность/гонку reset vs water/tick, стартовые сверки).
- `CGO_ENABLED=1 go test -race ./...` — зелёный без data race.
- Ручной smoke на временной БД: login `test-user` → WS auth/snapshot → WS-полив → snapshot → `POST /api/world/reset` → snapshot/идемпотентность → `/api/dev/reset`; токенов/секретов в логе нет.
- `./scripts/generate-openapi.sh` и `(cd apps/circle && bun run generate:api)` — дифф только ожидаемый `/api/world/reset`, повторный запуск ничего не меняет; перед генерацией в чистом worktree выполнен `NODE_AUTH_TOKEN=$(gh auth token) bun install --frozen-lockfile`.

### Остаток
- Push/PR не выполнялись; ветка `feat/server-multiplayer-ws` и worktree готовы к ревью владельца. Пункты 2–4 мастера открыты.
- Риски/ограничения: открытый сброс мира; временная имитация `test-user`; `world.db` не в бэкапе инфраструктуры; `/api/dev/reset` не чистит `watering_requests`/`world.db`; начальные цветы, созданные сегодня, участвуют в дневном лимите посадки `test-user`.

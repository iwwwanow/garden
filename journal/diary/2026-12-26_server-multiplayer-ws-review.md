---
status: done
topics: [garden, server, multiplayer, websocket, review, git]
---
# 2026-12-26 — ревью и влитие серверного мультиплеера в master

### Сделанное
- Влита ветка `feat/server-multiplayer-ws` из worktree `/home/iwwwanow/Projects/iwwwanow_garden-wt-server-multiplayer-ws` в локальный `master` репозитория `/home/iwwwanow/Projects/iwwwanow_garden`: коммиты `78ee8f69` (`feat(server): add WebSocket foundation and shared world state`) и `fdbbd803` (`fix(server): tighten world snapshot delivery and mutation errors`). HEAD `master` — merge-коммит `0f7a1562` (`Merge branch 'feat/server-multiplayer-ws'`), локально ahead `origin/master` на 4 коммита; push/PR не выполнялись. Worktree и ветка оставлены, ветка на `fdbbd803`.
- В `master` перед влитием уже был новый docs-коммит `82dcc47a` (`docs(journal): record sphere native and webview alternatives notes`), поэтому fast-forward был невозможен; выполнено локальное влитие merge-коммитом `0f7a1562` без конфликтов.
- В основном checkout остаётся untracked `journal/diary/2026-12-26_server-multiplayer-ws-session.md`; других незакоммиченных изменений нет.
- Независимое ревью диффа `master...HEAD` субагентом `code-reviewer`: блокеров и major-находок не найдено. Исправлены minor/nit замечания (коммит `fdbbd803`):
  1. `WorldCoordinator.Mutate`/`Reset`: ошибки синхронизации раскладки/инкремента ревизии/сборки и рассылки снапшота после уже закоммиченной мутации или сброса теперь логируются через `ports.Logger` и не возвращаются клиенту как отказ операции (в конструктор координатора передан `infra.logger`).
  2. Гонка между `AddClient` и первым снапшотом: `Client.OfferSnapshot(revision, data)` игнорирует снапшоты с ревизией меньше уже принятой; `WorldNotifier.PublishSnapshots` теперь принимает `revision`, `WorldCoordinator.CurrentSnapshot` возвращает `(revision, []byte, error)`; обновлены `hub_test.go` (проверка stale-снапшота) и WS-хендлер.
  3. `POST /api/flowers/{id}/request-watering` сериализован через новый `WorldCoordinator.Exclusive`, чтобы не гоняться с reset (`ResetUserGarden` удаляет `watering_requests`); ревизия/рассылка при этом не выполняются.
  4. Убран N+1 в снапшоте: в `WateringRepository` (application и infrastructure интерфейсы, SQLite-реализация, mock) добавлен `WateredIDsOnDate(ctx, date) (map[int]bool, error)`; `GetWorldSnapshotUseCase` берёт политые цветки одним запросом на сборку снапшота.
  5. `originAllowed` нормализован через `url.Parse`: для circle/sphere принимается `https` без порта или с `:443`, отклоняются userinfo/path/query/fragment; в development остаются `localhost`/`127.0.0.1`/`::1`; в тест allowed-origin добавлен `https://circle.garden.iwwwanow.ru:443`.
  6. В `world_reset_test.go` убран жёсткий `id=1` в тесте гонки: id `test-user` берётся запросом к БД.
  7. В `db/db.go` и `db/world.go` добавлен комментарий-инвариант о глобальных настройках goose (миграции garden.db и world.db применять последовательно).
- Не меняли: открытый `POST /api/world/reset` (осознанное решение владельца до продакшена), `/api/dev/reset` не тронут, ревизия по-прежнему растёт на любые мутации через единый координатор (trade-off, принято), `closeWithCode` оставлен как был.
- HTTP-контракт не менялся, поэтому `docs/openapi.json` и `apps/circle/src/infrastructure/generated/openapi.types.ts` не перегенерировались.

### Решения
- Вливать ветку merge-коммитом, а не rebase/fast-forward, потому что `master` ушёл вперёд docs-коммитом `82dcc47a`; история сохранена.
- По выбору владельца ограничиться локальным влитием в `master`, без push и без запуска планирования пункта 2.

### Проверки
- Выполнены в `/home/iwwwanow/Projects/iwwwanow_garden-wt-server-multiplayer-ws/apps/server`:
- `CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...` — зелёные (пакет `tests` ~12.4 с).
- `CGO_ENABLED=1 go test -race ./...` — зелёный (~101 с).
- `gofmt` применён; повторные проверки после `fdbbd803` выполнены на ветке до влития.

### Подводные камни
- После fast-forward-проверки `master` успел получить `82dcc47a`, поэтому `git merge --ff-only feat/server-multiplayer-ws` не сработал; потребовался merge-коммит `0f7a1562`.
- Снапшоты теперь отсекаются по ревизии: при ошибке инкремента ревизии после коммита мутации broadcast со старой ревизией может быть проигнорирован клиентами с уже принятой большей ревизией (ошибка логируется).
- Прежние ограничения пункта 1 остаются: открытый сброс мира, временная имитация `test-user`, `world.db` не в бэкапе инфраструктуры, `/api/dev/reset` не чистит `watering_requests`/`world.db`.

### Остаток
- Push/PR не выполнялись; локальный `master` ahead `origin/master` на 4 коммита.
- Пункты 2 (клиент circle), 3 (клиент sphere), 4 (логика подключения/FPS) мастер-плана открыты; `log-work-plan` для пункта 2 не запускался по выбору владельца.
- Связанные записи: мастер-план `journal/plans/2026-12-25.master.server-multiplayer.md`, дочерний план `journal/plans/2026-12-25_server-multiplayer-ws.md`, запуск `journal/runs/2026-12-26_server-multiplayer-ws.md`, итоговая заметка `journal/backlog/2026-12-26_server-multiplayer-ws-run.md`, подробный дневник реализации `journal/diary/2026-12-26_server-multiplayer-ws.md`, прошлый дневник сессии `journal/diary/2026-12-26_server-multiplayer-ws-session.md`.
- Возможный следующий шаг (не согласован): запустить `log-work-plan` для пункта 2 мастера (клиент circle) или выполнить push/PR локальных коммитов.

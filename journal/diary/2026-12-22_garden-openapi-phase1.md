---
status: open
topics: [garden, server, openapi]
---
# 2026-12-22 — garden: OpenAPI 3.0 спека сервера (фаза 1)

Продолжение `journal/diary/2026-12-22_garden-openapi-plan.md`. Репо `/home/iwwwanow/Projects/iwwwanow_garden`, создан worktree `/home/iwwwanow/Projects/iwwwanow_garden-openapi`, ветка `feat/openapi-typing` от `master` (`4cb8ee7c`); основной checkout на `feat/sphere-gpu-lab` с dirty sphere-файлами не тронут. План: `journal/plans/2026-12-22_garden-openapi-typing-2.md` (9 шагов, статус open). В worktree выполнен и закоммичен коммит `128ea878` — `feat(openapi): generate OpenAPI 3.0 spec from server handlers`.

### Сделано

- В `apps/server/cmd/server/main.go` добавлены general-аннотации swag: `@title Garden API`, `@version dev`, `@BasePath /`, `@schemes http https`, `@securityDefinitions.apikey BearerAuth` (`@in header`, `@name Authorization`, описание Bearer-токена).
- Создан `apps/server/internal/infrastructure/presentation/handlers/dto.go` с named DTO: request-типы `RegisterRequest`, `LoginRequest`, `UpdateMeRequest`, `PlantFlowerRequest`, `UpdateVisibilityRequest`, `ShareSeedsRequest`, `RequestSeedsRequest`; response-типы `ErrorResponse`, `StatusResponse`, `LoginResponse`, `UserResponse`, `FlowerResponse`, `UserFlowerResponse` (включая `total_fd`), `SeedResponse`, `NotificationResponse` (enum типов уведомлений, `Payload map[string]any` → object), `LeaderboardEntryResponse`, `MeResponse`.
- Анонимные request-struct в handler-ах заменены на named DTO (`auth`, `flower`, `herbarium`, `me`, `seed`); JSON-теги и поведение валидации не менялись. В `domain.Notification.Payload` добавлен `swaggertype:"object"`.
- Добавлены swag-аннотации на все прод-handler-методы (summary, tags, accept/produce, path/query/body params, success/failure, BearerAuth на защищённых; 403 у `PATCH /api/herbarium/{id}/visibility`; оба `@Router /health` и `/healthz`). Dev-роуты не аннотированы, статика `/flowers/*` в спеку не включена.
- Добавлен `scripts/generate-openapi.sh` (+x): `go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g main.go -d ./cmd/server,./internal/infrastructure/presentation/handlers,./internal/domain,./internal/application/use-cases --parseInternal --requiredByDefault --outputTypes json --output "$TMP_OUT" --quiet`, затем в `apps/circle` `bunx --no-install swagger2openapi "$TMP_OUT/swagger.json" -o "$ROOT/docs/openapi.json"`; temp-каталог удаляется через trap.
- В `apps/circle/package.json` и `bun.lock` добавлен devDependency точно `swagger2openapi@7.0.8` (lockfile закоммичен; транзитивные зависимости зафиксированы в lockfile).
- Сгенерирован и закоммичен `docs/openapi.json` — OpenAPI 3.0.0, `@version dev`; покрыты все 20 прод-API маршрутов и оба health-маршрута (22 пути), `BearerAuth` у всех `/api/*` кроме `/api/auth/*`, у `handlers.UserFlowerResponse` есть `total_fd`, `UserResponse` без `password_hash`, optional-поля с omitempty (`telegram_id`, `last_watered_at`, `dried_at`) не попали в required и не nullable, `NotificationResponse.payload` — object, enum уведомлений на месте, списки — `type: array`.

### Решения

- Оставлен swag `v1.16.6` (Swagger 2.0) + pinned конвертер `swagger2openapi@7.0.8` → OpenAPI 3.0.0, как в плане; openapi-typescript 7.x не принимает Swagger 2.0.
- В спеку включались только прод-эндпоинты и health; dev-роуты и статика вне спеки.
- `@version dev` в коммитнутом `docs/openapi.json`, версию тега не подставлять (чтобы CI diff был стабильным).
- В плане строка с `-i 4` исправлена: в swagger2openapi@7.0.8 `-i 4` воспринимается как строка-отступ «4» и делает JSON невалидным, поэтому используется отступ по умолчанию 4 пробела; фраза об этом добавлена в план, пункты 1–2 отмечены `[x]`.

### Проверка

- `./scripts/generate-openapi.sh` запущен дважды → diff пустой (детерминированно).
- `cd apps/server && go vet ./... && go test ./...` — зелёные.
- `jq` подтвердил: список путей, security, схемы, `total_fd`, payload object, enum, массивы, отсутствие dev и `/flowers/*`.
- Итог: фаза 1 принята; основной checkout с dirty sphere-файлами не изменён.

### Подводные камни

- `swagger2openapi@7.0.8` с `-i 4` выдаёт невалидный JSON (строка-отступ «4» перед каждой строкой); правильный вариант — без `-i`, отступ 4 пробела по умолчанию.
- Понадобился `NODE_AUTH_TOKEN` при `bun add` из-за `@iwwwanow/eslint-config` из GitHub Packages; сам скрипт генерации установку не выполняет.
- Основной checkout на `feat/sphere-gpu-lab` не переключать и его dirty sphere-файлы не трогать.

### Остаток

- Фазы 2–5 плана `journal/plans/2026-12-22_garden-openapi-typing-2.md`: пустые списки сервера и тесты (`[]` вместо `null`), CI-проверка спеки и TS-типы (`openapi-typescript@7.13.0`, gate typecheck на TS 6.0.3), zod 4.6.5 валидация в HTTP-адаптере и фикс `/home`, полные проверки, коммит/merge/release/деплой/smoke и удаление ветки/worktree.

## Промпт для продолжения

```text
Продолжаем garden: OpenAPI 3.0 спека сервера, фаза 1 выполнена, дальше фазы 2–5.

Контекст:
- Репо: /home/iwwwanow/Projects/iwwwanow_garden, ветка feat/openapi-typing от master 4cb8ee7c; основной checkout на feat/sphere-gpu-lab с dirty sphere-файлами — не трогать и не переключать
- Worktree: /home/iwwwanow/Projects/iwwwanow_garden-openapi, коммит 128ea878 — feat(openapi): generate OpenAPI 3.0 spec from server handlers
- Дневник: /home/iwwwanow/Projects/iwwwanow_garden-openapi/journal/diary/2026-12-22_garden-openapi-phase1.md — фаза 1, решения, подводные камни, проверки
- План: journal/plans/2026-12-22_garden-openapi-typing-2.md (9 шагов, статус open, пункты 1–2 отмечены [x])
- Прод/инфра: в фазе 1 не затрагивались — работа только в worktree, коммит не мержился

Сделано (фаза 1, пункты 1–2): swag-аннотации и named DTO в apps/server, scripts/generate-openapi.sh, docs/openapi.json (OpenAPI 3.0.0, 20 прод-API маршрутов и /health, /healthz); ./scripts/generate-openapi.sh дважды — diff пустой, go vet/go test зелёные.

Остаток (фазы 2–5): пустые списки сервера и тесты ([] вместо null), CI-проверка спеки и TS-типы (openapi-typescript@7.13.0, gate typecheck на TS 6.0.3), zod 4.6.5 валидация в HTTP-адаптере и фикс /home, полные проверки, коммит/merge/release/деплой/smoke и удаление ветки/worktree.

Следующий шаг: фаза 2 плана (пункт 3) — заменить nil-срезы на пустые массивы в репозиториях и mock, добавить repository/HTTP-тесты на [] вместо null.
```

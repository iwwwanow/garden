---
status: open
topics: [garden, server, openapi, client, zod]
---
# 2026-12-22 — garden: OpenAPI и zod-валидация клиента (фазы 2–5)

Продолжение `journal/diary/2026-12-22_garden-openapi-phase1.md`. Работа в worktree `/home/iwwwanow/Projects/iwwwanow_garden-openapi` (ветка `feat/openapi-typing` от `master 4cb8ee7c`), основной checkout на `feat/sphere-gpu-lab` с dirty sphere-файлами не тронут. План `journal/plans/2026-12-22_garden-openapi-typing-2.md` закрыт (`status: done`, пункты 1–9). Коммиты в ветке: `354addd6` — пустые списки сервера, `178cb25d` — TS-типы и CI, `94f7ac42` — zod-валидация клиента, `e7a8bf8c` — отметки плана.

### Сделано

- Сервер (фаза 2): в репозиториях `user-flower`, `seed`, `notification`, `flower`, `user` пустые выборки и `paginateEntries` возвращают не-nil срезы; mock-репозитории приведены к тому же поведению. Добавлены repository-тест на пустой SQLite (flowers, user-flowers, seeds, notifications, users, leaderboard + offset 100) и HTTP-тесты `/api/me` нового пользователя (`flowers: []`, `seeds` — массив), `/api/flowers/user/:id`, `/api/notifications`, `/api/leaderboard?tab=fd|streak|seeds&offset=100` (`[]`), `/api/seeds` после расхода стартового семени (массив с `quantity: 0`).
- Типы и CI (фаза 3): добавлен devDependency точно `openapi-typescript@7.13.0` (peer warning на TS 6.0.3, typecheck зелёный), скрипт `bun run generate:api` → `src/infrastructure/generated/openapi.types.ts`; файл и `generated/index.ts` (реэкспорт типов для барреля слоя) закоммичены, `generated/**` исключён из eslint. В `release.yml` job `test` добавлен шаг: `./scripts/generate-openapi.sh`, проверка `test -f` + `git ls-files --error-unmatch` + `git diff --exit-code` для `docs/openapi.json`, затем `bun run generate:api` и те же проверки для `openapi.types.ts`.
- Zod-валидация (фаза 4): `HttpRequestOptions`/`HttpPort` получили опциональные `requestSchema`/`responseSchema` (`ZodType`), `FetchHttpAdapter` валидирует тело до fetch и ответ после успешного статуса; при ошибке — новый `ApiValidationError` (отдельно от `ApiError`) с русским сообщением («Некорректный запрос/ответ сервера…»), битый JSON и `null` вместо массива отклоняются. Схемы всех запросов/ответов — в `src/infrastructure/shared/api-validation.helper.ts`, баррель `shared/index.ts`, все 7 `api-*.repository.ts` передают схемы (включая `StatusResponse` для void-методов). В `eslint.config.js` добавлено `applicationPackages: ["zod"]` (zod разрешён в `application` по bnd-03).
- Привязка схем к контракту: `api-validation.helper.test.ts` содержит type-level проверки `z.output<typeof schema>` против `components["schemas"]` из `openapi.types.ts` (через баррель `circle/infrastructure`) и runtime-тесты пустого `/api/me`, optional-полей, enum и `null` вместо массивов. Тесты адаптера и репозиториев покрывают валидные и битые ответы, валидацию запроса до fetch, пустой `/api/me` + `GardenMapper.split`, а также что все 20 методов репозиториев передают схемы; `garden.mapper.test.ts` покрывает пустой сад.
- Полные проверки: `make test`, `make build`, `./scripts/generate-openapi.sh` (diff спеки пустой), `cd apps/circle && bun run typecheck && bun run lint && bun run test` (28 тестов) — зелёные. `docs/curl-tests.md` и `docs/game-logic.md` не менялись: поведение и так описано, новых ответов нет.
- Релиз и деплой (фаза 5): ветка запушена, CI на ветке зелёный (`51100368931`); fast-forward merge в `master` (`e7a8bf8c`), CI на master зелёный (`51100714720`): semantic-release выпустил `v1.1.0`, оба образа `ghcr.io/iwwwanow/garden-server:1.1.0` и `garden-circle:1.1.0` опубликованы. Renovate PR не пришёл (последний прогон/dashboard — 13:06 UTC), по плану вручную обновлён `iwwwanow_infrastructure/stacks/ru-timeweb/garden/compose.yml` на `1.1.0` коммитом `c54fbb6`; doco-cd задеплоил, оба контейнера healthy на `1.1.0`.
- Smoke прода: `/healthz` — тело `{"status":"ok"}`; `/` и `/home` — 200 `text/html` 691 B с `id="app"`, новый JS-бандл `/assets/index-MrHQVN-a.js` 200 (567631 B); новый пользователь через API: `/api/me` → `flowers: []` и `seeds`-массив, `/api/flowers/user/:id` → `[]`, `/api/notifications` → `[]`, `/api/leaderboard` с `offset=100` по `fd`/`streak`/`seeds` → `[]`. Smoke-аккаунт удалён из прод-SQLite, `smoke_users=0`, `PRAGMA integrity_check` = ok (существующие user/seed не тронуты).

### Решения

- Zod-схемы размещены в `infrastructure/shared/api-validation.helper.ts` вместо `infrastructure/validation/api.schemas.ts`: правила имён (`helper` только в `shared`, `schema` только в `db/schema`) и границы слоёв не дают `shared` импортировать `infrastructure/generated`. Связь с generated-типами держит type-level тест, а не отключение правил линтера.
- `ApiValidationError` отдельный от `ApiError`, сообщения на русском; UI показывает их через `errorText`.
- Прод-контейнеры обновлены вручную тегом `1.1.0`, т.к. Renovate PR не появился; ветки Renovate с garden не было, конфликта нет.

### Проверка

- `go vet ./... && go test ./...`, `bun run typecheck && bun run lint && bun run test && bun run build`, `make test && make build`, `./scripts/generate-openapi.sh` — зелёные.
- CI: ветка и master (test + semantic-release + docker) — успешно; тег `v1.1.0`.
- Прод: образы/контейнеры `1.1.0` healthy; smoke тела ответов и нового пользователя пройден; прод-БД очищена от smoke-аккаунта.
- Worktree и ветка `feat/openapi-typing` удалены после пуша дневника.

### Подводные камни

- В `apps/circle/eslint.config.js` `applicationPackages` по умолчанию пуст (в отличие от service-профиля, где zod разрешён автоматически); для типа `ZodType` в `http.port.ts` пришлось явно указать `applicationPackages: ["zod"]`.
- Сгенерированный `openapi.types.ts` лежит в `infrastructure/generated`, который boundaries считает слоем `infrastructure`; импорт из `shared` запрещён. Промежуточный `generated/index.ts` и экспорт из `infrastructure/index.ts` дают type-level доступ тестам через баррель слоя.
- В shell на zsh нельзя использовать переменную `path` в цикле — затирает `PATH`; для путей использовать другое имя.
- HTML клиента монтируется в `#app`, а не `#root`.

### Остаток

- Открытых пунктов плана нет; остаётся только удаление ветки/worktree после этого коммита.

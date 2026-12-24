---
status: open
topics: [garden, server, openapi, client, typing, zod]
---
# 2026-12-22 — garden: OpenAPI Go-сервера (swag) и типизация/валидация клиента (zod)

## Порядок работ

1. [ ] Создать изолированный worktree от master — `git -C ~/Projects/iwwwanow_garden worktree add ../iwwwanow_garden-openapi -b feat/openapi-typing master`; приёмка: работаем в отдельном worktree, основной checkout с dirty sphere-файлами не тронут.
2. [ ] Добавить swag-аннотации и скрипт генерации OpenAPI — `cd apps/server && go test ./...`, `scripts/generate-openapi.sh` с закреплённым `swag@v1.16.6` (как в owo); приёмка: `docs/openapi.json` генерируется воспроизводимо и покрывает все прод-эндпоинты (auth, me, flowers, seeds, herbarium, leaderboard, notifications, users, healthz); пустые списки в схемах — массивы (`[]`), не `null`.
3. [ ] Закрепить проверку в CI — в `.github/workflows/release.yml` job `test`: генерация + `git diff --exit-code -- docs/openapi.json`; приёмка: изменение handler без регенерации спеки валит CI.
4. [ ] Сгенерировать TS-типы клиента из `docs/openapi.json` — закреплённый pinned-генератор (например `openapi-typescript`, без `^`/`~`), подключить в `apps/circle/src/application`/`infrastructure`; приёмка: типы API-границы из контракта, ручные дубли типов сверены/убраны.
5. [ ] Добавить zod 4.6.5 валидацию запросов/ответов в HTTP-адаптере клиента — `cd apps/circle && bun run test`; приёмка: схемы для всех ответов/запросов, некорректный ответ (в т.ч. `null` вместо массива) даёт контролируемую ошибку/обработку, unit-тесты на валидные и битые ответы.
6. [ ] Закрыть клиентскую ошибку из `journal/backlog/2026-12-22_circle-client-runtime-error.md` — сервер отдаёт `[]` для пустых списков (инициализировать срезы), клиент нормализует/валидирует; приёмка: новый пользователь на `/home` не падает, тесты на `/api/me`, `/api/flowers/user/:id` с пустыми данными.
7. [ ] Полные проверки и документация — `cd apps/server && go vet ./... && go test ./...`; `cd apps/circle && bun run typecheck && bun run lint && bun run test && bun run build`; обновить `docs/curl-tests.md`/`docs/game-logic.md` при изменениях ответов; приёмка: всё зелёное.
8. [ ] Коммит, релиз и деплой — Conventional Commits в ветку, merge в master, semantic-release, обновление тегов в `iwwwanow_infrastructure/stacks/ru-timeweb/garden/compose.yml`; приёмка: CI зелёный, прод на новой версии, smoke проверяет тело ответа/страницы (не только коды); после merge удалить ветку и worktree.

## Цель и приёмка

- Go-сервер отдаёт OpenAPI-спеку как источник контракта (swag pinned, как в owo, генерация скриптом, проверка актуальности в CI), а React/TS-клиент получает из неё типы и валидирует запросы/ответы через `zod` 4.6.5, исключая расхождения вроде `null` вместо `[]`.
- Проверяемые критерии: спека покрывает все эндпоинты и генерируется детерминированно; CI ловит устаревшую спеку; типы клиента сгенерированы из спеки; zod-схемы покрывают ответы/запросы и проверены тестами; `/home` нового пользователя работает; Go и circle проверки зелёные; прод обновлён и smoke пройден (с проверкой содержимого); ветка и worktree удалены.
- Вне области: TMA SDK, SSR, Playwright e2e, Feed, 3D, переезд на Postgres, изменение игровой семантики кроме исправления пустых списков.

## Контекст и ограничения

- Прод `https://circle.garden.iwwwanow.ru` на `ru-timeweb`, образы `garden-server`/`garden-circle` `1.0.3`, инфра `iwwwanow_infrastructure` `master` `d407ae6`, garden `master` `976b8161`; основной checkout `/home/iwwwanow/Projects/iwwwanow_garden` на `feat/sphere-gpu-lab` с dirty sphere-файлами — не трогать, работать в отдельном worktree.
- Образец owo: `/home/iwwwanow/Projects/iwwwanow_owo/scripts/generate-openapi.sh` — `SWAG_VERSION="v1.16.6"`, `swag init` с `--outputTypes json`, результат `docs/public/openapi.json`; CI (`docs.yml`) сверяет `git diff --exit-code -- docs/public/openapi.json` и обновляет `info.version` из тега.
- Сервер: Go 1.26.2, chi v5, SQLite, профиль `service` (`apps/server/AGENTS.md`), миграции goose embedded; клиент: React 19.3.1 + `@cloudflare/kumo` 2.22.0 + Tailwind 4.3.5 + Vite 8.4.4, Bun с `exact = true`, `zod` 4.6.5 уже в `apps/circle/package.json`; ESLint покрывает `.ts`, не `.tsx` (отступление в `apps/circle/AGENTS.md`).
- CI: `.github/workflows/release.yml` — `test` на любую ветку (setup-go 1.26.2, setup-bun 1.4.2), `release`/`docker` на master; `NODE_AUTH_TOKEN`/BuildKit secret `npm_token` для `@iwwwanow/eslint-config`.
- Все версии — точные пины, без `^`/`~`/`latest`; `zod` уже закреплён `4.6.5`.
- Связанные заметки: `journal/backlog/2026-12-22_garden-openapi-typing.md`, `journal/backlog/2026-12-22_circle-client-runtime-error.md`; текущее состояние — `journal/diary/2026-12-22_circle-current-state.md`.

## Решения и обоснования

| Решение | Почему | Отклонённые варианты |
| --- | --- | --- |
| swag (pinned `v1.16.6`), скрипт генерации и CI-проверка актуальности — как в owo | Уже проверенный в личном контуре подход; спека лежит в репо, дрейф ловится CI | ручной `openapi.yaml`, генерация только локально |
| Валидация клиента — точно `zod` `4.6.5` | Уже в зависимостях `apps/circle` (peer Kumo) и закреплён; единый слой валидации на границе API | yup/valibot/без рантайм-валидации |
| TS-типы из `docs/openapi.json` pinned-генератором (выбрать и закрепить на старте, напр. `openapi-typescript`) | Типобезопасность без ручных дублей | ручные интерфейсы |
| Сервер отдаёт `[]` для пустых списков + клиентская защита/zod | Устраняет причину `TypeError: e is not iterable` и подобные | только заплатка на клиенте |
| Работа в изолированном worktree `~/Projects/iwwwanow_garden-openapi`, ветка `feat/openapi-typing` от master | Основной checkout занят dirty sphere-файлами; чистая история и безопасный откат | работа в основном checkout |

## Фазы

### 1. OpenAPI-спека сервера (пункты 2–3)

- Добавить `swag`-аннотации к `cmd/server/main.go` и handler-методам (или отдельный `docs`-пакет), описать `@title`, `@version`, `@BasePath /api`, security (`BearerAuth`), модели/ответы, включая `[]` для пустых списков; dev-роуты в прод-спеку не включать или пометить.
- `scripts/generate-openapi.sh`: pinned `go run github.com/swaggo/swag/cmd/swag@v1.16.6 init ...` → `docs/openapi.json`; версию `info.version` при необходимости подставлять из тега/APP_VERSION (как в owo, но не ломать `git diff --exit-code` между релизами — зафиксировать правило).
- В job `test` CI добавить генерацию и `git diff --exit-code -- docs/openapi.json`.
- Проверка: `scripts/generate-openapi.sh`, `go vet ./... && go test ./...`; повторная генерация даёт пустой diff.
- Откат: отдельный коммит; удалить скрипт/аннотации/спеку и шаг CI.

### 2. Клиент: типы и zod-валидация (пункты 4–6)

- Выбрать и закрепить pinned-генератор TS-типов (напр. `openapi-typescript`) и скрипт `bun run generate:api` → `apps/circle/src/application/.../api.types.ts`; подключить в мапперы/адаптер.
- В `infrastructure/adapters` (HTTP-адаптер) добавить zod-схемы ответов/запросов и `.parse`/safeParse с понятной ошибкой; закрыть `null`→`[]` на сервере и клиенте.
- Тесты: адаптер с валидными/битыми ответами; пустой `/home`/`/api/me`/`/api/flowers/user/:id`; `bun run typecheck && bun run lint && bun run test && bun run build`.
- Откат: отдельный коммит; сгенерированные типы и схемы убираются вместе с ним.

### 3. Проверки, релиз, деплой (пункты 7–8)

- Полные проверки, обновление docs при изменении контрактов, коммиты Conventional Commits, merge в master, semantic-release, обновление тегов в инфре (doco-cd), smoke с проверкой тела HTML/API.
- Откат: revert коммита/предыдущий рабочий тег в compose (как в `journal/diary/2026-12-22_circle-host-routing-fix.md`).

## Риски и подводные камни

- Генератор `info.version` из тега без коммита спеки может ломать `git diff --exit-code` — правило версии зафиксировать при реализации (например, версия не в генерируемом файле или обновляется в релизном CI без проверки).
- `swag` с chi-роутером требует явных аннотаций на каждый handler; следить, чтобы спека не расходилась с реальными путями (`/healthz`, `/flowers/*`).
- Клиент ESLint не покрывает `.tsx`; типы/схемы держать в `.ts`, границы компонентов проверять ревью.
- `zod` 4.6.5 уже в зависимостях: не поднимать/менять версию без необходимости; точные пины для нового генератора.
- В основном checkout dirty sphere-файлы: не работать там и не трогать их; после merge удалить ветку и worktree.

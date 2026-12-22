---
status: open
topics: [garden, server, openapi, client, typing, zod]
---
# 2026-12-22 — garden: OpenAPI-контракт Go-сервера и типобезопасный клиент

В Go-сервер (`apps/server`) нужно добавить OpenAPI-спецификацию как источник контракта API — по образцу owo: там используется swag (`v1.16.6`), `scripts/generate-openapi.sh` генерирует `docs/public/openapi.json` из аннотаций с закреплённой версией swag, а CI проверяет актуальность спеки через `git diff --exit-code`. На клиенте (`apps/circle`, React + TypeScript) нужно подтянуть типизацию и рантайм-валидацию из этого контракта; валидация — точно на `zod` 4.6.5 (уже закреплён в `apps/circle/package.json` как peer Kumo), чтобы обеспечить типобезопасность на границе API и исключить расхождения вроде `null` вместо `[]`. В объём входит: аннотации и генерация спеки, проверка в CI, генерация типов клиента и zod-валидация запросов/ответов, тесты. План — `journal/plans/2026-12-22_garden-openapi-typing.md`; связанная ошибка клиента — `journal/backlog/2026-12-22_circle-client-runtime-error.md` (подробности — `journal/diary/2026-12-22_circle-current-state.md`).

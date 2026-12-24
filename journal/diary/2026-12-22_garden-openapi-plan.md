---
status: open
topics: [garden, server, openapi, client, typing, zod]
---
# 2026-12-22 — garden: план OpenAPI + zod и изолированный worktree

Продолжение `journal/diary/2026-12-22_circle-current-state.md`, `journal/diary/2026-12-22_circle-host-routing-fix.md`, `journal/diary/2026-12-22_garden-deploy-and-starter-seed.md`. Прод — `https://circle.garden.iwwwanow.ru` на версии `1.0.3`; в `master` garden коммит `976b8161`; основной checkout `/home/iwwwanow/Projects/iwwwanow_garden` на `feat/sphere-gpu-lab` с dirty sphere-файлами — не трогать.

### Сделано

- Заведена и уточнена backlog-заметка `journal/backlog/2026-12-22_garden-openapi-typing.md`: OpenAPI в Go-сервере по образцу owo (swag `v1.16.6`, `scripts/generate-openapi.sh` → `docs/public/openapi.json`, CI проверяет `git diff --exit-code`), типизация клиента из спеки и рантайм-валидация — точно `zod` `4.6.5` (уже закреплён в `apps/circle/package.json` как peer Kumo).
- Создан план `journal/plans/2026-12-22_garden-openapi-typing.md` (status: open): 8 шагов — изолированный worktree `git -C ~/Projects/iwwwanow_garden worktree add ../iwwwanow_garden-openapi -b feat/openapi-typing master`; swag-аннотации и скрипт-генерация спеки; проверка актуальности в CI (`test` job); генерация TS-типов pinned-генератором (напр. `openapi-typescript`); zod-валидация запросов/ответов в HTTP-адаптере клиента; закрытие ошибки `null`→`[]` (`journal/backlog/2026-12-22_circle-client-runtime-error.md`); полные проверки и доки; коммит/релиз/деплой и удаление ветки/worktree. В плане также цель/критерии, контекст, решения, фазы, риски и откаты.
- `journal/planning.md`: пункт про OpenAPI теперь ссылается на план (8 шагов) и бэклог.

### Решения

- Валидация клиента — точно `zod` `4.6.5`, без смены версии (уже закреплён).
- Спека — swag pinned `v1.16.6` и проверка в CI, как в owo.
- Следующую работу делать в изолированном worktree `~/Projects/iwwwanow_garden-openapi`, ветка `feat/openapi-typing` от `master`, чтобы не трогать основной checkout с dirty sphere-файлами.

### Проверка

- Код не менялся; изменения только документация/план/дневник; коммит и пуш в `master`, временный worktree для правок удалён.

### Остаток

- Реализовать план `journal/plans/2026-12-22_garden-openapi-typing.md` в изолированном worktree (OpenAPI-спека, TS-типы, zod-валидация, фикс `null`→`[]`, релиз и деплой).
- Прочее без изменений: отложенные TMA/SSR/Playwright/Feed/3D, Postgres, заметка React/Go в `iwwwanow_architecture`.

## Промпт для продолжения

```text
Продолжаем garden: OpenAPI Go-сервера (swag) + типизация и zod-валидация клиента.

Контекст:
- Репо: /home/iwwwanow/Projects/iwwwanow_garden, ветка master (976b8161 и новее); основной checkout на feat/sphere-gpu-lab с dirty sphere-файлами — не трогать, работать в изолированном worktree
- Дневник: /home/iwwwanow/Projects/iwwwanow_garden/journal/diary/2026-12-22_garden-openapi-plan.md — решения, план, подводные камни, остаток
- План: journal/plans/2026-12-22_garden-openapi-typing.md (8 шагов)
- Бэклог: journal/backlog/2026-12-22_garden-openapi-typing.md и journal/backlog/2026-12-22_circle-client-runtime-error.md
- Прод: https://circle.garden.iwwwanow.ru, образы garden-server/garden-circle :1.0.3, инфра iwwwanow_infrastructure master d407ae6

Сделано: заведены backlog-заметки, план OpenAPI+zod, дневники; прод на 1.0.3 (API-smoke, откат, бэкап проверены); старый worktree и ветка удалены.
Остаток: реализовать план OpenAPI+zod и исправить клиентскую ошибку `TypeError: e is not iterable` (API отдаёт null вместо [] для пустых списков).

Следующий шаг: создать изолированный worktree `git -C ~/Projects/iwwwanow_garden worktree add ../iwwwanow_garden-openapi -b feat/openapi-typing master`, перейти в него и выполнить шаг 1–2 плана — swag-аннотации и `scripts/generate-openapi.sh` для Go-сервера.
```

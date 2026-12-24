---
status: open
topics: [garden, ci-cd, docker, release]
---
# 2026-12-24 — Garden: разделить сборку образов в общем релизе

Сейчас один релизный workflow на `master` (semantic-release + docker-job в `.github/workflows/release.yml`) после каждого релиза собирает и публикует все три образа — `garden-server`, `garden-circle`, `garden-sphere` — с одной версией, даже если изменилось одно приложение; владелец 2026-12-24 заметил, что это выглядит перебором, и просил зафиксировать идею на потом. Варианты разделения: собирать образ только при изменении его путей/стадии Dockerfile (`dorny/paths-filter` или `git diff` по `apps/server`, `apps/circle`, `apps/client.sphere`, `Dockerfile`, `deploy/<app>`), вынести сборки в отдельные job/workflow с фильтрами, либо перейти к отдельным релизам/тегам/пакетам на приложение. Нужно решить отдельно: общий тег монорепозитория и его плюсы/минусы, триггеры для общих изменений (`Dockerfile`, корневые файлы, зависимости), совместимость с Renovate automerge и откатом, экономия сборок/кэша/лимитов GHCR; пока оставить как есть, обработать позже.

Связи: план пункта 9 `journal/plans/2026-12-24_sphere-wasm-hosting.md`, запуск `journal/runs/2026-12-24_sphere-wasm-hosting.md`, релиз `v1.4.0` (2026-12-24), пример общего конвейера `journal/plans/2026-12-20_garden-web-server-deploy.md`.

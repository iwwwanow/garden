---
status: done
topics: [garden, circle, git, release, ui]
---
# 2026-12-26 — circle: публикация в master, релиз v1.5.0 и следующие шаги

Завершение работ по circle после принятия пункта 2 мастер-плана `journal/plans/2026-12-24.master.circle-design-polish.md`; владелец 2026-12-26 выбрал прямой merge в `master` без PR («зачем ПР вообще? почему прям в мастер не можем вмерджить? обычно так и делаем для своих проектов»); подробности публикации — `journal/diary/2026-12-26_circle-design-publication.md`.

### Сделанное
- `feat/circle-design-foundation` (`8bb44cef`) влита в локальный `master` merge-коммитом `65b57a74`; в `feat/circle-design-pages` (`/home/iwwwanow/Projects/iwwwanow_garden-wt-design-pages`) влит обновлённый `master` merge-коммитом `50df0a63`; после вливания в `apps/circle` `typecheck/lint/test` (43 pass) и `build` зелёные.
- Локальный `master` переведён fast-forward на `50df0a63`, журнальные правки по публикации закоммичены (`b84b3cf6`: дневник `journal/diary/2026-12-26_circle-design-publication.md` и отметки в мастер-плане) и запушены: `git push origin master` (`1afd3f2e..b84b3cf6`), без force push и без PR.
- GitHub Actions `Release` на `master` запущен (`51929335671`): к моменту проверки workflow `in_progress`; релиз `v1.5.0` опубликован `2026-12-26T09:40:10Z` (semantic-release, minor из-за `feat(circle)` в пункте 1); docker-джоба ещё выполнялась.
- Все связанные журнальные материалы закоммичены в `wt-master` (`master`) и запушены: планы, дневники `2026-12-25_circle-design-pages.md` / `2026-12-26_circle-design-publication.md`, итоговые заметки, backlog-заметки `2026-12-25_circle-watering-request-picker.md` и `2026-12-25_circle-leaderboard-redesign.md`.
- Ветки `feat/circle-design-foundation` и `feat/circle-design-pages` и worktree `wt-design` / `wt-design-pages` оставлены (уже в `master`); `git status` чистый в `wt-master`, `wt-design`, `wt-design-pages`; основной checkout с dirty sphere-файлами не трогали.

### Решения
- Публикация без PR: для личного репо merge выполняется прямо в `master` (решение владельца 2026-12-26); без force push и rebase.
- Backlog-задачи по фидбэку владельца (запрос полива с выбором пользователя и запрос из чужого профиля; пересмотр рейтинга целиком) вынесены в отдельные задачи и в этот объём не входят.

### Проверки
- `cd apps/circle && bun run typecheck && bun run lint && bun run test && bun run build` — зелёные (43 pass) после вливания `master` в ветку пункта 2.
- `git merge --no-ff` / `git merge --ff-only` прошли без конфликтов; `git diff --check` чистый; границы `apps/server`, `docs/openapi.json`, `apps/circle/src/infrastructure/generated/openapi.types.ts` не изменены.
- `git status` чистый в трёх worktree; `master` = `origin/master` = `b84b3cf6`; CI workflow запущен, релиз `v1.5.0` опубликован.

### Подводные камни
- Локальный `master` был ahead `origin/master` на 10 docs-коммитов: прямой merge в `master` и один push выложили и журнал, и код; стековая ветка пункта 2 после вливания обновлённого `master` содержит всю историю пункта 1 и журнала.
- Push в `master` запускает `.github/workflows/release.yml` (test, semantic-release, docker-образы); на момент последней проверки workflow ещё `in_progress`, а тег `v1.5.0` уже создан.

### Остаток
- Две backlog-задачи по фидбэку владельца — делать отдельно: `journal/backlog/2026-12-25_circle-watering-request-picker.md` (нужно уточнить сценарий выбора пользователя/место на чужой странице, возможно изменение API) и `journal/backlog/2026-12-25_circle-leaderboard-redesign.md` (сначала согласовать направление фичи).
- Старый открытый пункт 3 мастер-плана `journal/plans/2026-12-22.master.circle-kumo-telegram-auth.md` (клиентская авторизация) остаётся незакрытым.
- Опционально: проверить завершение CI/docker-джобы после релиза `v1.5.0` и при желании убрать смерженные ветки/worktree `wt-design` и `wt-design-pages`.

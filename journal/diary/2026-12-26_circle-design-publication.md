---
status: done
topics: [garden, circle, git, release]
---
# 2026-12-26 — circle: публикация дизайн-фундамента и миграции страниц в master

Продолжение закрытого пункта 2 `journal/plans/2026-12-24.master.circle-design-polish.md`; владелец 2026-12-26 выбрал порядок публикации без PR — прямой merge в `master` (цитата владельца: «зачем ПР вообще? почему прям в мастер не можем вмерджить? обычно так и делаем для своих проектов»), без force push и без rebase. Журнал — в `/home/iwwwanow/Projects/iwwwanow_garden-wt-master` (`master`), ветка пункта 1 — `/home/iwwwanow/Projects/iwwwanow_garden-wt-design` (`feat/circle-design-foundation`, `8bb44cef`), ветка пункта 2 — `/home/iwwwanow/Projects/iwwwanow_garden-wt-design-pages` (`feat/circle-design-pages`, `f53dab1b`).

### Сделанное
- `feat/circle-design-foundation` (`8bb44cef`, 5 code/spec-коммитов) влита в локальный `master` merge-коммитом `65b57a74` (`Merge branch 'feat/circle-design-foundation'`) поверх `2736954b` (журнальные docs-коммиты пунктов 1–2 и две backlog-заметки).
- В `wt-design-pages` в `feat/circle-design-pages` влит обновлённый `master` merge-коммитом `50df0a63` (`Merge branch 'master' into feat/circle-design-pages`) без rebase и force push; после вливания в `apps/circle` прогнаны `bun run typecheck`, `bun run lint`, `bun run test` (43 pass), `bun run build` — зелёные.
- Локальный `master` переведён на `50df0a63` fast-forward от `feat/circle-design-pages`; ветка пункта 2 содержит всю историю пункта 1 и журнала.
- Журнальные правки (дневник, планы) закоммичены в `master` локально перед push; push `origin master` выполняется без force push; ветки `feat/circle-design-foundation`/`feat/circle-design-pages` не удалялись, worktree сохранены.
- Рабочий цикл публикации: push в `master` запускает GitHub Actions `.github/workflows/release.yml` (test на любую ветку, semantic-release и docker-образы на master).

### Решения
- Публикация без PR: владелец 2026-12-26 указал, что для своих проектов merge выполняется прямо в `master`; порядок — сначала `feat/circle-design-foundation` в `master`, затем влить обновлённый `master` в `feat/circle-design-pages`, затем `feat/circle-design-pages` в `master` и push `origin master`.
- Без force push и без rebase; merge-коммиты сохраняют историю веток; PR не создавались.

### Проверки
- `git status` чистый в `wt-master`, `wt-design`, `wt-design-pages`; `git merge --no-ff` и `git merge --ff-only` прошли без конфликтов; `git diff --check` чистый.
- `cd apps/circle && bun run typecheck && bun run lint && bun run test && bun run build` в `wt-design-pages` после вливания `master` — зелёные (43 pass).
- `apps/server`, `docs/openapi.json`, `apps/circle/src/infrastructure/generated/openapi.types.ts` не изменены; основной checkout с dirty sphere-файлами не трогали.

### Остаток
- Публикация завершена прямой отправкой `master` в `origin`; при необходимости проверить статус GitHub Actions и релиз после push (semantic-release должен выпустить minor из-за `feat(circle)` в пункте 1).
- Отдельные backlog-задачи по фидбэку владельца не входят: `journal/backlog/2026-12-25_circle-watering-request-picker.md` и `journal/backlog/2026-12-25_circle-leaderboard-redesign.md`.
- Журнальные записи по публикации закоммичены в `wt-master` (`master`).

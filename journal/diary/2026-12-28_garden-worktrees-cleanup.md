---
status: done
topics: [garden, git, worktree]
---
# 2026-12-28 — очистка влитых worktree и веток `feat/server-multiplayer-*`

### Сделанное
- По выбору владельца выполнена очистка влитых локальных worktree и веток `feat/server-multiplayer-circle` и `feat/server-multiplayer-ws` в репозитории `/home/iwwwanow/Projects/iwwwanow_garden` (ветка `master`) по процедуре `clean-git-feature-branches`, а также закоммичен дневник ревью.
- В main checkout на `master` `57c20983`, кроме untracked `journal/diary/2026-12-28_server-multiplayer-circle-review.md`, было чисто; `git worktree list --porcelain` показывал основной worktree и два linked worktree.
- `git fetch --prune origin` принёс новый тег `v1.6.0` (ветки не изменились); `git switch master && git merge --ff-only origin/master` — already up to date, `master...origin/master`.
- `git for-each-ref --merged=origin/master --format='%(refname:short)' refs/heads/` показал влитые ветки `feat/server-multiplayer-circle` (`270a25a7`), `feat/server-multiplayer-ws` (`fdbbd803`) и `master`.
- У обоих linked worktree `git -C <path> status --porcelain` пуст, вершины входят в `origin/master`.
- Удалены: `/home/iwwwanow/Projects/iwwwanow_garden-wt-server-multiplayer-circle` и ветка `feat/server-multiplayer-circle` (была на `270a25a7`); `/home/iwwwanow/Projects/iwwwanow_garden-wt-server-multiplayer-ws` и ветка `feat/server-multiplayer-ws` (была на `fdbbd803`). Удаление — через `git worktree remove <path>` без `--force` и `git branch -d -- <branch>`; remote-ветки не трогались.
- Дневник ревью закоммичен: `f0c23fa0` (`docs(journal): record circle merge review`), 1 файл, +30 строк.
- Текущее состояние на момент записи: worktree остался только основной `/home/iwwwanow/Projects/iwwwanow_garden`; `git branch -vv` — только `* master f0c23fa0 [origin/master: ahead 1]`; `git status --short --branch` чистый, `master...origin/master [ahead 1]`. Агентом push/PR не выполнялись; предыдущий коммит `57c20983` был автоматически запушен git-sync (reflog `origin/master`: `update by push`, 2026-12-28 16:11:08), поэтому `f0c23fa0` может быть запушен git-sync позже.

### Решения
- Удалять только подтверждённо влитые в `origin/master` ветки и только чистые linked worktree (обе вершины — предки `origin/master`); локальная очистка без push/PR; коммит дневника ревью — по просьбе владельца.
- Отклонено: `--force`, удаление remote-веток, push/PR агентом.

### Проверки
- Тесты/сборки не запускались (выполнялись только git-операции).
- Проверены `git status --short --branch`, `git worktree list --porcelain`, `git branch -vv`, `git diff --cached --check` перед коммитом дневника; после удаления `git worktree list` показывает только основной worktree, `git branch -vv` — только `master`.

### Подводные камни
- `git fetch --prune origin` попутно получил тег `v1.6.0`.
- На момент записи `master` опережает `origin/master` на 1 коммит до возможного автопуша git-sync.
- В старом дневнике ревью `journal/diary/2026-12-28_server-multiplayer-circle-review.md` осталась историческая фраза об оставшихся worktree — это прошлое состояние, не редактировалось.

### Остаток
- Открыты пункты 3 (клиент sphere native+WASM) и 4 (логика подключения/FPS) мастер-плана `journal/plans/2026-12-25.master.server-multiplayer.md`; для каждого нужен отдельный `log-work-plan`/запуск.
- Влитых локальных веток/worktree больше не осталось; возможный `f0c23fa0` в origin зависит от git-sync.
- Связанные записи: дневник ревью `journal/diary/2026-12-28_server-multiplayer-circle-review.md`, подробный дневник реализации `journal/diary/2026-12-28_server-multiplayer-circle.md`, мастер-план `journal/plans/2026-12-25.master.server-multiplayer.md`.

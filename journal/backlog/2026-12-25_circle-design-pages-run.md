---
status: done
topics: [garden, circle, ui, design, kumo, uiu]
---
# 2026-12-25 — Итог запуска: circle, миграция 11 страниц (пункт 2)

План `../plans/2026-12-25_circle-design-pages.md`, мастер `../plans/2026-12-24.master.circle-design-polish.md` (пункт 2), D1/D2 (`2026-12-25_circle-design-pages-base.md`, `2026-12-25_circle-design-pages-scope.md`); все 11 страниц переведены на примитивы/токены и token-based `app-*` классы страничных паттернов (`app-page-head/title`, `app-state`, `app-detail-media/badge/fd`, `app-meta-list`, `app-divider-label`, `app-form-card/stack`, `app-list-row`, `app-sticky-row`, `app-screen--bare/--with-sticky`); ушли старые литералы и `Badge variant="outline"`; `docs/ui-spec.md` актуализирован на английском; тексты/маршруты/логика/`/auth`/DevPanel сохранены; `apps/server`, `docs/openapi.json`, `openapi.types.ts` не изменены.

Проверки: `typecheck`, `lint`, `test` (43 pass), `build` зелёные; `rg` чист; CDP-скриншоты 32 состояния × light/dark (fullPage + viewport, 128 PNG) и датасет в `/tmp/opencode/circle-design-pages-check/` (`README.md`, `checks*.json`); overflow 0 на 320/390/402; тёмная схема с принудительным `dataset.mode="dark"` проверена; sticky-строка 53px с компенсацией 56px (padding-bottom 164px), последняя строка выше sticky на 320/390/402; ошибка консоли только известный 404 `/favicon.ico`; стенд остановлен; харнесс и скриншоты не коммитились.

Ветка `feat/circle-design-pages` в `/home/iwwwanow/Projects/iwwwanow_garden-wt-design-pages` от `8bb44cef`, локальные коммиты без push: `e03bbf6d`, `f53dab1b`; журнал — локально в `master` (`/home/iwwwanow/Projects/iwwwanow_garden-wt-master`); владелец принял скриншоты 2026-12-25 («отлично», раунд 1). Ограничения/точка продолжения: ветка стековая — перед публикацией после пункта 1 влить обновлённый `master` без force push; push/PR только по отдельному согласию; backlog-заметки по фидбэку владельца: `2026-12-25_circle-watering-request-picker.md` и `2026-12-25_circle-leaderboard-redesign.md`.

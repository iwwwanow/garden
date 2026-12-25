---
status: done
topics: [sphere, cpp, raylib, rmlui, ui, context-menu]
---
# 2026-12-24 — Итог пункта 10: контекстное меню по ЛКМ на RmlUi

Пункт 10 мастер-плана `journal/plans/2026-12-20.master.sphere-raylib-game.md` выполнен по плану `journal/plans/2026-12-24_sphere-context-menu.md` в запуске `journal/runs/2026-12-24_sphere-context-menu-and-textures.md`. UI-платформа — RmlUi по решению владельца 2026-12-24 (`journal/backlog/2026-12-24_sphere-ui-platform.md`): RmlUi 6.3 pinned (`ba95ffe8bfb6370efb2cdcca927eaad4710c5413`), статическая сборка из исходников `scripts/build-rmlui.sh native|web` в `.cache/rmlui-6.3/`, API 6.3 без Compatibility, шрифт LiberationSans (OFL 1.1).

Контекстное меню по ЛКМ на цветке: меню у курсора с кнопкой «Полить», клик вне/Esc/ПКМ закрывает, fallback при ошибке RmlUi/шрифта — прямой ЛКМ-`interact`; `src/game/` остаётся без raylib. Проверено: `make -C apps/client.sphere native` и `web` зелёные, `docker build --target sphere-runtime` EXIT:0; web smoke headless Chromium (открытие/полив/disabled/Esc/ПКМ/resize, без `err:`/исключений); native Xwayland+XTest (открытие, `context_menu_water`, `water_actions=1`, Esc) и fallback-лог при сломанном `context_menu.rml`. Подробности, ограничения и честные оговорки — `journal/diary/2026-12-24_sphere-context-menu.md`.

Точка продолжения: следующий пункт запуска `journal/runs/2026-12-24_sphere-context-menu-and-textures.md` (текстуры). Ограничения: touch-меню по ЛКМ недоступно, native HiDPI scissor, CSS-трансформы/фильтры/слои RmlUi не реализованы, native headless-скриншоты не получились. Локальный коммит без push; внешние действия не выполнялись.

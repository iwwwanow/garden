---
status: open
topics: [sphere, raylib, rmlui, ui, context-menu]
---
# 2026-12-25 — Sphere: Esc при открытом контекстном меню закрывает окно игры

При открытом контекстном меню нажатие Esc закрывает окно с игрой, хотя должно только закрывать меню и оставлять окно открытым. Причина: `ContextMenuUi::ProcessInput` в `apps/client.sphere/src/infrastructure/ui/context_menu_ui.cpp` при Esc выставляет `close_requested` для меню, но нажатие также видит `WindowShouldClose()` в `src/game_main.cpp` (raylib по умолчанию использует Esc как клавишу выхода из окна). Нужно: Esc при открытом меню закрывает только меню, окно игры остаётся. Статус: не исправлено, владелец сказал «займусь позже»; согласовано — Esc закрывает только меню, способ реализации открыт.

Ссылки: `journal/backlog/2026-12-24_sphere-context-menu-close.md`, `apps/client.sphere/src/infrastructure/ui/context_menu_ui.cpp`, `apps/client.sphere/src/game_main.cpp`.

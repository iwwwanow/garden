---
status: open
topics: [sphere, raylib, input, rmlui, context-menu]
---
# 2026-12-25 — Sphere: ПКМ при открытом контекстном меню не должна запускать перемещение

При открытом контекстном меню нажатие ПКМ сейчас не только закрывает меню, но и запускает перемещение персонажа. Владелец ожидает первый вариант логики: ПКМ при открытом меню только закрывает меню, без команды перемещения. Причина в коде: `ContextMenuUi::ProcessInput` в `apps/client.sphere/src/infrastructure/ui/context_menu_ui.cpp` выставляет `suppress_right_click` только когда ПКМ началась над меню (`rmb_started_over_menu`), поэтому при ПКМ вне меню `InputMapper` в `apps/client.sphere/src/game/input/input_mapper.cpp` получает `right_pressed` и отправляет `move_to`. Нужно подавлять ПКМ-перемещение на клик при открытом меню, оставив только закрытие меню. Не исправлено; владелец сказал «займусь позже», ожидаемое поведение согласовано, а способ реализации — нет.

Ссылки: `journal/backlog/2026-12-24_sphere-context-menu-close.md`, `apps/client.sphere/src/infrastructure/ui/context_menu_ui.cpp`, `apps/client.sphere/src/game/input/input_mapper.cpp`.

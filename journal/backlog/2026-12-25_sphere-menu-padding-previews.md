---
status: open
topics: [sphere, rmlui, ui, context-menu, design]
---
# 2026-12-25 — Sphere: уменьшить отступы контекстного меню по uiu с preview-вариантами

У контекстного меню слишком большие отступы; владелец хочет уменьшить их согласно `iwwwanow_uiu`. Перед внесением изменений нужно сделать несколько preview-вариантов и показать на согласование владельцу. Работа не начата: по словам владельца, «займусь позже». Согласовано направление — уменьшить отступы согласно uiu; конкретные значения и выбранный preview-вариант не согласованы, их нужно утвердить до правок. Текущее состояние после коммита `8faffb2c` (`fix(sphere): restyle context menu with uiu link theme`): панель меню в `apps/client.sphere/assets/ui/context_menu.rcss` имеет `padding: 6px 8px` и `width: 96px`, а ссылка в `apps/client.sphere/assets/ui/theme.rcss` — 14px/16px и `padding: 8px` (строка 32px); подход зафиксирован в `apps/client.sphere/AGENTS.md`.

Ссылки: `apps/client.sphere/assets/ui/context_menu.rcss`, `apps/client.sphere/assets/ui/theme.rcss`, `apps/client.sphere/AGENTS.md`.

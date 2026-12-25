---
topics: [sphere, cpp, raylib, rmlui, ui, textures, lighting, wasm]
status: running
mode: force
started_at: 2026-12-24T22:19:00+03:00
deadline: 2026-12-25T01:45:00+03:00
---
# 2026-12-24 — Sphere: контекстное меню (пункт 10) и текстуры/освещение (пункт 11)

## Полномочия и границы

- Согласовано владельцем 2026-12-24: мастер-план `journal/plans/2026-12-20.master.sphere-raylib-game.md`, пункты 10–11; режим `force`; бюджет 4 часа, абсолютный дедлайн 2026-12-25T01:45:00+03:00 (Europe/Moscow).
- Разрешено: записи журнала (runs/plans/backlog/diary), локальные сборки и тесты в изоляции, изменение кода в `apps/client.sphere` и связанных ассетов/CMake/скриптов, временные инструменты только в `/tmp/opencode`, установка зависимостей, локальные коммиты в `feat/sphere-gpu-lab`.
- Запрещено: нагрузочные прогоны/бенчмарки; внешние действия (git push, PR, GitHub Releases, правки `iwwwanow_infrastructure` — ответ на форму внешних действий не дан, по умолчанию запрещено).
- Указание владельца по пункту 11: теневой подход не утверждён как динамические тени; нужен самый простой вариант — готовые запечённые текстуры с тенью на модель из local-репозитория (`~/Projects/iwwwanow_garden_local`); если цветные — привести к палитре проекта (ЧБ) и контрасту, консистентному с другими объектами сцены, чтобы модель не выделялась.
- Рабочее дерево на старте: `/home/iwwwanow/Projects/iwwwanow_garden`, ветка `feat/sphere-gpu-lab`, HEAD `1afd3f2e`; в основном checkout есть незакоммиченные журнальные правки другого сеанса (решение RmlUi 2026-12-24, `journal/planning.md`, мастер-план, два бэклога) — не терять, учитывать в плане. Worktrees `wt-kumo`, `wt-master`, `wt-telegram-sdk` чистые; активных запусков нет.

## Активные планы

- Мастер-план: `journal/plans/2026-12-20.master.sphere-raylib-game.md` (пункты 10–11).
- Пункт 10: `journal/plans/2026-12-24_sphere-context-menu.md` (RmlUi, меню по ЛКМ).
- Пункт 11: `journal/plans/2026-12-24_sphere-textures-lighting.md` (готовые L2-текстуры из local-репозитория, ЧБ, освещение по указанию владельца).
- Оба плана созданы через `docs-writer`; отправлены на ревью `plan-reviewer`.

## Прогресс

- 22:20 — запуск начат, прочитаны мастер-план, решения по RmlUi, бэклоги, ревью и записи прошлых запусков; начата разведка `apps/client.sphere` и ассетов local-репозитория.
- 22:22 — найдены готовые текстуры `MDwarf_m000_*` в `~/Projects/iwwwanow_garden_local/interlude/systextures/mdwarf.utx` (14 шт., цветные; извлечены в `/tmp/opencode/dwarf_tex`), подтверждено соответствие мешам; созданы дочерние планы пунктов 10 и 11, добавлены ссылки в мастер-план; запущено ревью обоих планов.
- 22:30 — ревью раунда 1: пункт 10 — «готов с правками» (веб FreeType/CMAKE_MODULE_PATH, явные цели Makefile, доставка UI-файлов, DPI/координаты, порядок ввода/Esc, API RmlUi 6.3/premultiplied, шрифт, контракт UI, ошибки/fallback, LINK_DEPENDS, DOM-overlay, init/shutdown, debug/synthetic ЛКМ, rollback), пункт 11 — «переделать» (baseline `gnome.glb`: 668 380 байт / SHA256 `2b3fb07c…` / 6 JSON-мешей / 3 клипа / 1 материал `baseColorFactor 0.8`; разделение `material_0` на 6 материалов/изображений; альфа 32-битных TGA; изоляция чужих hunks мастер-плана; закрытие бэклога теней). Планы исправлены, запущены раунды 2 обоих ревью.
- 2026-12-25T13:10 — сессия была приостановлена после сборки RmlUi; продолжена по явной команде владельца `continue`. Дедлайн 2026-12-25T01:45 истёк во время паузы; работа продолжена без расширения объёма и без внешних действий.
- Пункт 10 — выполнен и проверен: RmlUi 6.3 собран native/web, подключён к CMake/Makefile/Docker; меню на RmlUi работает (открытие по ЛКМ на цветке, «Полить»/disabled, клик вне/Esc/ПКМ, resize), native/web сборки зелёные, `docker build --target sphere-runtime` EXIT:0; web smoke `cast start action=1`, repeated disabled click не добавляет cast; native XTest: `water_actions=1`, `cast start action=1`, Esc закрывает. Дневник `journal/diary/2026-12-24_sphere-context-menu.md`, итог `journal/backlog/2026-12-24_sphere-context-menu-close.md`. План `journal/plans/2026-12-24_sphere-context-menu.md` закрыт, пункт 10 мастера отмечен.
- Пункт 11 — текстуры готовы: скрипт `prepare_gnome_textures.py` экспортирует `gnome.glb` с 6 ЧБ-текстурами, 6 материалами, клипами idle/run/cast и 76 костями; толщина тона 40..175 (средние 95.6–123.9); `gnome.glb` 968 188 байт, SHA256 `2bc0e8a1c7a577454fe214a3d899b258bf85013df6d542d228295d0f40d318de`; POSITION min/max совпадают с baseline; native/web загружают 6 материалов/6 изображений, cast работает; web-скриншот `/tmp/opencode/item11-web2.png` (текстуры ЧБ, контраст согласован). Осталось: документы/бэклог/мастер и коммиты.

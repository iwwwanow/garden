---
status: done
topics: [sphere, cpp, raylib, textures, lighting, grayscale, wasm]
---
# 2026-12-24 — Итог пункта 11: текстуры и освещение гнома

Обновление 2026-12-25: растровые текстуры заменены плоскими гранями гнома и общей 6-тоновой палитрой uiu (подтверждена и согласована владельцем 2026-12-25) — `journal/diary/2026-12-25_sphere-gnome-flat-palette.md`.

Пункт 11 мастер-плана `journal/plans/2026-12-20.master.sphere-raylib-game.md` выполнен по плану `journal/plans/2026-12-24_sphere-textures-lighting.md` в запуске `journal/runs/2026-12-24_sphere-context-menu-and-textures.md`. Решение владельца 2026-12-24 (ответ на форму запуска): динамические тени не утверждены; самый простой вариант — готовые запечённые текстуры с тенью на модельке из local-репозитория; цветные привести в ЧБ, контраст согласовать с другими объектами сцены, чтобы модель не выделялась. Бэклог теней `journal/backlog/2026-12-23_sphere-model-shadows.md` переведён в `done`.

Готовые L2-текстуры `~/Projects/iwwwanow_garden_local/interlude/systextures/mdwarf.utx` приведены в ЧБ (нормализация по перцентилям p2..p98 в диапазон `TONE_LOW=40.0`..`TONE_HIGH=175.0`, opaque PNG `R=G=B`), 6 материалов/6 встроенных PNG — в новом `apps/client.sphere/assets/models/gnome.glb` (968 188 байт, SHA256 `2bc0e8a1c7a577454fe214a3d899b258bf85013df6d542d228295d0f40d318de`). Скрипт `apps/client.sphere/scripts/blender/prepare_gnome_textures.py` (Blender 5.3.1 headless): извлечение через `umodel -game=l2 -path=<interlude> -export -png -out=<tmp>/gnome-textures-XXXX -obj=<имя> systextures/mdwarf.utx`, luminance 0.2126R+0.7152G+0.0722B, 6 материалов `gnome_b/f/g/l/bh/u`. Подробности — `journal/diary/2026-12-24_sphere-textures-lighting.md`.

Проверено: `make -C apps/client.sphere native` и `make -C apps/client.sphere web` зелёные, `rg -n 'raylib|rlgl' apps/client.sphere/src/game` пуст; native headless sway/Xwayland (`Materials count: 6 (+1 default)`, 6 `IMAGE` 256x256/512x512 R8G8B8, `[model] loaded clips: idle=38 run=26 cast=61`); web headless Chromium (гном с ЧБ-текстурами, не выделяется); web smoke с меню и поливом (`cast start action=1`/`cast end`, без `err:`/исключений). Docker-стадия `sphere-runtime` с новым GLB пересобирается отдельно (см. `/tmp/opencode/item11-docker.log` в дневнике); предыдущая пересборка образа в пункте 10 прошла.

Ограничения: без динамических теней (решение владельца); остальные объекты сцены — сплошные цвета палитры uiu без отдельных текстур; текстуры L2 (`mdwarf.utx`) — локальное использование, публикация в релиз/внешний хостинг только по отдельному решению владельца; альфа-канал исходных текстур отброшен (opaque); native HiDPI/touch-ограничения пункта 10 не менялись. Локальный коммит без push; внешние действия не выполнялись.

Ссылки: план `journal/plans/2026-12-24_sphere-textures-lighting.md`, мастер-план `journal/plans/2026-12-20.master.sphere-raylib-game.md`, дневник `journal/diary/2026-12-24_sphere-textures-lighting.md`, запуск `journal/runs/2026-12-24_sphere-context-menu-and-textures.md`, бэклог теней `journal/backlog/2026-12-23_sphere-model-shadows.md`.

---
status: done
topics: [sphere, cpp, raylib, textures, lighting, grayscale, wasm]
---
# 2026-12-24 — Sphere: текстуры и освещение гнома (пункт 11)

Мастер-план `journal/plans/2026-12-20.master.sphere-raylib-game.md` (пункт 11), план `journal/plans/2026-12-24_sphere-textures-lighting.md`, запуск `journal/runs/2026-12-24_sphere-context-menu-and-textures.md`, бэклог `journal/backlog/2026-12-23_sphere-model-shadows.md` переведён в `done`. Решение владельца 2026-12-24 (ответ на форму запуска): динамические тени не утверждены; самый простой вариант — готовые запечённые текстуры с тенью на модельке из local-репозитория; цветные привести в ЧБ, контраст согласовать с другими объектами сцены, чтобы модель не выделялась. Репозиторий `~/Projects/iwwwanow_garden`, ветка `feat/sphere-gpu-lab`.

### Исходники

- `~/Projects/iwwwanow_garden_local/interlude/systextures/mdwarf.utx`, 14 текстур `MDwarf_m000_*`; выбраны 6: `MDwarf_m000_t1000_b` → меш `MDwarf_m000_b`, `MDwarf_m000_t00_f` → `MDwarf_m000_f`, `MDwarf_m000_t1000_g` → `MDwarf_m000_g`, `MDwarf_m000_t1000_l` → `MDwarf_m000_l`, `MDwarf_m000_t1000_u` → `MDwarf_m000_u`, `MDwarf_m000_t00_m00_bh` → `MDwarf_m000_m00_bh`; остальные варианты face/hair не использованы.
- У 32-битных TGA (`t00_f`/`t00_m00_bh`) проверена альфа (0/255 cutout), выбран opaque-вывод (raylib 6.2 не читает `alphaMode`/`alphaCutoff`); RGB под alpha=0 заполнен средним тоном.
- Исходный blend `~/Projects/iwwwanow_garden_local/out/blend/dwarf.m.m000.blend` не изменялся.

### Сделано

- Новый скрипт `apps/client.sphere/scripts/blender/prepare_gnome_textures.py` (Blender 5.3.1 headless, PIL/numpy доступны): извлекает 6 текстур через `umodel -game=l2 -path=<interlude> -export -png -out=<tmp>/gnome-textures-XXXX -obj=<имя> systextures/mdwarf.utx`, считает luminance 0.2126R+0.7152G+0.0722B, нормализует по перцентилям p2..p98 в единый диапазон `TONE_LOW=40.0`..`TONE_HIGH=175.0`, сохраняет opaque PNG `R=G=B`, создаёт 6 отдельных материалов `gnome_b/f/g/l/bh/u` с `ShaderNodeTexImage` → Principled Base Color и `baseColorFactor` не занижается (в GLB `baseColorFactor` отсутствует = 1), заменяет слот материала каждому мешу (по 1 primitive), удаляет лишние actions/переименовывает `idle`/`run`/`cast` как `export_character_glb.py`, экспортирует `apps/client.sphere/assets/models/gnome.glb`.
- Итоговые средние тона текстур: `t1000_u` 111.5 (p5=40 p95=174), `t1000_b` 95.6 (40/170), `t00_f` 107.4 (44/162), `t1000_g` 103.7 (40/167), `t1000_l` 123.9 (40/171), `t00_m00_bh` 104.7 (40/169).

### Новый `gnome.glb`

- 968 188 байт, SHA256 `2bc0e8a1c7a577454fe214a3d899b258bf85013df6d542d228295d0f40d318de`; по JSON-чанку 6 mesh-объектов (`MDwarf_m000_b/f/g/l/m00_bh/u`), по 1 primitive, 6 материалов с `baseColorTexture`, 6 встроенных PNG (внешних URI нет), 3 клипа `cast`/`idle`/`run` по 228 каналов (как baseline), 1 skin/76 костей, `POSITION` min/max всех 6 мешей совпадают с baseline `668 380` байт / SHA256 `2b3fb07c2308b405c0d4bdca634f1fc4c63cb7998ff803c157214d0ada60b545` (у старого был 1 материал `material_0`, `baseColorFactor 0.8`, 0 изображений).
- `inspect_glb.py` показывает 3 actions (`cast 0.00-24.00`, `idle 0.00-15.00`, `run 0.00-10.00`), 76 костей и helper `Icosphere` (в GLB его нет); bounds из helper не использовались.

### Обновлено

- `apps/client.sphere/AGENTS.md` (скрипт `prepare_gnome_textures.py`, команда, правило: ассеты моделей `.glb` в `assets/models/`, UI — `assets/ui/`, текстуры извлекаются из `interlude/` через umodel, исходные файлы не коммитятся), `journal/backlog/2026-12-23_sphere-model-shadows.md` (`status: done`, запись решения владельца), план и мастер-план.

### Проверки

- `make -C apps/client.sphere native` (no work to do после обновления GLB — ассет runtime) и `make -C apps/client.sphere web` зелёные; `sphere_web.data` перелинкован 1 442 304 байта, `sphere_web.wasm` 3 493 965 байт; `rg -n 'raylib|rlgl' apps/client.sphere/src/game` пуст.
- Native headless sway/Xwayland запуск (`/tmp/opencode/item11-native.log`): `Materials count: 6 (+1 default)`, 6 `IMAGE` 256x256/512x512 R8G8B8 загружены, `[model] loaded clips: idle=38 run=26 cast=61`, ошибок нет.
- Web headless Chromium (лог `/tmp/opencode/item11-web2.*`, скриншот `/tmp/opencode/item11-web2.png`): 6 материалов/6 изображений, гном с ЧБ-текстурами, не выделяется на фоне пола/цветов/препятствий.
- Web smoke с меню и поливом (`/tmp/opencode/item11-cast.txt`, скриншот `/tmp/opencode/item11-cast.png`): клик по цветку → меню → «Полить» → `cast start action=1`/`cast end`, ошибок `err:`/исключений нет (404 `/favicon.ico` допустим).
- Docker-стадия `sphere-runtime` пересобирается (см. `/tmp/opencode/item11-docker.log`); предыдущая пересборка образа в пункте 10 прошла, а образ с новым GLB пересобирается отдельно.

### Ограничения

- Текстуры L2 (`mdwarf.utx`) — локальное использование, в репозитории уже лежали L2-производные `gnome.glb`/`click_marker.glb`, публикация в релиз/внешний хостинг только по отдельному решению владельца.
- Динамические тени/shadow map не делались (решение владельца); остальные объекты сцены — сплошные цвета палитры uiu без отдельных текстур (запечённые ЧБ текстуры только у гнома); альфа-канал исходных текстур отброшен (opaque); native HiDPI/touch-ограничения пункта 10 не менялись; локальный коммит без push, внешние действия запрещены.

### Ссылки

- План `journal/plans/2026-12-24_sphere-textures-lighting.md`, мастер-план `journal/plans/2026-12-20.master.sphere-raylib-game.md`, итоговая заметка `journal/backlog/2026-12-24_sphere-textures-lighting-close.md`, запуск `journal/runs/2026-12-24_sphere-context-menu-and-textures.md`, дневник пункта 10 `journal/diary/2026-12-24_sphere-context-menu.md`.

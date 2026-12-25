---
status: done
topics: [sphere, cpp, raylib, gnome, palette, wasm]
---
# 2026-12-25 — Sphere: плоские грани гнома и общая палитра сцены

Мастер-план `journal/plans/2026-12-20.master.sphere-raylib-game.md` (пункт 11), предыдущая запись `journal/diary/2026-12-24_sphere-textures-lighting.md`. Текстуры L2 («запечённые ЧБ текстуры») не понравились владельцу; от растровых текстур на гноме отказались. Репозиторий `~/Projects/iwwwanow_garden`, ветка `feat/sphere-gpu-lab` (коммиты сессии `4a290754`, `f56b33f0`, `151d3d67`, `ac1b29bb`; запушена в `origin/feat/sphere-gpu-lab`).

### Решение

- Выбран вариант B (согласовано 2026-12-25): убрать текстуры, покрасить каждую грань целиком через вершинные цвета (`COLOR_0`), с фиксированным направленным светом, запечённым в грани в пространстве модели; без нового шейдера, без растровых текстур, без сглаживания/Subdivision Surface. Палитра — только ступени uiu (`~/Projects/iwwwanow_uiu/theme/palette.css`).
- Вариант D (flat-нормали и собственный шейдер освещения N·L, грани меняют тон при повороте/анимации) отложен на будущее; записан в `journal/backlog/2026-12-25_sphere-gnome-flat-lighting-shader.md` (`status: open`), реализация/план под него не начинались.
- Промежуточные шаги палитры гнома в этой сессии: 4 ступени `GRAY-44/58/72/85` → по просьбе владельца контраст снижали до 3 ступеней `GRAY-58/72/85` → вернули 4-ю тёмную ступень из-за плоской спины → расширили до итоговых 6 ступеней.

### Общая палитра сцены

Согласованные 6 тонов (все — ступени uiu, фон `GRAY-100 #fff` (255) вне шести тонов): `GRAY-44 #535353` (83), `GRAY-58 #7a7a7a` (122), `GRAY-72 #a4a4a4` (164), `GRAY-85 #cecece` (206), `GRAY-91 #e0e0e0` (224), `GRAY-94 #ebebeb` (235).

Распределение по сцене:

- мёртвый цветок — `GRAY-44` (83, самый тёмный в сцене);
- неполитые цветы — `GRAY-58` (122);
- стены — `GRAY-58` (122);
- препятствия — `GRAY-72` (164);
- пол — `GRAY-91` (224, без изменений);
- политые цветы — `GRAY-94` (235, без изменений).

`GRAY-0` (чёрный) и `GRAY-28` (41) из сцены убраны: раньше мёртвый цветок был чёрным, затем `GRAY-28`, по итогу — `GRAY-44`; на светлом полу `GRAY-28` выглядел почти чёрным. Клик-маркер уже использует `GRAY-44` и не менялся; UI-меню RmlUi вне 3D-сцены не менялось.

### Реализация

- `apps/client.sphere/scripts/blender/export_character_glb.py`: добавлен флаг `--flat-palette`. Для каждого меша удаляет модификаторы `SUBSURF` (в исходном blend их не было, только `ARMATURE`), выставляет `use_smooth=False`, создаёт один материал `flat_palette` (Principled Base Color = 1, Metallic 0, Roughness 0.5, без текстуры/UV), создаёт `FLOAT_COLOR`-атрибут `Col` (domain `CORNER`, активный цвет), каждому loop полигона пишет один и тот же серый цвет по нормали грани; экспорт с `export_texcoords=False`, `export_vertex_color='ACTIVE'`, `export_active_vertex_color_when_no_material=True`. Константы: `FLAT_PALETTE` = `GRAY-44/58/72/85/91/94` (83/122/164/206/224/235), `FLAT_LIGHT_DIRECTION = Vector((-0.35, -0.55, 0.75)).normalized()` (координаты Blender), `FLAT_TONE_THRESHOLDS = (0.16, 0.32, 0.48, 0.64, 0.80)` для `t = (N·L + 1) / 2`.
- Команда экспорта гнома: `blender --background --python apps/client.sphere/scripts/blender/export_character_glb.py -- --blend ~/Projects/iwwwanow_garden_local/out/blend/dwarf.m.m000.blend --out apps/client.sphere/assets/models/gnome.glb --idle Wait_Hand_MDwarf --run Run_Hand_MDwarf --cast CastShort_MDwarf --flat-palette`.
- Старый `apps/client.sphere/scripts/blender/prepare_gnome_textures.py` удалён; `apps/client.sphere/AGENTS.md` обновлён: команда с `--flat-palette`, описание 6 ступеней uiu и ссылка на backlog отложенного шейдера.
- `apps/client.sphere/src/flower_renderer.cpp`: `kFlowerDead` = 83 (`GRAY-44`), `kFlowerUnwatered` = 122 (`GRAY-58`), `kFlowerWatered` = 235 (`GRAY-94`).
- `apps/client.sphere/src/obstacle_renderer.cpp`: `kWallColor` = 122 (`GRAY-58`), `kObstacleColor` = 164 (`GRAY-72`).

### Новый `gnome.glb`

- 668 396 байт, SHA256 `e91be96e1fe3173d7599ebe5b35ac3ae4915281a52d1d21b141c628318cd3da6`; 6 mesh-объектов, 1 материал `flat_palette`, 0 изображений, без `TEXCOORD_0`; `POSITION` min/max и 3 клипа `idle=38`/`run=26`/`cast=61` (228 каналов), 76 костей, 1 skin сохранены относительно текстурированного baseline (968 188 байт, 6 материалов/6 PNG).

### Подводный камень

- Дефолтный fragment shader raylib не освещает и не делает sRGB-преобразование: выводит `texture * colDiffuse * vertexColor` напрямую, нормали не использует. Поэтому свет нужно запекать в цвета граней. glTF `COLOR_0` — линейный канал: при `BYTE_COLOR`/`color_srgb` Blender экспортировал линеаризованные значения и raylib показывал 22 вместо 83. Решение: `FLOAT_COLOR`, в `.color` писать `palette_byte / 255` как «линейное» значение; в GLB значения хранятся как UNSIGNED_SHORT normalized, raylib читает их как байты палитры, и на скриншоте получаются точные 83/122/164/206/224/235.

### Проверки

- `inspect_glb.py` на промежуточном экспорте: 6 meshes + helper `Icosphere` (в GLB его нет), 76 bones, 3 actions (`cast 0.00-24.00`, `idle 0.00-15.00`, `run 0.00-10.00`), images 0.
- По JSON-чанку финального `gnome.glb`: 0 изображений, 1 материал, у всех 6 мешей `COLOR_0`; распределение цветов по вершинам содержит только 83/122/164/206/224/235; `POSITION` min/max совпадают с текстурированным baseline, каналов анимаций 228/228/228.
- `make -C apps/client.sphere native` и `make -C apps/client.sphere web` (Emscripten) зелёные.
- Native headless-запуск: `Materials count: 1 (+1 default)`, `[model] loaded clips: idle=38 run=26 cast=61`, ошибок загрузки модели нет (процесс остановлен по timeout).
- Web headless Chromium (CDP, `sphere-cdp.mjs`) на финальной сборке: 6 meshes, 1 материал, 3 клипа; скриншот `/tmp/opencode/gnome-flat-web-v4.png`, кроп `/tmp/opencode/gnome-flat-crop-v4.png`; пиксельная проверка: у гнома присутствуют все 6 тонов, мёртвый цветок (83,83,83), неполитый (122,122,122). Ранее на первой сборке с `--flat-palette` проходил web-smoke полива (`[model] cast start action=1`, `[model] cast end`); после смены палитры анимационные каналы/геометрия не менялись.
- `rg -n 'raylib|rlgl' apps/client.sphere/src/game` — пусто (не менялось).

### Ограничения и остаток

- Владелец сказал «я посмотрю» — визуальная приёмка финальной 6-тоновой палитры ещё не подтверждена; при замечаниях можно менять пороги `FLAT_TONE_THRESHOLDS` и/или тона. Светлые ступени `GRAY-91/94` (224/235) близки к полу `GRAY-91` (224) и могут визуально сливаться на светлых гранях; при необходимости скорректировать пороги/распределение.
- Отложенный шейдер — `journal/backlog/2026-12-25_sphere-gnome-flat-lighting-shader.md` (`status: open`), вариант D не реализован.
- На ветке есть посторонние незакоммиченные/неотслеживаемые файлы других сессий/логов, в том числе `notify.log` — не коммитился; не трогать.
- Ветка `feat/sphere-gpu-lab` запушена в `origin`; force push не использовался.

### Ссылки

- Бэклог отложенного шейдера `journal/backlog/2026-12-25_sphere-gnome-flat-lighting-shader.md`, предыдущий дневник `journal/diary/2026-12-24_sphere-textures-lighting.md`, мастер-план `journal/plans/2026-12-20.master.sphere-raylib-game.md` (пункт 11), `apps/client.sphere/AGENTS.md`.

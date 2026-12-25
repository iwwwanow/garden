# sphere — инструкции для агентов

3D-клиент `apps/client.sphere`: C++23 + raylib 6.2, native (Linux/OpenGL) и WASM (Emscripten/WebGL2).
Требования к архитектуре: `src/game/` без raylib, raylib только в адаптерах `src/`.

## Запуск

Запускать сборку и игру через корневой `Makefile` (`make sphere`, `make -C apps/client.sphere ...` — только если
цели нет в корне). Корневой запуск приоритетнее запуска через вложенный `apps/client.sphere/Makefile`.
`make sphere` собирает и запускает native (`sphere_native`), `make sphere-web` — web-сборку (`sphere_web`).

## Платформы native и web

Платформа задаётся явно в `CMakePresets.json` (`SPHERE_PLATFORM=native|web`), а не через неявный `else`:
`sphere_native` → `build-native/`, `sphere_web` → `build-web/` (`sphere_web.html/.js/.wasm/.data`).
Платформенные defines и опции лежат в `cmake/platform-native.cmake` / `cmake/platform-web.cmake`
(`SPHERE_PLATFORM_NATIVE` / `SPHERE_PLATFORM_WEB`); общий код не использует `__EMSCRIPTEN__` и
`if(EMSCRIPTEN)`. Платформенно-зависимый код — в `src/infrastructure/platform/`: общий заголовок
`asset_path.h` и отдельные реализации `*_native.cpp` / `*_web.cpp`; в общих адаптерах только вызовы
интерфейса. Новые платформенные различия добавлять по той же схеме, а не `#ifdef` в общем коде.

## UI

UI-платформа sphere — RmlUi 6.3 (MIT, pinned-сборка из исходников `scripts/build-rmlui.sh native|web` в `.cache/rmlui-6.3/`).
UI-ассеты (RML/RCSS, шрифты и лицензии) лежат в `assets/ui/`; рендер и ввод — в `src/infrastructure/ui/`; `src/game/` не знает
RmlUi и raylib. Для native путь к UI-ассетам задаётся `SPHERE_UI_PATH`/`UiAssetDir()` в `cmake/platform-native.cmake`,
для web UI-файлы перечислены в `--preload-file` и `LINK_DEPENDS` в `cmake/platform-web.cmake` (обновлять списки при
добавлении файлов).

Подход к UI: все интерфейсы собираем через ссылки (`<a>`). Общие токены и базовые стили — в `assets/ui/theme.rcss`,
значения синхронизированы с `iwwwanow_uiu` (серые ступени палитры, `BLUE`, типографика 14px/16px, отступы 4/8/16,
состояния поверхностей/текста из `roles.css`); RCSS не поддерживает CSS-переменные, поэтому значения пишем явно в
`theme.rcss` и расширяем его по мере надобности, не дублируя в компонентных RCSS. Ссылка: `display: block`, 14px/16px,
`padding: 8px` (строка 32px, как у `btn`/строк таблиц uiu), цвет `BLUE` (`#009bff`), подчёркивание на hover;
disabled — `GRAY-72` без подчёркивания. Панели и
модалки: фон `GRAY-100`, рамка 1px `GRAY-28` (`--border-modal`), padding `6px 8px` (как у card в uiu), без радиусов и
теней. Шрифт — Roboto Condensed 400/700 и 300/700 italic (как в uiu), файлы и OFL в `assets/ui/`.

## Скрипты

Если один и тот же ручной сценарий/скрипт используется часто — рекомендовать вынести его в отдельный скрипт
в `scripts/`. Без согласования с владельцем новые скрипты не создавать.

## Blender-скрипты

Исходные модели лежат вне репозитория: `~/Projects/iwwwanow_garden_local/out/blend/*.blend` (подготовка
blend — `~/Projects/iwwwanow_garden_local/scripts/prepare_blender.py`). Переиспользуемые скрипты
лежат в `apps/client.sphere/scripts/blender/`; запуск — Blender 5.3.1 в headless-режиме:

```sh
# посмотреть actions и их диапазоны кадров в blend
blender --background --python apps/client.sphere/scripts/blender/list_actions.py -- \
  --blend /path/to/character.blend

# экспортировать гнома с плоскими гранями и запечённым светом в цветах вершин (палитра uiu, без текстур)
blender --background --python apps/client.sphere/scripts/blender/export_character_glb.py -- \
  --blend ~/Projects/iwwwanow_garden_local/out/blend/dwarf.m.m000.blend \
  --out apps/client.sphere/assets/models/gnome.glb \
  --idle Wait_Hand_MDwarf --run Run_Hand_MDwarf --cast CastShort_MDwarf \
  --flat-palette

# экспортировать произвольного персонажа: 2–3 клипа idle/run (+ опциональный cast), без --flat-palette — исходные материалы
blender --background --python apps/client.sphere/scripts/blender/export_character_glb.py -- \
  --blend ~/Projects/iwwwanow_garden_local/out/blend/dwarf.m.m000.blend \
  --out apps/client.sphere/assets/models/character.glb \
  --idle Wait_Hand_MDwarf --run Run_Hand_MDwarf --cast CastShort_MDwarf

# проверить GLB повторным импортом (меши, анимации, bounds)
blender --background --python apps/client.sphere/scripts/blender/inspect_glb.py -- \
  --glb apps/client.sphere/assets/models/gnome.glb

# собрать click_marker.blend из текстур эффекта клика L2 (local store)
blender --background --python apps/client.sphere/scripts/blender/prepare_click_marker_blend.py -- \
  --interlude ~/Projects/iwwwanow_garden_local/interlude \
  --out ~/Projects/iwwwanow_garden_local/out/blend/click_marker.blend

# экспортировать метку в GLB для игры
blender --background --python apps/client.sphere/scripts/blender/export_click_marker_glb.py -- \
  --blend ~/Projects/iwwwanow_garden_local/out/blend/click_marker.blend \
  --out apps/client.sphere/assets/models/click_marker.glb
```

Метка точки назначения в L2 — спрайтовый эффект: наземные слои кольца/орба (`fx_m_t0152`, `fx_m_t0153`)
и вертикальный билборд-указатель (`fx_m_t0154`), текстуры лежат в
`interlude/systextures/LineageEffectsTextures.utx`. `prepare_click_marker_blend.py` извлекает
текстуры через `umodel`, переводит в утверждённую серую палитру (`GRAY-44`, яркость → альфа,
RGB предумножен на альфу для корректного blending в raylib), пакует в один атлас и собирает плоские
quad-слои с общим материалом; экспортируется `click_marker.glb`. Статический меш `defense2` из
`LineageEffectsStaticmeshes.usx` не используется (в blend выглядел как стопка колец). Клипов анимации
в ассетах нет; поворот к камере и пульсация метки задаются в игре.

Подход: в исходном blend десятки actions, поэтому экспорт отбрасывает все лишние actions, переименовывает
выбранные в стабильные `idle`/`run` (и опциональный `cast`) и экспортирует `export_animation_mode='ACTIONS'` —
в GLB попадают два клипа idle/run или три с опциональным `cast`. Исходный blend не сохраняется. Ассеты моделей в репозиторий — только `.glb` в
`assets/models/` (UI-ассеты — в `assets/ui/`). С `--flat-palette` скрипт красит каждую грань в цвет палитры uiu
(`GRAY-44/58/72/85`, 4 ступени; тёмная `GRAY-44` только для сильно отвёрнутых от света граней) по фиксированному направленному свету в пространстве модели: фиксированный в гранях
свет пишется в `COLOR_0` (один материал без текстуры и UV, `use_smooth=False`, без Subdivision Surface), поэтому
модель выглядит фасеточной и не использует растровые текстуры; `COLOR_0` хранит байты палитры как линейные значения,
чтобы дефолтный шейдер raylib показывал точные оттенки uiu. Свет в гранях запечён, шейдер освещения отложен в
`journal/backlog/2026-12-25_sphere-gnome-flat-lighting-shader.md`. Исходные и извлечённые из `interlude/` файлы в
репозиторий не коммитятся. Новые модели экспортируются `export_character_glb.py` с другими
`--blend/--out/--idle/--run` (и при необходимости `--cast` или `--flat-palette`); имена actions не выдумываются, а
сначала смотрятся `list_actions.py`. Путь к ассету для native задаётся в `cmake/platform-native.cmake` (`SPHERE_MODEL_PATH`
в `*_native.cpp`), для web — preload в `assets/models/` (`*_web.cpp`).

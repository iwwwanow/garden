---
status: done
topics: [cpp, raylib, game, sphere, wasm, gltf, blender, input]
---
# 2026-12-23 — sphere: гном glTF, метка точки назначения и разделение native/web

Ветка `feat/sphere-gpu-lab`; предыдущая точка `cd684ee3`. Сессия разделила native/web, подключила glTF-модель гнома с анимациями и метку точки назначения по клику.

### Сделано
- Разделение native/web: цели `sphere_native` (`build-native/`) и `sphere_web` (`build-web/sphere_web.html`/`.js`/`.wasm`/`.data`); явный `SPHERE_PLATFORM=native|web` в `CMakePresets.json`; `cmake/platform-native.cmake` и `platform-web.cmake` (`SPHERE_PLATFORM_NATIVE`/`WEB`, `SPHERE_MODEL_PATH`, `SPHERE_CLICK_MARKER_PATH`, preload, `LINK_DEPENDS`); `src/infrastructure/platform/asset_path.h` + `asset_path_native.cpp` + `asset_path_web.cpp`; Makefile `native`/`web`/`web-serve`/`web-raylib`/`web-configure`/`native-clean`/`web-clean`; корневой `make sphere` -> `native-run`, добавлен `make sphere-web`; `scripts/build-raylib-web.sh` (из `build-raylib-wasm.sh`), кэш `.cache/raylib-web-6.2`; `.gitignore` `build-native/`, `build-web/`, `.cache/raylib-web-6.2/`; обновлены `CLAUDE.md`, `README.md`, `apps/client.sphere/AGENTS.md`.
- Гном: `scripts/blender/list_actions.py`, `export_character_glb.py`, `inspect_glb.py`; `apps/client.sphere/assets/models/gnome.glb` (541 624 байта, 6 мешей, 76 костей, 2 клипа `idle=Wait_Hand_MDwarf` и `run=Run_Hand_MDwarf`, Y-up, высота ~34.2 ед., без текстур — в blend только `material_0`); `character_model.h`/`.cpp`, `IsMoving`/`kMoveEpsilon` в `world`, `kScale=0.05`, `kMoveSpeed=4.0`, fallback на шар; CMake добавляет `character_model.cpp` и preload `gnome.glb` в web.
- Метка: текстуры `fx_m_t0152`/`fx_m_t0153`/`fx_m_t0154` из `LineageEffectsTextures.utx`; `prepare_click_marker_blend.py` (`umodel` -> локальный `out/blend/click_marker.blend`; текстуры в палитру GRAY-44 RGB 83,83,83, альфа из яркости, один атлас 512) и `export_click_marker_glb.py` -> `assets/models/click_marker.glb` (плоские слои ring/orb + вертикальный pointer); статический меш `defense2` не используется (в blend выглядел как стопка колец); `click_marker.h`/`.cpp` — метка в `world.target` пока `IsMoving`, поворот к камере по `orbit.yaw`, пульсация, scale 0.5; `ClickMarkerAssetPath` в `asset_path`; web preload.

### Решения
- Текстуры гнома не подключать сейчас (решение владельца): серый гном в палитре сцены, текстуры отдельной задачей.
- Скорость оставлена `kMoveSpeed=4.0F`; владелец подтвердил результат визуально.
- Тени на модели отложены: заметка `journal/backlog/2026-12-23_sphere-model-shadows.md`, раздел «Тени на модели (позже)» в плане; варианты: запечённое AO/lightmap в текстуру/vertex colors, N·L освещение, shadow map со скинингом.
- Метка: один материал/атлас, straight alpha + `BeginBlendMode(BLEND_ALPHA)`, прозрачность из яркости; фиксированный свет/анимации из `LineageEffect.u` не выгружались.

### Проверка
- `make native` и `make web` зелёные; `build-web/sphere_web.data` ~655K с обоими glb; headless Chromium (SwiftShader) и headless native (sway+Xwayland) smoke; glb проверены `inspect_glb.py`/JSON; `rg raylib|rlgl src/game` пусто; владелец визуально подтвердил гном анимации/масштаб.

### Подводные камни
- Белые квадраты метки: `DrawPlane`/`DrawGrid` в raylib 6.2 копятся в render batch, а `DrawModelEx` рисует сразу; пол выводился после метки, маркер писал depth во весь квад, пол отсекался и в прозрачных пикселях был виден цвет очистки. Исправлено `rlDrawRenderBatchActive()` после `DrawGrid` до метки/персонажа в `game_main.cpp`.
- После фикса: квад метки перекрывает модель гнома серым/делает её прозрачной в месте перекрытия; баг заведён в `journal/backlog/2026-12-23_sphere-click-marker-overlap.md`.
- В blend гнома не было текстур (все PSK на `material_0`).
- CMake кэш старого `build/` после переименования каталогов пришлось удалить.
- `l2decrypt` отсутствует; `umodel` читает local interlude напрямую.

### Остаток
- Исправить перекрытие меткой модели персонажа (backlog-заметка); разобраться детальнее ближе к фиксу.
- Текстуры гнома, тени на модели (позже), анимации/скорости из `LineageEffect.u`.
- Пункты 5–9 мастер-плана; push не выполнялся (не запрашивался).

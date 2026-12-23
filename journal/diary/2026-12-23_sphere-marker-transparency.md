---
status: done
topics: [cpp, raylib, game, sphere, wasm, marker, transparency]
---
# 2026-12-23 — sphere: прозрачность метки точки назначения

Продолжение `journal/diary/2026-12-23_sphere-click-marker-depth-fix.md`, ветка `feat/sphere-gpu-lab`, предыдущая точка `89bfd744`, коммит с исправлением `d7f8de76` (`fix(sphere): draw click marker without depth writes`).

### Сделано
- `apps/client.sphere/src/click_marker.cpp`: включён `<rlgl.h>`; в `ClickMarker::Draw` вокруг `DrawModelEx` добавлены `rlDisableDepthMask()` / `rlEnableDepthMask()` внутри `BeginBlendMode(BLEND_ALPHA)` / `EndBlendMode`.
- `apps/client.sphere/src/game_main.cpp`: порядок отрисовки — после flush batch пола/сетки сначала непрозрачный персонаж (гном или fallback-шар), затем прозрачная метка; для fallback `DrawSphere` добавлен дополнительный `rlDrawRenderBatchActive()` перед меткой.
- Новая backlog-заметка с полным сводом нюансов прозрачности: `journal/backlog/2026-12-23_sphere-transparency.md`; закрыта баг-заметка `journal/backlog/2026-12-23_sphere-click-marker-overlap.md`.

### Решения
- Прозрачная метка рисуется после непрозрачного персонажа с включённым depth test, но без записи depth: прозрачные пиксели квада не отсекают персонажа, а непрозрачные части метки перекрывают его по глубине. Отклонены: метка до персонажа — непрозрачные части не перекрывают персонажа по глубине; полное отключение depth test — метка была бы поверх всего.
- Текстуры гнома и тени не трогались: тени отложены, `journal/backlog/2026-12-23_sphere-model-shadows.md`. Push не выполнялся.

### Проверка
- `make native` и `make web` зелёные.
- Native: headless sway (`WLR_BACKENDS=headless`, Xwayland) + синтетический ПКМ-клик через XTest, скриншоты `grim`; web: headless Chromium (SwiftShader), synthetic `mousemove` + ПКМ `mousedown`/`mouseup` на canvas (mousemove нужен, чтобы raylib Emscripten обновил позицию мыши), скриншоты CDP. На обоих гном виден сквозь прозрачные пиксели квада метки, без серого прямоугольника/выреза.
- `rg -n 'raylib|rlgl' apps/client.sphere/src/game` — совпадений нет.

### Подводные камни
- `click_marker.glb`: 3 меша ring/orb/pointer, 1 материал, атлас 512×512; текстуры GRAY-44 RGB 83,83,83 + альфа из яркости (straight alpha, не premultiplied; в `apps/client.sphere/AGENTS.md` формулировка про premultiplied не соответствует скрипту `prepare_click_marker_blend.py`).
- raylib 6.2: `DrawPlane`/`DrawGrid` и `DrawSphere` копятся в render batch, `DrawModelEx` рисует сразу; `DrawModelEx` не включает alpha blending сам. Без flush пол/сетка рисовались после метки и в прозрачных пикселях был виден фон (белые квадраты). Без `rlDisableDepthMask` прозрачные пиксели квада писали depth и отсекали персонажа (серый/прозрачный вырез).
- Depth test оставлен включённым; слои метки не самоперекрываются и смешиваются в порядке мешей GLB.

### Остаток
- Текстуры гнома, тени на модели (`journal/backlog/2026-12-23_sphere-model-shadows.md`), анимации/скорости из `LineageEffect.u`, пункты 5–9 мастер-плана; push не выполнялся.

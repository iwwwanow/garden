---
status: done
topics: [cpp, raylib, game, sphere, wasm, marker]
---
# 2026-12-23 — sphere: исправление перекрытия меткой точки назначения

Продолжение `journal/diary/2026-12-23_sphere-gnome-model-and-click-marker.md`, ветка `feat/sphere-gpu-lab`, база `89bfd744`.

### Сделано
- `apps/client.sphere/src/click_marker.cpp`: в `ClickMarker::Draw` вокруг `DrawModelEx` добавлены `rlDisableDepthMask()` / `rlEnableDepthMask()` (`<rlgl.h>`); прозрачные пиксели квада метки больше не пишут depth.
- `apps/client.sphere/src/game_main.cpp`: порядок отрисовки — сначала непрозрачный персонаж (гном или шар-fallback, после сброса batch пола/сетки), затем прозрачная метка. Для шара-fallback добавлен промежуточный `rlDrawRenderBatchActive()`.

### Решения
- Прозрачная метка рисуется после непрозрачного персонажа с включённым depth test, но без записи depth: прозрачные пиксели квада не отсекают то, что уже нарисовано за ними, а непрозрачные части метки и её слои смешиваются поверх. Вариант «рисовать метку до персонажа» отклонён: тогда непрозрачные части метки не смогут перекрывать персонажа по глубине; отключать depth test целиком тоже не нужно.

### Проверка
- `make native` и `make web` зелёные.
- Native: headless sway (`WLR_BACKENDS=headless`, Xwayland) + синтетический ПКМ-клик через XTest; скриншоты `grim`: метка появляется в точке назначения, при пересечении с гномом модель видна сквозь прозрачные пиксели квада, указатель/кольцо перекрывают её по глубине без серого прямоугольника и без «прозрачного» выреза.
- Web: headless Chromium (SwiftShader), synthetic `mousemove` + ПКМ `mousedown`/`mouseup` на canvas; скриншоты CDP показывают то же поведение (в момент перекрытия гном полностью виден за прозрачной частью билборда метки).
- `rg -n 'raylib|rlgl' apps/client.sphere/src/game` — совпадений нет.

### Остаток
- Текстуры гнома, тени на модели (`journal/backlog/2026-12-23_sphere-model-shadows.md`), анимации/скорости из `LineageEffect.u`, пункты 5–9 мастер-плана; push не выполнялся.

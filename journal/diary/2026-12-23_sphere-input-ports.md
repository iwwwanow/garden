---
status: done
topics: [cpp, raylib, game, sphere, input, wasm]
---
# 2026-12-23 — sphere: слои ввода, порты и адаптеры

Пункт 6 мастер-плана `journal/plans/2026-12-20.master.sphere-raylib-game.md`, ветка `feat/sphere-gpu-lab`, план `journal/plans/2026-12-23_sphere-input-ports.md` (закрыт). Коммит фаз 1–2: `4327eb16` (`refactor(sphere): extract input ports, adapters and mapper`), фазы 3–5 — отдельным коммитом после приёмки владельцем; база отката `ad323de7`.

### Сделано
- Ядро `apps/client.sphere/src/game/input/`: `frame_input.h` (`FrameInput`), `mouse_input.h` (`MouseInput`, `MouseInputPort`), `screen_ray_port.h` (`ScreenRayPort`: `RayFromScreen`, `RayFromScreenCenter`, `FloorPointFromScreen`), `input_mapper.h/.cpp` (`InputMapper`), `keyboard_input.h` (`Key`, `KeyState`, `KeyboardInput`, `KeyboardInputPort`), `gamepad_input.h` (`GamepadButtonId`, `GamepadAxisId`, `GamepadButtonState`, `GamepadInput`, `GamepadInputPort`), `touch_input.h` (`TouchPoint`, `TouchInput`, `TouchInputPort`), `control_context_port.h` (`ControlContext {position, forward, right}`, `ControlContextPort`).
- Адаптеры: `src/infrastructure/adapters/input/raylib_mouse_input.*`, `raylib_keyboard_input.*`, `raylib_gamepad_input.*`, `raylib_touch_input.*`; `src/infrastructure/adapters/view/raylib_screen_ray.*` (хранит `Camera3D`, `GetScreenToWorldRay`, `GetRayCollisionQuad` по `kWorldHalfSize` из `game/world.h`), `raylib_control_context.*` (проекция `camera.target - camera.position` на пол + `player_position`).
- Платформа: `src/infrastructure/platform/touch_cancel.h`, `touch_cancel_native.cpp` (всегда `false`), `touch_cancel_web.cpp` (отдельный JS listener на `window` с capture через `EM_ASM`, не перетирает canvas-callback raylib); обновлены `cmake/platform-native.cmake` и `cmake/platform-web.cmake`.
- Композиция: `src/composition/input.h/.cpp` — `InputStack` (некопируемый/неперемещаемый, поля-адаптеры до `mapper_`), `CreateInputStack()`, `PollInput(stack, camera, player_position, dt)`. `src/game_main.cpp` вызывает `PollInput(input, camera, SpherePosition(world), dt)`, остальной цикл не менялся. Старые `src/raylib_input.h/.cpp` удалены; `CMakeLists.txt` обновлён.

### Решения
- Поведение мыши после рефакторинга 1:1 с `ad323de7`: порог 4 px, чувствительность 0.005, колесо — `zoom_delta`, ЛКМ всегда `interact` с лучом, ПКМ-клик — `move_to` при попадании в пол, порядок press → down → release.
- Клавиатура: WASD и стрелки — движение относительно камеры; Q/E — поворот камеры (1.8 рад/с), R/F — наклон (1.2 рад/с), `-`/`=` — зум (4.0 ед/с), Space — `interact` по лучу из центра экрана. Движение синтезирует `move_to` на `position + direction * 1.5` каждый кадр; при отпускании — `move_to` в текущую позицию (стоп без инерции), `UpdateWorld` не менялся.
- Геймпад: левая палка — движение относительно камеры, правая — камера (yaw 2.0, pitch 1.4 рад/с), RT/RB — зум ближе, LT/LB — зум дальше (4.0 ед/с), A — `interact` из центра; мёртвая зона 0.2. Без геймпада (`connected=false`) поведение не меняется.
- Тач (после проверки владельцем): tap (отпускание без движения) → как ПКМ-клик: `FloorPointFromScreen` → `move_to`; удержание ≥ 0.5 с без движения → как ЛКМ: `RayFromScreen` → `interact` один раз за удержание; drag > 8 px — вращение/наклон камеры (чувствительность 0.005); pinch — `zoom_delta` (0.02/px); вращение настроено корректно. Mouse-канал подавляется, пока касание активно, и кадр после завершения/отмены; `touchcancel` сбрасывает контакты/жесты/подавление без команд. Переключение схем и GUI-геймпад вне пункта 6.
- При одновременной активности источников дельты суммируются, команды в порядке мышь → клавиатура → геймпад → тач.
- Осознанное отступление от плейбука: `InputMapper` с состоянием жестов в ядре `src/game/input/` (`bnd-07`/`sta-02`/`uc-07`), причина — без raylib и общий для устройств.
- GUI-геймпад для тача вынесен в backlog-заметку `journal/backlog/2026-12-23_sphere-touch-gamepad.md` (идея, не согласовано).

### Проверка
- `make -C apps/client.sphere native` и `source /etc/profile.d/emscripten.sh && make -C apps/client.sphere web` зелёные без предупреждений (`-Wall -Wextra -Wpedantic`), после каждой фазы и после последней правки тача.
- `rg -n 'raylib|rlgl' apps/client.sphere/src/game` — совпадений нет.
- Владелец проверил native: мышь, клавиатура, геймпад («с геймпадом разобрался, всё работает хорошо»), вращение/тач; web-сборку тестировал с телефона через `python3 -m http.server 8090 --bind 0.0.0.0` из `apps/client.sphere/build-web` по `http://192.168.0.146:8090/sphere_web.html` / `http://100.64.0.2:8090/sphere_web.html` — тач/холд работают, дублей не обнаружено, итог «всё работает».
- Native desktop-тач не проверить (`GetTouchPointCount()` = 0 в GLFW-сборке).

### Подводные камни
- raylib уже объявляет typedef `GamepadButton`/`GamepadAxis` — нейтральные enum ядра названы `GamepadButtonId`/`GamepadAxisId` во избежание конфликта в TU с raylib-адаптерами.
- В raylib 6.2 бамперы — `GAMEPAD_BUTTON_LEFT_TRIGGER_1`/`GAMEPAD_BUTTON_RIGHT_TRIGGER_1`, а триггеры-оси отдаются в `[-1, 1]` (покой `-1`); адаптер нормализует их в `0..1` (`(v+1)/2`) до ядра.
- `GetTouchPosition` может вернуть устаревшую позицию `(-1,-1)` — адаптер пропускает такие точки и `id < 0`, лимит 8 контактов.
- raylib web при `touchcancel` не удаляет касание из списка (чистит только на `touchend`), поэтому нужен отдельный сигнал `ConsumeTouchCancel()`.
- Web `-sUSE_GLFW=3` превращает primary touch в mouse-события — без подавления mouse-канала tap дублировал бы команды.
- Изначально тач был настроен наоборот (tap = interact, hold = move_to); по замечанию владельца поменяли на tap = ПКМ (`move_to`), hold = ЛКМ (`interact`).

### Остаток
- Пункты 7–9 и 10–12 мастер-плана; GUI-геймпад и переключение схем управления — отдельные задачи (`journal/backlog/2026-12-23_sphere-touch-gamepad.md`); push выполнен по просьбе владельца 2026-12-23; untracked `journal/diary/2026-12-23_sphere-flowers-watering-session.md` и `journal/backlog/2026-12-23_sphere-interaction-radius.md` не трогать.

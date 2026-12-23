---
status: done
topics: [cpp, raylib, game, sphere, garden]
---
# 2026-12-20 — Sphere на raylib: мышь RTS/L2, команды ввода и движение шара

Мастер-план: journal/plans/2026-12-20.master.sphere-raylib-game.md (пункт 2)

## Порядок работ

1. [x] Вынести игровую логику в `src/game/` без raylib — `cmake --build build`; приёмка: `sphere_game` собирается, в `src/game/` нет `raylib.h`/`rlgl.h`.
2. [x] Добавить орбитальную камеру с управлением мышью — `cmake --build build`; приёмка: сборка без предупреждений; поведение камеры проверяется запуском в шаге 4; чекбоксы 2–3 отмечаются после шага 6.
3. [x] Добавить raylib-адаптер мыши — `cmake --build build`; приёмка: сборка без предупреждений; формирование команд проверяется запуском в шаге 4; чекбоксы 2–3 отмечаются после шага 6.
4. [x] Связать ввод, логику и отрисовку в `game_main.cpp` — `make -C apps/client.sphere run`; приёмка: ПКМ-клик ведёт шар в точку, шар останавливается у цели и не выходит за границы пола.
5. [x] Проверить ЛКМ-команду взаимодействия — `./build/sphere_game`; приёмка: клик ЛКМ печатает `interact: ...` в консоль.
6. [x] Проверить отсутствие конфликта ПКМ и работу камеры — `./build/sphere_game`; приёмка: ПКМ-drag не двигает шар, клик без движения не вращает камеру, колесо меняет зум, серия быстрых ПКМ-кликов всегда регистрируется.
7. [x] Проверить `sphere_cli` и ASan/UBSan — `./build/sphere_cli --help`; приёмка: вывод `usage: sphere_cli <file>`, ошибок санитайзеров нет (шум raylib/Mesa допустим).
8. [x] Обновить дочерний и мастер-план по итогам — просмотр diff; приёмка: пункты отмечены, ссылки на месте.
9. [x] Закоммитить фазу отдельным коммитом и запушить после согласования — `git add apps/client.sphere journal/plans CLAUDE.md && git commit`; приёмка: коммит создан, рабочее дерево чисто, ветка запушена.

## Цель и приёмка

- В `apps/client.sphere` игровая логика движения и команд вынесена в `src/game/` и не включает `raylib.h`/`rlgl.h`; ввод и рендер остаются в raylib-адаптерах `src/`.
- Мышь управляет в стиле RTS/L2: луч из камеры через курсор пересекает пол в точке; ПКМ-клик (без движения) — команда «идти в точку»; ПКМ-drag — вращение/наклон камеры вокруг цели; колесо — зум; ЛКМ — команда взаимодействия.
- Камера не вращается сама (автовращение `CAMERA_ORBITAL` убрано); шар плавно движется к точке с учётом `dt`, останавливается у цели и ограничен границами пола.
- `sphere_cli` продолжает собираться и работать; сборка без предупреждений с `-Wall -Wextra -Wpedantic` и ASan/UBSan.
- Работа фазы завершается отдельным коммитом после согласования; он — база отката следующего пункта.

## Контекст и ограничения

- Репозиторий `~/Projects/iwwwanow_garden`, ветка `feat/sphere-gpu-lab`, HEAD `dc90cbb6` (`docs(journal): add circle backlog notes and diary`), рабочее дерево чистое по коду; незакоммичены только правки планов (файл дочернего плана и ссылка в мастер-плане) и планируемая правка `CLAUDE.md`, уходящие в коммит фазы (шаг 9); дата 2026-12-20 (Europe/Moscow).
- Тулчейн: GCC 16.2.1, CMake 4.5.1, Ninja 1.13.2; raylib 6.2-1 установлена системным пакетом Arch (`/usr/include/raylib.h`, `/usr/include/raymath.h`, `/usr/include/rcamera.h`), CMake config `/usr/lib/cmake/raylib/raylib-config.cmake` с целью `raylib`.
- Текущий `apps/client.sphere/src/game_main.cpp`: окно 1280×720, `ClearBackground`, `DrawPlane` 20×20 в `y=0`, `DrawGrid(20, 1.0F)`, `DrawSphere({0,0.5,0}, 0.5F)`; палитра uiu (`GRAY-100` фон, `GRAY-91` пол, `GRAY-44` шар); камера `Camera3D` с `UpdateCamera(&camera, CAMERA_ORBITAL)` — сама вращается вокруг `target` со скоростью 0.5 рад/с (подтверждено `/usr/include/rcamera.h:208,461-467`).
- `apps/client.sphere/CMakeLists.txt`: функция `sphere_configure_target` применяет C++23 без GNU-расширений, `-Wall -Wextra -Wpedantic` и `SPHERE_SANITIZE` (ASan/UBSan, по умолчанию ON) к `sphere_cli` (`src/main.cpp`) и `sphere_game` (`src/game_main.cpp`); `sphere_game` линкуется с `raylib`. `apps/client.sphere/Makefile`: `configure`, `build`, `run`, `debug`, `clean`; в корневом `Makefile` цель `sphere` вызывает `$(MAKE) -C apps/client.sphere run`.
- Доступные API raylib 6.2: `GetScreenToWorldRay(Vector2, Camera)`, `GetMousePosition`, `GetMouseDelta`, `IsMouseButtonPressed/Down/Released`, `GetMouseWheelMove`/`GetMouseWheelMoveV`, `GetRayCollisionQuad(Ray, p1, p2, p3, p4)` (отдельного `GetRayCollisionPlane` нет), `Camera3D`, `DrawPlane/Grid/Sphere`; `raylib.h` содержит `MOUSE_BUTTON_LEFT`, `MOUSE_BUTTON_RIGHT`, `MOUSE_BUTTON_MIDDLE`.
- Мастер-план: `journal/plans/2026-12-20.master.sphere-raylib-game.md`, пункт 2. Требования мастер-плана: raylib-адаптер ввода переводит мышь в команды (луч из камеры через курсор на плоскость пола, ПКМ — идти в точку, ЛКМ — команда взаимодействия, колесо — зум, зажатая кнопка/движение мыши — камера); игровая логика движения и состояния — в `game/` без raylib; движение по команде с учётом `dt`, скорости и границ; проверка — ПКМ ведёт шар в точку, колесо меняет зум, камера вращается/наклоняется, ЛКМ выдаёт команду взаимодействия, в `game/` нет `raylib.h`/`rlgl.h`.
- Граница кода мастер-плана: игровая логика в `game/` не включает `raylib.h`/`rlgl.h`; ввод, рендер и загрузка ассетов — в raylib-адаптерах; типы координат на границе преобразуются в адаптере.
- Выбор пользователя 2026-12-20: ПКМ-клик без движения — команда «идти в точку»; ПКМ-drag (движение больше порога) — вращение/наклон камеры вокруг цели; колесо — зум; ЛКМ — команда взаимодействия. Вариант «ПКМ всегда идти, СКМ камера» и вариант с панорамой СКМ отклонены.
- Не делать: не возвращаться к своей математике, GLFW/GLAD и low-level OpenGL; не использовать ассеты Lineage 2; не добавлять атаки/боёвку; не вводить цветы/полив (пункт 5) и WASM (пункт 3); не строить универсальный движок заранее.
- Режим работы (с 2026-12-20): агент пишет код и запускает команды (сборка, запуск, коммит, push) только после отдельного явного согласования шага; перед изменением или запуском присылает в чат кусок кода/команды с объяснением синтаксиса и цели и ждёт «ок». Исключение по просьбе пользователя: обновления планов/чекбоксов и процессные шаги согласовывать не нужно.

## Решения и обоснования

| Решение | Почему | Отклонённые варианты |
| --- | --- | --- |
| ПКМ-клик/драг: короткий клик без движения (< 4 px) — `move_to`, ПКМ-drag — вращение/наклон камеры; колесо — зум; ЛКМ — `interact` | Выбор пользователя 2026-12-20; разводит конфликт ПКМ «идти» и «камера», привычно для RTS/L2 | ПКМ всегда идти + СКМ камера (неудобно без СКМ); панорама СКМ (лишний объём в пункте 2) |
| Игровая логика в `src/game/` только с POD-типами `GroundPoint {float x; float z;}` и `GameCommand` | Соблюдает границу мастер-плана (без raylib в `game/`), не тянет свою математику: в логике только скалярная арифметика, `std::sqrt`/`std::hypot` и линейное движение к цели | Своя векторная/матричная библиотека (отклонено — «не возвращаться к своей математике»); вызовы raylib в логике (нарушает границу) |
| Луч из курсора: `GetScreenToWorldRay` + `GetRayCollisionQuad` по кваду пола ±10 в `y=0` | Штатные функции raylib, без своей математики пересечения; квад совпадает с `DrawPlane` 20×20 | Ручное пересечение луча с плоскостью через raymath (своя формула); `GetRayCollisionBox` (лишний объём) |
| Своя орбитальная камера-адаптер `OrbitCamera` (focus, yaw, pitch, distance) с `Camera3D` и raymath/`sinf`/`cosf` вместо `CAMERA_ORBITAL` | `CAMERA_ORBITAL` в 6.2 автовращается и не даёт нужного управления; орбита вокруг focus нужна для RTS/L2 и будущего пункта 2 мастера | Оставить `CAMERA_ORBITAL` (автовращение, нет наклона); `UpdateCameraPro`/`CAMERA_FREE` (первое лицо, не орбита вокруг цели) |
| Начальные параметры камеры: focus `{0,0,0}`, yaw 45°, pitch 35°, distance 13.5; ограничения pitch 20°–80°, distance 3–30; чувствительность 0.005 рад/пиксель; зум множителем 0.9 на шаг колеса | Близко к текущему виду `{8,8,8}`, сохраняет пол/шар в кадре; ограничения не дают уйти под пол и слишком далеко | Фиксированная камера (нельзя осмотреть мир); произвольные ограничения без проверки (можно уйти под пол) |
| Камера следует за шаром: `orbit.focus.x/z` = позиция шара после `UpdateWorld`; вертикаль неинвертированная (`pitch_delta = delta.y * kMouseSensitivity`, drag вверх опускает камеру — взгляд поднимается) | Согласовано пользователем при проверке фазы 4 (2026-12-21); стандартное поведение мыши в TPS/RTS и орбитальных камерах | Фиксированный focus (шар уходит из центра); инвертированная вертикаль (как в авиасимуляторах, опциональна позже) |
| Модуль отладки `src/debug.h/.cpp` с флагом `SPHERE_DEBUG` (в Debug включён по умолчанию; при выключении — inline-заглушки в `debug.h`, `debug.cpp` не собирается); `game_main.cpp` вызывает только хуки `DebugLogCommand`/`DebugLogWorld` | Согласовано пользователем 2026-12-21: отладочные инструменты закладываются в клиент сразу и изолируются от основного кода, выключаются флагом сборки | Отладочные принты прямо в `game_main.cpp`; всегда включённая отладка |
| Движение шара: скорость 4 ед/с, границы ±9.5 (пол ±10 минус радиус 0.5), `dt = min(GetFrameTime(), 0.1)` в `game_main.cpp` | Простая кинематика по мастер-плану; ограничение `dt` защищает от прыжка шара после паузы/перетаскивания окна | Физический движок и коллизии (пункт 7 мастера); мгновенный телепорт в точку (нет движения по `dt`) |
| В пункте 2 команда `interact` только сохраняется в состоянии мира и печатается в stdout (`interact: x=..., z=...`); цветы/полив — в пункте 5 | Не расширять объём до пункта 5; даёт проверяемый отклик ЛКМ уже сейчас | Сразу рисовать цветы/полив (выходит за объём пункта 2) |
| Цвета сцены остаются из серой шкалы uiu (`GRAY-100`, `GRAY-91`, `GRAY-44`) | Согласованная ранее палитра проекта | Встроенные цвета raylib |

## Фазы

### 1. Игровая логика `src/game/`

- Создать `apps/client.sphere/src/game/commands.h`: `struct GroundPoint { float x = 0.0F; float z = 0.0F; };`, `enum class CommandType { move_to, interact };`, `struct GameCommand { CommandType type = CommandType::move_to; GroundPoint point{}; };`.
- Создать `apps/client.sphere/src/game/world.h` и `world.cpp`: `struct WorldState { GroundPoint position; GroundPoint target; GroundPoint last_interact; bool has_interact; };`, константы `kWorldHalfSize = 10.0F`, `kSphereRadius = 0.5F`, `kMoveSpeed = 4.0F`, `kMaxStep = 0.1F`; функции `WorldState CreateWorld()`, `void ApplyCommand(WorldState&, const GameCommand&)`, `void UpdateWorld(WorldState&, float dt)`, `GroundPoint SpherePosition(const WorldState&)`, `float SphereRadius()`.
- `ApplyCommand`: для `move_to` — ограничить точку в `±(kWorldHalfSize - kSphereRadius)` по x и z и записать в `target`; для `interact` — сохранить точку в `last_interact`, выставить `has_interact = true`, позицию/цель не менять. `UpdateWorld`: при `dt <= 0` ничего; шаг `speed * min(dt, kMaxStep)`, движение к `target` по отрезку, при достижении — `position = target`; границы не нарушаются. Никаких включений raylib.
- В `world.cpp` подключить `<cmath>` для `std::sqrt`/`std::hypot`; raylib-заголовки не включать.
- В `apps/client.sphere/CMakeLists.txt` добавить `src/game/world.cpp` в `add_executable(sphere_game ...)` и `target_include_directories(sphere_game PRIVATE src)`; флаги/линковка raylib — как есть.
- Проверка: из `apps/client.sphere` `cmake --build build` — сборка без предупреждений; `rg -n 'raylib|rlgl' src/game` — пусто; `sphere_game` запускается и старый кадр рисуется.
- Откат: удалить `apps/client.sphere/src/game/`, вернуть `CMakeLists.txt` из `dc90cbb6`.

### 2. Орбитальная камера `src/orbit_camera.h/.cpp`

- Создать `apps/client.sphere/src/orbit_camera.h` и `orbit_camera.cpp`: `struct OrbitCamera { Vector3 focus; float yaw; float pitch; float distance; };` (raylib-адаптер), `OrbitCamera CreateOrbitCamera()`, `void UpdateOrbitCamera(OrbitCamera&, float yaw_delta, float pitch_delta, float zoom_delta)`, `Camera3D OrbitCameraToCamera3D(const OrbitCamera&)`.
- Начальные значения: focus `{0,0,0}`, yaw `45°` (в радианах), pitch `35°`, distance `13.5`; ограничения pitch `20°..80°`, distance `3.0..30.0`; `zoom_delta` — колесо: `distance *= powf(0.9F, zoom_delta)` с ограничением; `yaw_delta`/`pitch_delta` — из адаптера в радианах; перевод в `Camera3D`: `horizontal = distance * cosf(pitch)`, `position = focus + {horizontal * sinf(yaw), distance * sinf(pitch), horizontal * cosf(yaw)}`, `target = focus`, `up = {0,1,0}`, `fovy = 45.0F`, `CAMERA_PERSPECTIVE`.
- В `orbit_camera.cpp` подключить `<cmath>`: `raylib.h` не включает `raymath.h`, а нужны `sinf`/`cosf`/`powf`.
- Добавить `src/orbit_camera.cpp` в `sphere_game` в `CMakeLists.txt`.
- Проверка: `cmake --build build` без предупреждений; в `game_main.cpp` пока не подключается (следующие фазы).
- Откат: удалить `src/orbit_camera.*`, убрать из `CMakeLists.txt`.

### 3. raylib-адаптер ввода `src/raylib_input.h/.cpp`

- Создать `apps/client.sphere/src/raylib_input.h` и `raylib_input.cpp`: класс/структура `RaylibInput` с состоянием `Vector2 rmb_start`, `bool rmb_dragging = false`; результат `FrameInput { float yaw_delta = 0.0F; float pitch_delta = 0.0F; float zoom_delta = 0.0F; std::vector<GameCommand> commands; };`; метод `FrameInput Poll(const Camera3D& camera)`.
- В `Poll`:
  - колесо: `zoom_delta = GetMouseWheelMoveV().y` (вертикальная ось колеса, чтобы горизонтальная дельта тачпада не дёргала зум);
  - ПКМ: на `IsMouseButtonPressed(MOUSE_BUTTON_RIGHT)` запомнить `GetMousePosition()` и сбросить `rmb_dragging`; пока `IsMouseButtonDown(MOUSE_BUTTON_RIGHT)`, при расстоянии курсора от `rmb_start` > 4 px включить `rmb_dragging`, затем накапливать `GetMouseDelta()` в `yaw_delta`/`pitch_delta` с чувствительностью 0.005 рад/пиксель (знаки подобрать так, чтобы drag вправо вращал камеру вокруг цели вправо, drag вверх — поднимал/наклонял); на `IsMouseButtonReleased(MOUSE_BUTTON_RIGHT)` — если `rmb_dragging == false`, пустить луч из текущей позиции курсора и при попадании в пол добавить `GameCommand{CommandType::move_to, {point.x, point.z}}`, затем сбросить состояние;
  - ЛКМ: на `IsMouseButtonPressed(MOUSE_BUTTON_LEFT)` — луч из курсора, при попадании в пол добавить `GameCommand{CommandType::interact, {point.x, point.z}}`;
  - луч: `GetScreenToWorldRay(GetMousePosition(), camera)` и `GetRayCollisionQuad(ray, {-10,0,10}, {10,0,10}, {10,0,-10}, {-10,0,-10})`; при `collision.hit` использовать `collision.point.x/z`.
- Порядок веток в `Poll` сохранить: press → down → release (быстрый клик в одном кадре обрабатывается release-веткой корректно); `raylib_input.h/.cpp` подключают `<raylib.h>`, `<cmath>`, `<vector>` и `game/commands.h`.
- Добавить `src/raylib_input.cpp` в `sphere_game` в `CMakeLists.txt`; в `game/` raylib не включать.
- Проверка: `cmake --build build` без предупреждений; `rg -n 'raylib|rlgl' src/game` — пусто.
- Откат: удалить `src/raylib_input.*`, убрать из `CMakeLists.txt`.

### 4. Связка в `game_main.cpp`

- В `apps/client.sphere/src/game_main.cpp`: убрать `UpdateCamera(&camera, CAMERA_ORBITAL)` и `camera.position/target/up` целиком; создать `OrbitCamera orbit = CreateOrbitCamera(); WorldState world = CreateWorld(); RaylibInput input;`.
- В цикле: `const float dt = std::min(GetFrameTime(), 0.1F);` (подключить `<algorithm>`), `const Camera3D camera = OrbitCameraToCamera3D(orbit);`, `FrameInput frame_input = input.Poll(camera);`, `UpdateOrbitCamera(orbit, frame_input.yaw_delta, frame_input.pitch_delta, frame_input.zoom_delta);`, для каждого `GameCommand` из `frame_input.commands`: `ApplyCommand(world, command)`, для `interact` печатать в stdout `interact: x=..., z=...` через `std::println` (`<print>`), затем `UpdateWorld(world, dt)`.
- Отрисовка: `DrawPlane`/`DrawGrid` как сейчас; `DrawSphere({position.x, SphereRadius(), position.z}, SphereRadius(), kSphere)` (шар на полу в текущей позиции мира); камера для `BeginMode3D` — обновлённая `OrbitCameraToCamera3D(orbit)`; цвета uiu оставить.
- Проверка: из `apps/client.sphere` `make build` и `make run` (или `make -C apps/client.sphere run` из корня): окно открывается, камера не вращается сама; ПКМ-drag вращает/наклоняет камеру, колесо меняет зум; ПКМ-клик без движения отправляет шар в точку пола (шар плавно едет, останавливается у цели, не выходит за ±9.5); ЛКМ печатает `interact: x=..., z=...`; ПКМ-drag не двигает шар; `rg -n 'raylib|rlgl' src/game` — пусто.
- Откат: вернуть `apps/client.sphere/src/game_main.cpp` из `dc90cbb6`, удалить новые файлы и правки `CMakeLists.txt`.

### 5. Проверка и коммит фазы

- Проверить `./build/sphere_cli --help` — вывод `usage: sphere_cli <file>`; запуск `./build/sphere_game` под ASan/UBSan — ошибок нет, возможный шум LeakSanitizer от raylib/Mesa допустим (при шуме `ASAN_OPTIONS=detect_leaks=0 ./build/sphere_game`); проверить сборку с `-Wall -Wextra -Wpedantic` без предупреждений.
- Обновить `journal/plans/2026-12-20_sphere-rts-input-movement.md` (чекбоксы) и при необходимости `journal/plans/2026-12-20.master.sphere-raylib-game.md` (отметить пункт 2 выполненным после приёмки пользователя); аккуратно обновить устаревшие строки о стеке `sphere` в корневом `CLAUDE.md` (сейчас там Zig 0.13.0 + raylib 5.x + Sciter; фактически C++23 + raylib 6.2) и `apps/client.sphere/README.md`, если описание стало неточным. Правка `CLAUDE.md` согласуется вместе с шагом 8/9 (исключение режима работы на неё не распространяется).
- После согласования из корня: `git add apps/client.sphere journal/plans CLAUDE.md && git status --short` (проверить отсутствие `build/` и `.cache/`), `git commit -m "feat(sphere): add RTS mouse input and sphere movement"`, `git push origin feat/sphere-gpu-lab` (если согласовано). Коммит — база отката пункта 3 мастер-плана.
- Проверка: коммит содержит изменения `apps/client.sphere`, `journal/plans` и `CLAUDE.md`; рабочее дерево чисто; `sphere_cli` по-прежнему собирается и работает.
- Откат: до коммита — удалить новые файлы и вернуть изменённые из `dc90cbb6` (файл дочернего плана на диске сохранить); после коммита — `git revert <хеш фазового коммита>` без force push (после пуша ветка уже опубликована), затем повторный push.

## Риски и открытые вопросы

- Порог ПКМ клик/драг (4 px) может оказаться слишком чувствительным/неудобным; после запуска подобрать по ощущениям пользователя (порог в одном месте адаптера). ПКМ-drag, начавшийся как клик и отпущенный с движением больше порога, не должен двигать шар — проверить.
- Луч из камеры на пол: если курсор смотрит выше горизонта или за пределы квада, `GetRayCollisionQuad` не даст попадания — команда не создаётся; проверить, что программа не падает и не шумит UBSan.
- Направление `GetMouseDelta`/осей yaw и pitch может отличаться по ощущениям (drag влево/вправо, вверх/вниз); знаки подобрать при проверке и зафиксировать.
- `dt = GetFrameTime()` после паузы/перетаскивания окна может быть большим — ограничение `0.1F` защищает от прыжка; проверить плавность при 60 FPS.
- Шум LeakSanitizer от raylib/Mesa возможен; правило — шум внутри raylib/Mesa не блокирует приёмку, при необходимости `ASAN_OPTIONS=detect_leaks=0` или `-DSPHERE_SANITIZE=OFF`.
- `GetMouseWheelMoveV().y` берёт вертикальную ось колеса; на тачпаде возможны горизонтальные жесты — проверить, что зум реагирует только на вертикальную прокрутку.
- raylib 6.2 локально проверена по заголовкам `/usr/include/raylib.h` и `rcamera.h`; поведение `GetRayCollisionQuad` и знаки мыши проверяются после сборки в фазах 3–4; при необходимости адаптировать код (согласуя изменения).
- Открытых вопросов владельцу нет: жест ПКМ-клик/драг выбран пользователем 2026-12-20; конкретные ощущения камеры (скорость, порог) согласуются после запуска.

## Ревью 2026-12-20

Раунд 1: блокеров нет; приняты сроки проверки шагов 2–3 (после шага 6), формулировка про незакоммиченные правки планов, обновление устаревшего стека sphere в `CLAUDE.md`, заметки об инклюдах `<cmath>`, порядок press → down → release, вертикальная ось колеса `GetMouseWheelMoveV().y`, откат с учётом журнальных правок; отклонённых пунктов нет.
Раунд 2: принят блокер — `CLAUDE.md` добавлен в `git add` и перечень коммита; уточнены момент простановки чекбоксов 2–3 (после шага 6), механизм отката (до коммита — правка файлов, после пуша — `git revert` без force push), заметка `<cmath>` в `world.cpp`, приёмка быстрых ПКМ-кликов.
Вердикт: готов; оба раунда проверены по репозиторию и заголовкам raylib; рантайм-поведение raylib проверяется при реализации и запуске.

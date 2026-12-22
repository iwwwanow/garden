---
status: done
topics: [sphere, rts, input, raylib, c++]
---
# 2026-12-21 — sphere: RTS-ввод и движение шара (пункт 2 мастер-плана)

Ветка `feat/sphere-gpu-lab` в `~/Projects/iwwwanow_garden`, HEAD `836ceeb4`. План пункта 2 — `journal/plans/2026-12-20_sphere-rts-input-movement.md` (ревью 2026-12-20 влито, 2 раунда; все чекбоксы 1–9 отмечены). Мастер-план — `journal/plans/2026-12-20.master.sphere-raylib-game.md` (пункт 2 отмечен выполненным).

### Сделано
- Предыстория: raylib 6.2-1 установлена системным пакетом Arch и подключена в `apps/sphere` через `find_package(raylib CONFIG REQUIRED)`; окно, пол 20×20, сетка, серый шар-заглушка и автовращающаяся `CAMERA_ORBITAL` были сделаны в предыдущих коммитах (`192c0683`, `ad2be902`). В этой сессии пункт 2 мастера реализован полностью.
- Фаза 1 (коммит `8936c22c` `feat(sphere): add game world logic and commands`): созданы `apps/sphere/src/game/commands.h` (POD-типы `GroundPoint {float x,z}`, `enum class CommandType { move_to, interact }`, `GameCommand`), `world.h` и `world.cpp` без raylib: `WorldState {position, target, last_interact, has_interact}`, константы `inline constexpr kWorldHalfSize=10.0F`, `kSphereRadius=0.5F`, `kMoveSpeed=4.0F`, `kMaxStep=0.1F`, функции `CreateWorld`, `ApplyCommand` (`move_to` клампит цель в ±9.5; `interact` сохраняет `last_interact` и `has_interact`), `UpdateWorld` (`dt<=0` — ничего; шаг `kMoveSpeed*min(dt,kMaxStep)`; движение к цели через `std::hypot`; при достижении `position=target`), `SpherePosition`, `SphereRadius`. В `apps/sphere/CMakeLists.txt` добавлены `src/game/world.cpp` и `target_include_directories(sphere_game PRIVATE src)`.
- Фаза 2: созданы `apps/sphere/src/orbit_camera.h`/`.cpp` (raylib-адаптер): `OrbitCamera {focus, yaw, pitch, distance}`; `CreateOrbitCamera` с focus `{0,0,0}`, yaw 45°, pitch 35°, distance 13.5; `UpdateOrbitCamera` с ограничениями pitch 20°–80°, distance 3–30, зум множителем `0.9^zoom_delta` через `std::pow`/`std::clamp`; `OrbitCameraToCamera3D` по сферическим координатам, fovy 45, `CAMERA_PERSPECTIVE`. Подключён в `sphere_game`.
- Фаза 3: созданы `apps/sphere/src/raylib_input.h`/`.cpp`: `FrameInput {yaw_delta, pitch_delta, zoom_delta, std::vector<GameCommand> commands}`, struct `RaylibInput {Vector2 rmb_start; bool rmb_dragging; Poll(const Camera3D&)}`. В `Poll`: зум из `GetMouseWheelMoveV().y`; ПКМ press запоминает старт, drag при смещении > 4 px (`std::hypot`), накопление `GetMouseDelta` с чувствительностью 0.005 рад/пиксель; release без drag шлёт `move_to` через луч; ЛКМ press шлёт `interact`; луч: `GetScreenToWorldRay` + `GetRayCollisionQuad` по кваду ±10 в y=0; при промахе команда не создаётся. Порядок веток press → down → release.
- Фаза 4: `apps/sphere/src/game_main.cpp` переписан: убран `UpdateCamera(&camera, CAMERA_ORBITAL)` и ручные `position`/`target`/`up`; создаются `OrbitCamera`, `WorldState`, `RaylibInput`; в цикле `dt = std::min(GetFrameTime(), 0.1F)`, луч по камере до обновления дельт, `UpdateOrbitCamera`, применение команд (`interact` печатает `interact: x=..., z=...` через `std::println`), `UpdateWorld`, рендер `DrawPlane`/`DrawGrid`/`DrawSphere` в позиции шара и по орбитальной камере; цвета uiu GRAY-100/91/44 сохранены.
- Итерации при проверке пользователем (согласованы): (1) камера должна следовать за шаром — в `game_main.cpp` после `UpdateWorld` `orbit.focus.x/z` ставятся в позицию шара (без сглаживания; вариант экспоненциального сглаживания отклонён пользователем); (2) вертикаль камеры была инвертирована — знак изменён на `pitch_delta = delta.y * kMouseSensitivity`, теперь неинвертированное управление (drag вверх опускает камеру, взгляд поднимается), горизонталь осталась `-delta.x * kMouseSensitivity`.
- Модуль отладки (по просьбе пользователя): `apps/sphere/src/debug.h`/`.cpp`; в `debug.h` при `#ifdef SPHERE_DEBUG` объявлены `DebugLogCommand` и `DebugLogWorld`, иначе inline-заглушки; `debug.cpp` печатает `[debug] command: ...` и `[debug] pos=(...) target=(...)` через `std::println`; в `CMakeLists.txt` опция `SPHERE_DEBUG`: по умолчанию ON при `CMAKE_BUILD_TYPE=Debug`, иначе OFF; при `SPHERE_DEBUG` ON для `sphere_game` задаётся `target_compile_definitions SPHERE_DEBUG` и добавляется `src/debug.cpp`; выключение `-DSPHERE_DEBUG=OFF`. `game_main.cpp` вызывает только хуки; печать `interact: ...` оставлена как требование плана, не отладка. Назначение — диагностика: в сессии при подключённом следовании камеры пользователь сообщил «сфера перестала двигаться»; после сборки с диагностикой пользователь подтвердил, что всё работает.
- Обновлён `CLAUDE.md` (корневые строки о стеке sphere): `apps/sphere/ # 3D client (C++23 + raylib)`, `| sphere | C++23 + raylib 6.2 |`, раздел «3D Client (apps/sphere/)» переписан на 3 пункта (C++23 + raylib 6.2, логика в `src/game/` без raylib и адаптеры в `src/`, desktop native и ранняя WASM-проверка — пункт 3 мастер-плана).
- Коммиты сессии: `8936c22c` — фаза 1 + план пункта 2 и ссылка в мастер-плане; `836ceeb4` `feat(sphere): add RTS mouse input and sphere movement` — фазы 2–4, модуль отладки, план, мастер-план, `CLAUDE.md`. Оба запушены в `origin/feat/sphere-gpu-lab` (push `dc90cbb6..836ceeb4`). Посторонние незакоммиченные файлы `journal/backlog/2026-12-21_circle-deferred-items.md` и `journal/plans/2026-12-20_garden-web-server-deploy.md` не трогали.

### Решения
- ПКМ-клик (<4 px) — `move_to`, ПКМ-drag — камера, колесо — зум, ЛКМ — `interact` (выбор пользователя 2026-12-20).
- Логика в `src/game/` только с POD-типами без raylib; на границе адаптер переводит raylib-типы в `GroundPoint`/`GameCommand`.
- Своя орбитальная камера `OrbitCamera` вместо `CAMERA_ORBITAL` (та автовращается); отклонены `CAMERA_ORBITAL` и `UpdateCameraPro`/`CAMERA_FREE`.
- Луч через `GetScreenToWorldRay` + `GetRayCollisionQuad` по кваду ±10 в y=0 (штатные функции raylib, без своей математики); отклонены ручное пересечение с плоскостью и `GetRayCollisionBox`.
- Движение: скорость 4 ед/с, границы ±9.5, `dt` ограничен 0.1 с; отклонены физический движок и телепорт.
- `interact` только сохраняется в состоянии мира и печатается в stdout; цветы/полив — пункт 5 мастер-плана.
- Камера следует за шаром мгновенно (`focus` = позиция шара); вертикаль неинвертированная (стандарт TPS/RTS; инвертированная опциональна позже).
- Модуль отладки изолирован в `debug.h`/`.cpp` и выключается флагом `SPHERE_DEBUG`; отклонены принты прямо в `game_main.cpp` и всегда включённая отладка.
- Ассеты Lineage 2 не извлекаем и не используем (лицензионный риск, решение мастер-плана); рассматривались только бесплатные glTF/GLB (Quaternius, KayKit, Kenney), выбор — в пункте 4.
- WASM-проверку (пункт 3) решили не параллелить с сервером: отдельный WS-сервер не нужен, достаточно статической раздачи (`emrun`/`python http.server`), multiplayer/интеграция с Go API вне области мастер-плана.
- Вынос состояния мира на сервер позже не сложен: состояние и команды — POD, логика шаговая/детерминированная; для сервера понадобятся формат команд/снапшотов, тик, prediction/reconciliation; сеть сейчас не закладываем (мастер-план исключает multiplayer из текущего объёма).

### Проверка
- `cmake --build build` из `apps/sphere` после каждой фазы и правок — без предупреждений с `-Wall -Wextra -Wpedantic`; `sphere_game` собирается.
- `rg -n 'raylib|rlgl' src/game` — пусто (код возврата 1).
- `./build/sphere_cli --help` — вывод `usage: sphere_cli <file>` (код 0).
- Ручная проверка пользователем: окно открывается, ПКМ-клик ведёт шар в точку, шар останавливается у цели и не выходит за границы, ЛКМ печатает `interact: ...`, ПКМ-drag не двигает шар, клик без движения не вращает камеру, колесо меняет зум, камера следует за шаром, вертикаль неинвертированная; ошибок санитайзеров при запуске пользователь не сообщал, итог: «все работает».

### Подводные камни
- Мгновенное следование камеры (`focus` = позиция шара) визуально выглядит как «шар не двигается»; для диагностики добавлен модуль debug с логами команд и позиции/цели.
- Вертикальный знак орбитальной камеры: `pitch_delta = delta.y * kMouseSensitivity` даёт стандартное неинвертированное управление (drag вверх опускает камеру); прежний минус был инверсией.
- `raylib.h` не включает `raymath.h` — в `orbit_camera.cpp` подключён `<cmath>` (`std::sin`/`std::cos`/`std::pow`, `std::clamp` из `<algorithm>`).
- Быстрый ПКМ-клик в одном кадре обрабатывается порядком press → down → release; порог 4 px отделяет клик от drag.
- В CMake опция `SPHERE_DEBUG` сама не пересчитывается при смене `CMAKE_BUILD_TYPE` после первой конфигурации; для явного включения/выключения использовать `-DSPHERE_DEBUG=ON`/`OFF`.
- Отладочный `DebugLogWorld` печатает строку каждый кадр, пока шар движется (при включённом `SPHERE_DEBUG`) — это ожидаемо для dev-режима.

### Остаток
- Пункт 3 мастер-плана: ранняя WASM-проверка — установить/настроить Emscripten (не установлен, требуется согласование установки), собрать raylib 6.2 из исходников под Emscripten, собрать первый играбельный кусок и запустить в браузере, проверить ПКМ/pointer lock/контекстное меню, записать ограничения; перед выполнением — отдельный план через log-work-plan (мастер-план требует детализировать нетривиальные пункты).
- Пункт 4 мастер-плана: заменить шар бесплатной glTF/GLB-моделью с анимациями idle/run (выбрать набор Quaternius/KayKit/Kenney).
- Пункт 5: цветы и полив (ЛКМ/подход/состояние цветка).
- Пункт 6: клавиатура, геймпад, тач через те же команды.
- Пункт 7: мир, препятствия, простые кинематические коллизии.
- Пункт 8: стабилизация, закрепление версий raylib/Emscripten и ассетов, повторная проверка Linux и WASM.
- Незакоммиченные посторонние файлы в `journal/` (circle backlog note, garden web server deploy plan) к этой задаче не относятся.

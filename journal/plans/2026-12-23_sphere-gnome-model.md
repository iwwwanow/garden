---
status: done
topics: [cpp, raylib, game, sphere, wasm, gltf]
---
# 2026-12-23 — Sphere: замена шара на гнома (glTF) и анимации idle/run

Мастер-план: journal/plans/2026-12-20.master.sphere-raylib-game.md (пункт 4)

## Порядок работ

1. [x] Экспортировать гнома из blend в glb, проверить клипы idle/run — `Blender 5.3.1` (`/usr/bin/blender`); приёмка: в glb ровно 2 анимации `idle` и `run` (переименованы из исходных actions), размер/масштаб зафиксированы, glb валидируется импортом в Blender
2. [x] Положить glb в репозиторий — `apps/client.sphere/assets/models/gnome.glb`; приёмка: ассет в репо, размер и состав зафиксированы, вне репо исходный blend не нужен для сборки
3. [x] Добавить raylib-адаптер модели/анимаций в `src/` (`character_model.h/.cpp`) и в список исходников `sphere_native`/`sphere_web` в `CMakeLists.txt` — загрузка `LoadModel`/`LoadModelAnimations`, замена `DrawSphere` на `DrawModel`; приёмка: сборка собирается
4. [x] Проверить запуск и idle/run — приёмка: в покое idle, при движении run, персонаж повёрнут по направлению движения и стоит на полу, камера следует за позицией, при ошибке загрузки модели — понятный лог/fallback (подтверждено владельцем визуально)
5. [x] Собрать web-сборку с упаковкой ассета — `make web` (`--preload-file ${CMAKE_CURRENT_SOURCE_DIR}/assets/models/gnome.glb@assets/models/gnome.glb`, ассет в `LINK_DEPENDS`); приёмка: сборка создаёт `build-web` без ошибок, обновление glb перелинковывает `.data`, native-сборка не сломана
6. [x] Проверить загрузку модели в браузере — `make web-serve`; приёмка: гном и анимации idle/run видны в браузере, ошибок загрузки ассета нет
7. [x] Проверить `src/game/` без raylib и неизменность механики — `rg -n 'raylib|rlgl' src/game`; приёмка: совпадений нет, ввод/движение/границы работают как раньше
8. [x] Визуально проверить масштаб и согласовать скорость с владельцем — оставлена `kMoveSpeed=4.0F`; приёмка: итоговая скорость зафиксирована в коде
9. [x] Записать дневник и обновить чекбоксы/план — новый файл дневника; приёмка: дневник создан, чекбоксы обновлены, пункт 4 мастер-плана отмечен
10. [x] Обновить `.gitignore` под новые имена (`build-native/`, `build-web/`, `.cache/raylib-web-6.2/`) и закоммитить после согласования — `git add` конкретными файлами; приёмка: коммит создан (push не выполнялся — не запрошен)

## Цель и приёмка

- Заменить шар в `sphere_game` на готовую локальную модель гнома из `dwarf.m.m000.blend`, экспортированную в glTF/GLB, с анимациями idle/run.
- Загрузка модели и переключение анимаций — в raylib-адаптере в `src/` (не в `src/game/`); переключение idle/run — по состоянию движения (персонаж движется к `target` или нет).
- Персонаж стоит на полу: корректные масштаб, поворот и смещение по Y; камера продолжает следить за позицией персонажа.
- Desktop и WASM сборки работают; в WASM ассет упакован и загружается в браузере.
- Схема ввода пункта 2 не меняется: ПКМ-клик `move_to`, ПКМ-drag — камера, колесо — зум, ЛКМ — `interact`.
- Скорость передвижения согласована с владельцем после визуальной проверки масштаба модели (сейчас не согласована — см. «Риски и открытые вопросы»).
- После приёмки результат записан в новый дневниковый файл, пункт 4 мастер-плана отмечен выполненным.

## Контекст и ограничения

- Репозиторий `/home/iwwwanow/Projects/iwwwanow_garden`, ветка `feat/sphere-gpu-lab`, последний коммит `cd684ee3`; дата 2026-12-23 (Europe/Moscow).
- В рабочем дереве владелец переименовал каталоги: `apps/client.circle` → `apps/client.circle`, `apps/client.sphere` → `apps/client.sphere`, `apps/server.cube` → `apps/server.cube.cube`. В этом плане все пути — новые (`apps/client.sphere`). Переименование оформляется отдельным коммитом до задачи пункта 4: обновляются `.gitignore` (все правила server/circle/sphere), `.dockerignore`, `docker-compose.yml`, корневой `Makefile`, `CLAUDE.md`, `apps/client.sphere/README.md` (пути и устаревшее «шар-заглушка»), Go module/импорты `github.com/iwwwanow/garden/apps/server.cube` → `.../apps/server.cube.cube` и не-дневниковые журнальные ссылки; приёмка — старые пути `apps/client.sphere`, `apps/client.circle`, `apps/server.cube` отсутствуют в `git status` и `rg` по конфигам/коду.
- `apps/client.sphere`: C++23/CMake + raylib 6.2; цели `sphere_cli` и `sphere_game`; `Makefile`: цели `configure`/`build`/`run`/`debug`/`clean` и `raylib-wasm`/`wasm-configure`/`wasm`/`wasm-serve`. WASM-сборка (Emscripten 7.0.5, raylib 6.2 Web/WebGL2) уже работает; shell — `apps/client.sphere/web/shell.html`, скрипт сборки raylib — `apps/client.sphere/scripts/build-raylib-wasm.sh`; `build/`, `build-wasm/` и `.cache/raylib-6.2/` в `.gitignore` (после обновления имён).
- Текущая игровая логика: `apps/client.sphere/src/game/world.h`: `inline constexpr float kWorldHalfSize=10.0F`, `kSphereRadius=0.5F`, `kMoveSpeed=4.0F`, `kMaxStep=0.1F`; `struct WorldState { GroundPoint position; GroundPoint target; GroundPoint last_interact; bool has_interact=false; }`; функции `CreateWorld()`, `ApplyCommand()`, `UpdateWorld()`, `SpherePosition()`, `SphereRadius()`. `world.cpp` двигает позицию к `target` с шагом `kMoveSpeed * min(dt,kMaxStep)`, `ClampToFloor` с limit `kWorldHalfSize - kSphereRadius`. В `src/game/` нет raylib.
- `apps/client.sphere/src/game_main.cpp`: `InitWindow` 1280x720, `SetTargetFPS(60)`, `OrbitCamera`, `WorldState`, `RaylibInput`; `dt=min(GetFrameTime(),0.1F)`; камера следует за позицией шара; рендер `DrawPlane` 20x20, `DrawGrid(20,1.0F)`, `DrawSphere({position.x,radius,position.z}, radius, kSphereColor)`; палитра uiu.
- Модели лежат вне репозитория в `/home/iwwwanow/Projects/iwwwanow_garden_local/out/blend/`: `darkelf.f.m000.blend`, `dwarf.m.m000.blend`, `elf.f.m000.blend`, `human.f.m000.blend` (плюс `.blend1`). Для пункта 4 по решению владельца берётся гном: `dwarf.m.m000.blend` (14 637 529 байт, 2026-12-22). Исходники PSK/PSA в `out/`, подготовка blend скриптом `scripts/prepare_blender.py`; Blender 5.3.1 установлен (`/usr/bin/blender`). Наличие нужных клипов idle/run в конкретном blend проверить при экспорте; конкретные имена действий не выдумывать.
- Не делать: не менять схему ввода пункта 2; не добавлять цветы/полив (пункт 5), клавиатуру/геймпад/тач (пункт 6), коллизии (пункт 7), хостинг/CI (пункт 9); не включать raylib в `src/game/`; не загружать ассеты Lineage 2 из interlude — берётся только подготовленный локальный blend гнома (внешние наборы и извлечение из interlude не выполняются).
- Требования к реализации (предложения, не согласованные детали): raylib-адаптер модели/анимаций в `src/` (`character_model.h/.cpp`), добавить его `.cpp` в `add_executable(sphere_game ...)` в `CMakeLists.txt`; загрузка glTF/GLB через raylib `LoadModel`/`LoadModelAnimations`, замена `DrawSphere` на `DrawModel`; переключение idle/run по состоянию движения — в `game/` добавить проверку `distance(position, target) > eps` (не сравнивать `position != target` напрямую); масштаб/поворот/смещение по Y, чтобы персонаж стоял на полу; yaw персонажа по направлению движения, при `distance <= eps` сохраняется последний yaw (в покое не дёргается); камера продолжает следить за позицией. Путь модели задаётся CMake-define из `CMAKE_CURRENT_SOURCE_DIR` для desktop (`SPHERE_MODEL_PATH`) и виртуальным путём `assets/models/gnome.glb` для WASM; desktop-запуск из `apps/client.sphere` (`make run`) — основной, но бинарь не должен зависеть от cwd. Для WASM — preload ассета в link options CMake: `--preload-file ${CMAKE_CURRENT_SOURCE_DIR}/assets/models/gnome.glb@assets/models/gnome.glb` и сохранить в `LINK_DEPENDS` оба файла: `web/shell.html;assets/models/gnome.glb`. Проверить загрузку: число мешей и анимаций, `IsModelAnimationValid`; если нет мешей или клипов `idle`/`run` — понятный лог и fallback на шар-заглушку, не падать и не вызывать `UpdateModelAnimation` на невалидной модели. Анимации: `kAnimationFps=30.0F` для обоих клипов, `frame = fmod(frame, keyframeCount)`, при смене клипа кадр сбрасывается в 0; `dt` уже клампится `min(GetFrameTime(), 0.1F)`; при выходе `UnloadModelAnimations`/`UnloadModel`. Для WASM в EMSCRIPTEN-ветке сразу добавить `-sALLOW_MEMORY_GROWTH=1` (ассет до 10 МБ + preload), при необходимости измерить и согласовать `-sINITIAL_MEMORY`. `kSphereRadius=0.5F`/`SphereRadius()` остаётся радиусом-заглушкой границ движения (`ClampToFloor`), если визуальный масштаб не требует другого — зафиксировать в фазе 4. В `src/game/` raylib не добавлять.
- Мастер-план ранее запрещал ассеты Lineage 2 и требовал бесплатную внешнюю glTF-модель; решение владельца 2026-12-23 это отступление меняет: берётся локально подготовленный гном из `garden_local/out/blend/dwarf.m.m000.blend` (модель получена из L2 Interlude, см. `journal/diary/2026-12-22_l2-interlude-assets-blender.md`). Внешние наборы не скачиваются, извлечение из `interlude/` в этой задаче не выполняется; мастер-план актуализируется по этому отступлению.

## Решения и обоснования

| Решение | Почему | Отклонённые варианты |
| --- | --- | --- |
| Использовать готовую локальную модель гнома из `garden_local/out/blend/dwarf.m.m000.blend` (решение владельца 2026-12-23; отступление от прежнего запрета L2-ассетов в мастер-плане) | Модель уже подготовлена в локальном сторе; не требует скачивания и конвертации; решение владельца | Не скачивать Quaternius/KayKit/Kenney, не конвертировать Mixamo |
| Выгрузка в glTF/GLB из `.blend` с ровно двумя клипами `idle` и `run` (переименовать из исходных actions, исходные имена зафиксировать); ассет — `apps/client.sphere/assets/models/gnome.glb`, размер проверить/зафиксировать (ориентир ≤ 10 МБ) | WASM и desktop-сборки должны собирать ассет из репозитория; в blend 89 actions, дефолтный экспорт затащит все | Экспортировать все actions; оставлять ассет только в `garden_local/out/blend/` |
| Модель/анимации загружать raylib-адаптером в `src/`, `src/game/` без raylib не трогать | Графика raylib, логика игры без raylib — существующая граница архитектуры sphere | Включать raylib в `src/game/` |
| Переключение idle/run по состоянию движения (`distance(position,target) > eps`), персонаж поворачивается по направлению движения; сейчас простое переключение без crossfade (`UpdateModelAnimationEx` в raylib 6.2 есть — можно добавить позже при необходимости) | raylib даёт отдельные клипы; состояние движения уже есть в `WorldState`; ранний этап не требует blend tree | Полноценный blend tree / отдельная система анимаций; обязательный crossfade в пункте 4 |
| Скорость передвижения — открытый вопрос владельцу: начать с текущей `kMoveSpeed=4.0F` (единицы мира/с, пол 20x20) и скорректировать после визуальной проверки под размер гнома, итог зафиксировать | Владелец сказал «скорость передвижения нужно будет продумать и согласовать»; текущее значение — отправная точка, а не согласованное решение | Записывать скорость как согласованную сейчас |

## Фазы

### 1. Экспорт/подготовка glb гнома из blend

- Открыть `dwarf.m.m000.blend` в Blender 5.3.1 (`/usr/bin/blender`): в нём 89 actions, активная — `Run_Hand_MDwarf` (дневник `journal/diary/2026-12-22_l2-interlude-assets-blender.md`); найти действия idle/run, зафиксировать их фактические имена и выбрать ровно два клипа. При экспорте glTF отфильтровать actions/NLA (не экспортировать все 89), переименовать выбранные клипы в `idle` и `run` (стабильные имена для адаптера; имена в raylib `char[32]`), текстуры встроить/упаковать.
- Сохранить в репозиторий `apps/client.sphere/assets/models/gnome.glb`; зафиксировать размер файла, число анимаций и исходные имена actions, масштаб/ориентацию. Ориентир размера — ≤ 10 МБ; если больше — обсудить/согласовать.
- Проверка: glb валидируется повторным импортом в Blender, в нём ровно 2 анимации `idle` и `run`, размер/масштаб зафиксированы; загрузка в raylib проверяется в фазе 2.
- Откат: удалить glb из репозитория; исходный blend не трогать.

### 2. Адаптер модели и замена шара (desktop)

- Добавить raylib-адаптер `src/character_model.h/.cpp`: `LoadModel` по CMake-define (`SPHERE_MODEL_PATH` для desktop, `assets/models/gnome.glb` для WASM), `LoadModelAnimations`, проверка загрузки (число мешей/клипов, `IsModelAnimationValid`), fallback на шар-заглушку и понятный лог при ошибке; замена `DrawSphere` на `DrawModel`; idle/run по состоянию движения (`distance(position,target) > eps` — helper в `game/` без raylib); масштаб/поворот/смещение по Y, чтобы персонаж стоял на полу; yaw по направлению движения с сохранением последнего в покое; `kAnimationFps=30.0F`, `frame = fmod(frame, keyframeCount)`, сброс кадра в 0 при смене клипа; `UnloadModelAnimations`/`UnloadModel` при выходе. Добавить `src/character_model.cpp` в `add_executable(sphere_game ...)` в `CMakeLists.txt` (desktop и WASM) и `target_compile_definitions` для пути desktop.
- Учесть `kSphereRadius=0.5F`/`SphereRadius()` для границ мира: оставить как радиус-заглушку движения (`ClampToFloor`), если визуальный масштаб не требует другого; механику движения не менять; при переименовании функций в game обновить вызовы в адаптерах.
- Проверка: `make build` и `make run` из `apps/client.sphere` — гном стоит на полу, в покое idle, при движении run, повёрнут по направлению движения, камера следует за позицией, схема ввода пункта 2 работает; при отсутствии файла модели/клипов — fallback/ошибка без падения.
- Откат: вернуть `DrawSphere`, убрать адаптер из `CMakeLists.txt` (включая `src/character_model.cpp` и define) и из сборки; desktop-сборка возвращается к шару.

### 3. WASM-сборка/загрузка ассета

- В CMake для `EMSCRIPTEN` добавить `--preload-file ${CMAKE_CURRENT_SOURCE_DIR}/assets/models/gnome.glb@assets/models/gnome.glb`, `-sALLOW_MEMORY_GROWTH=1` и в `LINK_DEPENDS` сохранить оба файла: `web/shell.html;assets/models/gnome.glb` (не затирая `shell.html`), чтобы обновление glb перелинковывало `.data`; desktop-ветка без изменений. При нехватке памяти измерить и согласовать `-sINITIAL_MEMORY`.
- Проверка: `source /etc/profile.d/emscripten.sh && make wasm` без ошибок, в `build-wasm` есть `sphere_game.data`; обновление mtime glb вызывает перелинковку (не `no work to do`); `make wasm-serve`, в браузере (hard reload/инкогнито) гном и анимации idle/run видны, ошибок загрузки ассета в `#output`/консоли нет, при битом/отсутствующем `.data` — лог и шар-fallback; `make build` desktop по-прежнему собирается.
- Откат: убрать упаковку ассета и `-sALLOW_MEMORY_GROWTH=1` из CMake; WASM возвращается к прежней сборке (без модели).

### 4. Согласование скорости/визуальная проверка и фиксация

- Визуально проверить масштаб модели относительно пола 20x20 и границы мира; с владельцем согласовать скорость передвижения (варианты: оставить `4.0F` после проверки масштаба; подобрать по высоте модели, например 3–5; задать отдельную скорость бега). Итог зафиксировать.
- Проверка: итоговая скорость записана в плане и коде как согласованная владельцем.
- Откат: вернуть `kMoveSpeed=4.0F` (текущее значение до согласования).

### 5. Дневник/чекбоксы/план и коммит

- Переименование каталогов оформляется отдельным коммитом до задачи пункта 4 (`apps/client.circle` → `apps/client.circle`, `apps/client.sphere` → `apps/client.sphere`, `apps/server.cube` → `apps/server.cube.cube`): обновить `.gitignore` (server/circle/sphere), `.dockerignore`, `docker-compose.yml`, корневой `Makefile`, `CLAUDE.md`, `apps/client.sphere/README.md`, Go module/импорты и не-дневниковые журнальные ссылки; проверить, что артефакты `build/`, `build-wasm/`, `.cache/raylib-6.2/` не попадают в git. Коммит пункта 4 — отдельно, чтобы `git revert` не откатывал переименование.
- Создать новый дневниковый файл (append-only, не дописывать старые), обновить чекбоксы плана; после приёмки отметить пункт 4 в мастер-плане.
- После согласования: `git add` конкретными файлами (не весь каталог `journal/diary`), коммит и push (если согласовано); проверить рабочее дерево по задаче и отсутствие старых путей в `git status`.
- Проверка: дневник и чекбоксы заполнены, пункт 4 отмечен, коммиты созданы и запушены, старые пути `apps/client.sphere`, `apps/client.circle`, `apps/server.cube` отсутствуют в `git status`.
- Откат: до коммита — вернуть изменённые файлы/удалить новые; после пуша — `git revert <хеш>` без force push (для пункта 4 — отдельный коммит, переименование не затрагивается).

## Риски и открытые вопросы

- Отсутствие/неверные имена idle/run в blend: клипы проверить при экспорте, имена действий не выдумывать; при отсутствии — зафиксировать и согласовать замену клипа.
- Ориентация/масштаб модели (оси L2/Blender, единицы): проверить при экспорте и в desktop-запуске, скорректировать масштаб/поворот/смещение по Y.
- glb размер/текстуры/встраивание: проверить, что текстуры встроены или упакованы, размер не ломает сборку (ориентир ≤ 10 МБ; в blend 89 actions — экспортировать только idle/run).
- WASM preload и размер бандла: ассет должен попадать в preload-упаковку CMake и `LINK_DEPENDS` (вместе с `web/shell.html`); проверить загрузку в браузере и размер результата; `-sALLOW_MEMORY_GROWTH=1` включён в EMSCRIPTEN-ветке, при нехватке памяти измерить и согласовать `-sINITIAL_MEMORY`.
- Анимации raylib без blend tree, переключение по движению: резкие переключения idle/run возможны — зафиксировать как ограничение пункта 4; `UpdateModelAnimationEx` в raylib 6.2 доступен для crossfade позже.
- Ошибка загрузки модели: `LoadModel` может вернуть пустую модель — проверять число мешей/клипов, логировать ошибку и использовать шар-заглушку.
- Скорость и радиус коллизии/границ: скорость не согласована (открытый вопрос владельцу); `kSphereRadius=0.5F` остаётся заглушкой границ, если визуальный масштаб не требует другого.
- Производительность: модель с анимациями тяжелее шара — проверить визуально на desktop и в браузере.
- Лицензия локального ассета: ассет локальный, не публиковать вне проекта без решения владельца.
- Возможность Blender 5.3.1 отфильтровать ровно 2 actions при glTF-экспорте (какие опции `export_animation_mode`/NLA доступны) и итоговый размер glb; фактические имена idle/run actions — проверить при экспорте.
- Открытый вопрос владельцу: скорость передвижения — нужно продумать и согласовать (стартовая точка — текущая `kMoveSpeed=4.0F`, после визуальной проверки масштаба гнома).

## Ревью 2026-12-23

Раунд 1: блокеры — не был обновлён `.gitignore` под новые имена (`apps/client.sphere/...`), не зафиксирован путь ассета/preload для desktop и WASM, не ограничен экспорт 2 клипов из 89 actions, не записано отступление от запрета L2-ассетов в мастер-плане; также приняты фиксация имён `idle`/`run`, поворот по движению, простое переключение клипов без crossfade, проверка ошибок загрузки/fallback, fps/кламп/dt, новые `.cpp` в CMake, память WASM, откат фазы 2 без `.cpp`.
Раунд 2: приняты — отдельный коммит переименования каталогов и полный список конфигов/ссылок, сохранение `web/shell.html` в `LINK_DEPENDS` вместе с ассетом, `-sALLOW_MEMORY_GROWTH=1` сразу в EMSCRIPTEN-ветке, блок `## Ревью`, CMake-define пути модели, yaw с сохранением последнего в покое, `kAnimationFps=30`/`fmod`/сброс кадра, fallback при нулевых клипах, обновление README, проверка `sphere_game.data` и перелинковки по mtime glb, отдельный коммит пункта 4.
Вердикт: готов; оба раунда проверены по репозиторию и документам, отложенные факты (имена actions/размер glb/Blender-фильтр) проверяются в фазе 1.

## Тени на модели (позже)

- Варианты теней на самой модели (самозатенение): запечённое AO/lightmap в текстуру или vertex colors (фиксированный свет, дёшево), освещение по нормалям N·L (не тени, а объём), shadow map со скинингом (динамически корректно, нужен depth-проход и шейдер); blob shadow — не про тень на модели. Решение не согласовано, примется ближе к реализации; заметка: `journal/backlog/2026-12-23_sphere-model-shadows.md`.

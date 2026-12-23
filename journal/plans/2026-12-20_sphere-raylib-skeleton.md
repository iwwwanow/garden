---
status: done
topics: [cpp, raylib, game, sphere, garden]
---
# 2026-12-20 — Sphere на raylib: каркас игры (окно, пол, камера, шар-заглушка)

Мастер-план: journal/plans/2026-12-20.master.sphere-raylib-game.md (пункт 1)

## Порядок работ

1. [x] Удалить устаревший каталог сборки — `rm -rf build`; приёмка: каталог удалён, старая конфигурация с glad не мешает новой сборке.
2. [x] Установить raylib системным пакетом — `sudo pacman -S raylib`; приёмка: пакет установлен, команда выполняется только после отдельного согласования.
3. [x] Проверить способ подключения raylib — `pkg-config --modversion raylib` и поиск CMake-конфига пакета; приёмка: доступен CMake config или pkg-config, способ линковки зафиксирован.
4. [x] Подключить raylib и цель `sphere_game` в CMake — `cmake -S . -B build -G Ninja -DCMAKE_CXX_COMPILER=g++`; приёмка: конфигурация находит raylib, цели `sphere_game` и `sphere_cli` определены.
5. [x] Написать каркас игры: окно, пол, шар, камера — `cmake --build build`; приёмка: обе цели собираются с предупреждениями и санитайзерами.
6. [x] Запустить и проверить сцену — `./build/sphere_game`; приёмка: открывается окно, видны пол и шар, камера работает.
7. [x] Проверить запуск под ASan/UBSan и шум LeakSanitizer — `ASAN_OPTIONS=detect_leaks=0 ./build/sphere_game` при шуме; приёмка: ошибок нет, шум raylib/Mesa зафиксирован или не проявляется.
8. [x] Проверить, что `sphere_cli` продолжает работать — `./build/sphere_cli --help`; приёмка: вывод `usage: sphere_cli <file>`.
9. [x] Закоммитить фазу отдельным коммитом после согласования (из корня репозитория) — `git add apps/client.sphere journal/plans && git commit`; приёмка: коммит создан (изменения фазы и план-файлы), является базой отката следующей фазы, рабочее дерево чистое.

## Цель и приёмка

- В `apps/client.sphere` подключена raylib (системный пакет 6.2-1 на ноутбуке) и добавлена игровая цель `sphere_game`; `sphere_cli` сохраняется и собирается.
- `sphere_game` собирается из `apps/client.sphere` командами `cmake -S . -B build -G Ninja -DCMAKE_CXX_COMPILER=g++` и `cmake --build build`.
- При запуске `./build/sphere_game` открывается окно, видны пол, шар-заглушка и работает камера; приёмка — визуальное наблюдение пользователя.
- Новая цель наследует предупреждения `-Wall -Wextra -Wpedantic` и `SPHERE_SANITIZE` (ASan/UBSan, по умолчанию ON).
- Работа фазы завершается отдельным коммитом после согласования; он — база отката следующей фазы.

## Контекст и ограничения

- Репозиторий `~/Projects/iwwwanow_garden`, ветка `feat/sphere-gpu-lab`, HEAD `08f515e8` (`chore(sphere): remove GLFW/GLAD and add raylib master plan`), на момент начала работы рабочее дерево чистое; после создания плана изменены мастер-план (ссылка на дочерний план и блок ревью) и добавлен файл дочернего плана; дата 2026-12-20 (Europe/Moscow).
- Тулчейн: GCC 16.2.1, Clang 23.1.7, CMake 4.5.1, Ninja 1.13.2. Компилятор для конфигурации — `g++` через `-DCMAKE_CXX_COMPILER=g++`.
- `apps/client.sphere` содержит `CMakeLists.txt`, `README.md`, `.clang-format`, `src/main.cpp` (исходник `sphere_cli`), `.cache/clangd`, устаревший `build/` с `libglad.a`, `sphere_cli`, `CMakeCache.txt` (CMAKE_BUILD_TYPE пуст, CMAKE_CXX_COMPILER=g++).
- raylib не установлен: `pkg-config --modversion raylib` не находит, `pacman -Q raylib` не находит, `/usr/include/raylib.h` отсутствует. В Arch extra доступен `raylib` 6.2-1 (лицензия Zlib; зависит от `glibc` и `libx11`; размер пакета 805.43 KiB, установленного 2385.08 KiB).
- Emscripten (`emcc`) не установлен и в эту фазу не входит (фаза 3 мастер-плана).
- Мастер-план: `journal/plans/2026-12-20.master.sphere-raylib-game.md`, пункт 1. Граница кода мастер-плана: игровая логика в `game/` не включает `raylib.h`/`rlgl.h`, ввод/рендер/ассеты — в raylib-адаптерах; в этой фазе каркас рендера допустимо держать в одном raylib-исходнике, разделение появится в следующих пунктах.
- Не делать: не возвращаться к своей математике, GLFW/GLAD и low-level OpenGL; не использовать ассеты Lineage 2; не добавлять атаки/боёвку.
- Режим работы (с 2026-12-20): агент пишет код и запускает команды (включая `sudo pacman -S raylib`, удаление `build/`, сборку, запуск игры и коммит) только после отдельного явного согласования шага; перед изменением или запуском присылает в чат кусок кода/команды с объяснением синтаксиса и цели и ждёт «ок».

## Решения и обоснования

| Решение | Почему | Отклонённые варианты |
| --- | --- | --- |
| raylib ставится системным пакетом Arch (`sudo pacman -S raylib`, 6.2-1) в этой фазе | Быстрый старт и проверка каркаса на ноутбуке; pinned-сборка из исходников нужна для WASM и воспроизводимости в фазах 3 и 8 мастер-плана | Собирать raylib из исходников сразу (дольше, отложено до фаз 3 и 8); подключать GLFW/GLAD |
| Новая цель `sphere_game`, исходник `src/game_main.cpp`; `sphere_cli` сохраняется | Мастер-план требует отдельную игровую цель и сохранить CLI; одного исходника достаточно для каркаса без преждевременного движка | Заменить `sphere_cli` игрой; сразу строить каталоги `game/`, `render/`, `input/` |
| Общие флаги предупреждений и санитайзеров применяются к обеим целям (вынести в функцию/список CMake) | Сейчас флаги `PRIVATE` у `sphere_cli`; новая цель должна наследовать те же `-Wall -Wextra -Wpedantic` и ASan/UBSan | Дублировать блок флагов; оставить `sphere_game` без санитайзеров |
| Линковка с raylib через CMake config (`find_package(raylib CONFIG REQUIRED)` → цель `raylib`) | Arch-пакет 6.2-1 предоставляет `/usr/lib/cmake/raylib/raylib-config.cmake` с импортируемой целью `raylib` (и `raylib.pc`, `pkg-config --modversion raylib` → 6.2.0); CMake config выбран как основной способ | Жёстко прописать `-lraylib` без проверки зависимостей; pkg-config |
| Временная камера фазы 1 — `Camera3D` + `UpdateCamera(&camera, CAMERA_ORBITAL)` | Показывает, что камера и перспектива работают, без ввода; мышь RTS/L2 вводится в пункте 2 | Сразу делать RTS-камеру (выходит за объём пункта 1) |
| Сцена: `DrawPlane` и/или `DrawGrid` как пол и `DrawSphere` как шар-заглушка на полу | Минимально наглядно проверяет пол, шар и глубину/камеру | Загружать модель/ассеты (пункт 4); писать свою геометрию |
| Цвета сцены из серой шкалы uiu (`GRAY-100`, `GRAY-91`, `GRAY-44`) | Единая монохромная палитра проекта; заданы константами в `game_main.cpp` | Встроенные цвета raylib (`RAYWHITE`/`DARKGREEN`/`MAROON`) |
| Сборка и запуск через `apps/client.sphere/Makefile` и `make sphere` из корня (`$(MAKE) -C apps/client.sphere`) | Единый вход из корня и гибкие цели build/run/debug/clean; рекурсивный make передаёт `-j` | Только ручные команды cmake; shell-скрипты |
| Шум LeakSanitizer из raylib/Mesa не блокирует приёмку; при шуме запускать `ASAN_OPTIONS=detect_leaks=0`, а выключение санитайзеров делать переконфигурацией `cmake -S . -B build -G Ninja -DCMAKE_CXX_COMPILER=g++ -DSPHERE_SANITIZE=OFF` | Мастер-план: линковка с неинструментированной `libraylib.so` допустима | Чинить/патчить raylib; отключать санитайзеры по умолчанию |

## Фазы

### 1. Подготовка окружения

- После согласования удалить устаревший `apps/client.sphere/build/` (`rm -rf build` из `apps/client.sphere`).
- После отдельного согласования установить raylib: `sudo pacman -S raylib`. Проверить `pkg-config --modversion raylib`, наличие `/usr/include/raylib.h`, CMake config (например, поиск в `/usr/lib/cmake` по `*raylib*`) и `pacman -Ql raylib | grep -E 'cmake|pkgconfig'`.
- Проверка: `pkg-config --modversion raylib` выдаёт 6.2 или `pacman -Q raylib` — 6.2-1; способ подключения в CMake зафиксирован.
- Откат: `sudo pacman -Rns raylib` после согласования; `build/` восстанавливать не нужно — он пересобирается.

### 2. CMake: цель sphere_game и подключение raylib

- В `apps/client.sphere/CMakeLists.txt` вынести общие флаги предупреждений и `SPHERE_SANITIZE` в функцию/переменную и применить к `sphere_cli` и `sphere_game`; добавить `add_executable(sphere_game src/game_main.cpp)`, C++23, `CXX_EXTENSIONS OFF`, линковку с raylib через найденный способ (`find_package(raylib CONFIG REQUIRED)` и `target_link_libraries(sphere_game PRIVATE raylib)` либо pkg-config `PkgConfig::raylib`).
- Создать минимальную заглушку `apps/client.sphere/src/game_main.cpp` (`int main() { return 0; }`, код согласуется в чате), чтобы конфигурация CMake прошла до наполнения сцены в фазе 3.
- Проверка: из `apps/client.sphere` выполнить `cmake -S . -B build -G Ninja -DCMAKE_CXX_COMPILER=g++` и `cmake --build build`; конфигурация находит raylib, обе цели собираются, флаги санитайзеров у `sphere_game` присутствуют в `compile_commands.json`/`build.ninja`.
- Откат: `git checkout 08f515e8 -- apps/client.sphere/CMakeLists.txt` и удалить `src/game_main.cpp`; цель `sphere_game` и зависимость raylib убрать; `sphere_cli` продолжает собираться.

### 3. Каркас игры: окно, пол, камера, шар-заглушка

- Добавить `apps/client.sphere/src/game_main.cpp`: `InitWindow` с размером окна и заголовком, `SetTargetFPS(60)`, цикл `while (!WindowShouldClose())`, `UpdateCamera(&camera, CAMERA_ORBITAL)`, `BeginDrawing`/`ClearBackground`/`BeginMode3D(camera)`/`EndMode3D`/`EndDrawing`, `CloseWindow`.
- Сцена: пол через `DrawPlane` (например, 20×20 в `y=0`, тёмный цвет) и/или `DrawGrid`; шар-заглушка через `DrawSphere` (радиус около 0.5, центр над полом `y=0.5`); камера `Camera3D` с `position`, `target`, `up`, `fovy=45`, `CAMERA_PERSPECTIVE`.
- Код показывается пользователю в чат до записи файла и сборки; после «ок» — записать и собрать.
- Проверка: `cmake --build build`; запуск `./build/sphere_game` из `apps/client.sphere` — окно открывается, видны пол и шар, камера движется по орбите; `./build/sphere_cli --help` печатает `usage: sphere_cli <file>`; при шуме LeakSanitizer — `ASAN_OPTIONS=detect_leaks=0 ./build/sphere_game`; для выключения санитайзеров — переконфигурация `cmake -S . -B build -G Ninja -DCMAKE_CXX_COMPILER=g++ -DSPHERE_SANITIZE=OFF` и повторная сборка.
- Откат: удалить `src/game_main.cpp` и лишние правки CMake (вернуть коммит до фазы).

### 4. Проверка и коммит фазы

- Зафиксировать результат: сборка, запуск, приёмка пользователя; устранить замечания.
- Обновить устаревшее предложение в `apps/client.sphere/README.md` (сейчас там сказано, что игровая цель на raylib появится): описать, что собраны `sphere_cli` и `sphere_game` и их запуск.
- После согласования закоммитить фазу отдельным коммитом из корня репозитория (например, `feat(sphere): add raylib game skeleton`), включив изменения `apps/client.sphere` и план-файлы `journal/plans/`; коммит — база отката пункта 2 мастер-плана.
- Проверка: перед коммитом `git diff --cached --stat` не содержит `build/` и `.cache/`; после коммита `git status` чист, коммит содержит изменения `apps/client.sphere` и `journal/plans/`; `sphere_cli` по-прежнему собирается и работает.
- Откат: вернуть коммит `08f515e8`; убрать цель `sphere_game` и зависимость от raylib.

## Риски и открытые вопросы

- Arch-пакет raylib 6.2-1 может не содержать CMake config; тогда используется pkg-config (`pkg-config --cflags --libs raylib`) или, при отсутствии обоих, ручной `find_library`/`find_path` с явными зависимостями (как минимум `libGL`, `libX11`, при необходимости `m`/`pthread`/`dl` по составу пакета) — проверить после установки.
- ASan/UBSan с неинструментированной `libraylib.so`: возможны шумные сообщения LeakSanitizer от raylib/Mesa; правило — шум внутри raylib/Mesa не блокирует приёмку, при необходимости `ASAN_OPTIONS=detect_leaks=0` или переконфигурация с `-DSPHERE_SANITIZE=OFF`.
- Поведение `UpdateCamera(&camera, CAMERA_ORBITAL)` в raylib 6.2 не проверено локально (заголовков нет); после установки сверить по `/usr/include/raylib.h` и при необходимости скорректировать код сцены до записи (код согласуется в чате).
- На ноутбуке raylib использует X11/OpenGL через встроенный GLFW; при проблемах с окружением (Wayland/XWayland, драйвер Mesa) зафиксировать и согласовать обход, не возвращаясь к своему GLFW/GLAD.
- Открытых вопросов владельцу на этапе планирования нет; выбор конкретного кода сцены и временной камеры (`CAMERA_ORBITAL`) согласуется перед выполнением шага 3.

## Ревью 2026-12-20

Раунд 1: приняты блокер про коммит план-файлов (шаг 9 включает `journal/plans`, приёмка «рабочее дерево чистое» достижима), уточнение истории рабочего дерева, откат фазы 2 через `git checkout 08f515e8`, примечание о переконфигурации для `-DSPHERE_SANITIZE=OFF`, проверка отсутствия `build/` и `.cache/` в индексе и риск по `CAMERA_ORBITAL`; отклонённых пунктов нет.
Раунд 2: принят блокер про заглушку `src/game_main.cpp` в фазе 2 (иначе configure падает до фазы 3), удаление заглушки в откате фазы 2, запуск `git add` из корня репозитория и обновление устаревшего предложения в `README.md`.
Вердикт: готов после правок раунда 2; третий раунд не проводился (лимит 2 раунда). Состав Arch-пакета raylib и `CAMERA_ORBITAL` локально не проверялись — план закрывает их проверкой после установки.

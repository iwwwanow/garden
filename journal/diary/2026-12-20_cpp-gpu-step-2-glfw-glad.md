---
status: done
topics: [cpp, gpu, cmake, opengl, glad, glfw, garden]
---
# 2026-12-20 — C++/GPU, шаг 2: GLFW и GLAD

Ветка `feat/sphere-gpu-lab` в `~/Projects/iwwwanow_garden`. План — `journal/plans/2026-12-15_cpp-gpu-track.md`, бэклог — `journal/backlog/2026-12-15_cpp-gpu-track.md`.

### Сделано
- Шаг 2 плана C++/GPU закрыт: подключены GLFW и GLAD.
- Пользователь установил системные пакеты `sudo pacman -S glfw glad`. В `/usr/lib/cmake/glfw3` есть `glfw3Config.cmake` и `glfw3Targets.cmake`. Установлен glad v2 (подкоманды `c`/`rust`, опции `--loader`, `--alias`, `--debug`, `--header-only`, `--mx`, `--on-demand`).
- Сгенерирован GLAD командой `glad --api gl:core=4.6 --out-path apps/sphere/third_party/glad --reproducible c --loader`. Получились файлы: `apps/sphere/third_party/glad/include/glad/gl.h`, `apps/sphere/third_party/glad/include/KHR/khrplatform.h`, `apps/sphere/third_party/glad/src/gl.c`.
- В `apps/sphere/CMakeLists.txt`: `project(sphere LANGUAGES C CXX)` (добавлен язык C); `find_package(glfw3 CONFIG REQUIRED)`; статическая цель `glad` из `third_party/glad/src/gl.c` с `target_include_directories(glad PUBLIC third_party/glad/include)`, `C_EXTENSIONS OFF`, `target_compile_features(glad PRIVATE c_std_11)`; `target_link_libraries(sphere_cli PRIVATE glad glfw)`.
- Создан `apps/sphere/README.md` на русском: заголовок `# sphere` и по параграфу про GLFW (окно, OpenGL-контекст и ввод; не рисует; системный пакет, находится через `find_package(glfw3 CONFIG REQUIRED)`, в `third_party/` нет) и GLAD (загрузчик функций OpenGL: `<GL/gl.h>` даёт только 1.1, функции 4.6 — через указатели; сгенерированный набор `gl:core=4.6` в `third_party/glad/`, статическая цель `glad`, команда перегенерации).
- Коммиты: `dc2b1ce6` — `feat(sphere): add GLFW and GLAD dependencies` (CMakeLists.txt, README, third_party/glad); `f3b8a247` — `docs(journal): mark cpp gpu step 2 done` (в плане отмечен шаг 2 и обновлена строка «Ход работы» с записью 2026-12-20).

### Решения
- **GLFW не вендорится в third_party**: ставится системным пакетом `glfw` и находится через CMake-конфиг (`find_package(glfw3 CONFIG REQUIRED)`); в third_party лежит только сгенерированный нами GLAD, зафиксированный в репозитории для воспроизводимости.
- **GLAD v2 генерируется вручную** командой с `--api gl:core=4.6`, `--reproducible` (без обращения к сети за свежими спецификациями) и `--loader` (встроенный загрузчик, не тащим указатели через `glfwGetProcAddress`).
- **Сейчас glad и glfw прилинкованы к `sphere_cli`**, чтобы проверить цепочку заголовков и линковки; фактически использовать их в рендере — на неделе 4.
- **README в apps/sphere добавлен по явной просьбе пользователя**; по одному абзацу на GLFW и GLAD.

### Проверка
- Пользователь переконфигурировал и собрал проект (`cmake -S . -B build -G Ninja -DCMAKE_CXX_COMPILER=g++`, `cmake --build build`), CLI работает, ошибок нет.
- Родитель по diff и `build/compile_commands.json` проверил: `sphere_cli` компилируется с `-I.../third_party/glad/include` (приходит из PUBLIC include цели glad), glad собирается в отдельный объект без предупреждений, получен `build/libglad.a`; лишних изменений нет.

### Подводные камни
- Рабочий каталог не важен для `pkg-config` и `pacman`; в `apps/sphere` заходят только для cmake/ninja.
- В C-цели glad GCC 16 собрал `src/gl.c` с `-std=c2x`: по умолчанию уже C23, а `c_std_11` — минимальное требование; это не ошибка. Если хочется строго C11 — `set_target_properties(glad PROPERTIES C_STANDARD 11 C_STANDARD_REQUIRED ON)` (не меняли).
- Порядок директив CMake: `add_executable`/`add_library` должны идти до любых `target_*` для этой цели; `find_package` — до использования его цели (`glfw`); взаимный порядок `target_link_libraries` и `target_compile_options` не важен; `CMAKE_*`-переменные действуют на цели, созданные после них.

### Остаток
- Шаг 3 плана: своя математика `Vec3`, `Mat4`, `perspective`, `lookAt`, вращение + юнит-тесты CTest; проверить проекцию в NDC.
- Неделя 4: окно GLFW, инициализация GLAD, VAO/VBO, GLSL 4.60, треугольник.
- До недели 12 установить `vulkan-validation-layers`.

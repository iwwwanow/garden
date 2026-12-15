---
status: done
topics: [cpp, gpu, opengl, vulkan, skia, garden]
---
# 2026-12-15 — Личный трек C++/GPU и переименование клиентов garden

Продолжили обсуждение личного учебного трека C++/GPU (исходная запись — `~/Projects/iwwwanow_notes/inbox/backlog/2026-12-15.c-low-level-gpu-personal-track.md`) и зафиксировали его в garden: бэклог `journal/backlog/2026-12-15_cpp-gpu-track.md`, план `journal/plans/2026-12-15_cpp-gpu-track.md` (10 шагов, 23 недели, буферные недели 9/20/23), ссылка добавлена в `journal/planning.md`. Параллельно клиенты garden переименованы в два отдельных приложения: `apps/circle` (2D) и `apps/sphere` (3D).

### Сделано
- Согласован стек и маршрут трека: C++23 + CMake; OpenGL 4.6 → куб → UV-шар с одним источником света; compute shader OpenGL; затем Vulkan (compute + портирование рендера); в конце отдельно Skia. Финальная форма — шар, куб промежуточный.
- План разбит на 23 календарные недели по 2–4 ч/неделю (старт 2026-12-15): фазы C++/математика (1–3), OpenGL (4–9), compute (10–11), Vulkan (12–20), Skia (21–22), буфер/итог (23). Правило: пока DoD недели не выполнен, следующая тема не начинается.
- План и бэклог созданы через `docs-writer`, план проверен на соответствие шаблону; в чат выданы промпты на независимую валидацию и на продолжение.
- `apps/client` → `apps/circle`, `apps/client-3d` → `apps/sphere` (`git mv`). Обновлены ссылки: `.gitignore`, `.dockerignore`, `docker-compose.yml` (сервис/volume `circle`/`circle_nm`), `Makefile` (`make circle`), `CLAUDE.md`, `journal/planning.md`, перенесённые доки `journal/plans/2026-04-23_3d-client-phase-0.md` и `journal/backlog/2026-04-23_platform-architecture.md`, план трека. Внутри `package.json` → `circle`, Zig-исполняемый файл → `sphere`, заглушка печатает `sphere stub`.

### Решения
- **C++23**, а не C++20: GCC 16.2.1/Clang 23.1.7 на ноутбуке поддерживают; пользователь выбрал свежий стандарт. C++26 не берём из-за неполной поддержки.
- **OpenGL первым, Vulkan второй ступенью**: при 2–4 ч/нед OpenGL даёт быстрый результат, а шейдеры/матрицы/свет переносятся в Vulkan; сразу Vulkan отклонён из-за boilerplate.
- **OpenCL исключён**: CUDA на Intel iGPU недоступна, OpenCL менее перспективен; сначала compute shader OpenGL, потом Vulkan.
- **Своя математика** (Vec3/Mat4) на старте вместо GLM — практика C++ и понимание матриц.
- **Куб промежуточный, шар финальный**: куб проще для отладки пайплайна, шар лучше показывает освещение; последовательность согласована.
- **Skia отдельным этапом в конце**, запасной вариант — ThorVG, если сборка окажется тяжёлой.
- **Два отдельных клиента garden: `circle` и `sphere`**, без общего имени-проекта; вариант `square+cube` отклонён, `+` в именах каталогов не используется.
- **Фокус только на ноутбуке** (решение пользователя); десктоп не проверяется.
- **Код трека — в `apps/sphere` в garden** (решение пользователя 2026-12-15); `apps/server` и `apps/circle` трек не меняет.

### Проверка
- Снято окружение ноутбука: Intel HD Graphics 520 (iGPU, unified memory), Mesa 26.3.1, OpenGL 4.6 Core/GLSL 4.60, Vulkan 1.4.x; `clinfo` отсутствует, `intel.icd` есть; CUDA недоступна. Валидационные слои Vulkan не установлены.
- `docker compose config -q` — успешно.
- `make -n circle` → `cd apps/circle && pnpm dev`.
- `git status`/grep: старых путей `apps/client` и `apps/client-3d` в активных конфигах/доках не осталось (кроме исторической пометки в `journal/planning.md` и `.name = .garden3d` в `apps/sphere/build.zig.zon`).
- **Zig-сборка не проверена**: первый `zig build` на ноутбуке долго компилировался (>120 c, без вывода), процесс остановлен.

### Подводные камни
- Во время работы `docs/3d-client-planning.md` и `docs/platform-planning.md` были перенесены в `journal/plans/2026-04-23_3d-client-phase-0.md` и `journal/backlog/2026-04-23_platform-architecture.md` (не нашими действиями); перед правками смотреть `git status`, ссылки в плане и доках обновлены на новые пути.
- Переименование каталогов затрагивает не только `git mv`: без обновления `.gitignore`/`.dockerignore`/`docker-compose.yml`/`Makefile`/`CLAUDE.md` и внутренних путей ломаются dev-запуск и компиляция. Внутреннее имя Zig-пакета в `build.zig.zon` (`.garden3d`) оставлено, чтобы не менять fingerprint; при переименовании пакета пересчитать fingerprint.
- Изменения не закоммичены; план и бэклог пока untracked.

### Остаток
- Начать шаг 1 плана в `apps/sphere`: CMake C++23 + ASan/UBSan + CLI-hello; решить, остаётся ли существующая Zig-заглушка в `apps/sphere` рядом с C++-проектом.
- Провести независимую валидацию плана промптом из чата.
- Установить `vulkan-validation-layers` до недели 12; проверить Zig-сборку `apps/sphere` при необходимости.
- `apps/circle` и `apps/sphere` — рабочий стек garden; `sphere` пока остаётся заглушкой, реальный Phase 0 3D-клиента не начат.

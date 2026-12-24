---
status: done
topics: [cpp, raylib, game, sphere, collisions]
---
# 2026-12-24 — sphere: препятствия, границы и коллизии

Пункт 7 мастер-плана `journal/plans/2026-12-20.master.sphere-raylib-game.md` закрыт: дочерний план `journal/plans/2026-12-23_sphere-world-collisions.md` (9 шагов, `done`), ветка `feat/sphere-gpu-lab`, база `7c16a661`. Владелец подтвердил визуальную приёмку шагов 5 и 7 словами «все ок»; пункт 7 отмечен `[x]`. Запуски: `journal/runs/2026-12-24_sphere-world-collisions.md` (шаги 1–4, 6, 8; пауза) и `journal/runs/2026-12-24_sphere-world-collisions-2.md` (закрытие). Итоговые заметки: `journal/backlog/2026-12-24_sphere-world-collisions-run.md` и `journal/backlog/2026-12-24_sphere-world-collisions-close.md`. Коммиты: `ebaf4de3` (`docs: удаление planning.md`), `383a804e` (`feat(sphere): world obstacles and kinematic collisions`), `4bea22e1` (`docs(journal): run results`); закрывающие документы и этот дневник — отдельным коммитом; push не выполнялся.

### Сделано
- Добавлены `apps/client.sphere/src/game/obstacle.h/.cpp` (`enum class ObstacleShape { box, cylinder }`, `struct Obstacle`, `CreateInitialObstacles()`: коробка center (0,5.0) size 6.0×0.6 height 0.8; коробка center (6.5,0) size 0.6×5.0 height 0.8; цилиндры center (-5.5,3.5) и (-5.5,-3.5) radius 0.9 height 1.2), `src/game/collision.h/.cpp` (`kCollisionSubstep = 0.05F`, `kMaxResolveIterations = 4`, `ClampToWorldBounds(point, radius)`, `ResolveCollisions(position, radius, obstacles, flowers)`), `src/obstacle_renderer.h/.cpp` (`DrawBoundaryWalls()`, `DrawObstacles(world)`).
- `world.h` получил инклюд `obstacle.h` и поле `std::vector<Obstacle> obstacles`; `CreateWorld` заполняет `obstacles`; `ApplyCommand` использует `ClampToWorldBounds`; `UpdateWorld` делит шаг на подшаги ≤0.05, прогоняет `ResolveCollisions` (препятствия → цветы → границы), ветка `distance<=0` тоже разрешает коллизии и ставит `target=position`, при смещении за кадр <= `kMoveEpsilon` ставит `target=position`, при `step>=distance` и попадании в `target` в пределах `kMoveEpsilon` снапит `position=target`; `ApplyCommand(interact)`, `PickFlower`, `WaterFlower` не менялись; `CMakeLists.txt` дополнен новыми файлами; `game_main.cpp` вызывает `DrawFlowers`, `DrawBoundaryWalls`, `DrawObstacles` до `rlDrawRenderBatchActive()`, затем персонаж и прозрачная метка.
- Рендер: стены-борт — 4 коробки толщиной 0.25, высотой 0.6, длиной 20.5 (`2*(kWorldHalfSize+0.25)`), центр на ±10.125 (внутренняя грань на ±10.0), цвет GRAY-44 (83,83,83); препятствия GRAY-72 (164,164,164), коробки `DrawCube({x, height/2, z}, ...)`, цилиндры `DrawCylinder({x, 0.0F, z}, r, r, height, 24, color)`.
- Попутно по указанию владельца: `journal/planning.md` упразднён (планирование живёт в `journal/plans/`, мастер-плане); убраны упоминания из скиллов `start-plan`, `log-backlog-note`, `audit-project-architecture` и `references/docs-layout.md`; в garden удалён `journal/planning.md`, обновлены `CLAUDE.md` и активные планы; исторические дневники и закрытые планы не правили; правки в `private/.agents` не закоммичены. Коммиты `ebaf4de3`, `383a804e`.

### Решения
- Согласовано владельцем 2026-12-24: кинематические 2D-коллизии на плоскости XZ, персонаж — круг радиуса `kSphereRadius=0.5`; скольжение по касательной при упоре под углом, при упоре в лоб остановка (`target=position`, idle, метка скрыта); цветы во всех состояниях — AABB `kFlowerWidth×kFlowerWidth`, препятствия, полив по лучу не меняется; текущая раскладка, цвета и размеры стен/препятствий.
- `GameCommand`, типы команд, ввод/маппер и константы движения (`kMoveSpeed=4.0`, `kMaxStep=0.1`, `kMoveEpsilon=0.001`, `kWorldHalfSize=10.0`, `kSphereRadius=0.5`) не менялись.
- Отклонено: физический движок Jolt/Bullet, pathfinding, новые команды/поля, raycast препятствий для клика/полива (персонаж идёт к точке за препятствием, упирается/скользит).

### Проверка
- `make -C apps/client.sphere native` зелёная; `source /etc/profile.d/emscripten.sh && make -C apps/client.sphere web` зелёная, новых ассетов нет.
- `rg -n 'raylib|rlgl' apps/client.sphere/src/game` — пуст.
- `git diff 7c16a661` — `commands.h` и `input/` без изменений, в `world.h` только obstacle-инклюд и поле `obstacles`, константы движения прежние, `kCollisionSubstep`/`kMaxResolveIterations` в `collision.h`.
- Владелец визуально проверил в `make sphere` шаги 5 и 7 (коллизии с препятствиями/границами/цветами, скольжение и остановка, отсутствие регрессий ввода, камеры и полива) — «все ок».
- Ревью `code-reviewer`: существенных замечаний нет; замечание про `DrawCylinder` отклонено проверкой исходника raylib 6.2 `.cache/raylib-web-6.2/src/src/rmodels.c` (строки 588–612): основание цилиндра на `position.y`, цилиндр рисуется вверх от `y=0`; низкие замечания: сходимость при перекрытии препятствий/зазоре меньше диаметра (на текущей раскладке не возникает: минимальный зазор 2.2), стоп-чек при `dt < ~0.25 мс` (при `SetTargetFPS(60)` недостижимо), raycast полива сквозь препятствия — вне области пункта 7.

### Подводные камни
- Непрозрачная геометрия (пол, сетка, цветы, стены, препятствия) копится в render batch raylib и должна вызываться до `rlDrawRenderBatchActive()`, иначе ломается порядок с прозрачной меткой.
- `DrawCylinder` в raylib 6.2 рисует от `position.y` вверх.
- Подшаги 0.05 при максимальном шаге 0.4 защищают от проскакивания тонких коллайдеров.
- Выталкивание из центра коробки по оси минимального проникновения.
- Клик по лучу пола не учитывает препятствия (проходящий сквозь стену клик по цветку всё ещё поливает — вне пункта 7).

### Остаток
- Пункт 8 мастер-плана (стабилизация сборки и закрепление версий raylib/Emscripten и ассетов) — детализировать отдельным `log-work-plan`; далее пункт 9 (хостинг WASM-клиента) и пункты 10–12.
- Бэклог-заметки по теням, прозрачности, радиусу взаимодействия, анимации полива и т.п. остаются отдельными задачами; push не выполнялся.

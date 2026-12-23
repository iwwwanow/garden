---
status: done
topics: [cpp, raylib, game, sphere, wasm, flowers, watering]
---
# 2026-12-23 — sphere: цветы-заглушки и полив

Пункт 5 мастер-плана `journal/plans/2026-12-20.master.sphere-raylib-game.md`, ветка `feat/sphere-gpu-lab`, план `journal/plans/2026-12-23_sphere-flowers-watering.md` (закрыт). Предыдущая точка `3bb33ff2`.

### Сделано
- `apps/client.sphere/src/game/commands.h`: типы `Vec3`, `WorldRay`, поле `GameCommand::ray` (после `point`).
- `src/game/flower.h/.cpp`: `FlowerState { unwatered, watered, dead }`, `Flower`, `kFlowerWidth = 0.4F`, `kFlowerHeight = 0.8F`; начальная раскладка из 6 цветов (4 неполитых, 1 политый `(0,-2)`, 1 мёртвый `(0,2)`); подбор по лучу slab-тестом AABB (основание на полу, отсечение `t < 0`, ближайшее попадание); полив только `unwatered → watered`.
- `src/game/world.h/.cpp`: `WorldState::flowers` заполняется в `CreateWorld()`; `interact` поливает цветок по лучу; удалены `last_interact`/`has_interact`.
- `src/raylib_input.cpp`: ЛКМ берёт луч `GetScreenToWorldRay` и всегда отправляет `interact` с `WorldRay`; ПКМ-клик/движение/камера/зум не менялись.
- `src/flower_renderer.h/.cpp`: `DrawFlowers` рисует кубы `DrawCube` в непрозрачном batch пола до персонажа и метки; цвета uiu: неполитый `GRAY-44` (83,83,83), политый `GRAY-94` (235,235,235), мёртвый `GRAY-0` (0,0,0).
- `src/debug.cpp`: `DebugLogCommand` печатает origin/direction луча; из `game_main.cpp` убран безусловный `println` по `interact`.
- Обновлены мастер-план (пункт 5 отмечен), `journal/planning.md`.

### Решения
- Мировой луч из камеры через курсор вместо точки пола: клик по вертикальному телу цветка попадает в цветок, а не в пол за ним; подбор в `game/` без raylib.
- После визуальной проверки владельца размеры уменьшены в 2 раза (`0.4×0.8×0.4`), политый цвет заменён с `GRAY-72` на `GRAY-94` (светлее, из палитры uiu).
- Анимация полива не входит в пункт 5 (пункт 12 мастер-плана, `journal/backlog/2026-12-23_sphere-watering-animation.md`); остаются `idle`/`run`.

### Проверка
- `make -C apps/client.sphere native` и `make -C apps/client.sphere web` зелёные.
- Native: владелец проверил `make sphere` — цветы видны, состояния различаются, ЛКМ по неполитому делает его светлым, по мёртвому — без изменений; ПКМ-движение, камера и зум работают.
- Web: headless Chromium (SwiftShader), сервер `python3 -m http.server` на `build-web`; после `mousemove` и ЛКМ по цветам неполитый `(3,-2)` стал светлым, мёртвый `(0,2)` и политый `(0,-2)` не изменились, повторный клик по светлому — без изменений; ошибок в консоли нет.
- `rg -n 'raylib|rlgl' apps/client.sphere/src/game` — совпадений нет.

### Подводные камни
- На web raylib обновляет позицию мыши только по `mousemove` — перед синтетическим кликом его нужно отправить; координаты цветов на экране зависят от фактического размера canvas (`innerHeight`), в headless Chromium нужно выставить `Emulation.setDeviceMetricsOverride` под размер окна.
- `DrawCube` копится в render batch raylib: `DrawFlowers` вызывается до `rlDrawRenderBatchActive()`, чтобы порядок персонажа и прозрачной метки не сломался.

### Остаток
- Пункты 6–9 и 10–12 мастер-плана; push не выполнялся.

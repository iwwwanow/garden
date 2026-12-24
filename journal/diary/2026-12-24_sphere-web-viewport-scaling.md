---
status: done
topics: [sphere, wasm, raylib, cpp, web]
---
# 2026-12-24 — Sphere: масштабирование web-канваса под вьюпорт

Работа выполнена по запросу владельца («вьюпорт растягивает картинку игры на вебе и телефоне, native только нормально открывается, без растягиваний»). Ветка `feat/sphere-gpu-lab`, репо `/home/iwwwanow/Projects/iwwwanow_garden`. Растяжение было заранее зафиксировано как известное ограничение ранней проверки в плане `journal/plans/2026-12-22_sphere-wasm-early-check.md`.

### Сделано
- Причина: canvas в `apps/client.sphere/web/shell.html` имел CSS `width:100vw; height:100vh`, а raylib держал буфер 1280x720 и не пересчитывал его под окно, поэтому картинка растягивалась.
- На web включён `FLAG_WINDOW_RESIZABLE` через новый платформенный вызов `ConfigurePlatformWindow()`: `src/infrastructure/platform/window_config.h`, `window_config_web.cpp`, `window_config_native.cpp` (native — no-op, поведение native не менялось). Вызов добавлен перед `InitWindow` в `src/game_main.cpp`.
- В `web/shell.html` убраны фиксированные CSS-размеры canvas; добавлены `syncCanvasSize()` и listener `resize`, которые выставляют canvas CSS `window.innerWidth` x `window.innerHeight` в пикселях — учитывает поворот телефона и изменение высоты из-за браузерной панели. raylib при `FLAG_WINDOW_RESIZABLE` обновляет размер canvas, viewport и проекцию камеры под фактический вьюпорт.
- Платформенные списки CMake обновлены: `cmake/platform-web.cmake`, `cmake/platform-native.cmake`.
- Коммит `6b68267b` `fix(sphere): fit web canvas to viewport without stretching` в `feat/sphere-gpu-lab`, ветка запушена; fast-forward merge в `master` (в worktree `/home/iwwwanow/Projects/iwwwanow_garden-wt-master`, `6a357e8e..6b68267b`) и push `origin/master`; попутно в merge вошёл коммит `1f3088d2` (`journal/backlog/2026-12-24_version-bottom-left.md`) из ветки.

### Решения
- Чинить не letterbox-ом с сохранением 16:9, а адаптивным размером буфера под вьюпорт — так сцена занимает весь экран без искажений.
- Платформенное различие вынесено в `src/infrastructure/platform/` по правилу `apps/client.sphere/AGENTS.md`; native оставлен no-op, поведение native не менялось.

### Проверка
- `make -C apps/client.sphere native` — успешно.
- `. /etc/profile.d/emscripten.sh && make -C apps/client.sphere web` — успешно.
- Визуальная проверка в браузере и на телефоне не проводилась.

### Остаток
- Живая проверка масштабирования на телефоне и desktop-браузере после выкладки новой сборки на `https://sphere.garden.iwwwanow.ru`; деплой/релиз в этой сессии не выполнялись. Новых планов/документации не создавалось.

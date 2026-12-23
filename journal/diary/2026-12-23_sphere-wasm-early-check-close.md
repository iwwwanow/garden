---
status: done
topics: [cpp, raylib, game, sphere, wasm, emscripten]
---
# 2026-12-23 — sphere: закрытие ранней WASM-проверки (пункт 3 мастер-плана)

Сессия началась 2026-12-22 и перешла на 2026-12-23; в этой записи — только закрытие пункта 3 коммитом и push. Подробности ранней проверки, версии, флаги и подводные камни — `journal/diary/2026-12-22_sphere-wasm-early-check.md` и `journal/plans/2026-12-22_sphere-wasm-early-check.md`. Мастер-план: `journal/plans/2026-12-20.master.sphere-raylib-game.md` (пункт 3). Ветка `feat/sphere-gpu-lab`, HEAD до коммита `f60c2f59`, после — `cd684ee3`, запушен в `origin/feat/sphere-gpu-lab`.

### Сделано
- Создан скрипт `apps/sphere/scripts/build-raylib-wasm.sh`, собрана raylib 6.2 Web/WebGL2; добавлены CMake WASM-ветка, `apps/sphere/web/shell.html`, цели Makefile `raylib-wasm`/`wasm-configure`/`wasm`/`wasm-serve` и правила `.gitignore` (подробности — дневник 2026-12-22).
- Коммит `cd684ee3` `feat(sphere): add early WASM build check` запушен в `origin/feat/sphere-gpu-lab`. Явным списком в коммит вошли: `.gitignore`, `apps/sphere` (`CMakeLists.txt`, `Makefile`, `scripts/build-raylib-wasm.sh`, `web/shell.html`), `journal/planning.md`, `journal/backlog/2026-04-23_platform-architecture.md`, планы `journal/plans/2026-12-20.master.sphere-raylib-game.md`, `journal/plans/2026-12-20_sphere-raylib-skeleton.md`, `journal/plans/2026-12-20_sphere-rts-input-movement.md`, `journal/plans/2026-12-22_sphere-wasm-early-check.md`, дневники `journal/diary/2026-12-22_sphere-wasm-early-check.md` и `journal/diary/2026-12-22_sphere-wasm-mobile-hosting.md`.
- Пункт 3 мастер-плана отмечен выполненным; план пункта 3 переведён в `status: done`.
- Локальный HTTP-сервер `python3 -m http.server 8080`, запущенный для проверок, остановлен при перезапуске окружения.

### Решения
- Новых решений сверх записанных в дневнике и плане 2026-12-22 нет.
- Включение untracked `journal/diary/2026-12-22_sphere-wasm-mobile-hosting.md` явным файлом (не весь каталог `journal/diary`) — решение владельца 2026-12-22, зафиксировано ранее.
- Коммит и push согласованы владельцем 2026-12-23.

### Проверка
- Desktop-браузер: сцена, мышь, ПКМ без контекстного меню, pointer lock после жеста (`pointerlockchange` `true`, после Esc — `false`).
- Mobile smoke по LAN: страница и WebGL-сцена отрисовываются, canvas растянут на весь экран, видимых ошибок в плашке нет; touch и адаптивный UI не входят в пункт 3.

### Подводные камни
- Новых нет; подводные камни ранней проверки — в дневнике 2026-12-22.
- После push в рабочем дереве остался только появившийся извне untracked `assets/logo.svg` — не трогали и не коммитили.

### Остаток
- Пункты 4–9 мастер-плана: glTF-модель с анимациями; цветы и полив; клавиатура/геймпад/тач; мир/препятствия/коллизии; стабилизация сборки и версий; хостинг WASM-клиента после отдельного плана и слияния `circle`.

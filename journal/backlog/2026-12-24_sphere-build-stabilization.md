---
status: done
topics: [cpp, raylib, game, sphere, wasm, build, assets, versions]
---
# 2026-12-24 — Итог пункта 8: сборка Sphere стабилизирована, версии и ассеты закреплены

Пункт 8 мастер-плана `journal/plans/2026-12-20.master.sphere-raylib-game.md` выполнен по плану `journal/plans/2026-12-24_sphere-build-stabilization.md`; запуск — `journal/runs/2026-12-24_sphere-stabilize-and-animation.md`. raylib 6.2 (тег `6.2`, commit `02566453880e06bec97f5b8160fa6fe1e98397ca`) собирается из исходников для native и web единым скриптом `apps/client.sphere/scripts/build-raylib.sh`, кэш `.cache/raylib-6.2/` с раздельными `prefix-native`/`prefix-web`; `CMakeLists.txt` защищён проверкой `raylib_DIR` от системного пакета, Emscripten закреплён `7.0.5-git (8a4769663e53a3b44b1da03809cb079b45e032a4)` (пакет `emscripten 7.0.5-1`) и проверяется скриптом.

Проверено: чистая пересборка `make clean native-raylib native web-raylib web` зелёная, `rg -n 'raylib|rlgl' apps/client.sphere/src/game` пуст, native smoke в headless sway/Xwayland — ок, web smoke в headless Chromium (WebGL2) — сцена рисуется, ошибок приложения нет (только 404 `/favicon.ico` и performance-предупреждения SwiftShader). Версии/ассеты (размеры, SHA256, происхождение, лицензионный статус L2-ассетов) и ограничения платформ — `journal/diary/2026-12-24_sphere-build-stabilization.md`.

Точка продолжения: пункт 12 (`journal/plans/2026-12-24_sphere-watering-animation.md`) в этом же запуске; пункты 9–11 и выбор UI-платформы отложены (`journal/backlog/2026-12-24_sphere-ui-platform.md`). Push не выполнялся; установка пакетов не требовалась/не выполнена, L2-ассеты не публиковать без решения владельца.

---
status: done
topics: [cpp, raylib, game, sphere, wasm, build, assets, versions]
---
# 2026-12-24 — Sphere: стабилизация сборки и закрепление версий (пункт 8)

Пункт 8 мастер-плана `journal/plans/2026-12-20.master.sphere-raylib-game.md`, ветка `feat/sphere-gpu-lab`, база `f73e24f9525a696c44128855ffa3589a0747cc00`, план `journal/plans/2026-12-24_sphere-build-stabilization.md`, запуск `journal/runs/2026-12-24_sphere-stabilize-and-animation.md`. Следующий пункт 12 выполняется в том же запуске по отдельному плану `journal/plans/2026-12-24_sphere-watering-animation.md`.

### Сделано
- Новый исполняемый скрипт `apps/client.sphere/scripts/build-raylib.sh native|web` заменил `build-raylib-web.sh`; пины raylib: тег `6.2`, commit `02566453880e06bec97f5b8160fa6fe1e98397ca` (источник `https://github.com/raysan5/raylib.git`), проверка commit; кэш `.cache/raylib-6.2/{src,build-native,prefix-native,build-web,prefix-web}`; native конфигурация `-G Ninja -DCMAKE_BUILD_TYPE=Release -DPLATFORM=Desktop -DBUILD_EXAMPLES=OFF -DCMAKE_INSTALL_PREFIX=prefix-native`; web `emcmake ... -DCMAKE_BUILD_TYPE=Release -DPLATFORM=Web -DOPENGL_VERSION="ES 3.0" -DBUILD_EXAMPLES=OFF -DCMAKE_INSTALL_PREFIX=prefix-web`; для web скрипт проверяет `emcc --version` на строку `7.0.5-git (8a4769663e53a3b44b1da03809cb079b45e032a4)` (пакет `emscripten 7.0.5-1`), при несовпадении падает.
- `apps/client.sphere/CMakePresets.json`: `native` задаёт `CMAKE_PREFIX_PATH=${sourceDir}/.cache/raylib-6.2/prefix-native`, `web` — `.../prefix-web`.
- `apps/client.sphere/CMakeLists.txt`: после `find_package(raylib CONFIG REQUIRED)` проверяется, что `raylib_DIR` начинается с `.cache/raylib-6.2/prefix-${SPHERE_PLATFORM}/`, иначе `FATAL_ERROR` с подсказкой `make -C apps/client.sphere native-raylib`/`web-raylib`.
- `apps/client.sphere/Makefile`: цели `native-raylib`/`web-raylib`; `web-configure` подключает `/etc/profile.d/emscripten.sh` в той же строке рецепта (`. /etc/profile.d/emscripten.sh && emcmake cmake --preset web`); `clean` удаляет `build-native/`, `build-web/` и `.cache/raylib-6.2/build-*`/`prefix-*`, сохраняя `src`.
- `.gitignore` игнорирует `apps/client.sphere/.cache/raylib-6.2/` (вместо старого `raylib-web-6.2`); старый кэш `.cache/raylib-web-6.2/` перенесён (исходники вместе с `.git`) и удалён.
- Обновлены `apps/client.sphere/README.md` (команды `native-raylib`/`web-raylib`, после `clean` повторить) и корневой `CLAUDE.md` (pinned raylib из исходников вместо системного пакета).

### Версии и окружение
- Arch Linux, ядро `7.3.9-arch1-1`; `gcc`/`g++` 16.2.1 20260810; `cmake 4.5.2`; `ninja 1.13.2`; `blender 5.3.1-2`; `chromium 159.0.8154.112-1`.
- raylib: тег `6.2`, commit `02566453880e06bec97f5b8160fa6fe1e98397ca`; сборка из исходников в `.cache/raylib-6.2/prefix-native` и `prefix-web`; системный пакет `raylib 6.2-1` остаётся установлен, но сборкой не используется (защищено проверкой `raylib_DIR`; оба `CMakeCache.txt` показывают pinned prefix).
- Emscripten: pacman `emscripten 7.0.5-1`; `emcc --version`: `7.0.5-git (8a4769663e53a3b44b1da03809cb079b45e032a4)`; `emsdk 5.0.2-1` не используется.

### Ассеты
- Снимок до пункта 12: `apps/client.sphere/assets/models/gnome.glb` 541 624 байта, SHA256 `5740450f3cac23537ee859ec3524e227f3ce130e04688ec0454ab6c5b1bb443a` (6 мешей, 1 арматура 76 костей, 0 изображений, `material_0`; в raylib клипы `idle` 38 кадров/0.625 с, `run` 26/0.416667 с; экспорт из `~/Projects/iwwwanow_garden_local/out/blend/dwarf.m.m000.blend` скриптом `apps/client.sphere/scripts/blender/export_character_glb.py`, actions `Wait_Hand_MDwarf`/`Run_Hand_MDwarf`; пункт 12 заменит GLB, добавив клип `cast`).
- `apps/client.sphere/assets/models/click_marker.glb` 43 380 байт, SHA256 `ee0e9b2f3b031ffaff1124055d50704d3765b478d99ba9c510e96ace42c9c75c` (3 меша, текстура-атлас 512×512, из `click_marker.blend` по L2-эффектам `fx_m_t0152`/`fx_m_t0153`/`fx_m_t0154`).
- Происхождение и лицензия ассетов: модели/текстуры получены из Lineage 2 Interlude и подготовлены локально (`iwwwanow_garden_local`); явной открытой лицензии нет; решение владельца 2026-12-23 разрешает локальное использование; не публиковать вне проекта и не выкладывать на публичный хостинг (пункт 9) без отдельного решения владельца.

### Решения
- Pinned raylib 6.2 из исходников для native и web (системный пакет только fallback-библиотека в системе, не для закрытия пункта); единый скрипт/кэш с раздельными prefix; жёсткая проверка Emscripten и `raylib_DIR`; фиксация версий/ассетов/лицензии/ограничений в журнале без новых doc-файлов; обновление существующих README/CLAUDE.md только по ставшим неточными командам; локальный коммит без push.
- Решения приняты агентом в force-режиме, в согласованном объёме.

### Проверка
- `make -C apps/client.sphere native-raylib` и `web-raylib` — зелёные (raylib native/web установлены в prefix-*).
- Чистая пересборка `make -C apps/client.sphere clean native-raylib native web-raylib web` — зелёная, raylib и оба клиента собраны из закреплённого источника (лог `/tmp/opencode/item8-clean-build.log`, temp-файл не коммитится).
- `rg -n 'raylib|rlgl' apps/client.sphere/src/game` — совпадений нет.
- Web: `sphere_web.html` 1 197 Б, `.js` 153 907 Б, `.wasm` 864 999 Б, `.data` 585 004 Б (gnome + click_marker preload). Smoke: сервер `python3 -m http.server 8080 --bind 127.0.0.1 --directory apps/client.sphere/build-web`, headless Chromium 159 (SwiftShader/WebGL2); сцена рисуется (гном, цветы, препятствия, стены; скриншот `/tmp/opencode/item8-web.png`), в `#output`/консоли `INFO: Initializing raylib 6.2`, WebGL 2.0/ES 3.0, gnome loaded (6 meshes; idle 38 / run 26), click_marker loaded; ошибок приложения нет; единственный сетевой 404 — `/favicon.ico` (запрос браузера), плюс performance-предупреждения SwiftShader `GPU stall due to ReadPixels`; строк `err:`/исключений нет.
- Native: headless sway (`WLR_BACKENDS=headless`, `WLR_LIBINPUT_NO_DEVICES=1`, `WLR_RENDERER=pixman`, отдельные `XDG_RUNTIME_DIR`/сокет) + Xwayland `:99`; `timeout 6 ./build-native/sphere_native` с `DISPLAY=:99 LIBGL_ALWAYS_SOFTWARE=1 ASAN_OPTIONS=detect_leaks=0` → код 124 (ожидаемый таймаут), в логе raylib инициализирован, gnome/click_marker загружены, ошибок нет; рабочий `DISPLAY=:0` владельца не использовался; скриншот `/tmp/opencode/item8-native.png`.

### Ограничения платформ
- Desktop OpenGL 3.3 / WebGL 2 / GLES 3.0; compute/SSBO/геометрические шейдеры и Vulkan в браузере недоступны; WASM-потоки требуют COOP/COEP; виртуальная ФС и preload ассетов в `.data`; pointer lock/правый клик требуют жеста и `preventDefault` в shell; звук после клика; мобильные ограничения памяти/жизненного цикла/touch; в raylib нет встроенной физики/pathfinding/сетей/UI/animation graph; Asyncify для синхронного цикла; `/etc/profile.d/emscripten.sh` только для login-шеллов (в рецептах Makefile/скрипте подключён явно); повторный запуск `native-raylib`/`web-raylib` пересобирает и переустанавливает prefix; L2-ассеты локальны и без открытой лицензии; без согласия владельца native-окно не открывать на рабочем `DISPLAY=:0`. Подробнее — мастер-план и дневники 2026-12-22/23.

### Остаток
- Пункт 12 — `journal/plans/2026-12-24_sphere-watering-animation.md` (в этом же запуске); пункты 9–11 и выбор UI-платформы отложен — `journal/backlog/2026-12-24_sphere-ui-platform.md`; push не выполнялся.
- Итоговая заметка пункта: `journal/backlog/2026-12-24_sphere-build-stabilization.md`.

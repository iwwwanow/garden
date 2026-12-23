---
status: done
topics: [cpp, raylib, game, sphere, wasm, emscripten]
---
# 2026-12-22 — sphere: ранняя WASM-проверка (пункт 3 мастер-плана)

План: `journal/plans/2026-12-22_sphere-wasm-early-check.md`. Мастер-план: `journal/plans/2026-12-20.master.sphere-raylib-game.md` (пункт 3). Ветка `feat/sphere-gpu-lab`, база `f60c2f59`. Связанные записи: `journal/diary/2026-12-22_sphere-wasm-mobile-hosting.md` (пункты 3 и 9, прошлая сессия).

### Сделано
- Emscripten установлен владельцем 2026-12-22: pacman-пакет `emscripten 7.0.5-1` (`emcc --version` → `7.0.5-git (8a4769663e53a3b44b1da03809cb079b45e032a4)`, бинарники `/usr/lib/emscripten/`, PATH для login-шеллов через `/etc/profile.d/emscripten.sh`); дополнительно `yay` поставил `emsdk 5.0.2-1`, SDK не активирован и не используется. `nodejs-lts-iron 20.20.2-1` и зависимые пакеты не тронуты.
- raylib 6.2 (тег `6.2`, commit `02566453880e06bec97f5b8160fa6fe1e98397ca`) собран из исходников GitHub под Web/WebGL2 скриптом `apps/sphere/scripts/build-raylib-wasm.sh`: клон в `apps/sphere/.cache/raylib-6.2/src` (вне репо, в `.gitignore`), `emcmake cmake` с `-DPLATFORM=Web -DOPENGL_VERSION="ES 3.0" -DBUILD_EXAMPLES=OFF -DCMAKE_BUILD_TYPE=Release`, сборка и установка в `apps/sphere/.cache/raylib-6.2/prefix`. В логе `PLATFORM=PLATFORM_WEB`, `GRAPHICS=GRAPHICS_API_OPENGL_ES3` (предупреждение raylib об override ES2→ES3), одно предупреждение в `stb_vorbis.c`; установленная цель экспортирует `PLATFORM_WEB;GRAPHICS_API_OPENGL_ES3` и link options `-sUSE_GLFW=3 -sEXPORTED_RUNTIME_METHODS=ccall -sMIN_WEBGL_VERSION=2 -sMAX_WEBGL_VERSION=2`.
- `apps/sphere/CMakeLists.txt`: при `EMSCRIPTEN` санитайзеры отключаются, `sphere_cli` не собирается, `sphere_game` получает суффикс `.html`, `-sASYNCIFY`, свой shell `apps/sphere/web/shell.html` и `LINK_DEPENDS` на shell; desktop-ветка не менялась.
- `apps/sphere/web/shell.html`: минимальный shell без CDN: `viewport`, canvas с `id="canvas"` и `oncontextmenu="event.preventDefault()"`, явный `Module.canvas`, вывод `print`/`printErr`/`window.onerror` в консоль и плашку `#output`; canvas растянут на весь viewport (`100vw`/`100vh`), лог — компактная полупрозрачная плашка внизу (`18vh`, `pointer-events: none`).
- `apps/sphere/Makefile`: цели `raylib-wasm`, `wasm-configure`, `wasm`, `wasm-serve`; desktop-цели не менялись. `.gitignore`: `apps/sphere/build-wasm/`, `apps/sphere/.cache/raylib-6.2/`.
- Сборка и запуск: `make build` (desktop; `sphere_cli --help` → `usage: sphere_cli <file>`, `rg -n 'raylib|rlgl' src/game` пусто); `source /etc/profile.d/emscripten.sh && make wasm` создал `build-wasm/sphere_game.html`, `sphere_game.js`, `sphere_game.wasm`; сервер `python3 -m http.server 8080 --bind 0.0.0.0 --directory build-wasm` отдаёт `.wasm` как `application/wasm`.
- Desktop-браузер (`http://localhost:8080/sphere_game.html`): сцена рисуется (пол/сетка/шар), ПКМ-клик ведёт шар, ПКМ-drag вращает камеру, колесо меняет зум, ЛКМ печатает `interact: x=..., z=...` в консоль и плашку; ПКМ не открывает контекстное меню. Pointer lock после жеста пользователя: обработчик `click` + физический клик по канвасу → `pointerlockchange: true`, `document.pointerLockElement === Module.canvas` истинно; выход по Esc → `false`. В Release `SPHERE_DEBUG` выключен, поэтому `move_to` не логируется — логируются только `interact`.
- Mobile smoke: страница открывается на телефоне по LAN (`http://192.168.0.146:8080/sphere_game.html`), WebGL-сцена рисуется, после правки CSS канвас занимает весь экран; видимых ошибок в плашке нет. Touch-управление и адаптивный UI не входят в пункт 3 (пункт 6).
- Обновлены чекбоксы плана и отмечен пункт 3 в мастер-плане.

### Решения
- Emscripten — pacman-пакет `7.0.5-1`; `emsdk` не используется.
- raylib 6.2 собирается из исходников под WebGL2/ES3; fallback на ES2/WebGL1 не понадобился.
- Для сборки `sphere_game` включён `-sASYNCIFY` из-за синхронного `while (!WindowShouldClose())`.
- Shell свой, без CDN FileSaver; `canvas` растянут на весь viewport без сохранения пропорций (ранняя smoke-проверка, адаптив — пункт 6).
- Pointer lock проверен только после жеста; игровой ввод остаётся на абсолютном курсоре, `DisableCursor` не используется.
- Untracked-дневник `journal/diary/2026-12-22_sphere-wasm-mobile-hosting.md` включается в коммит пункта 3 явным файлом (решение владельца 2026-12-22).

### Подводные камни
- В неинтерактивном шелле агента PATH Emscripten не подхватывается: нужен `source /etc/profile.d/emscripten.sh` или `/usr/lib/emscripten/emcc`/`emcmake`.
- Toolchain Emscripten ставит `CMAKE_FIND_ROOT_PATH_MODE_PACKAGE=ONLY`, поэтому `CMAKE_PREFIX_PATH` на префикс raylib не находился; в `wasm-configure` добавлен `-DCMAKE_FIND_ROOT_PATH_MODE_PACKAGE=BOTH`.
- `{{{ SCRIPT }}}` в Emscripten уже вставляет `<script ...>`: оборачивать его в свой `<script>` нельзя, иначе `sphere_game.js` не загружается.
- Shell, указанный через `--shell-file`, не является зависимостью линковки по умолчанию; добавлен `LINK_DEPENDS` на `apps/sphere/web/shell.html`, иначе после правки shell `ninja` пишет `no work to do` и HTML остаётся старым.
- Chrome DevTools блокирует вставку кода в консоль до ввода `allow pasting`; для проверки pointer lock это учитывать.
- Логи `move_to` в Release не выводятся (`SPHERE_DEBUG` off) — это не потеря ввода.

### Ограничения платформы
- WASM-сборка Release без ASan/UBSan; `sphere_cli` в WASM не собирается.
- Синхронный игровой цикл на Web работает через Asyncify (`emscripten_sleep(12)` в `WindowShouldClose`), возможны накладные расходы/stuttering; накладные расходы не измерялись.
- WebGL2/ES3; предупреждение raylib об override ES2→ES3 — сборка и запуск работают. AUDIO/ассеты/виртуальная ФС пока не использовались; для glTF в пункте 4 понадобится preload-file.
- Canvas растянут на весь viewport без сохранения пропорций; touch и адаптивный UI не реализованы (пункт 6).
- Pointer lock доступен только после жеста пользователя; текущая схема ввода pointer lock не использует.
- Мобильная консоль remote debugging не проверялась; ориентировались на видимую плашку и отрисовку.
- HTTP-сервер на `0.0.0.0:8080` — только для локальной проверки/телефона в LAN; хостинг и CI — пункт 9.

### Проверка
- `emcc --version` (login-шелл) → `7.0.5-git`; `command -v emcmake` → `/usr/lib/emscripten/emcmake`.
- `apps/sphere/scripts/build-raylib-wasm.sh` → `libraylib.a`, заголовки, `raylib-config.cmake`; WebGL2 link options в `raylib-targets.cmake`.
- `make build`, `./build/sphere_cli --help`, `rg -n 'raylib|rlgl' src/game` — успешно.
- `make wasm` → три артефакта в `build-wasm/`; link flags содержат `-sASYNCIFY`, `-sUSE_GLFW=3`, `-sMIN_WEBGL_VERSION=2`, `-sMAX_WEBGL_VERSION=2`, `--shell-file=.../web/shell.html`.
- Desktop-браузер: сцена, ПКМ-перемещение/камера/меню, колесо, ЛКМ-лог, pointer lock (`true` после клика, Esc → `false`).
- Mobile: загрузка по LAN, отрисовка сцены, растяжение на весь экран, ошибок в плашке не видно.

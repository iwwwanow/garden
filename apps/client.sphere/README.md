# sphere

3D-клиент Garden of the Goddess of Flowers на C++23 и raylib.

Платформы разделены явно: `sphere_native` (Linux/OpenGL, `build-native/`) и `sphere_web` (WASM/WebGL2, `build-web/`); плюс учебная CLI-утилита `sphere_cli` (только native).

```sh
make -C apps/client.sphere native-raylib        # один раз: pinned raylib 6.2 для native
make -C apps/client.sphere native-rmlui         # один раз: pinned RmlUi 6.3 для native
make -C apps/client.sphere native-libwebsockets # один раз: pinned libwebsockets 4.5.8 для native (TLS/OS CA)
make -C apps/client.sphere fetch-json           # один раз: pinned nlohmann/json 3.12.0 (native и web)
make -C apps/client.sphere web-raylib           # один раз: pinned raylib 6.2 для WASM (Emscripten)
make -C apps/client.sphere web-rmlui            # один раз: pinned RmlUi 6.3 для WASM (Emscripten)
make sphere                                     # корень: сборка и запуск sphere_native
make -C apps/client.sphere native-run
make -C apps/client.sphere web                  # сборка sphere_web (нужен fetch-json; libwebsockets не нужен)
make -C apps/client.sphere web-serve
```

После `make -C apps/client.sphere clean` нужно снова выполнить `native-raylib`/`native-rmlui`/`native-libwebsockets`/`fetch-json` (для native) и `web-raylib`/`web-rmlui`/`fetch-json` (для web) перед сборкой.

Тесты ядра, протокола и разбора URL: `make -C apps/client.sphere native-test`.

Общий мир по WebSocket включается временной конфигурацией; без неё клиент работает офлайн с локальными цветками и локальным поливом:

- native: переменные окружения `SPHERE_WS_URL` (например `ws://127.0.0.1:8080/api/ws`) и `SPHERE_WS_TOKEN` (JWT `test-user`);
- web: same-origin `world-config.json` (`{"url":"...","token":"..."}`) рядом с `sphere_web.html`; файл не коммитится, в `build-web` его кладут только на время локального smoke.

JWT/URL не коммитятся и не логируются. Сервер в development принимает только `Origin` `localhost`/`127.0.0.1`/`::1`; для HTTPS-страницы нужен `wss://`. При обрыве HUD показывает предупреждение с «Повторить» (авто-reconnect и heartbeat — вне текущего объёма).

`make -C apps/client.sphere web-serve` слушает `0.0.0.0`; для разработки с WebSocket открывайте страницу только через `localhost`/`127.0.0.1` (dev-Origin сервера разрешает только их, но не LAN-IP). Для мультиплеерного smoke запускайте статический сервер с `--bind 127.0.0.1`.

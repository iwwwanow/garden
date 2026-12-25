# sphere

3D-клиент Garden of the Goddess of Flowers на C++23 и raylib.

Платформы разделены явно: `sphere_native` (Linux/OpenGL, `build-native/`) и `sphere_web` (WASM/WebGL2, `build-web/`); плюс учебная CLI-утилита `sphere_cli` (только native).

```sh
make -C apps/client.sphere native-raylib  # один раз: pinned raylib 6.2 для native
make -C apps/client.sphere native-rmlui   # один раз: pinned RmlUi 6.3 для native
make -C apps/client.sphere web-raylib     # один раз: pinned raylib 6.2 для WASM (Emscripten)
make -C apps/client.sphere web-rmlui      # один раз: pinned RmlUi 6.3 для WASM (Emscripten)
make sphere                               # корень: сборка и запуск sphere_native
make -C apps/client.sphere native-run
make -C apps/client.sphere web            # сборка sphere_web
make -C apps/client.sphere web-serve
```

После `make -C apps/client.sphere clean` нужно снова выполнить `native-raylib`/`native-rmlui`/`web-raylib`/`web-rmlui` перед сборкой.

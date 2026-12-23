# sphere

3D-клиент Garden of the Goddess of Flowers на C++23 и raylib.

Платформы разделены явно: `sphere_native` (Linux/OpenGL, `build-native/`) и `sphere_web` (WASM/WebGL2, `build-web/`); плюс учебная CLI-утилита `sphere_cli` (только native).

```sh
make sphere                     # корень: сборка и запуск sphere_native
make -C apps/client.sphere native-run
make -C apps/client.sphere web  # сборка sphere_web
make -C apps/client.sphere web-serve
```

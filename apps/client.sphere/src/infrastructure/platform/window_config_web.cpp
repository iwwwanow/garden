#include "infrastructure/platform/window_config.h"

#if !defined(SPHERE_PLATFORM_WEB)
#error "window_config_web.cpp requires web platform configuration"
#endif

#include <raylib.h>

void ConfigurePlatformWindow() {
  // На web raylib пересчитывает размер canvas и viewport под окно браузера,
  // только если окно resizable; иначе буфер остаётся 1280x720 и CSS растягивает его.
  SetConfigFlags(FLAG_WINDOW_RESIZABLE);
}

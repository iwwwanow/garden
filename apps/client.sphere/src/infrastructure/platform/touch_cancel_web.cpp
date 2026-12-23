#include "infrastructure/platform/touch_cancel.h"

#if !defined(SPHERE_PLATFORM_WEB)
#error "touch_cancel_web.cpp requires web platform configuration"
#endif

#include <emscripten.h>

namespace {

// Отдельный listener на window с capture: не перетирает touch-cancel callback raylib на canvas.
void InstallTouchCancelListener() {
  static bool installed = false;
  if (installed) {
    return;
  }
  installed = true;
  EM_ASM({
    if (!window.__sphereTouchCancel) {
      window.__sphereTouchCancel = 0;
      window.addEventListener(
          'touchcancel',
          function() { window.__sphereTouchCancel = 1; },
          true);
    }
  });
}

}  // namespace

bool ConsumeTouchCancel() {
  InstallTouchCancelListener();
  const int cancelled = EM_ASM_INT({
    if (window.__sphereTouchCancel) {
      window.__sphereTouchCancel = 0;
      return 1;
    }
    return 0;
  });
  return cancelled != 0;
}

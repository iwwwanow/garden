#include "infrastructure/platform/touch_cancel.h"

#if !defined(SPHERE_PLATFORM_NATIVE)
#error "touch_cancel_native.cpp requires native platform configuration"
#endif

bool ConsumeTouchCancel() { return false; }

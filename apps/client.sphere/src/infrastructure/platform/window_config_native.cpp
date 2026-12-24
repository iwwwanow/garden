#include "infrastructure/platform/window_config.h"

#if !defined(SPHERE_PLATFORM_NATIVE)
#error "window_config_native.cpp requires native platform configuration"
#endif

void ConfigurePlatformWindow() {}

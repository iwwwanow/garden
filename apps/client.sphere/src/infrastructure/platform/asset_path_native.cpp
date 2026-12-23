#include "infrastructure/platform/asset_path.h"

#if !defined(SPHERE_PLATFORM_NATIVE) || !defined(SPHERE_MODEL_PATH) || \
    !defined(SPHERE_CLICK_MARKER_PATH)
#error "asset_path_native.cpp requires native platform configuration"
#endif

const char* ModelAssetPath() { return SPHERE_MODEL_PATH; }
const char* ClickMarkerAssetPath() { return SPHERE_CLICK_MARKER_PATH; }

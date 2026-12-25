#include "infrastructure/platform/asset_path.h"

#if !defined(SPHERE_PLATFORM_WEB)
#error "asset_path_web.cpp requires web platform configuration"
#endif

const char* ModelAssetPath() { return "assets/models/gnome.glb"; }
const char* ClickMarkerAssetPath() { return "assets/models/click_marker.glb"; }
const char* UiAssetDir() { return "assets/ui"; }

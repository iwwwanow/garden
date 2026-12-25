set(SPHERE_PLATFORM_SOURCE
    src/infrastructure/platform/asset_path_web.cpp
    src/infrastructure/platform/touch_cancel_web.cpp
    src/infrastructure/platform/window_config_web.cpp
)
set(SPHERE_PLATFORM_DEFINITIONS SPHERE_PLATFORM_WEB)
set(SPHERE_PLATFORM_SUFFIX ".html")
set(SPHERE_PLATFORM_LINK_DEPENDS
    "${CMAKE_CURRENT_SOURCE_DIR}/web/shell.html;${CMAKE_CURRENT_SOURCE_DIR}/assets/models/gnome.glb;${CMAKE_CURRENT_SOURCE_DIR}/assets/models/click_marker.glb;${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/context_menu.rml;${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/context_menu.rcss;${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/LiberationSans-Regular.ttf"
)
set(SPHERE_PLATFORM_LINK_OPTIONS
    -sASYNCIFY
    -sALLOW_MEMORY_GROWTH=1
    "--shell-file=${CMAKE_CURRENT_SOURCE_DIR}/web/shell.html"
    "--preload-file=${CMAKE_CURRENT_SOURCE_DIR}/assets/models/gnome.glb@assets/models/gnome.glb"
    "--preload-file=${CMAKE_CURRENT_SOURCE_DIR}/assets/models/click_marker.glb@assets/models/click_marker.glb"
    "--preload-file=${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/context_menu.rml@assets/ui/context_menu.rml"
    "--preload-file=${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/context_menu.rcss@assets/ui/context_menu.rcss"
    "--preload-file=${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/LiberationSans-Regular.ttf@assets/ui/LiberationSans-Regular.ttf"
)

set(SPHERE_PLATFORM_SOURCE
    src/infrastructure/platform/asset_path_web.cpp
    src/infrastructure/platform/touch_cancel_web.cpp
    src/infrastructure/platform/window_config_web.cpp
    src/infrastructure/platform/world_config_web.cpp
    src/infrastructure/platform/world_socket_web.cpp
)
set(SPHERE_PLATFORM_DEFINITIONS SPHERE_PLATFORM_WEB)
set(SPHERE_PLATFORM_SUFFIX ".html")
set(SPHERE_PLATFORM_LINK_DEPENDS
    "${CMAKE_CURRENT_SOURCE_DIR}/web/shell.html;${CMAKE_CURRENT_SOURCE_DIR}/assets/models/gnome.glb;${CMAKE_CURRENT_SOURCE_DIR}/assets/models/click_marker.glb;${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/theme.rcss;${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/context_menu.rml;${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/context_menu.rcss;${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/world_status.rml;${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/world_status.rcss;${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/RobotoCondensed-Regular.ttf;${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/RobotoCondensed-Bold.ttf;${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/RobotoCondensed-LightItalic.ttf;${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/RobotoCondensed-BoldItalic.ttf"
)
set(SPHERE_PLATFORM_LINK_OPTIONS
    -sASYNCIFY
    -sALLOW_MEMORY_GROWTH=1
    "--shell-file=${CMAKE_CURRENT_SOURCE_DIR}/web/shell.html"
    "--preload-file=${CMAKE_CURRENT_SOURCE_DIR}/assets/models/gnome.glb@assets/models/gnome.glb"
    "--preload-file=${CMAKE_CURRENT_SOURCE_DIR}/assets/models/click_marker.glb@assets/models/click_marker.glb"
    "--preload-file=${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/theme.rcss@assets/ui/theme.rcss"
    "--preload-file=${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/context_menu.rml@assets/ui/context_menu.rml"
    "--preload-file=${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/context_menu.rcss@assets/ui/context_menu.rcss"
    "--preload-file=${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/world_status.rml@assets/ui/world_status.rml"
    "--preload-file=${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/world_status.rcss@assets/ui/world_status.rcss"
    "--preload-file=${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/RobotoCondensed-Regular.ttf@assets/ui/RobotoCondensed-Regular.ttf"
    "--preload-file=${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/RobotoCondensed-Bold.ttf@assets/ui/RobotoCondensed-Bold.ttf"
    "--preload-file=${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/RobotoCondensed-LightItalic.ttf@assets/ui/RobotoCondensed-LightItalic.ttf"
    "--preload-file=${CMAKE_CURRENT_SOURCE_DIR}/assets/ui/RobotoCondensed-BoldItalic.ttf@assets/ui/RobotoCondensed-BoldItalic.ttf"
)

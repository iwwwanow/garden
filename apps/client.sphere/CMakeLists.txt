cmake_minimum_required(VERSION 4.0)

project(sphere LANGUAGES CXX)

# Генерировать build/compile_commands.json — его читает clangd
set(CMAKE_EXPORT_COMPILE_COMMANDS ON)

# Не сканировать C++-модули: флаги GCC (-fmodules-ts и др.) ломают clangd
set(CMAKE_CXX_SCAN_FOR_MODULES OFF)

# Платформа клиента задаётся явно: native или web (см. CMakePresets.json)
set(SPHERE_PLATFORM "" CACHE STRING "Client platform: native or web")
set_property(CACHE SPHERE_PLATFORM PROPERTY STRINGS native web)
if(NOT SPHERE_PLATFORM MATCHES "^(native|web)$")
    message(FATAL_ERROR "SPHERE_PLATFORM must be 'native' or 'web' (use cmake --preset native|web)")
endif()

# Тип сборки по умолчанию — Debug, если не передан -DCMAKE_BUILD_TYPE=...
if(NOT CMAKE_BUILD_TYPE AND NOT CMAKE_CONFIGURATION_TYPES)
    set(CMAKE_BUILD_TYPE Debug)
endif()

# Опция санитайзеров; выключить: cmake ... -DSPHERE_SANITIZE=OFF
option(SPHERE_SANITIZE "Enable ASan and UBSan" ON)

# Отладочные инструменты: в Debug включены по умолчанию; выключить: -DSPHERE_DEBUG=OFF
if(CMAKE_BUILD_TYPE STREQUAL "Debug")
    set(SPHERE_DEBUG_DEFAULT ON)
else()
    set(SPHERE_DEBUG_DEFAULT OFF)
endif()
option(SPHERE_DEBUG "Enable debug tools" ${SPHERE_DEBUG_DEFAULT})

include(cmake/platform-${SPHERE_PLATFORM}.cmake)

# Общие настройки цели: C++23 без GNU-расширений, предупреждения, санитайзеры
function(sphere_configure_target target)
    target_compile_features(${target} PRIVATE cxx_std_23)
    set_target_properties(${target} PROPERTIES CXX_EXTENSIONS OFF)

    target_compile_options(${target} PRIVATE
        -Wall
        -Wextra
        -Wpedantic
    )

    if(SPHERE_SANITIZE AND SPHERE_PLATFORM STREQUAL "native")
        target_compile_options(${target} PRIVATE
            -fsanitize=address,undefined
            -fno-omit-frame-pointer
            -fno-sanitize-recover=all
        )
        target_link_options(${target} PRIVATE
            -fsanitize=address,undefined
        )
    endif()
endfunction()

# raylib 6.2 из закреплённой сборки из исходников (см. scripts/build-raylib.sh)
find_package(raylib CONFIG REQUIRED)
set(SPHERE_PINNED_RAYLIB_PREFIX
    "${CMAKE_CURRENT_SOURCE_DIR}/.cache/raylib-6.2/prefix-${SPHERE_PLATFORM}/")
string(FIND "${raylib_DIR}" "${SPHERE_PINNED_RAYLIB_PREFIX}" _sphere_raylib_prefix_pos)
if(NOT _sphere_raylib_prefix_pos EQUAL 0)
    message(FATAL_ERROR
        "raylib must come from the pinned source build in ${SPHERE_PINNED_RAYLIB_PREFIX} "
        "(found ${raylib_DIR}). Run: make -C apps/client.sphere ${SPHERE_PLATFORM}-raylib")
endif()

# RmlUi 6.3 из закреплённой сборки из исходников (см. scripts/build-rmlui.sh)
if(SPHERE_PLATFORM STREQUAL "web" AND NOT TARGET Freetype::Freetype)
    add_library(Freetype::Freetype INTERFACE IMPORTED)
    target_compile_options(Freetype::Freetype INTERFACE -sUSE_FREETYPE=1)
    target_link_libraries(Freetype::Freetype INTERFACE -sUSE_FREETYPE=1)
endif()
find_package(RmlUi CONFIG REQUIRED)
set(SPHERE_PINNED_RMLUI_PREFIX
    "${CMAKE_CURRENT_SOURCE_DIR}/.cache/rmlui-6.3/prefix-${SPHERE_PLATFORM}/")
string(FIND "${RmlUi_DIR}" "${SPHERE_PINNED_RMLUI_PREFIX}" _sphere_rmlui_prefix_pos)
if(NOT _sphere_rmlui_prefix_pos EQUAL 0)
    message(FATAL_ERROR
        "RmlUi must come from the pinned source build in ${SPHERE_PINNED_RMLUI_PREFIX} "
        "(found ${RmlUi_DIR}). Run: make -C apps/client.sphere ${SPHERE_PLATFORM}-rmlui")
endif()

# libwebsockets 4.5.8 из закреплённой сборки из исходников (см. scripts/build-libwebsockets.sh)
if(SPHERE_PLATFORM STREQUAL "native")
    find_package(libwebsockets CONFIG REQUIRED)
    set(SPHERE_PINNED_LIBWEBSOCKETS_PREFIX
        "${CMAKE_CURRENT_SOURCE_DIR}/.cache/libwebsockets-4.5.8/prefix-native/")
    string(FIND "${libwebsockets_DIR}" "${SPHERE_PINNED_LIBWEBSOCKETS_PREFIX}" _sphere_lws_prefix_pos)
    if(NOT _sphere_lws_prefix_pos EQUAL 0)
        message(FATAL_ERROR
            "libwebsockets must come from the pinned source build in ${SPHERE_PINNED_LIBWEBSOCKETS_PREFIX} "
            "(found ${libwebsockets_DIR}). Run: make -C apps/client.sphere native-libwebsockets")
    endif()
endif()

# nlohmann/json 3.12.0 single header из закреплённой загрузки (см. scripts/fetch-json.sh)
set(SPHERE_PINNED_NLOHMANN_DIR "${CMAKE_CURRENT_SOURCE_DIR}/.cache/nlohmann-json-3.12.0")
if(NOT EXISTS "${SPHERE_PINNED_NLOHMANN_DIR}/nlohmann/json.hpp")
    message(FATAL_ERROR
        "nlohmann/json header not found in ${SPHERE_PINNED_NLOHMANN_DIR}. "
        "Run: make -C apps/client.sphere fetch-json")
endif()

# Учебная CLI-утилита (только native)
if(SPHERE_PLATFORM STREQUAL "native")
    add_executable(sphere_cli src/main.cpp)
    sphere_configure_target(sphere_cli)
endif()

# Модульные и контрактные тесты ядра (только native)
if(SPHERE_PLATFORM STREQUAL "native")
    enable_testing()
    add_executable(sphere_tests
        tests/world_sync_test.cpp
        src/game/world.cpp
        src/game/flower.cpp
        src/game/obstacle.cpp
        src/game/collision.cpp
        src/game/network/world_sync.cpp
        src/infrastructure/adapters/network/world_protocol.cpp
        src/infrastructure/adapters/network/world_socket_adapter.cpp
    )
    sphere_configure_target(sphere_tests)
    target_include_directories(sphere_tests PRIVATE src "${SPHERE_PINNED_NLOHMANN_DIR}")
    target_compile_definitions(sphere_tests PRIVATE
        SPHERE_ASYNCAPI_PATH="${CMAKE_CURRENT_SOURCE_DIR}/../../docs/asyncapi.json"
    )
    add_test(NAME sphere_tests COMMAND sphere_tests)

    add_executable(world_protocol_tests
        tests/world_protocol_test.cpp
        src/game/world.cpp
        src/game/flower.cpp
        src/game/obstacle.cpp
        src/game/collision.cpp
        src/game/network/world_sync.cpp
        src/infrastructure/adapters/network/world_protocol.cpp
        src/infrastructure/adapters/network/world_socket_adapter.cpp
    )
    sphere_configure_target(world_protocol_tests)
    target_include_directories(world_protocol_tests PRIVATE src "${SPHERE_PINNED_NLOHMANN_DIR}")
    target_compile_definitions(world_protocol_tests PRIVATE
        SPHERE_ASYNCAPI_PATH="${CMAKE_CURRENT_SOURCE_DIR}/../../docs/asyncapi.json"
    )
    add_test(NAME world_protocol_tests COMMAND world_protocol_tests)

    add_executable(world_url_tests
        tests/world_url_test.cpp
        src/infrastructure/platform/world_url.cpp
    )
    sphere_configure_target(world_url_tests)
    target_include_directories(world_url_tests PRIVATE src)
    add_test(NAME world_url_tests COMMAND world_url_tests)
endif()

# Игровой клиент на raylib: sphere_native или sphere_web
set(SPHERE_TARGET sphere_${SPHERE_PLATFORM})
add_executable(${SPHERE_TARGET}
    src/game_main.cpp
    src/game/world.cpp
    src/game/network/world_sync.cpp
    src/game/flower.cpp
    src/game/obstacle.cpp
    src/game/collision.cpp
    src/infrastructure/adapters/network/world_protocol.cpp
    src/infrastructure/adapters/network/world_socket_adapter.cpp
    src/character_model.cpp
    src/click_marker.cpp
    src/flower_renderer.cpp
    src/obstacle_renderer.cpp
    src/orbit_camera.cpp
    src/game/input/input_mapper.cpp
    src/infrastructure/ui/context_menu_ui.cpp
    src/infrastructure/ui/rmlui_render_interface.cpp
    src/infrastructure/ui/rmlui_system_interface.cpp
    src/infrastructure/ui/rmlui_file_interface.cpp
    src/infrastructure/adapters/input/raylib_mouse_input.cpp
    src/infrastructure/adapters/input/raylib_keyboard_input.cpp
    src/infrastructure/adapters/input/raylib_gamepad_input.cpp
    src/infrastructure/adapters/input/raylib_touch_input.cpp
    src/infrastructure/adapters/view/raylib_screen_ray.cpp
    src/infrastructure/adapters/view/raylib_control_context.cpp
    src/infrastructure/platform/world_url.cpp
    src/composition/input.cpp
    src/composition/network.cpp
    ${SPHERE_PLATFORM_SOURCE}
)
sphere_configure_target(${SPHERE_TARGET})
target_compile_definitions(${SPHERE_TARGET} PRIVATE ${SPHERE_PLATFORM_DEFINITIONS})
if(SPHERE_DEBUG)
    target_compile_definitions(${SPHERE_TARGET} PRIVATE SPHERE_DEBUG)
    target_sources(${SPHERE_TARGET} PRIVATE src/debug.cpp)
endif()
target_include_directories(${SPHERE_TARGET} PRIVATE src "${SPHERE_PINNED_NLOHMANN_DIR}")
target_link_libraries(${SPHERE_TARGET} PRIVATE raylib RmlUi::RmlUi)
if(SPHERE_PLATFORM STREQUAL "native")
    target_link_libraries(${SPHERE_TARGET} PRIVATE websockets)
endif()
if(SPHERE_PLATFORM STREQUAL "web")
    target_link_options(${SPHERE_TARGET} PRIVATE -lwebsocket.js -sFETCH=1)
endif()

if(DEFINED SPHERE_PLATFORM_SUFFIX)
    set_target_properties(${SPHERE_TARGET} PROPERTIES SUFFIX "${SPHERE_PLATFORM_SUFFIX}")
endif()
if(DEFINED SPHERE_PLATFORM_LINK_DEPENDS)
    set_target_properties(${SPHERE_TARGET} PROPERTIES LINK_DEPENDS "${SPHERE_PLATFORM_LINK_DEPENDS}")
endif()
if(DEFINED SPHERE_PLATFORM_LINK_OPTIONS)
    target_link_options(${SPHERE_TARGET} PRIVATE ${SPHERE_PLATFORM_LINK_OPTIONS})
endif()

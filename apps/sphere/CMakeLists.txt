cmake_minimum_required(VERSION 4.0)

project(sphere LANGUAGES CXX)

# Генерировать build/compile_commands.json — его читает clangd
set(CMAKE_EXPORT_COMPILE_COMMANDS ON)

# Не сканировать C++-модули: флаги GCC (-fmodules-ts и др.) ломают clangd
set(CMAKE_CXX_SCAN_FOR_MODULES OFF)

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

# Общие настройки цели: C++23 без GNU-расширений, предупреждения, санитайзеры
function(sphere_configure_target target)
    target_compile_features(${target} PRIVATE cxx_std_23)
    set_target_properties(${target} PROPERTIES CXX_EXTENSIONS OFF)

    target_compile_options(${target} PRIVATE
        -Wall
        -Wextra
        -Wpedantic
    )

    if(SPHERE_SANITIZE AND NOT EMSCRIPTEN)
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

# Системная raylib (Arch-пакет) с CMake config
find_package(raylib CONFIG REQUIRED)

# Учебная CLI-утилита (в WASM не собирается)
if(NOT EMSCRIPTEN)
    add_executable(sphere_cli src/main.cpp)
    sphere_configure_target(sphere_cli)
endif()

# Игровой клиент на raylib
add_executable(sphere_game src/game_main.cpp src/game/world.cpp src/orbit_camera.cpp src/raylib_input.cpp)
sphere_configure_target(sphere_game)
if(SPHERE_DEBUG)
    target_compile_definitions(sphere_game PRIVATE SPHERE_DEBUG)
    target_sources(sphere_game PRIVATE src/debug.cpp)
endif()
target_include_directories(sphere_game PRIVATE src)
target_link_libraries(sphere_game PRIVATE raylib)
if(EMSCRIPTEN)
    set_target_properties(sphere_game PROPERTIES
        SUFFIX ".html"
        LINK_DEPENDS "${CMAKE_CURRENT_SOURCE_DIR}/web/shell.html"
    )
    target_link_options(sphere_game PRIVATE
        -sASYNCIFY
        "--shell-file=${CMAKE_CURRENT_SOURCE_DIR}/web/shell.html"
    )
endif()

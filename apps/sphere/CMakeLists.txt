cmake_minimum_required(VERSION 4.0)

project(sphere LANGUAGES C CXX)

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

# GLFW: окно и OpenGL-контекст (CMake-конфиг glfw3 ставится пакетом)
find_package(glfw3 CONFIG REQUIRED)

# GLAD: загрузчик функций OpenGL 4.6 core, сгенерирован в third_party/glad
add_library(glad STATIC third_party/glad/src/gl.c)
target_include_directories(glad PUBLIC third_party/glad/include)
set_target_properties(glad PROPERTIES C_EXTENSIONS OFF)
target_compile_features(glad PRIVATE c_std_11)

# Цель sphere_cli из одного исходника
add_executable(sphere_cli src/main.cpp)

# C++23 без GNU-расширений: даст -std=c++23
target_compile_features(sphere_cli PRIVATE cxx_std_23)
set_target_properties(sphere_cli PROPERTIES CXX_EXTENSIONS OFF)

target_link_libraries(sphere_cli PRIVATE glad glfw)

# Предупреждения GCC/Clang
target_compile_options(sphere_cli PRIVATE
    -Wall
    -Wextra
    -Wpedantic
)

# Санитайзеры: compile-флаги + link-флаги
if(SPHERE_SANITIZE)
    target_compile_options(sphere_cli PRIVATE
        -fsanitize=address,undefined
        -fno-omit-frame-pointer
        -fno-sanitize-recover=all
    )
    target_link_options(sphere_cli PRIVATE
        -fsanitize=address,undefined
    )
endif()

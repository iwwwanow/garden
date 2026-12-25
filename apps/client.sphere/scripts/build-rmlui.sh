#!/usr/bin/env bash
set -euo pipefail

PLATFORM="${1:-}"
if [ "$PLATFORM" != "native" ] && [ "$PLATFORM" != "web" ]; then
  echo "usage: $0 <native|web>" >&2
  exit 1
fi

APP_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CACHE_DIR="$APP_DIR/.cache/rmlui-6.3"
SRC_DIR="$CACHE_DIR/src"
BUILD_DIR="$CACHE_DIR/build-$PLATFORM"
PREFIX_DIR="$CACHE_DIR/prefix-$PLATFORM"

RMLUI_TAG="6.3"
RMLUI_COMMIT="ba95ffe8bfb6370efb2cdcca927eaad4710c5413"
EMSCRIPTEN_VERSION="7.0.5"
EMSCRIPTEN_COMMIT="8a4769663e53a3b44b1da03809cb079b45e032a4"

mkdir -p "$CACHE_DIR"
if [ ! -d "$SRC_DIR/.git" ]; then
  git clone --branch "$RMLUI_TAG" --depth 1 https://github.com/mikke89/RmlUi.git "$SRC_DIR"
fi

actual_commit="$(git -C "$SRC_DIR" rev-parse HEAD)"
if [ "$actual_commit" != "$RMLUI_COMMIT" ]; then
  echo "RmlUi commit mismatch: expected $RMLUI_COMMIT, got $actual_commit" >&2
  echo "Remove the cached clone $SRC_DIR and retry." >&2
  exit 1
fi

RMLUI_OPTIONS=(
  -G Ninja
  -DCMAKE_BUILD_TYPE=Release
  -DBUILD_SHARED_LIBS=OFF
  -DRMLUI_SAMPLES=OFF
  -DBUILD_TESTING=OFF
  -DRMLUI_FONT_ENGINE=freetype
  -DRMLUI_LUA_BINDINGS=OFF
  -DRMLUI_LOTTIE_PLUGIN=OFF
  -DRMLUI_SVG_PLUGIN=OFF
  -DRMLUI_HARFBUZZ_SAMPLE=OFF
  -DCMAKE_INSTALL_PREFIX="$PREFIX_DIR"
)

if [ "$PLATFORM" = "web" ]; then
  if [ -f /etc/profile.d/emscripten.sh ]; then
    # shellcheck disable=SC1091
    . /etc/profile.d/emscripten.sh
  fi
  command -v emcmake >/dev/null || { echo "emcmake not found" >&2; exit 1; }
  emcc_version="$(emcc --version)"
  emcc_first_line="$(printf '%s\n' "$emcc_version" | head -n 1)"
  if [[ ! "$emcc_first_line" =~ [[:space:]]7\.0\.5(-git)?[[:space:]]\(${EMSCRIPTEN_COMMIT}\)$ ]]; then
    echo "emscripten version mismatch: expected ${EMSCRIPTEN_VERSION} (${EMSCRIPTEN_COMMIT})" >&2
    printf '%s\n' "$emcc_first_line" >&2
    exit 1
  fi
  emcmake cmake -S "$SRC_DIR" -B "$BUILD_DIR" "${RMLUI_OPTIONS[@]}" \
    -DCMAKE_MODULE_PATH="$SRC_DIR/CMake/Modules/Emscripten"
else
  cmake -S "$SRC_DIR" -B "$BUILD_DIR" "${RMLUI_OPTIONS[@]}"
fi

cmake --build "$BUILD_DIR"
cmake --install "$BUILD_DIR"

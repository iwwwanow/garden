#!/usr/bin/env bash
set -euo pipefail

APP_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CACHE_DIR="$APP_DIR/.cache/raylib-web-6.2"
SRC_DIR="$CACHE_DIR/src"
BUILD_DIR="$CACHE_DIR/build"
PREFIX_DIR="$CACHE_DIR/prefix"

RAYLIB_TAG="6.2"
RAYLIB_COMMIT="02566453880e06bec97f5b8160fa6fe1e98397ca"

if [ -f /etc/profile.d/emscripten.sh ]; then
  # shellcheck disable=SC1091
  . /etc/profile.d/emscripten.sh
fi

command -v emcmake >/dev/null || { echo "emcmake not found" >&2; exit 1; }

mkdir -p "$CACHE_DIR"
if [ ! -d "$SRC_DIR/.git" ]; then
  git clone --branch "$RAYLIB_TAG" --depth 1 https://github.com/raysan5/raylib.git "$SRC_DIR"
fi

actual_commit="$(git -C "$SRC_DIR" rev-parse HEAD)"
if [ "$actual_commit" != "$RAYLIB_COMMIT" ]; then
  echo "raylib commit mismatch: expected $RAYLIB_COMMIT, got $actual_commit" >&2
  exit 1
fi

emcmake cmake -S "$SRC_DIR" -B "$BUILD_DIR" -G Ninja \
  -DCMAKE_BUILD_TYPE=Release \
  -DPLATFORM=Web \
  -DOPENGL_VERSION="ES 3.0" \
  -DBUILD_EXAMPLES=OFF \
  -DCMAKE_INSTALL_PREFIX="$PREFIX_DIR"

cmake --build "$BUILD_DIR"
cmake --install "$BUILD_DIR"

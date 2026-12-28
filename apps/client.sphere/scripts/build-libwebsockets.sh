#!/usr/bin/env bash
set -euo pipefail

PLATFORM="${1:-}"
if [ "$PLATFORM" != "native" ]; then
  echo "usage: $0 native" >&2
  exit 1
fi

APP_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CACHE_DIR="$APP_DIR/.cache/libwebsockets-4.5.8"
SRC_DIR="$CACHE_DIR/src"
BUILD_DIR="$CACHE_DIR/build-native"
PREFIX_DIR="$CACHE_DIR/prefix-native"

LWS_TAG="v4.5.8"
LWS_COMMIT="fbb0baf6af9c4324f0f1591734c78b0089b599d4"

mkdir -p "$CACHE_DIR"
if [ ! -d "$SRC_DIR/.git" ]; then
  git clone --branch "$LWS_TAG" --depth 1 https://github.com/warmcat/libwebsockets.git "$SRC_DIR"
fi

actual_commit="$(git -C "$SRC_DIR" rev-parse HEAD)"
if [ "$actual_commit" != "$LWS_COMMIT" ]; then
  echo "libwebsockets commit mismatch: expected $LWS_COMMIT, got $actual_commit" >&2
  echo "Remove the cached clone $SRC_DIR and retry." >&2
  exit 1
fi

cmake -S "$SRC_DIR" -B "$BUILD_DIR" -G Ninja \
  -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_INSTALL_PREFIX="$PREFIX_DIR" \
  -DLWS_WITH_SSL=ON \
  -DLWS_SSL_CLIENT_USE_OS_CA_CERTS=ON \
  -DLWS_WITHOUT_TESTAPPS=ON \
  -DLWS_WITHOUT_TEST_SERVER=ON \
  -DLWS_WITHOUT_TEST_CLIENT=ON \
  -DLWS_WITHOUT_EXTENSIONS=ON \
  -DLWS_WITH_PLUGINS=OFF \
  -DLWS_WITH_PLUGINS_BUILTIN=OFF \
  -DLWS_WITH_PLUGINS_API=OFF \
  -DLWS_WITH_STATIC=ON \
  -DLWS_WITH_SHARED=OFF \
  -DLWS_WITH_LIBCAP=OFF \
  -DLWS_WITH_ZLIB=OFF \
  -DLWS_WITH_MINIMAL_EXAMPLES=OFF

cmake --build "$BUILD_DIR"
cmake --install "$BUILD_DIR"

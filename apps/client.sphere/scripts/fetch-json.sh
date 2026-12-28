#!/usr/bin/env bash
set -euo pipefail

APP_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CACHE_DIR="$APP_DIR/.cache/nlohmann-json-3.12.0"
HEADER="$CACHE_DIR/nlohmann/json.hpp"

JSON_VERSION="3.12.0"
JSON_URL="https://github.com/nlohmann/json/releases/download/v${JSON_VERSION}/json.hpp"
JSON_SHA256="aaf127c04cb31c406e5b04a63f1ae89369fccde6d8fa7cdda1ed4f32dfc5de63"

if [ -f "$HEADER" ]; then
  actual_sha="$(sha256sum "$HEADER" | awk '{print $1}')"
  if [ "$actual_sha" = "$JSON_SHA256" ]; then
    echo "nlohmann/json ${JSON_VERSION} already present: $HEADER"
    exit 0
  fi
  echo "nlohmann/json checksum mismatch: expected $JSON_SHA256, got $actual_sha" >&2
  echo "Remove the cached file $HEADER and retry." >&2
  exit 1
fi

mkdir -p "$CACHE_DIR/nlohmann"
tmp="$(mktemp "$CACHE_DIR/nlohmann/json.hpp.XXXXXX")"
trap 'rm -f "$tmp"' EXIT
if ! curl -fsSL "$JSON_URL" -o "$tmp"; then
  echo "failed to download nlohmann/json ${JSON_VERSION} from $JSON_URL" >&2
  exit 1
fi
actual_sha="$(sha256sum "$tmp" | awk '{print $1}')"
if [ "$actual_sha" != "$JSON_SHA256" ]; then
  echo "nlohmann/json checksum mismatch: expected $JSON_SHA256, got $actual_sha" >&2
  exit 1
fi
mv "$tmp" "$HEADER"
trap - EXIT
echo "nlohmann/json ${JSON_VERSION} downloaded: $HEADER"

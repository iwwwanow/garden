#!/usr/bin/env bash
# Regenerate docs/openapi.json (OpenAPI 3.0.0) from swag annotations.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SWAG_VERSION="v1.16.6"
TMP_OUT="$(mktemp -d)"
trap 'rm -rf "$TMP_OUT"' EXIT

cd "$ROOT/apps/server"
go run "github.com/swaggo/swag/cmd/swag@${SWAG_VERSION}" init \
	-g main.go \
	-d ./cmd/server,./internal/infrastructure/presentation/handlers,./internal/domain,./internal/application/use-cases \
	--parseInternal \
	--requiredByDefault \
	--outputTypes json \
	--output "$TMP_OUT" \
	--quiet

cd "$ROOT/apps/circle"
bunx --no-install swagger2openapi "$TMP_OUT/swagger.json" -o "$ROOT/docs/openapi.json"

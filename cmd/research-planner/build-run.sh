#!/usr/bin/env bash
set -euxo pipefail

HERE="$(dirname "$(realpath "$BASH_SOURCE")")"
APP_DIR="$HERE"

cd "$HERE/../.."
ROOT_DIR="$PWD"

go run github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0 generate bindings -ts -d research-planner-web/web/wailsjs ./...
(cd "$ROOT_DIR/research-planner-web" && pnpm b)

rm -rf "$APP_DIR/web-build"
mkdir -p "$APP_DIR/web-build"
cp -R "$ROOT_DIR/research-planner-web/build/." "$APP_DIR/web-build/"

go build -ldflags="-H=windowsgui" -o cmd/research-planner/research-planner.exe ./cmd/research-planner
"$APP_DIR/research-planner.exe"

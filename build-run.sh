#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

go run github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0 generate bindings -ts -d research-planner-web/web/wailsjs ./...
pnpm --dir research-planner-web b

rm -rf cmd/research-planner/web-build
mkdir -p cmd/research-planner/web-build
cp -R research-planner-web/build/. cmd/research-planner/web-build/

go build -tags production -o cmd/research-planner/research-planner.exe ./cmd/research-planner
./cmd/research-planner/research-planner.exe

#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p bin
cp LICENSE apps/{THIRD_PARTY.md,NOTICES.txt} bin/
cd apps
export GOWORK=off CGO_ENABLED=0
go build -trimpath -ldflags="-s -w" -o ../bin/eye ./eye
../bin/eye version

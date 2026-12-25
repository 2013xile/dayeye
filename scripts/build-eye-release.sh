#!/usr/bin/env bash
# Produce a source-independent distribution for Cloud operators.
set -euo pipefail
cd "$(dirname "$0")/.."
scripts/build-eye.sh
export GOWORK=off CGO_ENABLED=0
out="$PWD/bin/eye-release"
mkdir -p "$out"
cp LICENSE apps/eye/catalog/{default,crm}.zip templates/default/{NOTICES.txt,THIRD_PARTY.md} "$out/"
for target in linux-arm64 linux-amd64 darwin-arm64 darwin-amd64; do
  (cd apps; GOOS=${target%-*} GOARCH=${target#*-} go build -trimpath -o "$out/eye-$target" ./eye)
done
cd "$out"
sha256sum eye-linux-{amd64,arm64} eye-darwin-{amd64,arm64} default.zip crm.zip LICENSE NOTICES.txt THIRD_PARTY.md > SHA256SUMS

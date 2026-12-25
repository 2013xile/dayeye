#!/usr/bin/env bash
# Produce a source-independent distribution for Cloud operators.
set -euo pipefail
cd "$(dirname "$0")/.."
scripts/build-eye.sh
export GOWORK=off CGO_ENABLED=0
out="$PWD/bin/eye-release"
mkdir -p "$out"
scripts/local-core-proxy.sh "$out/core-proxy"
export GOPROXY="file://$out/core-proxy,${GOPROXY:-https://proxy.golang.org,direct}" GONOSUMDB=github.com/2013xile/dayeye/core
cp LICENSE apps/eye/catalog/{default,crm}.zip "$out/"
for file in THIRD_PARTY.md NOTICES.txt; do
  {
    cat "apps/$file"
    printf '\n'
    cat "templates/default/$file"
    if ! cmp -s "templates/default/$file" "examples/crm/$file"; then
      printf '\n'
      cat "examples/crm/$file"
    fi
  } > "$out/$file"
done
for target in linux-arm64 linux-amd64 darwin-arm64 darwin-amd64; do
  (cd apps; GOOS=${target%-*} GOARCH=${target#*-} go build -trimpath -ldflags="-s -w" -o "$out/eye-$target" ./eye)
done
cd "$out"
sha256sum eye-linux-{amd64,arm64} eye-darwin-{amd64,arm64} default.zip crm.zip LICENSE NOTICES.txt THIRD_PARTY.md core-proxy/github.com/2013xile/dayeye/core/@v/* > SHA256SUMS

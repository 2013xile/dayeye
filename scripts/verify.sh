#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off CGO_ENABLED=0
proxy=$(mktemp -d)
scripts/local-core-proxy.sh "$proxy"
export GOPROXY="file://$proxy,${GOPROXY:-https://proxy.golang.org,direct}" GONOSUMDB=github.com/2013xile/dayeye/core

src=$(realpath "${1:-templates/default}")
dir=$(mktemp -d)
echo "Independent test at $dir"
rsync -a --exclude=node_modules --exclude=data --exclude=bin --exclude=.git --exclude=.env --exclude=.dayeye --exclude=test-results --exclude='web/dist/*' "$src/" "$dir"
cd "$dir"
touch web/dist/placeholder.txt
test ! -e data
pnpm install --frozen-lockfile
go vet ./...
pnpm typecheck
pnpm build
for url in "" "${TEST_DATABASE_URL:?set PostgreSQL test DSN}"; do
 export TEST_DATABASE_URL="$url"
 go test -count=1 -v ./...
 pnpm test:e2e
done

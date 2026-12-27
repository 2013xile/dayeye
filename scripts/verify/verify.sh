#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
export GOWORK=off CGO_ENABLED=0
proxy=$(mktemp -d)
scripts/local-core-proxy.sh "$proxy"
source scripts/core-env.sh
use_core_proxy "$proxy"

root=$PWD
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
go test -count=1 -v ./...
pnpm test:e2e
go list -deps -test ./... > deps.txt
if grep -E 'github.com/(go-sql-driver/mysql|jackc/pgx|coreos/go-oidc|go-jose|2013xile/dayeye/packages/)|golang.org/x/oauth2' deps.txt go.mod; then exit 1; fi

"$root/scripts/verify/test-drivers.sh" "$dir"
TEST_DATABASE_URL= go test -count=1 ./database/migrations
if [[ -n ${TEST_DATABASE_URL:-} ]]; then
  go test -count=1 -v ./...
  pnpm test:e2e --postgres
fi
if [[ -n ${TEST_MYSQL_URL:-} ]]; then
  TEST_DATABASE_URL="$TEST_MYSQL_URL" go test -count=1 -v ./...
fi

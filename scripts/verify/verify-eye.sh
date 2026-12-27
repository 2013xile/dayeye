#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
root=$(pwd)
export CGO_ENABLED=0 GOWORK=off EYE="$root/bin/eye"
scripts/build-eye-release.sh
release=$root/bin/eye-release
(cd "$release"; sha256sum --strict -c SHA256SUMS)
source scripts/core-env.sh
use_core_proxy "$release/core-proxy"
(cd apps; test "$(go list -f '{{join .EmbedFiles " "}}' ./eye)" = catalog/cloud-openapi.json)
(cd apps; go vet ./eye; go test -count=1 ./eye)
work=$(mktemp -d)
echo "E01–E04 at $work"
cd "$work"
(
 export XDG_CACHE_HOME="$work/cache" DAYEYE_TEMPLATE_URL="file://$work/mirror"
 ln -s "$release" mirror
 "$EYE" new blank
 "$EYE" new trade --template crm
 unlink mirror
 "$EYE" new offline
 cmp blank/go.mod offline/go.mod
 "$EYE" new --template crm local --from "$release/crm.zip"
 cmp trade/go.mod local/go.mod
 mkdir mirror
 cp "$release"/{SHA256SUMS,default.zip} mirror/
 printf 'corruption' >>mirror/default.zip
 if XDG_CACHE_HOME="$work/empty" "$EYE" new corrupt >log 2>&1; then exit 1; fi
 grep 'SHA-256 mismatch' log
 test ! -e corrupt
 if "$EYE" new blank || "$EYE" new ../bad; then exit 1; fi
 ln -s blank alias
 if "$EYE" new alias; then exit 1; fi
)
for app in blank trade;do
 (
 cd "$app"
 test -s .agents/skills/develop/SKILL.md && test -s AGENTS.md
 cmp "$root/LICENSE" LICENSE
 test ! -e docs
 test ! -e data
 test ! -e node_modules
 node -e 'const p=require("./.dayeye/project.json");require("assert")(p.name===process.argv[1]&&p.digest.length===64&&p.template===(p.name==="trade"?"crm":"default"))' "$app"
 "$EYE" build
 ADDR=127.0.0.1:19082 "bin/$app" &
 pid=$!
 trap 'kill "$pid" || true' EXIT
 curl --retry-connrefused --retry 5 -fsS http://127.0.0.1:19082/api/health | grep ready
 kill "$pid"; wait "$pid"; trap - EXIT
 )
done
cd blank
sha256sum bin/blank >previous
mkdir mocks
printf '#!/bin/sh\nexit 19\n' >mocks/pnpm
chmod +x mocks/pnpm
if PATH="$PWD/mocks:$PATH" "$EYE" build >log 2>&1; then exit 1; fi
grep 'pnpm install.*exit status 19' log
node -e 'const p=require("./package.json"); p.scripts.build="rm -f web/dist/index.html";require("fs").writeFileSync("package.json",JSON.stringify(p))'
if "$EYE" build >log 2>&1;then exit 1;fi
grep 'missing web/dist/index.html' log
sha256sum -c previous
cd ../trade
cp "$root/scripts/verify/cli-dev.mjs" .
TEST_DATABASE_URL= node cli-dev.mjs

arch=amd64
if [ "$(go env GOARCH)" = amd64 ];then arch=arm64;fi
"$EYE" build --os linux --arch "$arch"
go version -m bin/trade | grep "GOARCH=$arch"
if [[ -n ${TEST_DATABASE_URL:-} ]]; then
  "$root/scripts/verify/test-drivers.sh" "$PWD"
  node cli-dev.mjs
fi
echo "E01–E04 OK"

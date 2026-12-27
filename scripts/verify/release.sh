#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
root=$PWD
export CGO_ENABLED=0 GOWORK=off
scripts/build-eye-release.sh
proxy="$root/bin/eye-release/core-proxy"
export DAYEYE_TEMPLATE_URL="file://$root/bin/eye-release"
source scripts/core-env.sh
use_core_proxy "$proxy"

work=$(mktemp -d)
echo "Release at $work"
cp -R "$proxy" "$work/core-proxy"
for tpl in default crm;do
 src=templates/default
 if [ "$tpl" = crm ];then src=examples/crm;fi
 for mode in manual cli;do
 (
 id="$mode-$tpl"
 if [ "$mode" = manual ];then
 git archive "HEAD:$src" | (mkdir "$work/$id" && cd "$work/$id" && tar -xf -)
 else
 (cd "$work" && XDG_CACHE_HOME="$work/cache" "$root/bin/eye" new "$id" --template "$tpl")
 fi
 cd "$work/$id"
 cmp "$root/LICENSE" LICENSE
 test ! -e docs
 test -s NOTICES.txt && test -s THIRD_PARTY.md
 test ! -e data && test ! -e .dayeye/cloud.json
 test -z "$(find . \( -name '*.sqlite*' -o -name '*.key' -o -name '*.pem' -o -name .env \) -print)"
 if [ "$tpl" = default ];then test ! -e server/demo.go; fi
 export id
 if [ "$mode" = manual ];then
 cmd=(bash -ec 'pnpm install --frozen-lockfile; pnpm typecheck; pnpm build; mkdir -p bin; go build -trimpath -o "bin/$id" .')
 else
 cmd=("$root/bin/eye" build)
 fi
 /usr/bin/time -f "$id %e %U %S %P %M" -o "$work/build.txt" -a "${cmd[@]}"
 go mod verify
 go list -deps -test -f '{{with .Module}}{{.Path}} {{.Version}}{{end}}' ./...|sort -u|while read -r name ver;do
 if [ -n "$ver" ];then grep -Fq "$name | $ver |" THIRD_PARTY.md;fi
 done
 python3 - <<'PY'
from pathlib import Path
import re
ledger=Path("THIRD_PARTY.md").read_text()
for line in Path("pnpm-lock.yaml").read_text().split("packages:\n")[1].split("snapshots:")[0].splitlines():
 if re.match("^  [^ ]",line):
    name,ver=line.strip().rstrip(":").strip("'").rsplit("@",1)
    assert name+" | "+ver+" |" in ledger,(name,ver)
PY
 gzip -nc "bin/$id" > "$work/$id.gz"
 cp "bin/$id" "$work/$id.app"
 (cd "$work"; wc -c "$id.app" "$id.gz" >>size.txt;sha256sum "$id.app" "$id.gz" "$id/LICENSE" "$id/THIRD_PARTY.md" "$id/NOTICES.txt" "$id/go.sum" "$id/pnpm-lock.yaml" >>SHA256SUMS)
 )
 done
done
cd "$work"
sha256sum -c SHA256SUMS
cat build.txt size.txt

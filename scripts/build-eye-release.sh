#!/usr/bin/env bash
# Produce a source-independent distribution for Cloud operators.
set -euo pipefail
cd "$(dirname "$0")/.."
node scripts/sync-guide.mjs --check
node scripts/sync-ui.mjs --check --local-only
scripts/build-eye.sh
export GOWORK=off CGO_ENABLED=0
out="$PWD/bin/eye-release"
mkdir -p "$out"
scripts/local-core-proxy.sh "$out/core-proxy"
export GOPROXY="file://$out/core-proxy,${GOPROXY:-https://proxy.golang.org,direct}" GONOSUMDB="github.com/2013xile/dayeye/*"
python3 - "$out" <<'PY'
from pathlib import Path
from zipfile import ZipFile,ZipInfo,ZIP_DEFLATED
import subprocess, sys
for name,src in [('default','templates/default'),('crm','examples/crm')]:
    if (Path(src)/'LICENSE').read_bytes() != Path('LICENSE').read_bytes():
        raise ValueError(f"{src}/LICENSE must match the repository license")
    with ZipFile(Path(sys.argv[1]) / (name+'.zip'),'w') as z:
        for f in subprocess.check_output(['git','ls-files','-z'],cwd=src).decode().split('\0')[:-1]:
            p=Path(src)/f
            if p.name in ("go.work", "go.work.sum"): continue
            if any(x in p.parts for x in ['docs','node_modules','data','.git','bin','.dayeye','test-results']) or (p.name.startswith('.env') and p.name!='.env.example') or p.suffix in ['.sqlite','.pem','.key'] or f.startswith('web/dist/') and f!='web/dist/placeholder.txt':
                raise ValueError(f)
            if p.is_symlink() or not p.is_file():raise ValueError(f)
            z.writestr(ZipInfo(f),p.read_bytes(),compress_type=ZIP_DEFLATED)
PY
cp LICENSE "$out/"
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
sha256sum eye-linux-{amd64,arm64} eye-darwin-{amd64,arm64} default.zip crm.zip LICENSE NOTICES.txt THIRD_PARTY.md core-proxy/github.com/2013xile/dayeye/{core,packages/sso,packages/mail,packages/verify,packages/mfa,packages/audit,packages/token}/@v/* > SHA256SUMS

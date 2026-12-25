#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
python3 - <<'PY'
from pathlib import Path
from zipfile import ZipFile,ZipInfo,ZIP_DEFLATED
import subprocess
for name,src in [('default','templates/default'),('crm','examples/crm')]:
    if (Path(src)/'LICENSE').read_bytes() != Path('LICENSE').read_bytes():
        raise ValueError(f"{src}/LICENSE must match the repository license")
    with ZipFile('apps/eye/catalog/'+name+'.zip','w') as z:
        for f in subprocess.check_output(['git','ls-files','-z'],cwd=src).decode().split('\0')[:-1]:
            p=Path(src)/f
            if p.name in ("go.work", "go.work.sum"): continue
            if any(x in p.parts for x in ['docs','node_modules','data','.git','bin','.dayeye','test-results']) or (p.name.startswith('.env') and p.name!='.env.example') or p.suffix in ['.sqlite','.pem','.key'] or f.startswith('web/dist/') and f!='web/dist/placeholder.txt':
                raise ValueError(f)
            if p.is_symlink() or not p.is_file():raise ValueError(f)
            z.writestr(ZipInfo(f),p.read_bytes(),compress_type=ZIP_DEFLATED)
PY
mkdir -p bin
cp LICENSE apps/{THIRD_PARTY.md,NOTICES.txt} bin/
cd apps
export GOWORK=off CGO_ENABLED=0
go build -trimpath -ldflags="-s -w" -o ../bin/eye ./eye
../bin/eye version

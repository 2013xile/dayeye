#!/usr/bin/env bash
# Package Core, SSO, mail, verify, MFA, audit and token as independent pre-release Go modules.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
python3 - "$root" "${1:?usage: local-core-proxy.sh OUT_DIR [VERSION]}" "${2:-v0.1.0}" <<'PY'
import json, re, sys, zipfile
from pathlib import Path
root, out, ver = Path(sys.argv[1]), Path(sys.argv[2]), sys.argv[3]
if not re.fullmatch(r'v0\.\d+\.\d+(?:-[a-zA-Z0-9.-]+)?', ver):
    raise SystemExit("expected a v0 semantic version")
for name in ('core', 'packages/sso', 'packages/mail', 'packages/verify', 'packages/mfa', 'packages/audit', 'packages/token'):
    src = root / name
    module = 'github.com/2013xile/dayeye/' + name
    if (src/'LICENSE').read_bytes() != (root/'LICENSE').read_bytes():
        raise ValueError(f"{name}/LICENSE must match the repository license")
    dest = out / module / '@v'
    dest.mkdir(parents=True, exist_ok=True)
    (dest/(ver+'.info')).write_text(json.dumps(dict(Version=ver, Time="2026-12-26T00:00:00Z"))+'\n')
    (dest/(ver+'.mod')).write_bytes((src/'go.mod').read_bytes())
    with zipfile.ZipFile(dest/(ver+'.zip'), 'w') as z:
        for file in sorted(src.rglob('*')):
            rel = file.relative_to(src)
            if any(p.startswith('.') or p in ('vendor','bin','data') for p in rel.parts):
                continue
            if file.is_symlink() or not file.is_file(): continue
            if file.suffix != '.go' and str(rel) not in ('go.mod','go.sum','LICENSE','README.md','NOTICES.txt','THIRD_PARTY.md'): continue
            z.writestr(zipfile.ZipInfo(f'{module}@{ver}/{rel}'), file.read_bytes(), compress_type=zipfile.ZIP_DEFLATED)
    (dest/'list').write_text(''.join(f.stem+'\n' for f in sorted(dest.glob('*.info'))))
PY

# Source at the repository root for standalone tests of the pinned modules.
use_core_proxy() {
  local proxy base digest
  proxy=$(realpath "$1") || return 1
  base="$proxy/github.com/2013xile/dayeye"
  # Keep candidates sharing a version in separate caches. Reuse downloaded
  # third-party archives through Go's file proxy protocol.
  digest=$(cd "$base" && sha256sum {core,packages/sso,packages/mail,packages/verify,packages/mfa,packages/audit,packages/token}/@v/v0.1.0.zip | sha256sum | cut -d' ' -f1) || return 1
  export GOPROXY="file://$proxy,file://$(go env GOMODCACHE)/cache/download,${GOPROXY:-https://proxy.golang.org,direct}"
  export GONOSUMDB="github.com/2013xile/dayeye/*"
  export GOMODCACHE="$PWD/bin/modcache/$digest"
}

if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -euo pipefail
  cd "$(dirname "$0")/.."
  use_core_proxy "$1"
  go env -json GOPROXY GONOSUMDB GOMODCACHE
fi

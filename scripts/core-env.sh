# Source at the repository root for standalone tests of the pinned Core candidate.
use_core_proxy() {
  local proxy=$1 module=github.com/2013xile/dayeye/core
  export GOPROXY="file://$proxy,${GOPROXY:-https://proxy.golang.org,direct}" GONOSUMDB="$module"
  local cached="$(go env GOMODCACHE)/cache/download/$module/@v/v0.1.0.ziphash"
  if [[ -f "$cached" ]] && ! grep -Fqx "$module v0.1.0 $(cat "$cached")" templates/default/go.sum; then
    export GOMODCACHE="$PWD/bin/modcache/$(sha256sum "$proxy/$module/@v/v0.1.0.zip" | cut -d' ' -f1)"
  fi
}

if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  set -euo pipefail
  cd "$(dirname "$0")/.."
  use_core_proxy "$1"
  go env -json GOPROXY GONOSUMDB GOMODCACHE
fi

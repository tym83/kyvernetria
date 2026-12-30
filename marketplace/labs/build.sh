#!/usr/bin/env bash
# Builds the browser labs and the handbook into one directory of static files.
#
#   marketplace/labs/build.sh engine   # the two WASM modules (needs the network the first time)
#   marketplace/labs/build.sh test     # the engine's own tests, natively
#   marketplace/labs/build.sh site     # pages, handbook and the modules into OUT
#   marketplace/labs/build.sh all      # everything
#
# The modules are the distribution's own code. mosaic.wasm is x-inactivation;
# cluster.wasm is built inside the patched Kubernetes tree, the one
# hack/build.sh compiles Xm from, with the lab's files laid over it
# (go build -overlay), so the tree itself is not touched.
#
# Environment:
#   XM     upstream tag to build from             (default: as in hack/build.sh)
#   TREE   a patched tree that exists already     (default: _work/<XM>, made here)
#   OUT    where the site goes                    (default: _output/site)
#   WASM   where the modules go                   (default: _output/wasm)
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
# shellcheck source=hack/lib.sh
source "${root}/hack/lib.sh"
labs="${root}/marketplace/labs"
# shellcheck disable=SC2016 # sed looks for the text ${XM:-...}
XM="${XM:-$(sed -n 's/^XM="${XM:-\(.*\)}"$/\1/p' "${root}/hack/build.sh")}"
TREE="${TREE:-${root}/_work/${XM}}"
OUT="${OUT:-${root}/_output/site}"
WASM="${WASM:-${root}/_output/wasm}"

log() { printf '\n==> %s\n' "$*"; }

prepare_tree() {
  if [ ! -d "${TREE}/.git" ]; then
    log "fetching kubernetes ${XM}"
    git clone --quiet --depth 1 --branch "${XM}" https://github.com/kubernetes/kubernetes.git "${TREE}"
  fi
  "${root}/hack/apply.sh" "${TREE}"
  # go vet and go test start in the package's directory. Empty, it is nothing
  # git or the build would notice.
  mkdir -p "${TREE}/cmd/kyvernetria-lab"
}

# write_overlay lists the files go build should see in place of the tree's:
# the engine as cmd/kyvernetria-lab, and four packages the plugins are handed
# their clients through, cut down to the one API group they use (slim/).
write_overlay() { # file
  python3 - "${TREE}" "${labs}" > "$1" <<'PY'
import json
import pathlib
import sys

tree, labs = pathlib.Path(sys.argv[1]).resolve(), pathlib.Path(sys.argv[2])
staging = tree / "staging/src/k8s.io"
replace = {str(tree / "cmd/kyvernetria-lab" / f.name): str(f) for f in (labs / "engine").glob("*.go")}
for package in ("client-go/kubernetes", "client-go/kubernetes/scheme", "client-go/informers", "apiserver/pkg/admission/initializer"):
    for f in (staging / package).glob("*.go"):
        replace[str(f)] = ""  # as if the file did not exist
    replace[str(staging / package / "slim.go")] = str(labs / "slim" / f"{pathlib.Path(package).name}.go")
json.dump({"Replace": replace}, sys.stdout, indent=1)
PY
}

# in_tree runs go in the patched tree, with the lab's overlay.
in_tree() { # command arguments...
  local command="$1" toolchain overlay
  shift
  toolchain="go$(go_version "${TREE}")"
  overlay="$(mktemp)"
  write_overlay "${overlay}"
  (cd "${TREE}" && GOTOOLCHAIN="${toolchain}" CGO_ENABLED=0 go "${command}" -overlay "${overlay}" "$@")
  rm -f "${overlay}"
}

engine() {
  local goroot
  prepare_tree
  mkdir -p "${WASM}"
  log "mosaic.wasm: x-inactivation"
  (cd "${root}/x-inactivation" && GOTOOLCHAIN="go$(go_version "${TREE}")" GOOS=js GOARCH=wasm go build -trimpath -ldflags "-s -w" -o "${WASM}/mosaic.wasm" .)
  log "cluster.wasm: admission plugins, Apgar score and voices from ${XM}"
  GOOS=js GOARCH=wasm in_tree build -trimpath -ldflags "-s -w" -o "${WASM}/cluster.wasm" ./cmd/kyvernetria-lab
  goroot="$(cd "${TREE}" && GOTOOLCHAIN="go$(go_version "${TREE}")" go env GOROOT)"
  cp "${goroot}/lib/wasm/wasm_exec.js" "${WASM}/wasm_exec.js"
  ls -l "${WASM}"
}

engine_test() {
  prepare_tree
  log "engine tests"
  in_tree vet ./cmd/kyvernetria-lab
  in_tree test ./cmd/kyvernetria-lab
}

site() {
  [ -f "${WASM}/cluster.wasm" ] || { echo "no modules in ${WASM}; run $0 engine first" >&2; exit 1; }
  log "site in ${OUT}"
  (cd "${root}/marketplace/site" && go run . -root "${root}" -out "${OUT}")
  mkdir -p "${OUT}/lab"
  cp -R "${labs}/web/." "${OUT}/lab/"
  cp "${WASM}/mosaic.wasm" "${WASM}/cluster.wasm" "${WASM}/wasm_exec.js" "${OUT}/lab/"
}

case "${1:-all}" in
  engine) engine ;;
  test) engine_test ;;
  site) site ;;
  all) engine_test; engine; site ;;
  *) echo "usage: $0 [engine|test|site|all]" >&2; exit 2 ;;
esac

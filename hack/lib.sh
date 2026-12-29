#!/usr/bin/env bash
# Helpers shared by the hack/ scripts. Source it, do not run it.

# tree_minor prints the Kubernetes major.minor of a checkout (1.38 for
# v1.38.0), from KYVERNETRIA_MINOR or the tag the checkout is on.
tree_minor() { # tree
  local tag minor
  if [ -n "${KYVERNETRIA_MINOR:-}" ]; then
    echo "${KYVERNETRIA_MINOR}"
    return
  fi
  tag="$(git -C "$1" describe --tags --exact-match 2>/dev/null || git -C "$1" describe --tags --abbrev=0)"
  minor="${tag#v}"
  echo "${minor%.*}"
}

# go_version prints the Go release to build a checkout with: the one it pins,
# or the first later patch without known vulnerabilities in the standard
# library. 1.26.11, which Kubernetes 1.37.4 pins, has GO-2026-7049,
# GO-2026-7051 and GO-2026-7052.
go_version() { # tree
  local pinned
  pinned="$(cat "$1/.go-version")"
  case "${pinned}" in
    1.26.[0-9] | 1.26.1[01]) echo 1.26.12 ;;
    *) echo "${pinned}" ;;
  esac
}

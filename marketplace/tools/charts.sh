#!/usr/bin/env bash
# Packages the charts of a published catalog for clusters without Cozystack.
#
#   charts.sh <unpacked catalog> <version> <directory>
#
# The input is the catalog as "flux pull artifact" unpacks it, so the charts
# are the ones that Cozystack installs. kyvernetria-workbench is left out: it
# orders the others through Cozystack.
set -euo pipefail

catalog="${1:?say where the unpacked catalog is}"
version="${2:?say which version: vX.Y.Z}"
out="${3:?say where the packages go}"

for chart in kyvernetria kyvernetria-handbook kyvernetria-lab; do
  helm package "${catalog}/apps/${chart}" --version "${version#v}" --destination "${out}"
done

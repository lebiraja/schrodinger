#!/usr/bin/env bash
# Rebuild dist/ from the official Wine source plus the patches in this folder.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
tag=wine-11.23
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

git -c advice.detachedHead=false clone --quiet --depth 1 --branch "$tag" --filter=blob:none --sparse \
  https://github.com/wine-mirror/wine.git "$work/wine"
git -C "$work/wine" sparse-checkout set --no-cone \
  '/dlls/taskschd/' '!/dlls/taskschd/tests/' '/include/wine/debug.h' '/include/wine/schrpc.idl'
for p in "$here"/patches/*.patch; do patch -d "$work/wine" -p1 < "$p"; done

# Only these two headers come from the source. The rest are the system's Wine headers.
bash "$here/build-taskschd.sh" "$work/wine/dlls/taskschd" "$work/wine/include" "$here/dist"

#!/usr/bin/env bash
# Test the DLLs in dist/ (or in the folder given) in a throwaway Wine prefix.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
dist=$(realpath "${1:-$here/dist}")
work=$(mktemp -d); export WINEPREFIX="$work/prefix" WINEDEBUG="${WINEDEBUG:--all}"
export WINEDLLOVERRIDES="winemenubuilder.exe=d;winedbg.exe=d;mscoree=;mshtml="
trap 'wineserver -k || true; rm -rf "$work"' EXIT
run=(); command -v xvfb-run >/dev/null && run=(xvfb-run -a)

"${run[@]}" wineboot -i >/dev/null 2>&1; wineserver -w
status=0
for t in "i386 syswow64" "x86_64 system32"; do
  read -r arch dir <<<"$t"
  winegcc -b "$arch-windows" -O1 -Wall -o "$work/$arch.exe" "$here/test/taskschd_test.c" -lole32 -loleaut32 -luuid
  rm -f "$WINEPREFIX/drive_c/windows/$dir/taskschd.dll"
  cp "$dist/$arch/taskschd.dll" "$WINEPREFIX/drive_c/windows/$dir/"
  cp "$work/$arch.exe" "$WINEPREFIX/drive_c/"
  "${run[@]}" timeout 60 wine "C:\\$arch.exe" 2> >(grep -vE '^(MESA|pci id|X connection)' >&2) || { echo "$arch: failed with exit code $?"; status=1; }
done
exit $status

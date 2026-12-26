#!/usr/bin/env bash
# Test the patches on a Wine tree, by default the one from build.sh. Runs in the build image.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)

if [ "${1:-}" != inside ]; then
  tree=${1:-$(find "$here/out" -maxdepth 1 -type d -name 'schrodinger-wine-*' -print -quit)}
  tree=$(realpath "$tree")
  [ -x "$tree/bin/wine" ] || { echo "no Wine in $tree, run wine/build.sh first" >&2; exit 1; }
  exec docker run --rm --init --user "$(id -u):$(id -g)" -e HOME=/tmp -v "$here:/tests:ro" -v "$tree:/wine:ro" \
    schrodinger-wine-build xvfb-run -a -s "-screen 0 1024x768x24" bash /tests/test.sh inside
fi

mkdir /tmp/test
export PATH=/wine/bin:$PATH WINEPREFIX=/tmp/test/prefix WINEDEBUG=${WINEDEBUG:--all}
export WINEDLLOVERRIDES="winemenubuilder.exe=d;winedbg.exe=d;mscoree=;mshtml="
wineboot -i >/dev/null 2>&1
ln -s /wine/share "$WINEPREFIX/dosdevices/u:"
wine reg add 'HKCU\Software\Wine\Fonts' /v Path /d 'U:\fonts' /f >/dev/null
wineserver -k; wineserver -w

status=0
run() { # architecture, program, libraries
  "$1-w64-mingw32-gcc" -O1 -Wall -o "/tmp/test/$2-$1.exe" "/tests/test/$2.c" "${@:3}"
  timeout 60 wine "/tmp/test/$2-$1.exe" || { echo "$2 ($1) failed with exit code $?"; status=1; }
}
run i686 taskschd_test -lole32 -loleaut32 -luuid
run x86_64 taskschd_test -lole32 -loleaut32 -luuid
run i686 icu_test
run x86_64 icu_test
run x86_64 window_test -lgdi32 -ldwrite -luuid
exit $status

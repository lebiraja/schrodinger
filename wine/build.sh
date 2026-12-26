#!/usr/bin/env bash
# Build Schrodinger's Wine in Docker: official Wine source plus the patches in this folder.
# The result is out/schrodinger-wine-<release>-x86_64.tar.xz. A second run only builds what changed.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
release=$(sed -n 's/^const wineRelease = "\(.*\)"$/\1/p' "$here/../wine.go")
version=${release%-*}
# The files in this archive were compared with the official wine-11.23 git tag and are the same.
sha256=b3eeee8837383b3eefb65e5b95851a2568d1dc54702cb100207dd0082b1a227f
source=wine-$version.tar.xz

if [ "${1:-}" != inside ]; then
  mkdir -p "$here/out"
  [ -f "$here/out/$source" ] || {
    curl -fL --retry 3 -o "$here/out/$source.part" "https://dl.winehq.org/wine/source/${version%%.*}.x/$source"
    mv "$here/out/$source.part" "$here/out/$source"
  }
  docker build -t schrodinger-wine-build "$here"
  exec docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp -v "$here/..:/repo" \
    schrodinger-wine-build bash /repo/wine/build.sh inside
fi

out=$here/out
jobs=${JOBS:-$(nproc)}
echo "$sha256  $out/$source" | sha256sum -c -

# Start again when the patches or the release change.
stamp=$(cat "$here"/patches/*.patch "$here/build.sh" "$here/Dockerfile" | sha256sum)
if [ "$(cat "$out/stamp" 2>/dev/null)" != "$stamp" ]; then
  rm -rf "$out/src" "$out/obj" "$out/stamp"
  mkdir -p "$out/src" "$out/obj"
  tar -xJf "$out/$source" -C "$out/src" --strip-components=1
  for p in "$here"/patches/*.patch; do
    patch -d "$out/src" -p1 --no-backup-if-mismatch < "$p"
  done
  (cd "$out/obj" && ../src/configure --prefix=/wine --enable-archs=i386,x86_64 --disable-tests \
    --without-capi --without-cups --without-ffmpeg --without-gphoto --without-gstreamer \
    --without-opencl --without-oss --without-pcap --without-pcsclite --without-sane \
    --without-usb --without-v4l2 CFLAGS=-O2 CROSSCFLAGS=-O2)
  # Wine leaves out icu.dll without a word if there's no C++ compiler for it, and .NET needs it.
  if grep -q "some modules won't be built" "$out/obj/config.log"; then
    echo "configure left out some modules, see $out/obj/config.log" >&2
    exit 1
  fi
  # Debian 12's 32-bit MinGW GCC crashes on these two files at -O2.
  for f in dlls/oleaut32/i386-windows/vartype.o libs/faudio/i386-windows/src/FAudio_internal_simd.o; do
    echo "$f: i386_CFLAGS = -Os" >> "$out/obj/Makefile"
  done
  echo "$stamp" > "$out/stamp"
fi

tree=$out/schrodinger-wine-$release
rm -rf "$tree" "$out/install"
nice -n 15 make -C "$out/obj" -j"$jobs" --no-print-directory
make -C "$out/obj" -s install-lib DESTDIR="$out/install" INSTALL_PROGRAM_FLAGS=-s
mv "$out/install/wine" "$tree"
rm -rf "$out/install"

# WPF needs a Windows path for every font, so the launcher maps this folder to a drive.
mkdir "$tree/share/fonts"
mv "$tree"/share/wine/fonts/*.ttf "$tree/share/fonts/"
cp "$out/src/LICENSE" "$out/src/COPYING.LIB" "$out/src/AUTHORS" "$tree/"
cat > "$tree/README" <<R
Wine $version, built for Schrodinger (https://github.com/lebiraja/schrodinger).
Source: https://dl.winehq.org/wine/source/${version%%.*}.x/$source with the patches from
https://github.com/lebiraja/schrodinger/tree/wine-$release/wine/patches applied.
Licence: LGPL-2.1-or-later, see LICENSE and COPYING.LIB.
R

archive=schrodinger-wine-$release-x86_64.tar.xz
tar -C "$out" --sort=name --owner=0 --group=0 --numeric-owner --mtime="@$(stat -c %Y "$out/src/VERSION")" \
  -c "schrodinger-wine-$release" | xz -9 -T"$jobs" > "$out/$archive.part"
mv "$out/$archive.part" "$out/$archive"
(cd "$out" && sha256sum "$archive" | tee "$archive.sha256")

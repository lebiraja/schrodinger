#!/usr/bin/env bash
# Build the patched taskschd.dll with the system's Wine toolchain (needs winegcc, widl, clang, lld).
# usage: build-taskschd.sh <patched dlls/taskschd dir> <extra include dir> <output dir>
set -euo pipefail
src=$(realpath "$1"); inc=$(realpath "$2"); out=$(realpath -m "$3")
for arch in i386 x86_64; do
  w=$(mktemp -d); trap 'rm -rf "$w"' EXIT; cp "$src"/* "$w"/; mkdir -p "$out/$arch"
  ( cd "$w"
    flags=(-b "$arch-windows"); I=(-I. -I"$inc" -I/usr/include/wine -I/usr/include/wine/windows)
    widl "${flags[@]}" "${I[@]}" -h -o schrpc.h schrpc.idl
    widl "${flags[@]}" "${I[@]}" -c -o schrpc_c.c schrpc.idl
    widl "${flags[@]}" "${I[@]}" -t -o taskschd_tlb.res taskschd_tlb.idl
    for c in folder folder_collection regtask task taskschd schrpc_c; do
      winegcc "${flags[@]}" -c -O2 -D__WINESRC__ -D_UCRT -Wall -Wno-pragma-pack "${I[@]}" -o "$c.o" "$c.c" & pids+=($!)
    done; for p in "${pids[@]}"; do wait "$p"; done
    winegcc "${flags[@]}" -shared -o taskschd.dll taskschd.spec ./*.o taskschd_tlb.res -loleaut32 -lole32 -ladvapi32 -lxmllite -lrpcrt4 -Wb,--prefer-native )
  cp "$w/taskschd.dll" "$out/$arch/"; rm -rf "$w"; trap - EXIT
done
file "$out"/*/taskschd.dll

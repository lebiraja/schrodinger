#!/bin/sh
# Installs Schrodinger, then downloads and sets up UiPath Studio. Run it again to update.
#
#   curl -fsSL https://raw.githubusercontent.com/lebiraja/schrodinger/main/install.sh | sh
#
# Settings (put them after the | and before sh):
#   SCHRODINGER_VERSION=v0.1.0   install this release instead of the latest one
#   SCHRODINGER_BIN=/some/dir    where the program goes, by default ~/.local/bin
#   SCHRODINGER_NO_SETUP=1       only install the program, don't set up Studio
set -eu

repo=https://github.com/lebiraja/schrodinger
terms=https://www.uipath.com/legal/trust-and-security/legal-terms

say() { printf '%s\n' "$*"; }
die() { printf 'install.sh: %s\n' "$*" >&2; exit 1; }

# Everything is in a function, so that a download that breaks off halfway runs nothing.
main() {
  [ "$(id -u)" -ne 0 ] || die "run this as your normal user, without sudo. It only writes to your home folder."
  [ "$(uname -s)" = Linux ] || die "this only works on Linux."
  [ "$(uname -m)" = x86_64 ] || die "this needs a 64-bit x86 machine, this one is $(uname -m)."
  for tool in curl sha256sum mktemp; do
    command -v "$tool" >/dev/null || die "$tool is missing, install it with your package manager."
  done

  version=${SCHRODINGER_VERSION:-}
  if [ -z "$version" ]; then
    # GitHub sends "latest" on to the page of the newest release, such as …/releases/tag/v0.1.0
    page=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$repo/releases/latest") || die "can't reach GitHub."
    version=${page##*/}
  fi
  case $version in
    v[0-9]*) ;;
    *) die "found no release ($version)." ;;
  esac

  bin=${SCHRODINGER_BIN:-$HOME/.local/bin}
  file=schrodinger-linux-x86_64
  mkdir -p "$bin"
  tmp=$(mktemp -d "$bin/.schrodinger-XXXXXX")
  trap 'rm -rf "$tmp"' EXIT
  trap 'exit 1' HUP INT TERM

  say "Installing Schrodinger $version to $bin/schrodinger"
  for f in "$file" SHA256SUMS; do
    curl -fsSL --retry 3 -o "$tmp/$f" "$repo/releases/download/$version/$f" || die "can't download $f of $version."
  done
  (cd "$tmp" && grep " $file\$" SHA256SUMS | sha256sum -c - >/dev/null 2>&1) || die "the download is damaged, please try again."
  chmod 755 "$tmp/$file"
  mv -f "$tmp/$file" "$bin/schrodinger"

  case ":$PATH:" in
    *":$bin:"*) command=schrodinger ;;
    *)
      command=$bin/schrodinger
      say "Note: $bin isn't in your PATH, so use the full path or add it."
      ;;
  esac

  if [ -n "${SCHRODINGER_NO_SETUP:-}" ]; then
    say "Done. Set up Studio with: $command install"
    return
  fi
  say ""
  say "Next, UiPath Studio Community is downloaded from UiPath and installed."
  say "UiPath's terms apply to it: $terms"
  say "Press Ctrl+C to stop."
  say ""
  "$bin/schrodinger" install || die "Studio isn't set up yet. Fix the problem above, then run: $command install"
}

main

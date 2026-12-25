# Installation guide

## Quick install

```sh
curl -fsSL https://raw.githubusercontent.com/lebiraja/schrodinger/main/install.sh | sh
```

The script checks your machine, downloads the latest [release](https://github.com/lebiraja/schrodinger/releases)
to `~/.local/bin/schrodinger`, verifies its checksum, and runs `schrodinger install`. That command:

1. downloads Schrodinger's Wine build from this repository, Wine Mono from WineHQ and Studio from UiPath,
2. creates a Wine prefix that only sees its own folder, `~/Schrodinger` and your fonts,
3. runs UiPath's installer with its telemetry option off,
4. adds a menu entry, which also receives UiPath's sign-in links from your browser.

It takes a few minutes plus the download of about 800 MB. Everything goes in your home folder, and it
never asks for root.

## Requirements

- A 64-bit x86 machine (`x86_64`)
- glibc 2.36 or newer. Ubuntu 22.04, Debian 11 and RHEL 9 are too old.
- 10 GB of free disk space
- A desktop with X11 or Wayland. On Wayland, XWayland must be there, which is the default.
- The system packages below. Most desktops have them all.

If something is missing, the installer stops and shows the command for your distribution:

**Ubuntu, Debian, Linux Mint, Pop!_OS**

```sh
sudo apt install xz-utils xdg-utils xvfb fonts-liberation libx11-6 libxext6 libxrender1 libxcursor1 libxrandr2 libxi6 libxfixes3 libxcomposite1 libfreetype6 libfontconfig1 libgnutls30 libgl1 libegl1
```

**Fedora**

```sh
sudo dnf install xz xdg-utils xorg-x11-server-Xvfb liberation-sans-fonts libX11 libXext libXrender libXcursor libXrandr libXi libXfixes libXcomposite freetype fontconfig gnutls mesa-libGL mesa-libEGL
```

**Arch, CachyOS, EndeavourOS, Manjaro**

```sh
sudo pacman -S --needed xz xdg-utils xorg-server-xvfb ttf-liberation libx11 libxext libxrender libxcursor libxrandr libxi libxfixes libxcomposite freetype2 fontconfig gnutls libglvnd
```

**openSUSE Tumbleweed**

```sh
sudo zypper install xz xdg-utils liberation-fonts libX11-6 libXext6 libXrender1 libXcursor1 libXrandr2 libXi6 libXfixes3 libXcomposite1 libfreetype6 libfontconfig1 libgnutls30 Mesa-libGL1 Mesa-libEGL1
```

Xvfb is optional. It keeps UiPath's setup windows out of sight during the install. On openSUSE, setup
hangs with it, so remove `xvfb-run` there before you install.

## Other ways to install

**Read the script first**

```sh
curl -fsSLO https://raw.githubusercontent.com/lebiraja/schrodinger/main/install.sh
less install.sh
sh install.sh
```

**Pick a version, or only install the program**

```sh
curl -fsSL https://raw.githubusercontent.com/lebiraja/schrodinger/main/install.sh | SCHRODINGER_VERSION=v0.1.0 SCHRODINGER_NO_SETUP=1 sh
```

**By hand.** Download `schrodinger-linux-x86_64` and `SHA256SUMS` from the
[latest release](https://github.com/lebiraja/schrodinger/releases/latest), then:

```sh
sha256sum -c SHA256SUMS
install -Dm755 schrodinger-linux-x86_64 ~/.local/bin/schrodinger
~/.local/bin/schrodinger install
```

With the GitHub CLI you can also check that the file was built by this repository's workflow:

```sh
gh attestation verify schrodinger-linux-x86_64 --repo lebiraja/schrodinger
```

**With Go**

```sh
go install github.com/lebiraja/schrodinger@latest
~/go/bin/schrodinger install
```

If you move the program later, run `schrodinger install` again, because the menu entry points to it.

## Update

Run the install command again. It updates Schrodinger, its Wine build and its settings, and keeps
Studio, your sign-in and your projects. Close Studio first.

## Uninstall

```sh
schrodinger uninstall
rm ~/.local/bin/schrodinger
```

This removes Studio, the Wine prefix, the downloads and the logs. Your projects in `~/Schrodinger` stay.

## Where things are

| Path | Contents |
| --- | --- |
| `~/Schrodinger` | Your projects. Studio sees this folder as Documents. |
| `~/.local/share/schrodinger` | The Wine build and the prefix with Studio |
| `~/.cache/schrodinger` | Downloaded installers, safe to delete |
| `~/.local/state/schrodinger` | Logs |

The `XDG_DATA_HOME`, `XDG_CACHE_HOME` and `XDG_STATE_HOME` variables are respected.

Next: [sign in and run your first workflow](using.md).

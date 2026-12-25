# Schrodinger

Run **UiPath Studio** on Linux through Wine, the way [Vinegar](https://vinegarhq.org) does it for
Roblox Studio.

UiPath doesn't support Studio on Linux. Schrodinger downloads the official Community installer from
UiPath, sets it up in its own Wine prefix, and fixes the gaps on the Wine side. It never changes
UiPath's files and doesn't include any of them.

> **Early and experimental.** Not affiliated with or endorsed by UiPath.

## Status

Tested with Studio Community 26.0.180 and Wine 11.23 on CachyOS (GNOME, Wayland).

| Part | State |
| --- | --- |
| Installing Studio | Works |
| Studio starts and shows its sign-in window | Works |
| "Sign in" opens your browser | Works |
| Returning from the browser to Studio | The link reaches Studio. A complete sign-in is **not tested yet**. |
| Studio's main window, building and running a workflow | **Not tested yet**, this needs a sign-in |
| Automating Linux apps | Not possible: Studio only sees Windows apps in the same Wine prefix |
| "Windows - Legacy" projects | Don't work: they need .NET Framework parts that Wine Mono doesn't have |
| UiPath's automatic updates | The updater starts, but installing an update is not tested |

Reports are welcome, including failures. Remove account details from logs before you post them.

## Install

You need a 64-bit x86 machine, Wine 11 or newer with 32-bit program support, `xdg-utils`, about
10 GB of free disk space and Go 1.24 or newer to build. `xvfb-run` is optional and keeps setup
windows hidden.

```sh
go install github.com/lebiraja/schrodinger@latest
schrodinger install
schrodinger run
```

`go install` puts the program in `~/go/bin`. If you move it later, run `schrodinger install` again to
update the menu entry.

| Command | What it does |
| --- | --- |
| `schrodinger install` | Downloads and sets up Studio (about 700 MB) |
| `schrodinger run` | Starts Studio |
| `schrodinger assistant` | Starts UiPath Assistant |
| `schrodinger stop` | Closes everything running in the prefix |
| `schrodinger doctor` | Checks your machine and the install |
| `schrodinger uninstall` | Removes Studio and keeps your projects |

Set `SCHRODINGER_WINE` to use a different `wine` program.

## Where things go

| Path | Contents |
| --- | --- |
| `~/Schrodinger` | Your projects. Studio sees this folder as Documents. |
| `~/.local/share/schrodinger` | The Wine prefix with Studio |
| `~/.cache/schrodinger` | Downloaded installers |
| `~/.local/state/schrodinger` | Logs |

Wine normally gives Windows programs your whole disk. Schrodinger removes those links, so Studio sees
only its own drive, `~/Schrodinger` and your font folders. This prevents accidents, but **it is not a
security sandbox**: a program that knows it runs in Wine can still reach your files.

## How it works

1. Creates a Wine prefix and installs Wine Mono, which UiPath's installer needs.
2. Adds a patched `taskschd.dll`. Wine doesn't implement enough of the Windows Task Scheduler, which
   makes the installer fail and undo itself. See [wine/](wine/README.md).
3. Runs UiPath's installer with its telemetry option off. This covers the installer only. Studio has
   its own privacy settings.
4. Adds a menu entry that also receives UiPath's sign-in links from the browser.

## UiPath's terms

You need your own UiPath account, and UiPath's licence applies to Studio. Community has limits on
commercial use. Read [UiPath's legal terms](https://www.uipath.com/legal/trust-and-security/legal-terms) before using it for work.

## Development

```sh
go test ./...   # the launcher, doesn't need Wine
wine/test.sh    # the patched DLLs, needs Wine and its development tools
go build .
```

Neither covers the real install, so also run `schrodinger install` on a clean setup before releasing.

## Licence

[Apache-2.0](LICENSE), except the `wine/` folder, which is
[LGPL-2.1-or-later](wine/COPYING.LIB) like Wine itself.

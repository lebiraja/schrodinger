# Schrodinger's Wine

UiPath Studio needs fixes in parts of Wine that can't be replaced inside a Wine prefix, so
Schrodinger brings its own build: official Wine 11.23 plus the patches in this folder. UiPath's own
files are never changed.

| Patch | What was wrong | What it does |
| --- | --- | --- |
| [0001](patches/0001-taskschd-Store-and-run-task-definitions.patch) | UiPath's installer creates a scheduled task. Wine couldn't store it, so the installer undid everything. | Stores and runs tasks. Triggers such as "at logon" are accepted, but not saved. |
| [0002](patches/0002-taskschd-HACK-Accept-actions-without-a-path.patch) | The installer sets the program path in a way that Wine Mono loses. | Workaround: running a task without a program path counts as success. Schrodinger starts that program, UiPath's update agent, itself. |
| [0003](patches/0003-winex11-Keep-layered-child-windows-inside-their-pare.patch) | Studio's designer panels were missing, in the wrong place, or black. | Puts layered child windows inside their parent's X window, and shows the parent where they're transparent. |
| [0004](patches/0004-win32u-HACK-Let-the-mouse-through-transparent-pixels.patch) | Invisible overlay windows took all mouse clicks. | Lets the mouse through fully transparent pixels, as Windows does. |
| [0005](patches/0005-win32u-Fix-a-heap-overflow-when-loading-fonts-from-a.patch) | Wine wrote past the end of a buffer when a custom font folder was set, which Studio's fonts need. | Uses a buffer that's large enough. |

They were made with AI help and haven't been sent to the Wine project.

## Build and test

You need Docker, about 8 GB of disk space, and up to an hour for the first build.

```sh
wine/build.sh   # writes wine/out/schrodinger-wine-<release>-x86_64.tar.xz
wine/test.sh    # tests the patches in a throwaway prefix
```

`window_test.c` fails on Wine without patches 0003 and 0004.

To try a build with Studio:

```sh
SCHRODINGER_WINE=$PWD/wine/out/schrodinger-wine-11.23-1/bin/wine schrodinger run
```

## Publish a new build

1. Raise `wineRelease` in [wine.go](../wine.go), for example to `11.23-2`.
2. Push a tag with the same number: `wine-11.23-2`. GitHub Actions builds, tests and publishes it.
3. Put the new checksum in `wine.go`, then release Schrodinger itself.

## Licence

These files are derived from or made for [Wine](https://www.winehq.org) and are licensed under the
LGPL, version 2.1 or later. See [COPYING.LIB](COPYING.LIB). Every published build has the Wine source
attached. The rest of the repository is Apache-2.0.

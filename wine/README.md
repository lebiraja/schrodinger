# Patched Wine files

UiPath's installer creates a scheduled task. Wine 11.23 doesn't implement enough of the Task
Scheduler for that, so the installer fails and undoes itself. This folder holds the fix.

| Path | What it is |
| --- | --- |
| `patches/0001` | Lets `taskschd.dll` store and run tasks. Meant to be generally useful. |
| `patches/0002` | A workaround: running a task whose program path is missing counts as success. |
| `dist/` | `taskschd.dll` built from Wine 11.23 with both patches, 32-bit and 64-bit |
| `rebuild.sh` | Downloads the Wine source, applies the patches and rebuilds `dist/` |
| `test.sh` | Tests both DLLs in a throwaway Wine prefix. The tests are in `test/`. |

Why patch 2 is needed: the installer uses a .NET library that sets the program path in a way Wine
Mono doesn't support, so the path gets lost. Schrodinger starts that program (UiPath's update agent)
itself when you open Studio.

Still missing in Wine: tasks with triggers, such as "at logon", are accepted, but the trigger isn't
saved and never fires.

## Rebuild and test

You need Wine 11 with its development tools (`winegcc`, `widl`), `clang`, `lld`, `git` and `patch`.

```sh
wine/rebuild.sh
wine/test.sh
```

A rebuild with the same tools gives the same DLLs, apart from the build time stored in them.

To use your own build, replace the files in `dist/` and run `go build`.

## Licence

These files come from [Wine](https://www.winehq.org) and are licensed under the LGPL, version 2.1 or
later. See [COPYING.LIB](COPYING.LIB). The rest of the repository is Apache-2.0.

# How it works

Schrodinger is one Go program without dependencies, plus a patched Wine build.

```
install.sh ──> schrodinger install ──> Wine build     from this repository's releases
                                  ├──> Wine Mono      from WineHQ
                                  └──> Studio (MSI)   from UiPath
                                            │
browser <── sign-in link ── Studio in its own Wine prefix ──> ~/Schrodinger
   └── com.uipath.robot.oidc: ──> menu entry ──> schrodinger run <link> ──> Studio
```

## The rule

Only the Wine side is fixed. UiPath's files are downloaded from UiPath, never changed, and never
redistributed.

## The install

- Every download has a fixed SHA-256 checksum in the source code. Interrupted downloads continue.
- The Wine prefix gets no `Z:` drive and no links to your home folder. `~/Schrodinger` is Documents,
  and your font folders get drive letters, because WPF crashes on fonts without a Windows path.
- UiPath's MSI runs silently with `TELEMETRY_ENABLED=0`. That covers the installer only. Studio has its
  own privacy settings.

## The Wine build

Studio is a WPF program that puts panels from a second process into its main window. Official Wine
11.23 shows them in the wrong place, or not at all, and sends clicks to invisible windows. The fixes are
in Wine's X11 driver, `win32u` and `wineserver`, and those can't be replaced inside a prefix. So
Schrodinger ships a complete build. [wine/README.md](https://github.com/lebiraja/schrodinger/blob/main/wine/README.md) describes each patch, and
`wine/build.sh` builds it from the official source in Docker.

Three registry settings do the rest: WPF draws without the GPU, Arial gets a substitute if it's
missing, and Wine's own fonts are loaded from a folder with a drive letter.

## Signing in

Studio opens the login page in your normal browser and waits. The browser returns with a
`com.uipath.robot.oidc:` link. The menu entry is registered for it and hands it to the program that
Studio registered in the prefix. Schrodinger doesn't store or log the link.

## Files in this repository

| Path | What it is |
| --- | --- |
| `install.sh` | The one-line installer |
| `main.go`, `install.go` | Commands and the install |
| `wine.go`, `prefix.go` | The Wine build, the prefix and its settings |
| `desktop.go` | Menu entry and sign-in links |
| `download.go`, `packages.go`, `paths.go` | Downloads, package hints and folders |
| `wine/` | Patches, build script and tests for Wine |

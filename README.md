<div align="center">

<img src="logo.svg" width="112" alt="">

# Schrodinger: UiPath Studio on Linux

**Install and run UiPath Studio on Ubuntu, Debian, Fedora or Arch with one command.**

[![test](https://github.com/lebiraja/schrodinger/actions/workflows/test.yml/badge.svg)](https://github.com/lebiraja/schrodinger/actions/workflows/test.yml)
[![release](https://img.shields.io/github/v/release/lebiraja/schrodinger?color=58c9a3)](https://github.com/lebiraja/schrodinger/releases/latest)
[![licence](https://img.shields.io/badge/licence-Apache--2.0-58c9a3)](LICENSE)

[Install](docs/install.md) · [Use](docs/using.md) · [Troubleshooting](docs/troubleshooting.md) · [What's tested](docs/tested.md) · [How it works](docs/how-it-works.md)

</div>

![UiPath Studio on Linux after running a workflow: the designer, and the Output panel with "Hello from Linux! 6 x 7 = 42"](docs/images/studio-run.png)

UiPath Studio only exists for Windows. Schrodinger runs UiPath on Linux through Wine, the way
[Vinegar](https://vinegarhq.org) does it for Roblox Studio. It downloads the official Community
installer from UiPath, sets it up in its own folder, and brings a Wine build with the fixes Studio
needs. UiPath's files are never changed, and none of them are in this repository.

> [!NOTE]
> This is a young, unofficial project. It isn't affiliated with or endorsed by UiPath, and UiPath
> doesn't support Studio on Linux.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/lebiraja/schrodinger/main/install.sh | sh
```

You need a 64-bit x86 machine, glibc 2.36 or newer (Ubuntu 24.04, Debian 12, a current Fedora,
Arch or openSUSE Tumbleweed) and 10 GB of free disk space. You don't need Wine or root. If a system
package is missing, the installer shows the command that adds it.

Then start **UiPath Studio (Schrodinger)** from your app menu, or run `schrodinger run`, click
**Sign in**, and finish in your browser. A free UiPath account is enough.

Prefer to read first? See the [script](install.sh) and the [installation guide](docs/install.md).

## What works

| | |
| --- | --- |
| ✅ | Installing Studio Community, starting it, signing in through your browser, staying signed in |
| ✅ | Creating and opening projects, the designer, activity search, properties, variables |
| ✅ | Building, debugging and running workflows in "Windows" projects |
| ⚠️ | UiPath Assistant opens, but stays on its loading screen |
| ❔ | UI automation of Windows programs, Excel and browser activities, publishing to Orchestrator, and UiPath's automatic updates aren't tested yet |
| ❌ | Automating Linux apps. Studio only sees Windows programs in its own Wine prefix |
| ❌ | "Windows - Legacy" projects. They need .NET Framework parts that Wine doesn't have |

[What's tested](docs/tested.md) has the details, the screenshots and the exact versions.

## Commands

| Command | What it does |
| --- | --- |
| `schrodinger run` | Starts Studio |
| `schrodinger install` | Sets up Studio, or updates an existing setup |
| `schrodinger stop` | Closes everything that runs in the prefix |
| `schrodinger doctor` | Checks your machine and the install |
| `schrodinger uninstall` | Removes Studio and keeps your projects in `~/Schrodinger` |

To update, run the install command again.

## Questions

**Can UiPath Studio run on Linux?** Not officially. With Schrodinger it does: Studio Community starts,
signs in, and builds and runs workflows. See [what's tested](docs/tested.md).

**Do I need a virtual machine or a Windows licence?** No. Studio runs through Wine, and Schrodinger
brings its own Wine build.

**What about UiPath's own Linux robot?** UiPath offers a Linux robot in containers that runs
cross-platform automations. It has no Studio, so you can't design workflows with it. Schrodinger is for
the desktop Studio.

**Can I automate Linux programs with it?** No, only what's inside the Wine prefix: files, data, web
requests and Windows programs.

## UiPath's terms

You use your own UiPath account, and UiPath's licence applies to Studio. The Community edition has
limits on commercial use, so read [UiPath's legal terms](https://www.uipath.com/legal/trust-and-security/legal-terms)
before you use it for work.

## Contributing

Reports from other distributions, desktops and graphics cards help the most, including the ones where
it fails. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Licence

[Apache-2.0](LICENSE), except the `wine/` folder and the Wine builds, which are
[LGPL-2.1-or-later](wine/COPYING.LIB) like Wine itself. UiPath and UiPath Studio are trademarks of
UiPath.

---
title: UiPath Studio on Linux
description: How to install and run UiPath Studio on Ubuntu, Debian, Fedora or Arch Linux with one command, using Wine. No virtual machine and no Windows licence.
---

# UiPath Studio on Linux

**Yes, UiPath Studio can run on Linux.** UiPath doesn't support it, but
[Schrodinger](https://github.com/lebiraja/schrodinger), a free open source project, installs Studio
Community through Wine with one command:

```sh
curl -fsSL https://raw.githubusercontent.com/lebiraja/schrodinger/main/install.sh | sh
```

You don't need a virtual machine, a Windows licence or root.

![UiPath Studio on Linux after running a workflow](images/studio-run.png)

## How to install UiPath Studio on Linux

1. Run the command above. If a system package is missing, it shows you what to install.
2. Start **UiPath Studio (Schrodinger)** from your app menu, or run `schrodinger run`.
3. Click **Sign in** and log in with a free UiPath account in your browser.
4. Create a process, add activities and press F6 to run it.

The [installation guide](install.md) has the requirements and the packages for each distribution.

## What works, and what doesn't

Installing, signing in, designing, debugging and running "Windows" projects work. UiPath Assistant,
"Windows - Legacy" projects and automating Linux apps don't. The [test page](tested.md) lists exact
versions and everything that isn't tested yet.

## Schrodinger, a virtual machine or UiPath's Linux robot?

| | Design workflows | Needs Windows | Automates |
| --- | --- | --- | --- |
| Schrodinger | Yes, desktop Studio | No | Files, data, web requests, Windows programs in Wine |
| Virtual machine | Yes, desktop Studio | Yes | Everything in that Windows |
| [UiPath's Linux robot](https://docs.uipath.com/robot/standalone/2024.10/admin-guide/docker-installation) | No, it only runs them | No | Cross-platform automations in containers |

## More

[Use Studio](using.md) · [Troubleshooting](troubleshooting.md) · [How it works](how-it-works.md) · [Source code](https://github.com/lebiraja/schrodinger)

Schrodinger isn't affiliated with or endorsed by UiPath.

# What's tested

Everything here was really done, on the versions listed. If it isn't listed, assume it's untested.

## Studio

CachyOS (Arch based), GNOME on Wayland through XWayland, NVIDIA and Intel graphics, December 2026.
Studio Community 26.0.180, Schrodinger's Wine 11.23-2.

| Test | Result |
| --- | --- |
| UiPath's installer finishes | ✅ |
| Sign in through the browser with a Google account | ✅ |
| Still signed in after a restart | ✅ |
| Create a project, close it, open it again | ✅ |
| Designer: search 185 activities, add one, type an expression, save | ✅ |
| Debug a workflow | ✅ |
| Run a workflow without the debugger | ✅ |
| Workflow writes a file that shows up in `~/Schrodinger` | ✅ |
| Four cold starts in a row, each with a run: all panels drawn correctly | ✅ |
| UiPath Assistant | ❌ Opens, but stays on its loading screen |
| "Windows - Legacy" projects | ❌ `UiPath.Executor.exe` crashes in Wine Mono |

The test workflow logs two messages and writes a file. The second message was added in the designer on
Linux. This is what the robot wrote:

```
UiPath robot ran on Microsoft Windows NT 10.0.19045.0 at 22:09:16, 6 x 7 = 42
```

![Output panel: "Hello from Linux! 6 x 7 = 42" and "Added in the designer, on Linux"](images/studio-run.png)

![Activity search in the designer](images/activity-search.png)

Account details were painted over in the screenshots.

## Distributions

In clean containers: the package command from the [installation guide](install.md) works, `schrodinger
doctor` finds no problems afterwards, and the Wine build starts Windows programs.

| Distribution | glibc | Result |
| --- | --- | --- |
| Ubuntu 24.04 | 2.39 | ✅ |
| Debian 12 | 2.36 | ✅ |
| Fedora (latest image) | 2.44 | ✅ |
| Arch Linux | 2.44 | ✅ |
| openSUSE Tumbleweed | 2.44 | ⚠️ Works without `xvfb-run`. With it, setup hangs. |

On Ubuntu 24.04, Studio was also installed from scratch, which took 2 min 15 s with the files already
downloaded, and it opened its sign-in window. Signing in and building workflows was only tested on CachyOS.

![Studio's sign-in window in a clean Ubuntu 24.04 container](images/ubuntu-sign-in.png)

## Not tested yet

UI automation of Windows programs, Excel and browser activities, publishing to Orchestrator, UiPath's
automatic updates, several monitors, high-DPI screens, and AMD graphics.

Did you try one of these? [Tell us](https://github.com/lebiraja/schrodinger/issues/new/choose).

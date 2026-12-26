# Troubleshooting

Start with:

```sh
schrodinger doctor
```

It checks your system packages, the Wine build, the install and the menu entry.

## The browser doesn't return to Studio

After signing in, the browser has to open a link that starts with `com.uipath.robot.oidc:`.

- Look for a question such as "Open Schrodinger?" near the address bar, and allow it.
- Start again from Studio's **Sign in** button. Each link works only once, and only while Studio is
  waiting for it.
- Run `schrodinger install`. It registers the link again, for example after you moved the program.
- Browsers installed as a Flatpak or Snap may ask which app to use. Pick Schrodinger.

## "Robot Error", or Studio asks you to sign in again

This happens when Studio was killed while it renewed its login. Sign in again. To close everything
properly, use `schrodinger stop` instead of killing the processes. It can take 10 seconds.

## The install stops or fails

- **"libraries are missing"**: run the command it shows, then the installer again.
- **"an unfinished install is in …"**: run `schrodinger uninstall`, then `schrodinger install`. The
  downloads are fetched again.
- **"Wine doesn't run on this system"**: your distribution is too old, see the
  [requirements](install.md#requirements).
- Anything else: look in `~/.local/state/schrodinger/install.log` and `studio-install.log`.

## Studio is slow to start

The first start sets up a lot. After that, about 10 seconds is normal.

## Text looks wrong

Studio expects Arial. If you don't have it, Schrodinger uses Liberation Sans, Arimo, Noto Sans or
DejaVu Sans. Install one of those, then run `schrodinger install`.

## A window is black, empty or doesn't react

That's a bug in Schrodinger's Wine. Please [report it](https://github.com/lebiraja/schrodinger/issues/new/choose)
with a screenshot. `schrodinger stop` and a new start usually help for the moment.

## Reading the logs

`~/.local/state/schrodinger/run.log` has Wine's messages from the last start. These lines are normal:

- `UiPath.Executor.exe` crashing: it's only used by "Windows - Legacy" projects
- `MESA-EGL` and `pci id for fd` warnings
- `NU3018` or `NU3037` in Studio's Output panel

**Before you post a log**, remove your user name, e-mail address and any `token` or `code` values.

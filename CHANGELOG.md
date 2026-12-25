# Changelog

## 0.1.0

First release. UiPath Studio Community 26.0.180 installs, signs in, and builds and runs workflows on
Linux.

- One-line installer that also updates.
- Own Wine 11.23 build, so Wine doesn't have to be installed. It fixes the designer panels, clicks
  that went to invisible windows, UiPath's installer, and font loading.
- Sign-in through your normal browser.
- Isolated prefix: Studio sees `~/Schrodinger` and your fonts, not the rest of your home folder.
- `doctor` shows the command that installs missing packages on Debian, Fedora, Arch and openSUSE.

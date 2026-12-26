# Security

## Report a vulnerability

Please use [private vulnerability reporting](https://github.com/lebiraja/schrodinger/security/advisories/new)
instead of a public issue. Problems in UiPath's software itself go to
[UiPath](https://www.uipath.com/legal/trust-and-security/security).

Only the latest release gets fixes.

## What Schrodinger does and doesn't protect

- Every download has a SHA-256 checksum that's fixed in the source code. The installer script checks
  the program against the checksum in the same release. Program releases have a build
  attestation. The Wine build 11.23-1 was made on the maintainer's machine and has none.
- It never needs root, and it never sees your UiPath password.
- The sign-in link is passed on as one argument, so it can't add options to the command.
- The Wine prefix hides your home folder, but **it isn't a sandbox**. A Windows program that knows it
  runs in Wine can reach everything your user can.

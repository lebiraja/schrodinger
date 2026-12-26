# Contributing

Thanks for helping. Test reports are as useful as code.

## Report a problem

Use the [issue form](https://github.com/lebiraja/schrodinger/issues/new/choose). Include the output of
`schrodinger doctor` and `schrodinger version`, your distribution, desktop and graphics card.

Please remove your user name, e-mail address and any `token` or `code` values from logs and
screenshots first.

## One rule

Fix the Wine side only. Changes that patch, bypass, redistribute or reverse engineer UiPath's
software won't be accepted, and neither will anything that gets around its licensing. Never commit
UiPath files, installers, Wine prefixes or logs.

## Work on the launcher

You need Go 1.24 or newer. The tests don't need Wine or UiPath.

```sh
go test ./...
go vet ./... && gofmt -l .
go build . && ./schrodinger doctor
```

The unit tests don't cover the real install. If you change it, run `schrodinger install` on a clean
setup and start Studio. To keep your own setup, use another home folder:

```sh
HOME=$(mktemp -d) ./schrodinger install
```

## Work on Wine

See [wine/README.md](wine/README.md). Every patch needs a test in `wine/test/` that fails without it, if
that's possible.

## Pull requests

- Keep them small, one topic each, with a [conventional commit](https://www.conventionalcommits.org) title.
- Say what you tested, and on which distribution.
- Add a line to `CHANGELOG.md` if users will notice the change.
- The `wine/` folder is LGPL-2.1-or-later, the rest is Apache-2.0. By contributing you agree to that.

## Release

1. Move the changes in `CHANGELOG.md` under a new version heading and commit it.
2. Push a tag such as `v0.2.0`. GitHub Actions tests, builds and publishes it.

package main

import (
	"os"
	"path/filepath"
)

// paths holds every location Schrodinger writes to.
type paths struct {
	home     string
	data     string // Wine build and prefix
	cache    string // downloaded installers
	state    string // logs
	share    string // the user's data folder, for the menu entry and icon
	apps     string // .desktop files
	projects string // host folder shown to Studio as "Documents"
}

func newPaths(getenv func(string) string) (paths, error) {
	home := getenv("HOME")
	if home == "" {
		var err error
		if home, err = os.UserHomeDir(); err != nil {
			return paths{}, err
		}
	}
	xdg := func(key, fallback string) string {
		if v := getenv(key); filepath.IsAbs(v) {
			return v
		}
		return filepath.Join(home, fallback)
	}
	share := xdg("XDG_DATA_HOME", ".local/share")
	return paths{
		home:     home,
		data:     filepath.Join(share, "schrodinger"),
		cache:    filepath.Join(xdg("XDG_CACHE_HOME", ".cache"), "schrodinger"),
		state:    filepath.Join(xdg("XDG_STATE_HOME", ".local/state"), "schrodinger"),
		share:    share,
		apps:     filepath.Join(share, "applications"),
		projects: filepath.Join(home, "Schrodinger"),
	}, nil
}

func (p paths) wine() string   { return filepath.Join(p.data, "wine-"+wineRelease) }
func (p paths) prefix() string { return filepath.Join(p.data, "prefix") }
func (p paths) driveC() string { return filepath.Join(p.prefix(), "drive_c") }
func (p paths) icon() string {
	return filepath.Join(p.share, "icons", "hicolor", "scalable", "apps", "schrodinger.svg")
}
func (p paths) staging() string { return filepath.Join(p.driveC(), "schrodinger") }
func (p paths) studioDir() string {
	return filepath.Join(p.driveC(), "Program Files", "UiPath", "Studio")
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// installed reports whether Studio and its bundled activity packages are both present.
// A half-finished install has the executable but no Packages folder.
func (p paths) installed() bool {
	pkgs, err := os.ReadDir(filepath.Join(p.studioDir(), "Packages"))
	return err == nil && len(pkgs) > 0 && exists(filepath.Join(p.studioDir(), "UiPath.Studio.exe"))
}

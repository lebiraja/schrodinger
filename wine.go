package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// wineRelease names Schrodinger's own Wine build: official Wine plus the patches in the wine
// folder. Studio needs fixes in parts of Wine that can't be replaced inside a prefix.
const wineRelease = "11.23-1"

var wineBuild = download{
	name:   "Wine " + wineRelease,
	url:    "https://github.com/lebiraja/schrodinger/releases/download/wine-" + wineRelease + "/schrodinger-wine-" + wineRelease + "-x86_64.tar.xz",
	file:   "schrodinger-wine-" + wineRelease + "-x86_64.tar.xz",
	sha256: "5ebfe6b1b904050678adff4734e95b65f3f0c2f8f0e1ed0345007a43f2ec6159",
	magic:  "\xfd7zXZ\x00",
}

// Libraries that Wine loads from the host. All desktop distributions have packages for them.
var hostLibs = []string{
	"libX11.so.6", "libXext.so.6", "libXrender.so.1", "libXcursor.so.1", "libXrandr.so.2",
	"libXi.so.6", "libXfixes.so.3", "libXcomposite.so.1", "libfreetype.so.6", "libfontconfig.so.1",
	"libgnutls.so.30",
}

func wineBin(p paths) string {
	if v := os.Getenv("SCHRODINGER_WINE"); v != "" {
		return v
	}
	return filepath.Join(p.wine(), "bin", "wine")
}

// wineserverBin finds the wineserver that belongs to wineBin. Mixing versions doesn't work.
func wineserverBin(p paths) string {
	if wine, err := exec.LookPath(wineBin(p)); err == nil {
		if server := filepath.Join(filepath.Dir(wine), "wineserver"); exists(server) {
			return server
		}
	}
	return "wineserver"
}

// ensureWine downloads and unpacks the Wine build unless it's already there.
func ensureWine(ctx context.Context, client *http.Client, p paths, out io.Writer) error {
	if os.Getenv("SCHRODINGER_WINE") == "" && !exists(wineBin(p)) {
		archive, err := fetch(ctx, client, wineBuild, p.cache, out)
		if err != nil {
			return err
		}
		if err := unpackWine(ctx, archive, p); err != nil {
			return fmt.Errorf("unpack Wine: %w", err)
		}
	}
	if msg, err := exec.CommandContext(ctx, wineBin(p), "--version").CombinedOutput(); err != nil {
		return fmt.Errorf("Wine doesn't run on this system (it needs glibc 2.36 or newer): %w\n%s", err, msg)
	}
	return nil
}

// unpackWine only puts the new build in place once it's complete, and then removes older ones.
func unpackWine(ctx context.Context, archive string, p paths) error {
	if err := os.MkdirAll(p.data, 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(p.data, ".wine-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if msg, err := exec.CommandContext(ctx, "tar", "-xJf", archive, "-C", tmp, "--strip-components=1").CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, msg)
	}
	if !exists(filepath.Join(tmp, "bin", "wine")) {
		return errors.New("the archive has no bin/wine")
	}
	if err := os.Chmod(tmp, 0o755); err != nil {
		return err
	}
	if err := stopAll(p); err != nil { // an older Wine may still be running in the prefix
		return err
	}
	old, err := filepath.Glob(filepath.Join(p.data, "wine-*"))
	if err != nil {
		return err
	}
	if err := os.Rename(tmp, p.wine()); err != nil {
		return err
	}
	for _, dir := range old {
		if dir != p.wine() {
			if err := os.RemoveAll(dir); err != nil {
				return err
			}
		}
	}
	return nil
}

// missingLibs lists the host libraries Wine needs that ldconfig doesn't know about.
func missingLibs(ldconfig string) []string {
	var missing []string
	for _, lib := range hostLibs {
		found := false
		for line := range strings.Lines(ldconfig) {
			if name, rest, _ := strings.Cut(strings.TrimSpace(line), " "); name == lib && strings.Contains(rest, "x86-64") {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, lib)
		}
	}
	return missing
}

// ldconfigCache returns the list of installed libraries, or "" if the system doesn't keep one.
func ldconfigCache() string {
	for _, bin := range []string{"ldconfig", "/sbin/ldconfig", "/usr/sbin/ldconfig"} {
		if out, err := exec.Command(bin, "-p").Output(); err == nil {
			return string(out)
		}
	}
	return ""
}

func wineserver(p paths, flag string) error {
	cmd := exec.Command(wineserverBin(p), flag)
	cmd.Env = wineEnv(os.Environ(), p, "")
	return cmd.Run()
}

// stopAll closes the programs in the prefix. They're asked first, so that Studio can save its
// sign-in, and ended after a few seconds.
func stopAll(p paths) error {
	if !exists(p.prefix()) {
		return nil
	}
	// wineserver exits with 1 when nothing is running.
	var exit *exec.ExitError
	if err := wineserver(p, "-k0"); errors.As(err, &exit) {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, wineBin(p), "wineboot", "--end-session")
	cmd.Dir = p.driveC()
	cmd.Env = wineEnv(os.Environ(), p, "")
	_ = cmd.Run() // whatever is left is ended below
	if err := wineserver(p, "-k"); err != nil && !errors.As(err, &exit) {
		return err
	}
	return nil
}

// Studio is a WPF program, and WPF needs these settings to work in Wine.
func wpfSettings(arial string) string {
	reg := "REGEDIT4\n\n" +
		"; With GPU drawing, partly transparent windows turn black.\n" +
		"[HKEY_CURRENT_USER\\Software\\Microsoft\\Avalon.Graphics]\n" +
		"\"DisableHWAcceleration\"=dword:00000001\n" +
		"\n; Wine's own fonts, in a place that has a Windows path.\n" +
		"[HKEY_CURRENT_USER\\Software\\Wine\\Fonts]\n" +
		"\"Path\"=\"U:\\\\fonts\"\n"
	if arial != "" {
		reg += "\n; WPF ends the program if it needs a fallback font and there's no Arial.\n" +
			"[HKEY_CURRENT_USER\\Software\\Wine\\Fonts\\Replacements]\n" +
			"\"Arial\"=\"" + arial + "\"\n"
	}
	return reg
}

// arialSubstitute picks an installed font to stand in for Arial, given fontconfig's list of
// families. It returns "" if Arial itself is there. Tahoma comes with Wine.
func arialSubstitute(families string) string {
	have := map[string]bool{}
	for line := range strings.Lines(families) {
		for name := range strings.SplitSeq(strings.TrimSpace(line), ",") {
			have[name] = true
		}
	}
	if have["Arial"] {
		return ""
	}
	for _, name := range []string{"Liberation Sans", "Arimo", "Noto Sans", "DejaVu Sans"} {
		if have[name] {
			return name
		}
	}
	return "Tahoma"
}

func applySettings(ctx context.Context, p paths, log io.Writer) error {
	families, _ := exec.CommandContext(ctx, "fc-list", ":", "family").Output()
	file := filepath.Join(p.driveC(), "windows", "temp", "schrodinger.reg")
	if err := os.WriteFile(file, []byte(wpfSettings(arialSubstitute(string(families)))), 0o644); err != nil {
		return err
	}
	defer os.Remove(file)
	cmd := hidden(ctx, p, "regedit", "/S", `C:\windows\temp\schrodinger.reg`)
	cmd.Dir = p.driveC()
	cmd.Env = wineEnv(os.Environ(), p, "")
	cmd.Stdout, cmd.Stderr = log, log
	return runStep(p, cmd)
}

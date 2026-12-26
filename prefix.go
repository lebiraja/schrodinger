package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// wineEnv builds the environment for a Wine command. winemenubuilder stays off so Wine
// never adds its own menu entries or takes over file types on the host.
func wineEnv(base []string, p paths, extraOverrides string) []string {
	env := make([]string, 0, len(base)+3)
	for _, kv := range base {
		if k, _, _ := strings.Cut(kv, "="); k == "WINEPREFIX" || k == "WINEDLLOVERRIDES" || k == "WINEARCH" {
			continue
		}
		env = append(env, kv)
	}
	overrides := "winemenubuilder.exe=d"
	if extraOverrides != "" {
		overrides += ";" + extraOverrides
	}
	if os.Getenv("WINEDEBUG") == "" {
		env = append(env, "WINEDEBUG=err+all,fixme-all")
	}
	return append(env, "WINEPREFIX="+p.prefix(), "WINEDLLOVERRIDES="+overrides)
}

// hidden wraps a Wine command in a virtual display when Xvfb is available, so setup
// steps don't flash windows on the desktop.
func hidden(ctx context.Context, p paths, args ...string) *exec.Cmd {
	args = append([]string{wineBin(p)}, args...)
	if x, err := exec.LookPath("xvfb-run"); err == nil {
		args = append([]string{x, "-a"}, args...)
	}
	return exec.CommandContext(ctx, args[0], args[1:]...)
}

func createPrefix(ctx context.Context, p paths, log io.Writer) error {
	if err := os.MkdirAll(p.data, 0o755); err != nil {
		return err
	}
	cmd := hidden(ctx, p, "wineboot", "-i")
	cmd.Env = wineEnv(os.Environ(), p, "mscoree=;mshtml=") // no Mono or Gecko prompts
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("create Wine prefix: %w", err)
	}
	// wineboot is done, so end Wine's services. Waiting for them with -w can take forever, because
	// some of them start again after the virtual display is gone.
	var exit *exec.ExitError
	if err := wineserver(p, "-k"); err != nil && !errors.As(err, &exit) {
		return fmt.Errorf("stop Wine: %w", err)
	}
	if err := isolate(p); err != nil {
		return fmt.Errorf("isolate Wine prefix: %w", err)
	}
	return nil
}

// isolate cuts the links Wine makes from the prefix to the real home folder and to "/".
// Studio only sees its own drive plus the projects folder, which it gets as "Documents".
func isolate(p paths) error {
	users := filepath.Join(p.driveC(), "users")
	err := filepath.WalkDir(users, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink == 0 {
			return nil
		}
		if err := os.Remove(path); err != nil { // removes the link, never its target
			return err
		}
		return os.Mkdir(path, 0o755)
	})
	if err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(p.prefix(), "dosdevices", "z:")); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	if err := os.MkdirAll(p.projects, 0o755); err != nil {
		return err
	}
	docs, err := filepath.Glob(filepath.Join(users, "*", "Documents"))
	if err != nil {
		return err
	}
	for _, dir := range docs {
		if owner := filepath.Base(filepath.Dir(dir)); owner == "Public" || owner == "Default" {
			continue
		}
		if err := os.Remove(dir); err != nil { // fails if it is not empty, on purpose
			return err
		}
		if err := os.Symlink(p.projects, dir); err != nil {
			return err
		}
	}
	return nil
}

// mapFonts gives font folders a drive letter. WPF crashes on any font that Wine knows about
// but that has no Windows path. Wine's own fonts are in u:, see wpfSettings.
func mapFonts(p paths) error {
	for drive, dir := range map[string]string{
		"y:": "/usr/share",
		"x:": filepath.Join(p.home, ".local/share/fonts"),
		"w:": filepath.Join(p.home, ".fonts"),
		"v:": "/usr/local/share/fonts",
		"u:": filepath.Join(p.wine(), "share"),
	} {
		link := filepath.Join(p.prefix(), "dosdevices", drive)
		if err := os.Remove(link); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if !exists(dir) {
			continue
		}
		if err := os.Symlink(dir, link); err != nil {
			return err
		}
	}
	return nil
}

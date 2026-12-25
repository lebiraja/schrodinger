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

	"github.com/lebiraja/schrodinger/wine"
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

func wineBin() string {
	if v := os.Getenv("SCHRODINGER_WINE"); v != "" {
		return v
	}
	return "wine"
}

// hidden wraps a Wine command in a virtual display when Xvfb is available, so setup
// steps don't flash windows on the desktop.
func hidden(ctx context.Context, args ...string) *exec.Cmd {
	args = append([]string{wineBin()}, args...)
	if x, err := exec.LookPath("xvfb-run"); err == nil {
		args = append([]string{x, "-a"}, args...)
	}
	return exec.CommandContext(ctx, args[0], args[1:]...)
}

func wineserver(p paths, flag string) error {
	cmd := exec.Command("wineserver", flag)
	cmd.Env = wineEnv(os.Environ(), p, "")
	return cmd.Run()
}

func createPrefix(ctx context.Context, p paths, log io.Writer) error {
	if err := os.MkdirAll(p.data, 0o755); err != nil {
		return err
	}
	cmd := hidden(ctx, "wineboot", "-i")
	cmd.Env = wineEnv(os.Environ(), p, "mscoree=;mshtml=") // no Mono or Gecko prompts
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("create Wine prefix: %w", err)
	}
	if err := wineserver(p, "-w"); err != nil {
		return fmt.Errorf("wait for Wine: %w", err)
	}
	if err := isolate(p); err != nil {
		return fmt.Errorf("isolate Wine prefix: %w", err)
	}
	if err := mapFonts(p); err != nil {
		return fmt.Errorf("map fonts: %w", err)
	}
	return installPatchedDLLs(p)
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

// mapFonts gives host font folders a drive letter. WPF crashes on any font that Wine
// knows about but that has no Windows path.
func mapFonts(p paths) error {
	for drive, dir := range map[string]string{
		"y:": "/usr/share",
		"x:": filepath.Join(p.home, ".local/share/fonts"),
		"w:": filepath.Join(p.home, ".fonts"),
		"v:": "/usr/local/share/fonts",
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

func installPatchedDLLs(p paths) error {
	for dir, dll := range map[string][]byte{"syswow64": wine.Taskschd32, "system32": wine.Taskschd64} {
		dst := filepath.Join(p.driveC(), "windows", dir, "taskschd.dll")
		// Remove first: in some setups this is a link into the system's Wine.
		if err := os.Remove(dst); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err := os.WriteFile(dst, dll, 0o644); err != nil {
			return err
		}
	}
	return nil
}

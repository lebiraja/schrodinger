package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf16"
)

const installLog = "studio-install.log"

func install(ctx context.Context, p paths, out io.Writer) error {
	installed := p.installed()
	if !installed && exists(p.prefix()) {
		return fmt.Errorf("an unfinished install is in %s\nRemove it with `schrodinger uninstall`, then try again", p.prefix())
	}
	if problems := checkHost(p); len(problems) > 0 {
		return errors.New("this machine isn't ready:\n  - " + strings.Join(problems, "\n  - "))
	}
	if err := os.MkdirAll(p.state, 0o755); err != nil {
		return err
	}
	log, err := os.Create(filepath.Join(p.state, "install.log"))
	if err != nil {
		return err
	}
	defer log.Close()

	client := &http.Client{}
	if installed {
		fmt.Fprintln(out, "Studio is already installed. Bringing its Wine build and settings up to date.")
		if err := ensureWine(ctx, client, p, out); err != nil {
			return err
		}
		if err := finish(ctx, p, log); err != nil {
			return err
		}
		fmt.Fprintln(out, "Done. Start Studio from your app menu or with: schrodinger run")
		return nil
	}

	fmt.Fprintln(out, "[1/4] Downloading Wine, Wine Mono and UiPath Studio (about 800 MB)")
	if err := ensureWine(ctx, client, p, out); err != nil {
		return err
	}
	files := make([]string, 0, 2)
	for _, d := range []download{monoMSI, studioMSI} {
		f, err := fetch(ctx, client, d, p.cache, out)
		if err != nil {
			return err
		}
		files = append(files, f)
	}

	fmt.Fprintln(out, "[2/4] Creating an isolated Wine prefix")
	if err := createPrefix(ctx, p, log); err != nil {
		return err
	}
	if err := os.MkdirAll(p.staging(), 0o755); err != nil {
		return err
	}

	fmt.Fprintln(out, "[3/4] Installing Wine Mono, then UiPath Studio (a few minutes, mostly WebView2)")
	if err := msi(ctx, p, log, files[0], "/qn"); err != nil {
		return fmt.Errorf("install Wine Mono: %w", err)
	}
	// Wine doesn't select a parent feature with its children, so DesktopFeature must be named.
	studioErr := msi(ctx, p, log, files[1],
		"ADDLOCAL=DesktopFeature,Studio,Robot", "TELEMETRY_ENABLED=0", "/qn", "/l*v", `C:\schrodinger\`+installLog)
	if raw, err := os.ReadFile(filepath.Join(p.staging(), installLog)); err == nil {
		_ = os.WriteFile(filepath.Join(p.state, installLog), []byte(decodeUTF16(raw)), 0o644)
	}
	if studioErr != nil || !p.installed() {
		return fmt.Errorf("UiPath's installer did not finish (%v)\nLog: %s", studioErr, filepath.Join(p.state, installLog))
	}
	if err := os.RemoveAll(p.staging()); err != nil {
		return err
	}

	fmt.Fprintln(out, "[4/4] Adding the menu entry and sign-in links")
	if err := finish(ctx, p, log); err != nil {
		return err
	}
	fmt.Fprintf(out, "Done. Start Studio from your app menu or with: schrodinger run\nYour projects are kept in %s\n", p.projects)
	return nil
}

// finish applies everything that a later version of Schrodinger may want to change.
func finish(ctx context.Context, p paths, log io.Writer) error {
	if err := mapFonts(p); err != nil {
		return fmt.Errorf("map fonts: %w", err)
	}
	if err := applySettings(ctx, p, log); err != nil {
		return fmt.Errorf("apply settings: %w", err)
	}
	return installDesktopEntry(p)
}

// msi copies an installer into the prefix, which can't see the host's files, and runs it.
func msi(ctx context.Context, p paths, log io.Writer, file string, args ...string) error {
	name := filepath.Base(file)
	inside := filepath.Join(p.staging(), name)
	if err := copyFile(file, inside); err != nil {
		return err
	}
	defer os.Remove(inside)
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	cmd := hidden(ctx, p, append([]string{"msiexec", "/i", `C:\schrodinger\` + name}, args...)...)
	cmd.Dir = p.staging()
	// Without winedbg, a crash ends the program instead of leaving it hanging in the debugger.
	cmd.Env = wineEnv(os.Environ(), p, "mshtml=;winedbg.exe=d")
	cmd.Stdout, cmd.Stderr = log, log
	return runStep(p, cmd)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}

// decodeUTF16 turns a Windows installer log into UTF-8. Anything else is returned as is.
func decodeUTF16(b []byte) string {
	if len(b) < 2 || b[0] != 0xff || b[1] != 0xfe {
		return string(b)
	}
	u := make([]uint16, 0, len(b)/2)
	for i := 2; i+1 < len(b); i += 2 {
		u = append(u, uint16(b[i])|uint16(b[i+1])<<8)
	}
	return string(utf16.Decode(u))
}

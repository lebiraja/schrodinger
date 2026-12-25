package main

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const (
	desktopFile = "schrodinger.desktop"
	studioExe   = `C:\Program Files\UiPath\Studio\UiPath.Studio.exe`
	assistExe   = `C:\Program Files\UiPath\Studio\UiPathAssistant\UiPath.Assistant.exe`

	updateAgentExe = `C:\Program Files\UiPath\Studio\UiPath.UpdateService.Agent.exe`
)

//go:embed logo.svg
var logo []byte

// Links that UiPath's programs register for themselves. Sign-in returns through the last one.
var schemes = []string{"uipath-studio", "uipath-assistant", "com.uipath.robot.oidc"}

func mimeTypes() []string {
	types := make([]string, len(schemes))
	for i, s := range schemes {
		types[i] = "x-scheme-handler/" + s
	}
	return types
}

func desktopEntry(exe string) string {
	quoted := `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`, `%`, `%%`).Replace(exe) + `"`
	return `[Desktop Entry]
Type=Application
Name=UiPath Studio (Schrodinger)
Comment=Run UiPath Studio on Linux through Wine
Exec=` + quoted + ` run %u
Icon=schrodinger
Terminal=false
Categories=Development;
StartupWMClass=uipath.studio.exe
MimeType=` + strings.Join(mimeTypes(), ";") + `;
`
}

func installDesktopEntry(p paths) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return err
	}
	for _, dir := range []string{p.apps, filepath.Dir(p.icon())} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	if err := os.WriteFile(p.icon(), logo, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(p.apps, desktopFile), []byte(desktopEntry(exe)), 0o644); err != nil {
		return err
	}
	_ = exec.Command("update-desktop-database", p.apps).Run() // optional cache refresh
	for _, s := range mimeTypes() {
		if out, err := exec.Command("xdg-mime", "default", desktopFile, s).CombinedOutput(); err != nil {
			return fmt.Errorf("register %s: %w: %s", s, err, out)
		}
	}
	return nil
}

// target decides what the arguments given to "run" mean: a program to start or a link to open.
func target(args []string) (exe, link string, err error) {
	if len(args) == 0 {
		return studioExe, "", nil
	}
	if len(args) == 1 {
		if args[0] == "assistant" {
			return assistExe, "", nil
		}
		if scheme, _, ok := strings.Cut(args[0], ":"); ok && slices.Contains(schemes, strings.ToLower(scheme)) {
			return "", args[0], nil
		}
	}
	return "", "", fmt.Errorf("don't know how to open %q", strings.Join(args, " "))
}

// linkHandler looks up the program registered for a link. Studio registers the sign-in link
// for the current user only, and Wine's own link opener doesn't look there.
func linkHandler(ctx context.Context, p paths, link string) ([]string, error) {
	scheme, _, _ := strings.Cut(link, ":")
	for _, root := range []string{"HKCU", "HKLM"} {
		cmd := exec.CommandContext(ctx, wineBin(p), "reg", "query", root+`\Software\Classes\`+scheme+`\shell\open\command`, "/ve")
		cmd.Dir = p.driveC()
		cmd.Env = wineEnv(os.Environ(), p, "")
		out, err := cmd.Output()
		if err != nil {
			continue // not registered here
		}
		if args := linkCommand(string(out), link); args != nil {
			return args, nil
		}
	}
	return nil, fmt.Errorf("Studio isn't waiting for a %s link. Start Studio and click Sign in again", scheme)
}

// linkCommand reads the output of "reg query" and puts the link in place of %1. The command is
// split up first, so nothing in the link can add arguments. It returns nil if it can't be used.
func linkCommand(regOutput, link string) []string {
	_, command, _ := strings.Cut(regOutput, "REG_SZ")
	command, _, _ = strings.Cut(command, "\r")
	command, _, _ = strings.Cut(command, "\n")

	var args []string
	var arg strings.Builder
	quoted, started := false, false
	for _, r := range strings.TrimSpace(command) + " " {
		switch {
		case r == '"':
			quoted, started = !quoted, true
		case r == ' ' && !quoted:
			if started {
				args = append(args, arg.String())
			}
			arg.Reset()
			started = false
		default:
			arg.WriteRune(r)
			started = true
		}
	}
	used := false
	for i, a := range args {
		used = used || strings.Contains(a, "%1")
		args[i] = strings.ReplaceAll(a, "%1", link)
	}
	if quoted || !used {
		return nil
	}
	return args
}

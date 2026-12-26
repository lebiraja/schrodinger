// Schrodinger runs UiPath Studio on Linux through Wine.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
)

const docsURL = "https://github.com/lebiraja/schrodinger/blob/main/docs/install.md"

// version is set by the release build.
var version = "dev"

const (
	needFreeGB = 10
	usage      = `Schrodinger runs UiPath Studio on Linux through Wine.

  schrodinger install     download and set up Studio, or update an existing setup
  schrodinger run         start Studio
  schrodinger assistant   start UiPath Assistant
  schrodinger stop        close everything running in the prefix
  schrodinger doctor      check this machine and the install
  schrodinger uninstall   remove Studio (your projects stay)
  schrodinger version     show the version

Set SCHRODINGER_WINE to use a different wine binary.
Not affiliated with or endorsed by UiPath.
`
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := cli(ctx, os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "schrodinger:", err)
		os.Exit(1)
	}
}

func cli(ctx context.Context, args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 {
		args = []string{"help"}
	}
	p, err := newPaths(os.Getenv)
	if err != nil {
		return err
	}
	switch args[0] {
	case "install":
		return install(ctx, p, out)
	case "run":
		return run(ctx, p, args[1:])
	case "assistant":
		return run(ctx, p, []string{"assistant"})
	case "stop":
		return stopAll(p)
	case "doctor":
		return doctor(p, out)
	case "uninstall":
		return uninstall(p, in, out)
	case "version", "--version":
		fmt.Fprintf(out, "schrodinger %s, Wine build %s\n", version, wineRelease)
		return nil
	case "help", "-h", "--help":
		fmt.Fprint(out, usage)
		return nil
	}
	return fmt.Errorf("unknown command %q, see: schrodinger help", args[0])
}

func run(ctx context.Context, p paths, args []string) error {
	if !p.installed() {
		return errors.New("Studio isn't installed yet, run: schrodinger install")
	}
	if os.Getenv("SCHRODINGER_WINE") == "" && !exists(wineBin(p)) {
		return errors.New("Schrodinger was updated and needs a newer Wine build, run: schrodinger install")
	}
	exe, link, err := target(args)
	if err != nil {
		return err
	}
	command := []string{exe}
	if link != "" {
		if command, err = linkHandler(ctx, p, link); err != nil {
			return err
		}
	}
	if err := mapFonts(p); err != nil { // font folders may have appeared since install
		return err
	}
	if err := os.MkdirAll(p.state, 0o755); err != nil {
		return err
	}
	name := "run.log"
	if exe != studioExe { // Studio may be running, so leave its log alone
		name = "run-other.log"
	}
	log, err := os.OpenFile(filepath.Join(p.state, name), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer log.Close()
	if exe == studioExe {
		startUpdateAgent(p)
	}
	cmd := exec.CommandContext(ctx, wineBin(p), command...)
	cmd.Dir = p.driveC()
	cmd.Env = wineEnv(os.Environ(), p, "")
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Run(); err != nil && ctx.Err() == nil {
		return fmt.Errorf("Studio stopped: %w\nLog: %s", err, log.Name())
	}
	return nil
}

// startUpdateAgent runs UiPath's own updater. On Windows a scheduled task starts it at
// logon, but Wine doesn't run logon triggers. Studio works without it, so errors are ignored.
func startUpdateAgent(p paths) {
	cmd := exec.Command(wineBin(p), updateAgentExe)
	cmd.Dir = p.driveC()
	cmd.Env = wineEnv(os.Environ(), p, "")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err == nil {
		go func() { _ = cmd.Wait() }()
	}
}

func checkHost(p paths) []string {
	var problems []string
	for _, tool := range []string{"tar", "xz", "xdg-mime"} {
		if _, err := exec.LookPath(tool); err != nil {
			problems = append(problems, tool+" is missing")
		}
	}
	needPackages := len(problems) > 0
	if cache := ldconfigCache(); cache != "" {
		if missing := missingLibs(cache); len(missing) > 0 {
			problems = append(problems, "libraries are missing: "+strings.Join(missing, ", "))
			needPackages = true
		}
	}
	if needPackages {
		osRelease, _ := os.ReadFile("/etc/os-release")
		if command := packageCommand(string(osRelease)); command != "" {
			problems = append(problems, "install what's missing with:\n      "+command)
		} else {
			problems = append(problems, "see which packages you need: "+docsURL+"#requirements")
		}
	}
	if !exists(p.prefix()) {
		var fs syscall.Statfs_t
		if err := syscall.Statfs(p.home, &fs); err == nil {
			if free := fs.Bavail * uint64(fs.Bsize) >> 30; free < needFreeGB {
				problems = append(problems, fmt.Sprintf("%d GB of free disk space is needed, found %d GB", needFreeGB, free))
			}
		}
	}
	return problems
}

func doctor(p paths, out io.Writer) error {
	problems := checkHost(p)
	if _, err := exec.LookPath("xvfb-run"); err != nil {
		fmt.Fprintln(out, "note: xvfb-run is missing, so windows may flash up during install")
	}
	switch {
	case p.installed():
		fmt.Fprintln(out, "ok: Studio is installed in", p.prefix())
		if os.Getenv("SCHRODINGER_WINE") == "" && !exists(wineBin(p)) {
			problems = append(problems, "the Wine build is missing. Run: schrodinger install")
		}
		if !exists(filepath.Join(p.apps, desktopFile)) {
			problems = append(problems, "the menu entry is missing, so sign-in can't return to Studio. Run: schrodinger install")
		}
	case exists(p.prefix()):
		problems = append(problems, "the install is unfinished. Run: schrodinger uninstall, then schrodinger install")
	default:
		fmt.Fprintln(out, "Studio isn't installed yet")
	}
	for _, s := range problems {
		fmt.Fprintln(out, "problem:", s)
	}
	if len(problems) > 0 {
		return fmt.Errorf("%d problem(s) found", len(problems))
	}
	fmt.Fprintln(out, "ok: this machine is ready")
	return nil
}

func uninstall(p paths, in io.Reader, out io.Writer) error {
	fmt.Fprintf(out, "This deletes Studio, its settings and downloads:\n  %s\n  %s\n  %s\nProjects in %s are kept.\nType yes to continue: ",
		p.data, p.cache, p.state, p.projects)
	answer, _ := bufio.NewReader(in).ReadString('\n')
	if strings.TrimSpace(answer) != "yes" {
		return errors.New("nothing was deleted")
	}
	if err := stopAll(p); err != nil {
		return err
	}
	// RemoveAll deletes links, not what they point to, so the projects folder is safe.
	for _, dir := range []string{p.data, p.cache, p.state} {
		if err := os.RemoveAll(dir); err != nil {
			return err
		}
	}
	for _, file := range []string{filepath.Join(p.apps, desktopFile), p.icon()} {
		if err := os.Remove(file); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	fmt.Fprintln(out, "Removed.")
	return nil
}

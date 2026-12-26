package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func testPaths(t *testing.T) paths {
	t.Helper()
	home := t.TempDir()
	p, err := newPaths(func(k string) string {
		if k == "HOME" {
			return home
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func link(t *testing.T, target, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
}

// fakePrefix mimics a fresh Wine prefix, including its links into the real home folder.
func fakePrefix(t *testing.T, p paths) (precious string) {
	t.Helper()
	precious = filepath.Join(p.home, "Documents", "thesis.txt")
	write(t, precious, "keep me")
	user := filepath.Join(p.driveC(), "users", "lebi")
	link(t, filepath.Join(p.home, "Documents"), filepath.Join(user, "Documents"))
	link(t, filepath.Join(p.home, "Documents"), filepath.Join(user, "AppData", "Roaming", "Templates"))
	link(t, "/", filepath.Join(p.prefix(), "dosdevices", "z:"))
	return precious
}

func TestIsolateCutsHostLinksAndKeepsHostFiles(t *testing.T) {
	p := testPaths(t)
	precious := fakePrefix(t, p)
	if err := isolate(p); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(precious); err != nil || string(b) != "keep me" {
		t.Fatalf("host file was touched: %q, %v", b, err)
	}
	user := filepath.Join(p.driveC(), "users", "lebi")
	if got, _ := os.Readlink(filepath.Join(user, "Documents")); got != p.projects {
		t.Errorf("Documents points to %q, want %q", got, p.projects)
	}
	if fi, err := os.Lstat(filepath.Join(user, "AppData", "Roaming", "Templates")); err != nil || !fi.Mode().IsDir() {
		t.Errorf("nested link was not replaced by a folder: %v, %v", fi, err)
	}
	if _, err := os.Lstat(filepath.Join(p.prefix(), "dosdevices", "z:")); !os.IsNotExist(err) {
		t.Error("drive z: still exposes the whole disk")
	}
}

func TestUninstall(t *testing.T) {
	t.Setenv("PATH", t.TempDir()+":"+os.Getenv("PATH"))
	for _, tc := range []struct {
		answer  string
		removed bool
	}{{"yes\n", true}, {"no\n", false}, {"\n", false}, {"", false}} {
		p := testPaths(t)
		precious := fakePrefix(t, p)
		if err := isolate(p); err != nil {
			t.Fatal(err)
		}
		project := filepath.Join(p.projects, "Bot", "Main.xaml")
		write(t, project, "work")
		write(t, p.icon(), "<svg/>")
		// A stub wineserver keeps the test independent of an installed Wine.
		stub := filepath.Join(t.TempDir(), "wineserver")
		if err := os.WriteFile(stub, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", filepath.Dir(stub)+":"+os.Getenv("PATH"))

		err := uninstall(p, strings.NewReader(tc.answer), io.Discard)
		if (err == nil) != tc.removed || exists(p.data) == tc.removed {
			t.Errorf("answer %q: err=%v, data still there=%v", tc.answer, err, exists(p.data))
		}
		if exists(p.icon()) == tc.removed {
			t.Errorf("answer %q: icon still there=%v", tc.answer, !tc.removed)
		}
		if !exists(project) || !exists(precious) {
			t.Fatalf("answer %q deleted user files", tc.answer)
		}
	}
}

func TestMapFontsSkipsMissingAndRepeats(t *testing.T) {
	p := testPaths(t)
	t.Setenv("SCHRODINGER_WINE", "")
	write(t, filepath.Join(p.wine(), "share/fonts/tahoma.ttf"), "tahoma")
	fonts := filepath.Join(p.home, ".local/share/fonts")
	write(t, filepath.Join(fonts, "a.ttf"), "")
	if err := os.MkdirAll(filepath.Join(p.prefix(), "dosdevices"), 0o755); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := mapFonts(p); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := os.Readlink(filepath.Join(p.prefix(), "dosdevices", "x:")); got != fonts {
		t.Errorf("x: points to %q", got)
	}
	if !exists(filepath.Join(p.prefix(), "dosdevices", "u:", "fonts", "tahoma.ttf")) {
		t.Error("Wine's own fonts have no Windows path")
	}
	if _, err := os.Lstat(filepath.Join(p.prefix(), "dosdevices", "w:")); !os.IsNotExist(err) {
		t.Error("w: was mapped although ~/.fonts does not exist")
	}
}

func TestInstalledNeedsPackages(t *testing.T) {
	p := testPaths(t)
	write(t, filepath.Join(p.studioDir(), "UiPath.Studio.exe"), "")
	if p.installed() {
		t.Error("a half-finished install counts as installed")
	}
	write(t, filepath.Join(p.studioDir(), "Packages", "a.nupkg"), "")
	if !p.installed() {
		t.Error("a complete install is not recognised")
	}
}

func TestFetch(t *testing.T) {
	good := oleMagic + "payload"
	sum := sha256.Sum256([]byte(good))
	hash := hex.EncodeToString(sum[:])
	for name, tc := range map[string]struct {
		body, sha string
		status    int
		wantErr   string
	}{
		"good":         {good, hash, 200, ""},
		"no checksum":  {good, "", 200, ""},
		"bad checksum": {good, strings.Repeat("0", 64), 200, "checksum mismatch"},
		"html page":    {"<html>login</html>", "", 200, "not the expected kind of file"},
		"not found":    {"", "", 404, "404"},
	} {
		t.Run(name, func(t *testing.T) {
			hits := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				hits++
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			dir := t.TempDir()
			d := download{name: "x", url: srv.URL, file: "x.msi", sha256: tc.sha, magic: oleMagic}
			_, err := fetch(context.Background(), srv.Client(), d, dir, io.Discard)
			left, _ := os.ReadDir(dir)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want %q", err, tc.wantErr)
				}
				if len(left) != 0 {
					t.Errorf("a rejected download left %v behind", left)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := fetch(context.Background(), srv.Client(), d, dir, io.Discard); err != nil || hits != 1 {
				t.Errorf("finished download was not reused: hits=%d err=%v", hits, err)
			}
		})
	}
}

func TestFetchRecovers(t *testing.T) {
	stallTimeout, retryDelay = 100*time.Millisecond, time.Millisecond
	t.Cleanup(func() { stallTimeout, retryDelay = 30*time.Second, 3*time.Second })
	body := oleMagic + strings.Repeat("x", 5000)

	for _, tc := range []struct {
		name     string
		changed  bool // the file on the server is replaced after the first request
		failures int
		want     []string // Range header of every request
		ok       bool
	}{
		{"stall then resume", false, 1, []string{"", "bytes=1000-"}, true},
		{"file replaced meanwhile", true, 1, []string{"", "bytes=1000-"}, true},
		{"gives up", false, 99, []string{"", "bytes=1000-", "bytes=1000-", "bytes=1000-", "bytes=1000-"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var ranges []string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				ranges = append(ranges, r.Header.Get("Range"))
				n := len(ranges)
				mu.Unlock()
				tag, content := `"v1"`, body
				if tc.changed && n > 1 {
					tag, content = `"v2"`, oleMagic+strings.Repeat("y", 7000)
				}
				w.Header().Set("ETag", tag)
				if n <= tc.failures {
					if n == 1 {
						w.Header().Set("Content-Length", strconv.Itoa(len(content)))
						_, _ = io.WriteString(w, content[:1000])
						w.(http.Flusher).Flush()
					}
					<-r.Context().Done() // the connection goes silent
					return
				}
				http.ServeContent(w, r, "", time.Time{}, strings.NewReader(content))
			}))
			defer srv.Close()

			dir := t.TempDir()
			file, err := fetch(context.Background(), srv.Client(), download{name: "x", url: srv.URL, file: "x.msi", magic: oleMagic}, dir, io.Discard)
			if (err == nil) != tc.ok {
				t.Fatalf("err = %v", err)
			}
			mu.Lock()
			defer mu.Unlock()
			if !slices.Equal(ranges, tc.want) {
				t.Errorf("ranges = %q, want %q", ranges, tc.want)
			}
			if !tc.ok {
				if left, _ := os.ReadDir(dir); len(left) != 0 {
					t.Errorf("left behind: %v", left)
				}
				return
			}
			want := body
			if tc.changed {
				want = oleMagic + strings.Repeat("y", 7000)
			}
			if got, _ := os.ReadFile(file); string(got) != want {
				t.Errorf("got %d bytes, want %d: old and new data may be mixed", len(got), len(want))
			}
		})
	}
}

func TestVersionTag(t *testing.T) {
	const date = "Thu, 13 Nov 2025 13:39:09 GMT"
	for etag, want := range map[string]string{`"abc"`: `"abc"`, `W/"abc"`: date, "0x8DE22BA063F2BEE": date, "": date} {
		h := http.Header{}
		h.Set("ETag", etag)
		h.Set("Last-Modified", date)
		if got := versionTag(h); got != want {
			t.Errorf("versionTag(%q) = %q, want %q", etag, got, want)
		}
	}
}

func TestTarget(t *testing.T) {
	const signIn = "com.uipath.robot.oidc://oauthredirect?code=1&state=2"
	for _, tc := range []struct {
		args      []string
		exe, link string
	}{
		{nil, studioExe, ""},
		{[]string{"assistant"}, assistExe, ""},
		{[]string{"uipath-studio://auth?code=1"}, "", "uipath-studio://auth?code=1"},
		{[]string{"UiPath-Assistant:x"}, "", "UiPath-Assistant:x"},
		{[]string{signIn}, "", signIn},
	} {
		exe, link, err := target(tc.args)
		if err != nil || exe != tc.exe || link != tc.link {
			t.Errorf("target(%q) = %q, %q, %v", tc.args, exe, link, err)
		}
	}
	for _, bad := range [][]string{{"https://evil.example"}, {"file:///etc/passwd"}, {"--flag"}, {"/unix"}, {"uipath-studio:x", "--extra"}, {""}} {
		if _, _, err := target(bad); err == nil {
			t.Errorf("target(%q) was accepted", bad)
		}
	}
}

func TestLinkCommand(t *testing.T) {
	const link = `com.uipath.robot.oidc://oauthredirect?code=a%20b&x="1"&state=2`
	reg := func(cmd string) string {
		return "\r\nHKEY_CURRENT_USER\\Software\\Classes\\x\\shell\\open\\command\r\n    (Default)    REG_SZ    " + cmd + "\r\n\r\n"
	}
	for _, tc := range []struct {
		out  string
		want []string
	}{
		{reg(`"C:\Program Files\UiPath\Studio\UiPath.Oidc.exe" "Pipe_ROG@me" "%1"`), []string{`C:\Program Files\UiPath\Studio\UiPath.Oidc.exe`, "Pipe_ROG@me", link}},
		{reg(`C:\a.exe %1`), []string{`C:\a.exe`, link}},
		{reg(`"C:\a.exe" "" --link=%1`), []string{`C:\a.exe`, "", "--link=" + link}},
		{reg(`"C:\a.exe"`), nil},     // would drop the link
		{reg(`"C:\a.exe" "%1`), nil}, // unbalanced quotes
		{"reg: Unable to find\r\n", nil},
		{"", nil},
	} {
		if got := linkCommand(tc.out, link); !slices.Equal(got, tc.want) {
			t.Errorf("linkCommand(%q) = %q, want %q", tc.out, got, tc.want)
		}
	}
}

func TestDesktopEntry(t *testing.T) {
	got := desktopEntry(`/home/a b/100%/$x/schrodinger`)
	for _, want := range []string{
		`Exec="/home/a b/100%%/\$x/schrodinger" run %u`,
		"MimeType=x-scheme-handler/uipath-studio;x-scheme-handler/uipath-assistant;x-scheme-handler/com.uipath.robot.oidc;",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestWineEnvReplacesInheritedPrefix(t *testing.T) {
	p := testPaths(t)
	env := wineEnv([]string{"PATH=/bin", "WINEPREFIX=/home/me/.wine", "WINEDLLOVERRIDES=foo=n"}, p, "mshtml=")
	if slices.Contains(env, "WINEPREFIX=/home/me/.wine") || !slices.Contains(env, "WINEPREFIX="+p.prefix()) {
		t.Errorf("another Wine prefix could be used: %q", env)
	}
	if !slices.Contains(env, "WINEDLLOVERRIDES=winemenubuilder.exe=d;mshtml=") || !slices.Contains(env, "PATH=/bin") {
		t.Errorf("env = %q", env)
	}
}

func TestWpfSettings(t *testing.T) {
	reg := wpfSettings("Liberation Sans")
	for _, want := range []string{"REGEDIT4\n", `"DisableHWAcceleration"=dword:00000001`, `"Arial"="Liberation Sans"`, `"Path"="U:\\fonts"`} {
		if !strings.Contains(reg, want) {
			t.Errorf("settings lack %q:\n%s", want, reg)
		}
	}
	if strings.Contains(wpfSettings(""), "Arial") {
		t.Error("a real Arial would be replaced")
	}
}

// Without a stand-in for Arial, Studio ends itself while it opens a project.
func TestArialSubstitute(t *testing.T) {
	for families, want := range map[string]string{
		"Noto Sans\nArial,Arial Black\n":                        "",
		"DejaVu Sans,DejaVu Sans Light\nLiberation Sans\n":      "Liberation Sans",
		"DejaVu Sans,DejaVu Sans Condensed\nArial Unicode MS\n": "DejaVu Sans",
		"": "Tahoma",
	} {
		if got := arialSubstitute(families); got != want {
			t.Errorf("arialSubstitute(%q) = %q, want %q", families, got, want)
		}
	}
}

func TestMissingLibs(t *testing.T) {
	var cache strings.Builder
	cache.WriteString("42 libs found in cache `/etc/ld.so.cache'\n")
	for _, lib := range hostLibs {
		cache.WriteString("\t" + lib + " (libc6,x86-64) => /usr/lib/" + lib + "\n")
	}
	if got := missingLibs(cache.String()); len(got) != 0 {
		t.Errorf("reported as missing: %q", got)
	}
	only32 := strings.ReplaceAll(cache.String(), "libgnutls.so.30 (libc6,x86-64)", "libgnutls.so.30 (libc6)")
	if got := missingLibs(only32); !slices.Equal(got, []string{"libgnutls.so.30"}) {
		t.Errorf("missing = %q, want only the library that's there for 32-bit", got)
	}
}

func wineArchive(t *testing.T, files ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, f := range files {
		write(t, filepath.Join(dir, "build", f), "#!/bin/sh\n")
	}
	archive := filepath.Join(dir, "wine.tar.xz")
	if out, err := exec.Command("tar", "-cJf", archive, "-C", dir, "build").CombinedOutput(); err != nil {
		t.Skipf("tar with xz is needed: %v %s", err, out)
	}
	return archive
}

func TestUnpackWineReplacesOldBuild(t *testing.T) {
	p := testPaths(t)
	old := filepath.Join(p.data, "wine-0.1", "bin", "wine")
	write(t, old, "")

	if err := unpackWine(context.Background(), wineArchive(t, "README"), p); err == nil {
		t.Error("an archive without Wine was accepted")
	}
	if !exists(old) || exists(p.wine()) {
		t.Error("a bad archive changed the installed build")
	}

	if err := unpackWine(context.Background(), wineArchive(t, "bin/wine", "bin/wineserver"), p); err != nil {
		t.Fatal(err)
	}
	if !exists(wineBin(p)) || exists(old) {
		t.Errorf("new build there: %v, old build there: %v", exists(wineBin(p)), exists(old))
	}
	if left, _ := filepath.Glob(filepath.Join(p.data, ".wine-*")); len(left) > 0 {
		t.Errorf("temporary files left behind: %q", left)
	}
}

func TestWineBinaries(t *testing.T) {
	p := testPaths(t)
	t.Setenv("SCHRODINGER_WINE", "")
	if got := wineBin(p); !strings.HasPrefix(got, p.data) {
		t.Errorf("wineBin = %q, want Schrodinger's own build", got)
	}
	dir := t.TempDir()
	for _, name := range []string{"wine", "wineserver"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("SCHRODINGER_WINE", filepath.Join(dir, "wine"))
	if got := wineserverBin(p); got != filepath.Join(dir, "wineserver") {
		t.Errorf("wineserverBin = %q, want the one next to wine", got)
	}
}

// Studio must be asked to close before it's ended, or it can lose its sign-in.
func TestStopAsksBeforeEnding(t *testing.T) {
	p := testPaths(t)
	if err := os.MkdirAll(p.driveC(), 0o755); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	for name, script := range map[string]string{
		"wine":       "echo wine $* >>" + calls,
		"wineserver": "echo wineserver $* >>" + calls + "\n[ $1 != -k0 ] || exit ${NOT_RUNNING:-0}",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("SCHRODINGER_WINE", filepath.Join(dir, "wine"))
	if err := stopAll(p); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(calls)
	if want := "wineserver -k0\nwine wineboot --end-session\nwineserver -k\n"; string(got) != want {
		t.Errorf("calls:\n%swant:\n%s", got, want)
	}

	os.Remove(calls)
	t.Setenv("NOT_RUNNING", "1")
	if err := stopAll(p); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(calls); string(got) != "wineserver -k0\n" {
		t.Errorf("Wine was started just to stop it: %s", got)
	}
}

func TestDecodeUTF16(t *testing.T) {
	if got := decodeUTF16([]byte{0xff, 0xfe, 'O', 0, 'K', 0}); got != "OK" {
		t.Errorf("got %q", got)
	}
	if got := decodeUTF16([]byte("plain")); got != "plain" {
		t.Errorf("got %q", got)
	}
}

func TestCLIHelpAndUnknown(t *testing.T) {
	var out bytes.Buffer
	if err := cli(context.Background(), nil, strings.NewReader(""), &out); err != nil || !strings.Contains(out.String(), "schrodinger install") {
		t.Errorf("help: %v %q", err, out.String())
	}
	if err := cli(context.Background(), []string{"nope"}, strings.NewReader(""), &out); err == nil {
		t.Error("unknown command was accepted")
	}
}

func TestPackageCommand(t *testing.T) {
	for name, tc := range map[string]struct{ osRelease, want string }{
		"debian":   {"PRETTY_NAME=\"Debian GNU/Linux 12\"\nID=debian\n", "sudo apt "},
		"mint":     {"ID=linuxmint\nID_LIKE=\"ubuntu debian\"\n", "sudo apt "},
		"fedora":   {"ID=fedora\n", "sudo dnf "},
		"cachyos":  {"ID=cachyos\nID_LIKE=arch\n", "sudo pacman "},
		"opensuse": {"ID=\"opensuse-tumbleweed\"\nID_LIKE=\"opensuse suse\"\n", "sudo zypper "},
	} {
		if got := packageCommand(tc.osRelease); !strings.HasPrefix(got, tc.want) {
			t.Errorf("%s: got %q, want %q", name, got, tc.want)
		}
	}
	if got := packageCommand("ID=nixos\n"); got != "" {
		t.Errorf("unknown distribution: got %q", got)
	}
}

// Wine left running between setup steps made the install hang on Ubuntu.
func TestRunStepEndsWine(t *testing.T) {
	for _, tt := range []struct{ name, running, want string }{
		{"ends the Wine it started", "1", "-k0\nstep\n-k\n"},
		{"leaves an open Studio alone", "0", "-k0\nstep\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := testPaths(t)
			if err := os.MkdirAll(p.prefix(), 0o755); err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			calls := filepath.Join(dir, "calls")
			script := "#!/bin/sh\necho $1 >>" + calls + "\n[ $1 != -k0 ] || exit " + tt.running + "\n"
			for _, name := range []string{"wine", "wineserver"} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("SCHRODINGER_WINE", filepath.Join(dir, "wine"))
			if err := runStep(p, exec.Command("sh", "-c", "echo step >>"+calls)); err != nil {
				t.Fatal(err)
			}
			if got, _ := os.ReadFile(calls); string(got) != tt.want {
				t.Errorf("calls:\n%swant:\n%s", got, tt.want)
			}
		})
	}
}

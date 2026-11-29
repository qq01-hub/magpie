package proc

import (
	"context"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/testenv"
)

// A CLI is asked its version once per binary: one that fails to run (macOS
// stopping it as malware, #864) isn't started again until it changes, one
// cut off by the timeout is, and an npm CLI's is read from its package
// without running it.
func TestVersionRunsOnce(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell scripts")
	}
	dir := t.TempDir()
	runs := filepath.Join(dir, "runs")
	bin := filepath.Join(dir, "codex")
	write := func(body string) {
		testenv.Program(t, bin, "#!/bin/sh\necho x >> '"+runs+"'\n"+body)
	}
	count := func() int {
		b, _ := os.ReadFile(runs)
		return strings.Count(string(b), "x")
	}
	write("exit 9\n")
	for range 3 {
		if v := Version(bin); v != "" {
			t.Fatalf("a failing CLI said %q", v)
		}
	}
	if n := count(); n != 1 {
		t.Fatalf("a failing CLI was run %d times", n)
	}
	// changed (reinstalled), it is asked again
	write("echo codex-cli 0.161.1\n")
	os.Chtimes(bin, time.Now().Add(time.Minute), time.Now().Add(time.Minute))
	if v := Version(bin); v != "codex-cli 0.161.1" {
		t.Fatalf("got %q", v)
	}
	if n := count(); n != 2 {
		t.Fatalf("run %d times", n)
	}

	// a timeout is asked again
	other := filepath.Join(dir, "slow")
	testenv.Program(t, other, "#!/bin/sh\n")
	old := runVersion
	t.Cleanup(func() { runVersion = old })
	asked := 0
	runVersion = func(string) (string, error) { asked++; return "", context.DeadlineExceeded }
	Version(other)
	Version(other)
	if asked != 2 {
		t.Fatalf("a timed-out CLI was asked %d times", asked)
	}

	// an npm CLI: the package says it, nothing is run
	asked = 0
	pkg := filepath.Join(dir, "lib", "node_modules", "@openai", "codex")
	os.MkdirAll(filepath.Join(pkg, "bin"), 0o755)
	os.WriteFile(filepath.Join(pkg, "package.json"), []byte(`{"name":"@openai/codex","version":"0.162.0"}`), 0o644)
	os.WriteFile(filepath.Join(pkg, "bin", "codex.js"), []byte("#!/usr/bin/env node\n"), 0o755)
	link := filepath.Join(dir, "bin", "codex")
	os.MkdirAll(filepath.Dir(link), 0o755)
	if err := os.Symlink(filepath.Join(pkg, "bin", "codex.js"), link); err != nil {
		t.Fatal(err)
	}
	if v := Version(link); v != "0.162.0" || asked != 0 {
		t.Fatalf("npm CLI: %q, run %d times", v, asked)
	}
}

// npm on Windows installs cline as a cline.cmd shim beside node_modules,
// not a link into it. Its version is read from the package the shim names,
// so Cline isn't started, and so never gets to schedule its own npm install
// -g cline@latest (新v学员 on Discord).
func TestVersionReadsAnNpmShim(t *testing.T) {
	old := runVersion
	t.Cleanup(func() { runVersion = old })
	asked := 0
	runVersion = func(string) (string, error) { asked++; return "", nil }
	for _, c := range []struct{ name, shim, pkg, want string }{
		{"cline.cmd", "@ECHO off\r\nGOTO start\r\n:find_dp0\r\nSET dp0=%~dp0\r\nEXIT /b\r\n:start\r\nSETLOCAL\r\nCALL :find_dp0\r\n\r\nIF EXIST \"%dp0%\\node.exe\" (\r\n  SET \"_prog=%dp0%\\node.exe\"\r\n) ELSE (\r\n  SET \"_prog=node\"\r\n)\r\n\r\nendLocal & goto #_undefined_# 2>NUL || title %COMSPEC% & \"%_prog%\"  \"%dp0%\\node_modules\\cline\\bin\\cline\" %*\r\n", "cline", "3.0.71"},
		{"cline", "#!/bin/sh\nbasedir=$(dirname \"$(echo \"$0\" | sed -e 's,\\\\,/,g')\")\nexec node  \"$basedir/node_modules/cline/bin/cline\" \"$@\"\n", "cline", "3.0.70"},
		{"codex.ps1", "#!/usr/bin/env pwsh\n$basedir=Split-Path $MyInvocation.MyCommand.Definition -Parent\n& \"node$exe\"  \"$basedir/node_modules/@openai/codex/bin/codex.js\" $args\n", "@openai/codex", "0.162.0"},
	} {
		dir := t.TempDir()
		pkg := filepath.Join(dir, "node_modules", filepath.FromSlash(c.pkg))
		os.MkdirAll(pkg, 0o755)
		os.WriteFile(filepath.Join(pkg, "package.json"), []byte(`{"name":"`+c.pkg+`","version":"`+c.want+`"}`), 0o644)
		bin := filepath.Join(dir, c.name)
		os.WriteFile(bin, []byte(c.shim), 0o755)
		if v := Version(bin); v != c.want || asked != 0 {
			t.Fatalf("%s: %q, run %d times", c.name, v, asked)
		}
	}
}

// dshDesktopShimFixture lays out the Windows desktop shim and its GUI target
// in a temporary install, with the CLI package at the desktop app's APPDATA path.
func dshDesktopShimFixture(t *testing.T, packageJSON string) (shim, gui string) {
	t.Helper()
	root := t.TempDir()
	install := filepath.Join(root, "Programs", "DeepSeek Harness")
	shimDir := filepath.Join(install, "resources", "runtime", "cli", "bin")
	if err := os.MkdirAll(shimDir, 0o755); err != nil {
		t.Fatal(err)
	}
	shim = filepath.Join(shimDir, "dsh.cmd")
	body := strings.Join([]string{
		`@echo off`,
		`setlocal DisableDelayedExpansion`,
		`set "ELECTRON_RUN_AS_NODE=1"`,
		`"%~dp0..\..\..\..\DeepSeek Harness.exe" --expose-internals "%~dp0..\..\..\app.asar\dsh\node_modules\@deepseek-ai\dsh-desktop-host\lib\cli.js" %*`,
		`exit /b %errorlevel%`,
	}, "\r\n")
	if err := os.WriteFile(shim, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	gui = filepath.Join(install, "DeepSeek Harness.exe")
	pe := make([]byte, 0x100)
	pe[0], pe[1] = 'M', 'Z'
	binary.LittleEndian.PutUint32(pe[0x3c:], 0x40)
	copy(pe[0x40:], []byte{'P', 'E', 0, 0})
	opt := 0x40 + 4 + 20
	binary.LittleEndian.PutUint16(pe[opt:], 0x20b)
	binary.LittleEndian.PutUint16(pe[opt+68:], peSubsystemGUI)
	if err := os.WriteFile(gui, pe, 0o600); err != nil {
		t.Fatal(err)
	}
	if !guiExe(gui) {
		t.Fatal("test fixture is not a GUI executable")
	}

	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	if packageJSON != "" {
		pkg := filepath.Join(appData, "dsh-tauri", "dependencies", "dsh", "node_modules", "@deepseek-ai", "dsh")
		if err := os.MkdirAll(pkg, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pkg, "package.json"), []byte(packageJSON), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return shim, gui
}

func copyDshDesktopShimAs(t *testing.T, source, name string) string {
	t.Helper()
	b, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(filepath.Dir(source), name)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// A desktop shim's --version starts a GUI application rather than answering.
// Read its installed CLI package without launching that shim, even when the
// package is missing and so its version cannot be learned.
func TestVersionReadsDeepSeekHarnessDesktopShim(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("DeepSeek Harness desktop shim is Windows-only")
	}
	for _, tc := range []struct {
		name, packageJSON, want string
	}{
		{"valid package", `{"name":"@deepseek-ai/dsh","version":"0.2.1-rc.4"}`, "0.2.1-rc.4"},
		{"missing package", "", ""},
		{"wrong package name", `{"name":"@deepseek-ai/other","version":"0.2.1-rc.4"}`, ""},
		{"invalid JSON", `{`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := runVersion
			asked := 0
			runVersion = func(string) (string, error) { asked++; return "unsafe fallback", nil }
			t.Cleanup(func() { runVersion = old })

			shim, _ := dshDesktopShimFixture(t, tc.packageJSON)
			if got := Version(shim); got != tc.want {
				t.Fatalf("Version: %q, want %q", got, tc.want)
			}
			if got := PackageVersion(shim); got != tc.want {
				t.Fatalf("PackageVersion: %q, want %q", got, tc.want)
			}
			if asked != 0 {
				t.Fatalf("ran the desktop shim %d times", asked)
			}
		})
	}
}

// ProbeContext can be called directly without going through Version, so it
// refuses the known desktop shim before CommandContext rewrites .cmd to cmd.exe.
func TestProbeRejectsDeepSeekHarnessDesktopShim(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("DeepSeek Harness desktop shim is Windows-only")
	}
	shim, _ := dshDesktopShimFixture(t, `{"name":"@deepseek-ai/dsh","version":"0.2.1-rc.4"}`)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	cmd := ProbeContext(ctx, shim, "--version")
	if cmd.Err != errAppMain {
		t.Fatalf("ProbeContext command error: %v, want %v", cmd.Err, errAppMain)
	}
}

func TestProbeRejectsDeepSeekHarnessDesktopShimNames(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("DeepSeek Harness desktop shim is Windows-only")
	}
	for _, name := range []string{"dsh.bat", "DSH.CMD"} {
		t.Run(name, func(t *testing.T) {
			shim, _ := dshDesktopShimFixture(t, "")
			shim = copyDshDesktopShimAs(t, shim, name)
			ctx, cancel := context.WithCancel(context.Background())
			t.Cleanup(cancel)
			cmd := ProbeContext(ctx, shim, "--version")
			if cmd.Err != errAppMain {
				t.Fatalf("ProbeContext command error: %v, want %v", cmd.Err, errAppMain)
			}
		})
	}
}

func TestProbeRejectsDeepSeekHarnessDesktopShimFoundOnPath(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("DeepSeek Harness desktop shim is Windows-only")
	}
	shim, _ := dshDesktopShimFixture(t, "")
	shimDir := filepath.Dir(shim)
	t.Setenv("PATH", shimDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	resolved, err := exec.LookPath("dsh")
	if err != nil || !strings.EqualFold(filepath.Clean(resolved), filepath.Clean(shim)) {
		t.Fatalf("PATH resolved dsh to %q, %v; want temporary shim %q", resolved, err, shim)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	cmd := ProbeContext(ctx, "dsh", "--version")
	if cmd.Err != errAppMain {
		t.Fatalf("ProbeContext command error: %v, want %v", cmd.Err, errAppMain)
	}
}

func TestProbeLeavesOrdinaryCLIShimCommandUnset(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("batch shim command is Windows-only")
	}
	shim := filepath.Join(t.TempDir(), "cli.cmd")
	if err := os.WriteFile(shim, []byte("@echo off\r\necho CLI version\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	cmd := ProbeContext(ctx, shim, "--version")
	if cmd.Err != nil {
		t.Fatalf("ordinary CLI shim was refused: %v", cmd.Err)
	}
}

// Similar wording alone does not classify a console shim as the desktop
// shim; ordinary CLI fallbacks stay available.
func TestVersionDoesNotRejectUnrelatedHarnessShim(t *testing.T) {
	old := runVersion
	asked := 0
	runVersion = func(string) (string, error) { asked++; return "console CLI", nil }
	t.Cleanup(func() { runVersion = old })
	shim := filepath.Join(t.TempDir(), "other.cmd")
	if err := os.WriteFile(shim, []byte("@echo off\r\nrem DeepSeek Harness.exe\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := Version(shim); got != "console CLI" || asked != 1 {
		t.Fatalf("Version: %q, run %d times; want console CLI from one fallback", got, asked)
	}
}

// A CLI asked its version is told not to update itself: Cline checks on
// every start, --version too.
func TestVersionRunTellsClineNotToUpdate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell scripts")
	}
	bin := filepath.Join(t.TempDir(), "cline")
	testenv.Program(t, bin, "#!/bin/sh\necho \"cline ${CLINE_NO_AUTO_UPDATE:-updates}\"\n")
	if v := Version(bin); v != "cline 1" {
		t.Fatalf("got %q", v)
	}
}

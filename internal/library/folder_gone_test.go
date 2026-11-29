package library

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/yetone/magpie/internal/agent"
	"github.com/yetone/magpie/internal/appdir"
)

// A skill copy/link or an environment write used to make a disappeared
// agent home before the atomic config writer could refuse it (#4634)
func TestLibraryWritersLeaveGoneAgentFolders(t *testing.T) {
	sandbox(t)
	write(t, filepath.Join(skillDir("example"), "SKILL.md"), "# Example\n")
	for _, c := range []struct {
		name, env, file string
		write           func(string) error
	}{
		{"link", "CLAUDE_CONFIG_DIR", "skills/example/SKILL.md", func(d string) error { return link(filepath.Join(d, "skills/example"), "example") }},
		{"copy-in", "CLAUDE_CONFIG_DIR", "skills/example/SKILL.md", func(d string) error { return copyIn(filepath.Join(d, "skills/example"), "example") }},
		{"copy-tree", "PI_CODING_AGENT_DIR", "skills/example/SKILL.md", func(d string) error { return copyDir(skillDir("example"), filepath.Join(d, "skills/example")) }},
		{"mirror-tree", "PI_CODING_AGENT_DIR", "skills/example/SKILL.md", func(d string) error { return mirrorDir(skillDir("example"), filepath.Join(d, "skills/example")) }},
		{"env", "CLAUDE_CONFIG_DIR", "settings.json", func(d string) error {
			return writeEnv("claude", filepath.Join(d, "settings.json"), map[string]string{"EXAMPLE": "yes"}, nil)
		}},
		{"pi-env", "PI_CODING_AGENT_DIR", "extensions/magpie-env.ts", func(d string) error {
			return writePiEnv(filepath.Join(d, "extensions/magpie-env.ts"), map[string]string{"EXAMPLE": "yes"}, nil)
		}},
		{"pi-copy", "PI_CODING_AGENT_DIR", "extensions/example/SKILL.md", func(d string) error { return piCopyTree(skillDir("example"), filepath.Join(d, "extensions/example")) }},
		{"command-stub", "CLAUDE_CONFIG_DIR", "commands/example.md", func(d string) error {
			_, err := writeIfNot(filepath.Join(d, "commands/example.md"), "# Example\n")
			return err
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			base := t.TempDir()
			parent := filepath.Join(base, "moved-data")
			dir := filepath.Join(parent, "agent")
			t.Setenv(c.env, dir)
			var gone *appdir.GoneError
			if err := c.write(dir); !errors.As(err, &gone) || gone.Var != c.env {
				t.Errorf("writer recreated a gone %s: %v", c.env, err)
			}
			if _, err := os.Stat(parent); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("writer made the deleted parent: %v", err)
			}
			if err := os.Mkdir(parent, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := c.write(dir); err != nil {
				t.Fatal(err)
			}
			if b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(c.file))); err != nil || len(b) == 0 {
				t.Fatalf("first-run agent file was not written: %q, %v", b, err)
			}
		})
	}
}

// Both package install paths must refuse a disappeared configured home
// before the settings writer or an external Pi can create it again
func TestPiPackageInstallLeavesGoneAgentFolders(t *testing.T) {
	for _, cli := range []bool{false, true} {
		name := "settings-only"
		if cli {
			name = "cli"
		}
		t.Run(name, func(t *testing.T) {
			h := sandbox(t)
			parent := filepath.Join(t.TempDir(), "moved-data")
			dir := filepath.Join(parent, "agent")
			t.Setenv("PI_CODING_AGENT_DIR", dir)
			wasPlaces, wasBin, wasRun := piPlaces, piBin, piRun
			t.Cleanup(func() { piPlaces, piBin, piRun = wasPlaces, wasBin, wasRun })
			piPlaces = func() []piPlace {
				return []piPlace{{a: &agent.Agent{ID: "pi", Name: "Pi", Dir: dir}, dir: dir, home: h}}
			}
			piBin = func(piPlace) string {
				if cli {
					return "fake-pi"
				}
				return ""
			}
			runs := 0
			piRun = func(bin, d string, args ...string) (string, error) {
				runs++
				if bin != "fake-pi" || d != dir || len(args) != 2 || args[0] != "install" || args[1] != "npm:example" {
					t.Fatalf("unexpected Pi invocation: %q %q %q", bin, d, args)
				}
				if err := os.MkdirAll(d, 0o755); err != nil {
					return "", err
				}
				return "", os.WriteFile(filepath.Join(d, "settings.json"), []byte(`{"packages":["npm:example"]}`), 0o644)
			}
			var gone *appdir.GoneError
			if _, err := InstallPiPackage("pi", "npm:example"); !errors.As(err, &gone) || gone.Var != "PI_CODING_AGENT_DIR" {
				t.Errorf("install recreated a gone Pi home: %v", err)
			}
			if runs != 0 {
				t.Errorf("Pi ran %d times for a gone home", runs)
			}
			if _, err := os.Stat(parent); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("install made the deleted parent: %v", err)
			}
			if err := os.Mkdir(parent, 0o755); err != nil {
				t.Fatal(err)
			}
			v, err := InstallPiPackage("pi", "npm:example")
			if err != nil {
				t.Fatal(err)
			}
			if v.Pending == cli {
				t.Errorf("pending = %v with CLI %v", v.Pending, cli)
			}
			if p := piSettingsPackages(t, dir); len(p) != 1 || p[0] != "npm:example" {
				t.Errorf("first-run packages = %#v", p)
			}
			if cli {
				failure := errors.New("fake Pi install failed")
				piRun = func(string, string, ...string) (string, error) { return "", failure }
				if _, err := InstallPiPackage("pi", "npm:failed"); !errors.Is(err, failure) {
					t.Errorf("Pi failure was not returned: %v", err)
				}
				if p := piSettingsPackages(t, dir); len(p) != 1 || p[0] != "npm:example" {
					t.Errorf("failed install changed packages: %#v", p)
				}
			}
		})
	}
}

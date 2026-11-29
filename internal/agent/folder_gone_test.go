package agent

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/yetone/magpie/internal/appdir"
	"github.com/yetone/magpie/internal/edit"
)

// Private-file writers make their folder before edit.WriteAtomic gets to
// check it — they must not recreate a moved or deleted agent home (#4634)
func TestPrivateWritersLeaveGoneAgentFolders(t *testing.T) {
	for _, c := range []struct {
		name, env, file string
		write           func(string) error
	}{
		{"cline", "CLINE_DIR", "data/settings/providers.json", func(p string) error {
			return clineWrite(p, "{}", edit.KV{Path: "version", Value: 1})
		}},
		{"dsh", "DSH_HOME", "profiles/web/cordis.patch.yml", dshMakeProfile},
		{"dim", "DIMCODE_HOME", "state.json", func(p string) error { return writeDimState(p, dimState{}) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			base := t.TempDir()
			parent := filepath.Join(base, "moved-data")
			dir := filepath.Join(parent, "agent")
			t.Setenv(c.env, dir)
			path := filepath.Join(dir, filepath.FromSlash(c.file))
			var gone *appdir.GoneError
			if err := c.write(path); !errors.As(err, &gone) || gone.Var != c.env {
				t.Errorf("writer recreated a gone %s: %v", c.env, err)
			}
			if _, err := os.Stat(parent); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("writer made the deleted parent: %v", err)
			}
			// A configured home before the agent's first run is still made
			// when its parent exists, as appdir.Gone has always allowed
			if err := os.Mkdir(parent, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := c.write(path); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(path); err != nil {
				t.Fatalf("first-run config was not written: %v", err)
			}
		})
	}
}

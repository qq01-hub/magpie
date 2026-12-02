package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/yetone/magpie/internal/testenv"
)

// `magpie opencode a/m` wires OpenCode to magpie; `magpie opencode default`
// puts back the model OpenCode was on before (#1900), as the Agents page's
// Disconnect does. DevEco Code, OpenCode's fork with its own folder, the
// same. Each case owns PATH so an installed OpenCode cannot pick its layout
// (#8677), including versions that discover models through magpie's plugin
func TestAgentOpenCodeDefaultPutsBackTheModel(t *testing.T) {
	for _, c := range []struct{ name, id, file, version, provider, small string }{
		{"unknown", "opencode", "opencode/opencode.json", "", "provider", "small_model"},
		{"opencode1", "opencode", "opencode/opencode.json", "1.3.9", "provider", "small_model"},
		{"opencode1-plugin", "opencode", "opencode/opencode.json", "1.4.0", "provider", "small_model"},
		{"opencode2", "opencode", "opencode/opencode.json", "2.0.4", "providers", "agents.title.model"},
		{"opencode2-plugin", "opencode", "opencode/opencode.json", "2.3.2", "providers", "agents.title.model"},
		{"opencode2-legacy", "opencode", "opencode/opencode.json", "2.3.2", "providers", "small_model"},
		{"deveco", "deveco", "deveco/deveco.json", "", "provider", "small_model"},
	} {
		t.Run(c.name, func(t *testing.T) {
			groupsHome(t)
			bin := t.TempDir()
			t.Setenv("PATH", bin)
			if c.version != "" {
				if runtime.GOOS == "windows" {
					t.Skip("OpenCode version fixture is a shell script")
				}
				testenv.Program(t, filepath.Join(bin, "opencode"), "#!/bin/sh\n[ \"$#\" = 1 ] && [ \"$1\" = --version ] || exit 1\nprintf 'opencode v"+c.version+"\\n'\n")
			}
			path := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), c.file)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			own := `{
  "$schema": "https://opencode.ai/config.json",
  "model": "native/glm-5",
  "small_model": "native/glm-5-mini",
  "theme": "dark"
}`
			if c.small == "agents.title.model" {
				own = strings.Replace(own, `"small_model": "native/glm-5-mini"`, `"agents": {"title": {"model": "native/glm-5-mini"}}`, 1)
			}
			if err := os.WriteFile(path, []byte(own), 0o644); err != nil {
				t.Fatal(err)
			}
			read := func() string {
				b, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				return string(b)
			}
			if err := run([]string{c.id, "a/m"}); err != nil {
				t.Fatal(err)
			}
			s := read()
			if gjson.Get(s, "model").String() != "magpie/a/m" || !gjson.Get(s, c.provider+".magpie").Exists() {
				t.Fatalf("not wired:\n%s", s)
			}
			if err := run([]string{c.id, "default"}); err != nil {
				t.Fatal(err)
			}
			s = read()
			if gjson.Get(s, "model").String() != "native/glm-5" || gjson.Get(s, c.small).String() != "native/glm-5-mini" || strings.Contains(s, `"magpie"`) || strings.Contains(s, "baseURL") || gjson.Get(s, "theme").String() != "dark" {
				t.Fatalf("default didn't put back what was there:\n%s", s)
			}
		})
	}
}

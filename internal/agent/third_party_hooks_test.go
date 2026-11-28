package agent

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/proc"
)

const disabledPingIsland = `{
  "hooks": {
    "internal": {
      "entries": {
        "ping-island-openclaw": {
          "enabled": false
        }
      }
    }
  }
}`

// These commands and the event/command/timeout/matcher shape are emitted by
// Orca's Kimi hook service and CodeIsland's installKimiHooks. No hook is run.
const reportedOrcaHook = `if [ -f '/Users/reporter/.orca/agent-hooks/kimi-hook.sh' ] && [ -r '/Users/reporter/.orca/agent-hooks/kimi-hook.sh' ] && [ -x '/Users/reporter/.orca/agent-hooks/kimi-hook.sh' ]; then /bin/sh '/Users/reporter/.orca/agent-hooks/kimi-hook.sh'; else { command -p cat 2>/dev/null || cat; } >/dev/null 2>&1 || :; fi`

func integrationKimiHook(command string) string {
	return "[[hooks]]\nevent = \"PreToolUse\"\ncommand = " + strconv.Quote(command) + "\ntimeout = 10\nmatcher = \".*\"\n\n"
}

func integrationHookHome(t *testing.T, id, config string) (*Agent, func() *Agent) {
	t.Helper()
	home, _ := cindyDetectHome(t)
	for _, key := range []string{"KIMI_CODE_HOME", "KIMI_SHARE_DIR", "OPENCLAW_HOME", "OPENCLAW_STATE_DIR", "OPENCLAW_CONFIG_PATH", "OPENCLAW_PROFILE"} {
		t.Setenv(key, "")
	}
	makeAgent := func() *Agent { return kimi(home) }
	if id == "openclaw" {
		makeAgent = func() *Agent { return openClaw(home) }
	}
	a := makeAgent()
	writeAt(t, a.Path, config)
	writeAt(t, filepath.Join(a.Dir, "skills", "fixture", "SKILL.md"), "fixture")
	writeAt(t, filepath.Join(a.Dir, "logs", "fixture.log"), "fixture")
	proc.Forget()
	t.Cleanup(proc.Forget)
	return a, makeAgent
}

// #5302: known integrations alone passed both the config-file gate and the
// directory fallback, so neither command nor application was needed.
func TestThirdPartyHookOnlyConfigsAreNotAgents(t *testing.T) {
	orca := strings.Repeat(integrationKimiHook(reportedOrcaHook), 7)
	island := strings.Repeat(integrationKimiHook("~/.codeisland/codeisland-bridge --source kimi"), 11)
	for _, tc := range []struct{ name, id, config string }{
		{"Orca seven hooks", "kimi", orca},
		{"CodeIsland eleven hooks", "kimi", island},
		{"both eighteen hooks", "kimi", orca + island},
		{"disabled Ping Island", "openclaw", disabledPingIsland},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, makeAgent := integrationHookHome(t, tc.id, tc.config)
			if a.Detected() || a.configHere() {
				t.Errorf("%s's integration-only config is installation evidence", a.Name)
			}
			// A shared folder cannot pass fallback: exercise the file gate alone.
			a.dirShared = true
			if a.Detected() {
				t.Error("integration-only file passed the config-file gate")
			}
			// Reject the file at pathOwn: it cannot re-enter via the directory.
			a = makeAgent()
			a.pathOwn = func() bool { return false }
			if a.Detected() {
				t.Error("integration-only file re-entered through directory fallback")
			}
			if got := readFile(a.Path); got != tc.config {
				t.Error("detection changed the user's integration config")
			}
		})
	}
}

func TestThirdPartyHookDetectionKeepsIndependentEvidence(t *testing.T) {
	for _, tc := range []struct{ id, config string }{
		{"kimi", integrationKimiHook(reportedOrcaHook)},
		{"openclaw", disabledPingIsland},
	} {
		for _, evidence := range []string{"CLI", "application", "own file"} {
			t.Run(tc.id+"/"+evidence, func(t *testing.T) {
				a, _ := integrationHookHome(t, tc.id, tc.config)
				switch evidence {
				case "CLI":
					bin := filepath.Join(t.TempDir(), exe(a.Bin))
					writeAt(t, bin, "fixture, never executed")
					if err := os.Chmod(bin, 0o755); err != nil {
						t.Fatal(err)
					}
					t.Setenv("PATH", filepath.Dir(bin))
					proc.Forget()
				case "application":
					// sign is the existing application's independent evidence gate.
					a.sign = func() bool { return true }
				case "own file":
					writeAt(t, filepath.Join(a.Dir, "history.jsonl"), "{}")
				}
				if !a.Detected() {
					t.Error("integration config hid independent installation evidence")
				}
			})
		}
	}
}

func TestThirdPartyHookDetectionKeepsUnknownConfigs(t *testing.T) {
	for _, tc := range []struct{ name, id, config string }{
		{"Kimi model", "kimi", "default_model = \"own\"\n" + integrationKimiHook(reportedOrcaHook)},
		{"Kimi user hook", "kimi", integrationKimiHook("~/bin/my-kimi-hook")},
		{"Kimi mixed hooks", "kimi", integrationKimiHook(reportedOrcaHook) + integrationKimiHook("~/bin/my-kimi-hook")},
		{"Kimi not an invocation", "kimi", integrationKimiHook("echo ~/.orca/agent-hooks/kimi-hook.sh")},
		{"Kimi extra command", "kimi", integrationKimiHook("~/.codeisland/codeisland-bridge --source kimi; ~/bin/mine")},
		{"Kimi other source", "kimi", integrationKimiHook("~/.codeisland/codeisland-bridge --source other")},
		{"Kimi unknown hook key", "kimi", integrationKimiHook(reportedOrcaHook) + "own_option = true\n"},
		{"Kimi unknown event", "kimi", strings.Replace(integrationKimiHook(reportedOrcaHook), "PreToolUse", "OwnEvent", 1)},
		{"Kimi malformed", "kimi", "[[hooks]\ncommand = \"~/.orca/agent-hooks/kimi-hook.sh\"\n"},
		{"Kimi empty hooks", "kimi", "hooks = []\n"},
		{"Kimi empty", "kimi", ""},
		{"OpenClaw models", "openclaw", `{"models":{},"hooks":{"internal":{"entries":{"ping-island-openclaw":{"enabled":false}}}}}`},
		{"OpenClaw user hook", "openclaw", `{"hooks":{"internal":{"entries":{"mine":{"enabled":false}}}}}`},
		{"OpenClaw enabled", "openclaw", strings.Replace(disabledPingIsland, "false", "true", 1)},
		{"OpenClaw unknown entry key", "openclaw", strings.Replace(disabledPingIsland, `"enabled": false`, `"enabled": false, "own": true`, 1)},
		{"OpenClaw unknown hooks key", "openclaw", `{"hooks":{"own":true,"internal":{"entries":{"ping-island-openclaw":{"enabled":false}}}}}`},
		{"OpenClaw malformed", "openclaw", disabledPingIsland + "{"},
		{"OpenClaw empty", "openclaw", "{}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, _ := integrationHookHome(t, tc.id, tc.config)
			if !a.Detected() {
				t.Error("unknown or agent-owned config was hidden")
			}
		})
	}
}

func TestThirdPartyHookRecognitionStaysAtOwnConfig(t *testing.T) {
	for _, tc := range []struct{ id, config string }{
		{"kimi", integrationKimiHook(reportedOrcaHook)},
		{"openclaw", disabledPingIsland},
	} {
		t.Run(tc.id, func(t *testing.T) {
			a, _ := integrationHookHome(t, tc.id, tc.config)
			if err := os.Rename(a.Path, filepath.Join(a.Dir, "own-config-backup")); err != nil {
				t.Fatal(err)
			}
			if !a.Detected() {
				t.Error("a different file was hidden because its bytes match an integration")
			}
			writeAt(t, a.Path, tc.config)
			if err := os.Remove(filepath.Join(a.Dir, "own-config-backup")); err != nil {
				t.Fatal(err)
			}
			other := *a
			other.ID = "other-agent"
			if !other.Detected() {
				t.Error("another agent's config was hidden")
			}
			if a.Detected() {
				t.Fatal("integration-only config unexpectedly detected")
			}
			own := "default_model = \"own\"\n" + tc.config
			if tc.id == "openclaw" {
				own = `{"models":{"providers":{}},"hooks":{"internal":{"entries":{"ping-island-openclaw":{"enabled":false}}}}}`
			}
			writeAt(t, a.Path, own)
			if !a.Detected() {
				t.Error("cached integration-only answer hid new agent settings")
			}
			writeAt(t, a.Path, tc.config)
			if a.Detected() {
				t.Error("cached agent settings kept an integration-only config detected")
			}
		})
	}
}

func TestThirdPartyHookKnownInvocations(t *testing.T) {
	for _, command := range []string{
		"~/.orca/agent-hooks/kimi-hook.sh",
		"/bin/sh '/Users/a user/.orca/agent-hooks/kimi-hook.sh'",
		`"/Users/a user/.codeisland/codeisland-bridge" --source kimi`,
		"'/Users/a user/.codeisland/codeisland-bridge' --source kimi",
	} {
		t.Run(command, func(t *testing.T) {
			a, _ := integrationHookHome(t, "kimi", integrationKimiHook(command))
			if a.Detected() {
				t.Error("known integration invocation is installation evidence")
			}
		})
	}
}

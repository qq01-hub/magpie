package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/edit"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

// A new explicit pick retires only the unchanged tune-owned key. The user's
// original value comes back and still blocks the pick until they remove it
func TestCodexCompactSaveRetiresOnlyTuneOwnedLimit(t *testing.T) {
	for _, tc := range []struct {
		name string
		old  tuneStash
		want string
	}{
		{name: "old lower limit", old: tuneStash{Set: "120000"}},
		{name: "restore original", old: tuneStash{Set: "120000", Had: true, Raw: "800000"}, want: "800000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := tuneSandbox(t)
			if err := settings.Save(settings.Settings{AgentCompacts: map[string]settings.AgentCompact{"codex": {At: 900000}}}); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(home, ".codex", "config.toml")
			tuneWrite(t, path, "model_auto_compact_token_limit = 120000\n")
			b, err := json.Marshal(tc.old)
			if err != nil {
				t.Fatal(err)
			}
			stash(map[string]string{tuneKey("codex", TuneCompact, ""): string(b)})
			err = provider.SetAgentCompact("codex", &settings.AgentCompact{At: 400000})
			if tc.want != "" {
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("original limit: %v, want %s conflict", err, tc.want)
				}
				if got := settings.Load().ForAgent("codex").Compact(); got != 900000 {
					t.Fatalf("refused pick persisted %d", got)
				}
			} else if err != nil || settings.Load().ForAgent("codex").Compact() != 400000 {
				t.Fatalf("new pick did not replace old tune limit: %v", err)
			}
			if v, _ := edit.GetTOMLTop(path, codexCompactKey); v != tc.want {
				t.Fatalf("config limit = %q, want %q", v, tc.want)
			}
			if _, ok := tuneStashed("codex", TuneCompact, ""); ok {
				t.Fatal("retired tune key still claims ownership")
			}
		})
	}
}

func TestCodexCompactSaveRefusesUnreadConfig(t *testing.T) {
	home := tuneSandbox(t)
	path := filepath.Join(home, ".codex", "config.toml")
	const bad = "model_auto_compact_token_limit = [\n"
	tuneWrite(t, path, bad)
	if err := provider.SetAgentCompact("codex", &settings.AgentCompact{At: 400000}); err == nil {
		t.Fatal("saved a threshold with Codex's override unknown")
	}
	if got := tuneFile(t, path); got != bad {
		t.Fatalf("unread config changed: %q", got)
	}
	if _, own := settings.Load().AgentCompacts["codex"]; own {
		t.Fatal("refused save persisted a threshold")
	}
}

func TestCodexCompactTakeoverWithOwnLong(t *testing.T) {
	home := tuneSandbox(t)
	if err := provider.SetAgentCompact("codex", &settings.AgentCompact{At: 400000}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".codex", "config.toml")
	tuneWrite(t, path, "model_auto_compact_token_limit = 900000\n")
	if err := TuneTakeOver(home, "codex"); err != nil {
		t.Fatal(err)
	}
	if got := settings.Load().ForAgent("codex").Compact(); got != 400000 {
		t.Fatalf("takeover changed own Long conversations to %d", got)
	}
	if err := TuneUndo(home, "codex", TuneCompact, ""); err != nil {
		t.Fatal(err)
	}
	if v, _ := edit.GetTOMLTop(path, codexCompactKey); v != "900000" {
		t.Fatalf("Undo lost the user's original limit: %q", v)
	}
}

// A model_context_window or model_auto_compact_token_limit in Codex's
// config.toml comes before the window and threshold magpie's catalog gives
// (zgjfjfl on Discord: 128000 there, Long conversations at 544K, and Codex
// compacted every conversation near 128K). Long conversations names each
// one, top-level or in the profile the config picks, and takes them out
// when asked, leaving the rest of the file as it was.
func TestCodexCompactHeldNamedAndTakenOut(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CODEX_HOME", "")
	dir := filepath.Join(home, ".codex")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "config.toml")
	cfg := `model = "magpie/relay/big"
model_provider = "magpie"
model_context_window = 128_000 # from a guide
profile = "work"

[profiles.work]
model_auto_compact_token_limit = 120000
model = "magpie/relay/big"

[profiles.other]
model_context_window = 64000
`
	if err := os.WriteFile(path, []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	got := CodexCompactHeld(home)
	want := []CodexCompactHold{
		{Path: path, Key: "model_context_window", Value: "128000"},
		{Path: path, Key: "model_auto_compact_token_limit", Profile: "work", Value: "120000"},
	}
	if len(got) != len(want) {
		t.Fatalf("held = %+v; want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("held[%d] = %+v; want %+v", i, got[i], want[i])
		}
	}

	if err := DropCodexCompactHolds(home); err != nil {
		t.Fatal(err)
	}
	if h := CodexCompactHeld(home); len(h) != 0 {
		t.Fatalf("after taking them out, held = %+v; want none", h)
	}
	b, _ := os.ReadFile(path)
	out := string(b)
	for _, keep := range []string{`model_provider = "magpie"`, `profile = "work"`, "[profiles.work]", "[profiles.other]", "model_context_window = 64000"} {
		if !strings.Contains(out, keep) {
			t.Fatalf("taking them out lost %q:\n%s", keep, out)
		}
	}
	if strings.Contains(out, "128_000") || strings.Contains(out, "120000") {
		t.Fatalf("still there:\n%s", out)
	}
}

// With none of them, nothing is named, and a config with no file is none.
func TestCodexCompactHeldNone(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CODEX_HOME", "")
	if h := CodexCompactHeld(home); len(h) != 0 {
		t.Fatalf("no config: held = %+v", h)
	}
	if err := DropCodexCompactHolds(home); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, ".codex", "config.toml")); err == nil {
		t.Fatal("taking nothing out wrote a config")
	}
}

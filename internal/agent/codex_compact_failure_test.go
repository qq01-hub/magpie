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

func failCompactSettingsSave(t *testing.T, save func() error) error {
	t.Helper()
	path := settings.Path()
	backup := path + ".review-backup"
	var fault error
	blocked := false
	err := edit.Filtered(func(p string, data []byte) []byte {
		if p == path && !blocked {
			fault = os.Rename(path, backup)
			if fault == nil {
				blocked = true
				fault = os.Mkdir(path, 0o700)
			}
		}
		return data
	}, save)
	if blocked {
		if removeErr := os.Remove(path); removeErr != nil && !os.IsNotExist(removeErr) {
			t.Fatal(removeErr)
		}
		if restoreErr := os.Rename(backup, path); restoreErr != nil {
			t.Fatal(restoreErr)
		}
	}
	if fault != nil || !blocked {
		t.Fatalf("settings write fault was not installed: %v", fault)
	}
	return err
}

func TestCodexCompactSaveForgetsLostOwnership(t *testing.T) {
	for _, initial := range []string{"", "model_auto_compact_token_limit = 900000\n"} {
		t.Run(strings.TrimSpace(initial), func(t *testing.T) {
			home := tuneSandbox(t)
			path := filepath.Join(home, ".codex", "config.toml")
			tuneWrite(t, path, initial)
			b, _ := json.Marshal(tuneStash{Set: "120000"})
			stash(map[string]string{tuneKey("codex", TuneCompact, ""): string(b)})
			err := provider.SetAgentCompact("codex", &settings.AgentCompact{At: 400000})
			if (err != nil) != (initial != "") {
				t.Fatalf("first save: %v", err)
			}
			if _, owned := tuneStashed("codex", TuneCompact, ""); owned {
				t.Error("a removed or changed limit still claims tune ownership")
			}
			tuneWrite(t, path, "model_auto_compact_token_limit = 120000\n")
			if err := provider.SetAgentCompact("codex", &settings.AgentCompact{At: 500000}); err == nil {
				t.Error("saved over the user's later 120000 override")
			}
			if v, _ := edit.GetTOMLTop(path, codexCompactKey); v != "120000" {
				t.Fatalf("the user's later limit was removed: %q", v)
			}
		})
	}
}

func TestCodexCompactSaveRestoresOwnedLimitOnFailure(t *testing.T) {
	for _, percent := range []bool{false, true} {
		name := "tokens"
		if percent {
			name = "percent"
		}
		t.Run(name, func(t *testing.T) {
			home := tuneSandbox(t)
			if err := settings.Save(settings.Settings{AgentCompacts: map[string]settings.AgentCompact{"codex": {At: 900000}}}); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(home, ".codex", "config.toml")
			tuneWrite(t, path, "model_auto_compact_token_limit = 120000\n")
			b, _ := json.Marshal(tuneStash{Set: "120000"})
			stash(map[string]string{tuneKey("codex", TuneCompact, ""): string(b)})
			err := failCompactSettingsSave(t, func() error {
				if percent {
					return provider.SetAgentCompactPct("codex", 65)
				}
				return provider.SetAgentCompact("codex", &settings.AgentCompact{At: 400000})
			})
			if err == nil {
				t.Fatal("settings save unexpectedly succeeded")
			}
			if v, _ := edit.GetTOMLTop(path, codexCompactKey); v != "120000" {
				t.Errorf("failed save removed the effective old limit: %q", v)
			}
			if st, ok := tuneStashed("codex", TuneCompact, ""); !ok || st.Set != "120000" {
				t.Errorf("failed save lost tune ownership: %+v, %v", st, ok)
			}
		})
	}
}

func TestCodexCompactTakeoverFailurePreservesUndo(t *testing.T) {
	home := tuneSandbox(t)
	if err := provider.SetAgentCompact("codex", &settings.AgentCompact{At: 400000}); err != nil {
		t.Fatal(err)
	}
	if err := TuneApply(home, "codex", TuneCompact, "", "300000"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".codex", "config.toml")
	tuneWrite(t, path, "model_auto_compact_token_limit = 200_000\n")
	if err := failCompactSettingsSave(t, func() error { return TuneTakeOver(home, "codex") }); err == nil {
		t.Fatal("takeover unexpectedly succeeded")
	}
	var doc struct {
		Limit int `toml:"model_auto_compact_token_limit"`
	}
	if err := edit.UnmarshalTOML([]byte(tuneFile(t, path)), &doc); err != nil || doc.Limit != 200000 {
		t.Errorf("failed takeover did not restore a numeric limit: %+v, %v", doc, err)
	}
	if err := DropCodexCompactHolds(home); err != nil {
		t.Fatal(err)
	}
	if err := TuneUndo(home, "codex", TuneCompact, ""); err != nil {
		t.Fatal(err)
	}
	if got := settings.Load().ForAgent("codex").Compact(); got != 400000 {
		t.Fatalf("failed takeover lost the previous Undo: %d, want 400000", got)
	}
}

func TestCodexCompactTakeoverRequiresStash(t *testing.T) {
	home := tuneSandbox(t)
	if err := settings.Save(settings.Settings{}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".codex", "config.toml")
	const config = "model_auto_compact_token_limit = 200000\n"
	tuneWrite(t, path, config)
	if err := os.Mkdir(stashPath(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := TuneTakeOver(home, "codex"); err == nil {
		t.Error("takeover succeeded without keeping the user's limit for Undo")
	}
	if got := tuneFile(t, path); got != config {
		t.Fatalf("takeover removed the limit without a stash: %q", got)
	}
}

func TestCodexCompactUndoRetriesAfterProfileConflict(t *testing.T) {
	home := tuneSandbox(t)
	if err := provider.SetAgentCompact("codex", &settings.AgentCompact{At: 400000}); err != nil {
		t.Fatal(err)
	}
	if err := TuneApply(home, "codex", TuneCompact, "", "300000"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".codex", "config.toml")
	tuneWrite(t, path, "profile = \"work\"\n[profiles.work]\nmodel_auto_compact_token_limit = 200000\n")
	if err := TuneUndo(home, "codex", TuneCompact, ""); err == nil {
		t.Fatal("Undo succeeded under a profile override")
	}
	if err := DropCodexCompactHolds(home); err != nil {
		t.Fatal(err)
	}
	if err := TuneUndo(home, "codex", TuneCompact, ""); err != nil {
		t.Fatalf("refused Undo could not be retried: %v", err)
	}
	if got := settings.Load().ForAgent("codex").Compact(); got != 400000 {
		t.Fatalf("retried Undo = %d, want 400000", got)
	}
}

func TestCodexCompactTakeoverRefusesProfileOverride(t *testing.T) {
	for _, own := range []bool{false, true} {
		name := "shared Long conversations"
		if own {
			name = "own Long conversations"
		}
		t.Run(name, func(t *testing.T) {
			home := tuneSandbox(t)
			if err := provider.SetCompactAt(400000); err != nil {
				t.Fatal(err)
			}
			if own {
				if err := provider.SetAgentCompact("codex", &settings.AgentCompact{At: 400000}); err != nil {
					t.Fatal(err)
				}
			}
			path := filepath.Join(home, ".codex", "config.toml")
			tuneWrite(t, path, "model_auto_compact_token_limit = 200000\nprofile = \"work\"\n[profiles.work]\nmodel_auto_compact_token_limit = 150000\n")
			err := TuneTakeOver(home, "codex")
			if err == nil || !strings.Contains(err.Error(), "profiles.work") {
				t.Errorf("takeover did not report the selected profile: %v", err)
			}
			if got := settings.Load().ForAgent("codex").Compact(); got != 400000 {
				t.Errorf("refused takeover changed Long conversations to %d", got)
			}
			if v, _ := edit.GetTOMLTop(path, codexCompactKey); v != "200000" {
				t.Errorf("refused takeover lost the top-level limit: %q", v)
			}
			if _, ok := stashShared()[tuneFileKey]; ok {
				t.Error("refused takeover left an Undo record for an unapplied change")
			}
		})
	}
}

package provider

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/codexcat"
	"github.com/yetone/magpie/internal/settings"
)

// Live account entries must survive parsing and the provider catalog before
// their instructions can reach a relay whose own Codex cache is behind
func TestCodexLiveInstructionsReachRelay(t *testing.T) {
	for _, source := range []struct {
		name         string
		p            Provider
		templateOnly bool
	}{
		{"chatgpt", Provider{ID: "codex", Account: &Account{Agent: "codex"}}, false},
		{"openai", Provider{ID: "openai", Responses: "https://api.openai.com/v1/responses"}, false},
		{"template only", Provider{ID: "codex", Account: &Account{Agent: "codex"}}, true},
	} {
		t.Run(source.name, func(t *testing.T) {
			isolate(t)
			t.Setenv("CODEX_HOME", t.TempDir())
			raw := `{"models":[{"slug":"gpt-6.2-astra","display_name":"Official Astra","visibility":"list","priority":1,"context_window":900000,"shell_type":"shell_command","base_instructions":"live official instructions","model_messages":{"instructions_template":"live official template","collaboration_modes":{"plan":"official plan"}},"supported_reasoning_levels":[{"effort":"low"},{"effort":"high"}]}]}`
			wantInstructions := "live official instructions"
			if source.templateOnly {
				raw = strings.Replace(raw, `"base_instructions":"live official instructions",`, "", 1)
				wantInstructions = "live official template"
			}
			ms := parseCodexModels([]byte(raw))
			if len(ms) != 1 {
				t.Fatalf("parsed models: %+v", ms)
			}
			relay := Provider{ID: "relay", Responses: "https://relay.invalid/v1/responses"}
			shown := []Entry{
				entryFor(source.p, ms[0], settings.Settings{}),
				entryFor(relay, catalog.Model{ID: "gpt-6.2-astra-2026-11-22", Name: "Relay Astra", Context: 64000, Efforts: []string{"low", "high"}}, settings.Settings{}),
			}
			listed := CodexCatalog(shown)
			var got struct {
				Models []map[string]any `json:"models"`
			}
			if err := json.Unmarshal(codexcat.Catalog(listed), &got); err != nil {
				t.Fatal(err)
			}
			if len(got.Models) != 2 {
				t.Fatalf("catalog models: %d", len(got.Models))
			}
			e := got.Models[1]
			if e["base_instructions"] != wantInstructions {
				t.Errorf("relay lost the live account instructions: %.60q", e["base_instructions"])
			}
			wantMessages := map[string]any{"instructions_template": "live official template", "collaboration_modes": map[string]any{"plan": "official plan"}}
			if !reflect.DeepEqual(e["model_messages"], wantMessages) {
				t.Errorf("relay lost live model_messages: %v", e["model_messages"])
			}
			name, _ := e["display_name"].(string)
			if e["slug"] != "relay/gpt-6.2-astra-2026-11-22" || !strings.HasPrefix(name, "Relay Astra") || e["context_window"] != float64(64000) || e["shell_type"] != "unified_exec" {
				t.Errorf("relay metadata changed: slug=%v name=%v window=%v shell=%v", e["slug"], e["display_name"], e["context_window"], e["shell_type"])
			}
			if codexcat.OwnIn(listed)("relay/gpt-6.2-astra-2026-11-22") {
				t.Error("relay became a ChatGPT-owned model")
			}
			writeFile(t, filepath.Join(catalog.CodexHome(), "models_cache.json"), map[string]any{"models": []any{map[string]any{"slug": "gpt-6.2-astra", "base_instructions": "cached official instructions"}}})
			got.Models = nil
			if err := json.Unmarshal(codexcat.Catalog(listed), &got); err != nil {
				t.Fatal(err)
			}
			if e := got.Models[1]; e["base_instructions"] != "cached official instructions" || e["model_messages"] != nil {
				t.Error("live account instructions displaced the local Codex cache")
			}
		})
	}
}

func TestCodexLiveInstructionsKeepSourceBoundary(t *testing.T) {
	for _, source := range []struct {
		name        string
		p           Provider
		rawSlug     string
		description string
		want        string
	}{
		{"relay", Provider{ID: "untrusted", Preset: "openai", Responses: "https://relay.invalid/v1/responses"}, "gpt-unbundled-live", "vendor entry", codexcat.Prompt},
		{"lookalike host", Provider{ID: "untrusted", Responses: "https://api.openai.com.invalid/v1/responses"}, "gpt-unbundled-live", "vendor entry", codexcat.Prompt},
		{"other account", Provider{ID: "copilot", Account: &Account{Agent: "copilot"}}, "gpt-unbundled-live", "vendor entry", codexcat.Prompt},
		{"remote own", Provider{ID: "office", Preset: RemoteMagpiePreset}, "codex/gpt-unbundled-live", "official entry", "source instructions"},
		{"remote generated", Provider{ID: "office", Preset: RemoteMagpiePreset}, "codex/gpt-unbundled-live", "vendor entry via magpie", codexcat.Prompt},
		{"mismatched slug", Provider{ID: "openai", Responses: "https://api.openai.com/v1/responses"}, "different-model", "official entry", codexcat.Prompt},
	} {
		t.Run(source.name, func(t *testing.T) {
			isolate(t)
			t.Setenv("CODEX_HOME", t.TempDir())
			raw, err := json.Marshal(map[string]any{"slug": source.rawSlug, "description": source.description, "base_instructions": "source instructions", "shell_type": "shell_command", "supported_reasoning_levels": []any{}})
			if err != nil {
				t.Fatal(err)
			}
			modelID := "gpt-unbundled-live"
			if source.p.IsRemoteMagpie() {
				modelID = "codex/" + modelID
			}
			shown := []Entry{
				entryFor(source.p, catalog.Model{ID: modelID, Codex: raw}, settings.Settings{}),
				entryFor(Provider{ID: "relay"}, catalog.Model{ID: "gpt-unbundled-live"}, settings.Settings{}),
				{ID: "group/gpt-unbundled-live", Model: "gpt-unbundled-live", Group: "gpt-unbundled-live", Provider: &Provider{}},
				entryFor(Provider{ID: "relay"}, catalog.Model{ID: "unknown-model"}, settings.Settings{}),
			}
			listed := CodexCatalog(shown)
			var got struct {
				Models []map[string]any `json:"models"`
			}
			if err := json.Unmarshal(codexcat.Catalog(listed), &got); err != nil {
				t.Fatal(err)
			}
			if len(got.Models) != 4 {
				t.Fatalf("catalog models: %d", len(got.Models))
			}
			if e := got.Models[1]; e["base_instructions"] != source.want || e["model_messages"] != nil {
				t.Errorf("wrong source instructions: %.60q, messages %v", e["base_instructions"], e["model_messages"])
			}
			for _, e := range got.Models[2:] {
				if e["base_instructions"] != codexcat.Prompt || e["model_messages"] != nil {
					t.Errorf("%v inherited live instructions", e["slug"])
				}
			}
		})
	}
}

func TestCodexLiveEntriesKeepPriorityAndVisibility(t *testing.T) {
	ms := parseCodexModels([]byte(`{"models":[{"slug":"same","display_name":"late","priority":2},{"slug":"same","display_name":"early","priority":0},{"slug":"hidden","visibility":"hide","priority":-1},{"slug":"peer","priority":0},{"display_name":"no slug","priority":-1}]}`))
	var names []string
	for _, m := range ms {
		names = append(names, m.Name)
	}
	if !reflect.DeepEqual(names, []string{"early", "", "late"}) {
		t.Errorf("model order or visibility changed: %v", names)
	}
	if got := parseCodexModels([]byte(`{"models":[{"slug":"valid"},{"slug":false}]}`)); got != nil {
		t.Errorf("malformed list became a partial list: %v", got)
	}
}

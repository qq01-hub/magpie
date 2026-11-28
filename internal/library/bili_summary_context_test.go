package library

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/tidwall/gjson"

	"github.com/yetone/magpie/internal/provider"
)

func biliSummaryContextSandbox(t *testing.T) string {
	t.Helper()
	h := sandbox(t)
	p := filepath.Join(h, "billion-context.json")
	t.Setenv("BILI_CONFIG_FILE", p)
	if err := provider.Save(provider.Provider{
		ID: "summary-fixture", Name: "Summary fixture", Chat: "http://127.0.0.1:1/v1", Key: "fixture-key",
		Models:   []string{"deepseek-v4.1-flash", "unknown-summary-fixture"},
		Contexts: map[string]int{"deepseek-v4.1-flash": 1_000_000},
	}); err != nil {
		t.Fatal(err)
	}
	return p
}

// A summary target needs the same known window as the gateway's model, not
// billion-context's 128K fallback (#8110). An explicit value stays the user's.
func TestBiliSummaryModelKeepsKnownContext(t *testing.T) {
	for _, c := range []struct {
		name, model string
		entry       map[string]any
		recipe      bool
		want        int
		window      bool
	}{
		{name: "new recipe", model: "deepseek-v4.1-flash", want: 1_000_000, window: true},
		{name: "new model", model: "deepseek-v4.1-flash", recipe: true, want: 1_000_000, window: true},
		{name: "existing empty model", model: "deepseek-v4.1-flash", recipe: true, entry: map[string]any{}, want: 1_000_000, window: true},
		{name: "existing model options", model: "deepseek-v4.1-flash", recipe: true, entry: map[string]any{"maxTokens": 8192, "temperature": 0.2}, want: 1_000_000, window: true},
		{name: "explicit window", model: "deepseek-v4.1-flash", recipe: true, entry: map[string]any{"contextWindow": 64000, "maxTokens": 4096}, want: 64000, window: true},
		{name: "explicit zero", model: "deepseek-v4.1-flash", recipe: true, entry: map[string]any{"contextWindow": 0}, window: true},
		{name: "unknown window", model: "unknown-summary-fixture", recipe: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := biliSummaryContextSandbox(t)
			ref := "summary-fixture/" + c.model
			root := map[string]any{"retained": true}
			if c.recipe {
				models := map[string]any{"old-model": map[string]any{"contextWindow": 32000}}
				if c.entry != nil {
					models[ref] = c.entry
				}
				root["providers"] = map[string]any{"magpie": map[string]any{
					"baseUrl": biliGatewayURL(), "api": "openai", "credentialRef": "magpie", "models": models,
				}}
			}
			data, err := json.Marshal(root)
			if err != nil {
				t.Fatal(err)
			}
			write(t, p, string(data))
			on := true
			if _, err := setBiliSettings(p, BiliChange{Model: &ref, Summary: &on}); err != nil {
				t.Fatal(err)
			}
			r := biliJSON(t, p)
			entry := r.Get("providers.magpie.models." + gjson.Escape(ref))
			got := entry.Get("contextWindow")
			if got.Exists() != c.window || got.Int() != int64(c.want) {
				t.Errorf("summary model contextWindow = %s, exists %t; want %d, exists %t", got.Raw, got.Exists(), c.want, c.window)
			}
			for k, want := range c.entry {
				if got := entry.Get(k).Value(); got != want {
					// JSON numbers are float64 when read back.
					if n, ok := want.(int); ok && got == float64(n) {
						continue
					}
					t.Errorf("user model option %s = %v, want %v", k, got, want)
				}
			}
			if !r.Get("retained").Bool() || !r.Get("compress.externalSummary.enabled").Bool() || r.Get("compress.externalSummary.targets.0").String() != "magpie/"+ref {
				t.Errorf("summary target or unrelated setting lost: %s", r.Raw)
			}
			if c.recipe && r.Get("providers.magpie.models.old-model.contextWindow").Int() != 32000 {
				t.Error("another model's window changed")
			}
		})
	}
}

func TestBiliSummarySwitchKeepsOwnRecipeContext(t *testing.T) {
	p := biliSummaryContextSandbox(t)
	write(t, p, `{"providers":{"mine":{"baseUrl":"http://127.0.0.1:1/v1","api":"openai","models":{"summary":{"contextWindow":77777}}}}}`)
	model := "summary-fixture/deepseek-v4.1-flash"
	if _, err := setBiliSettings(p, BiliChange{Model: &model}); err != nil {
		t.Fatal(err)
	}
	target := "mine/summary"
	if _, err := setBiliSettings(p, BiliChange{Target: &target}); err != nil {
		t.Fatal(err)
	}
	r := biliJSON(t, p)
	if r.Get("compress.externalSummary.targets.0").String() != target || r.Get("compress.externalSummary.targets.1").String() != "magpie/"+model {
		t.Errorf("summary fallback targets changed: %s", r.Raw)
	}
	if r.Get("providers.mine.models.summary.contextWindow").Int() != 77777 {
		t.Error("switching targets overwrote the user's recipe")
	}
	if r.Get("providers.magpie.models."+gjson.Escape(model)+".contextWindow").Int() != 1_000_000 {
		t.Error("switching targets lost the gateway model's known window")
	}
}

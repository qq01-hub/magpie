package agent

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/provider"
)

// guojinpeng (#8309): DSH's title provider takes the first thinking level a
// model offers. Alibaba's Token Plan model turns thinking off with
// enable_thinking false, so its route offers off first and asks pi-ai's qwen
// format to send that switch. The old off:null workaround becomes none, while
// hand-set maxTokens and compat survive.
func TestDshTitleOffersAlibabaOffAndKeepsUserValues(t *testing.T) {
	home, dir, web := dshRouteHome(t)
	dshKeyFixture(dir)
	os.MkdirAll(filepath.Dir(catalog.CachePath()), 0o755)
	if err := os.WriteFile(catalog.CachePath(), []byte(`{
	  "alibaba-token-plan-cn": {"models": {
	    "deepseek-v4.1-flash-1017": {
	      "id": "deepseek-v4.1-flash-1017",
	      "name": "DeepSeek V4.1 Flash",
	      "reasoning": true,
	      "reasoning_options": [{"type": "toggle"}, {"type": "effort", "values": ["low", "high", "max"]}],
	      "limit": {"context": 1000000, "output": 64000}
	    }
	  }}
	}`), 0o644); err != nil {
		t.Fatal(err)
	}
	catalog.Reset()
	t.Cleanup(catalog.Reset)
	const id = "bailian/deepseek-v4.1-flash-1017"
	if err := provider.Save(provider.Provider{
		ID: "bailian", Name: "Bailian Token Plan", Key: "k",
		Chat: "http://127.0.0.1:1/v1", Catalog: "alibaba-token-plan-cn", Models: []string{"deepseek-v4.1-flash-1017"},
	}); err != nil {
		t.Fatal(err)
	}
	own := "# Your patch layer for this dsh profile.\n" +
		"- id: llm-pi-ai\n  name: \"@deepseek-ai/dsh-llm-pi-ai\"\n  config:\n    providers:\n" +
		"      magpie:\n        displayName: Magpie\n        apiKeyEnv: " + dshKeyRef + "\n        api: openai-completions\n        baseURL: " + gatewayV1() + "\n        reasoning: high\n        models:\n" +
		"          - id: " + id + "\n            name: stale\n            reasoningEfforts:\n              off: null\n              low: low\n              high: high\n              max: max\n            compat:\n              maxTokensField: max_tokens\n              supportsStore: false\n" +
		"- id: agent-default-model\n  config:\n    provider: magpie\n    model: \"" + id + "\"\n"
	if err := os.WriteFile(web, []byte(own), 0o644); err != nil {
		t.Fatal(err)
	}

	a := dsh(home)
	check := func(round, wantThinking string) dshPiModel {
		t.Helper()
		route, model := dshRouteEntry(t, web, id)
		if route != dshRoute {
			t.Fatalf("%s: model on route %q, want %q", round, route, dshRoute)
		}
		want := dshPiLevels{Off: "none", Low: "low", High: "high", Max: "max"}
		if model.ReasoningEfforts == nil || *model.ReasoningEfforts != want {
			t.Fatalf("%s: reasoningEfforts %+v, want %+v", round, model.ReasoningEfforts, want)
		}
		_, compat := dshRouteCompat(t, web, dshRoute)
		if c := compat[id]; c["maxTokensField"] != "max_tokens" || c["supportsStore"] != false || c["thinkingFormat"] != wantThinking {
			t.Fatalf("%s: the user's compat changed: %v", round, c)
		}

		opts := a.Field("effort").Options(map[string]string{"model": "magpie/" + id})
		got := make([]string, 0, len(opts))
		for _, option := range opts {
			got = append(got, option.Value)
		}
		if want := []string{"off", "low", "high", "max"}; !slices.Equal(got, want) {
			t.Fatalf("%s: DSH thinking levels %v, want %v", round, got, want)
		}
		raw, err := os.ReadFile(web)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), `"off": none`) || !strings.Contains(string(raw), "reasoning: high") {
			t.Fatalf("%s: route lost off or the user's reasoning:\n%s", round, raw)
		}
		return model
	}

	if err := a.Sync(); err != nil {
		t.Fatal(err)
	}
	model := check("first route", "qwen")
	if model.MaxTokens <= 0 {
		t.Fatalf("first route has no maxTokens:\n%s", readFile(web))
	}
	wantMax := "maxTokens: " + strconv.Itoa(model.MaxTokens)
	raw := readFile(web)
	if !strings.Contains(raw, wantMax) {
		t.Fatalf("first route does not name magpie's %s:\n%s", wantMax, raw)
	}
	raw = strings.Replace(raw, wantMax, "maxTokens: 2048", 1)
	raw = strings.Replace(raw, "thinkingFormat: qwen", "thinkingFormat: openai", 1)
	if err := os.WriteFile(web, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	for round := 1; round <= 2; round++ {
		if err := a.Sync(); err != nil {
			t.Fatal(err)
		}
		model = check("after hand-set maxTokens and thinkingFormat, round "+strconv.Itoa(round), "openai")
		if model.MaxTokens != 2048 {
			t.Fatalf("round %d: the user's maxTokens = %d, want 2048", round, model.MaxTokens)
		}
	}
}

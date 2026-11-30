package gui

import (
	"encoding/json"
	"io/fs"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/MoeForge/moejs"
)

// Execute the embedded chart functions without opening a window or a server
func usageChartRuntime(t *testing.T) *moejs.Runtime {
	t.Helper()
	b, err := fs.ReadFile(assets, "assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	app := strings.ReplaceAll(string(b), "\r\n", "\n")
	var parts []string
	for _, name := range []string{"allTokens", "ledSpeed", "ledTTFT", "ledMean", "ledBytes", "ledValue", "ledRankValue", "ledPart", "LED_SHOWN"} {
		line := regexp.MustCompile(`(?m)^const ` + name + ` = [^\n]+`).FindString(app)
		if line == "" {
			t.Fatalf("chart declaration %s missing", name)
		}
		parts = append(parts, line)
	}
	start := strings.Index(app, "function ledCategories(")
	if start < 0 {
		t.Fatal("chart categories missing")
	}
	end := strings.Index(app[start:], "\n}\n")
	if end < 0 {
		t.Fatal("chart categories not closed")
	}
	parts = append(parts, app[start:start+end+2])
	parts = append(parts, `const CSS = { escape: (s) => s.replace(/[^a-zA-Z0-9_-]/g, (c) => "\\" + c) };`)
	rt := moejs.NewRuntime(moejs.Options{})
	p, err := moejs.CompileScript("usage-chart.js", strings.Join(parts, "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rt.RunScript(p); err != nil {
		t.Fatal(err)
	}
	return rt
}

func usageChartJSON(t *testing.T, rt *moejs.Runtime, expression string, out any) {
	t.Helper()
	p, err := moejs.CompileScript("usage-fixture.js", "JSON.stringify("+expression+")")
	if err != nil {
		t.Fatal(err)
	}
	v, err := rt.RunScript(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(v.String()), out); err != nil {
		t.Fatal(err)
	}
}

func TestUsageBrandColors(t *testing.T) {
	rt := usageChartRuntime(t)
	const rows = `[
		{id:"claude",icon:"claude-color",input:10,output:0,cache_read:0,cache_write:0,calls:30},
		{id:"deepseek",icon:"deepseek-color",input:30,output:0,cache_read:0,cache_write:0,calls:20},
		{id:"codex",icon:"codex-color",input:20,output:0,cache_read:0,cache_write:0,calls:10}
	]`
	for _, tt := range []struct {
		metric string
		want   []string
	}{
		{"tokens", []string{"var(--usage-deepseek-color, var(--c1))", "var(--usage-codex-color, var(--c2))", "var(--usage-claude-color, var(--c3))"}},
		{"calls", []string{"var(--usage-claude-color, var(--c1))", "var(--usage-deepseek-color, var(--c2))", "var(--usage-codex-color, var(--c3))"}},
	} {
		t.Run(tt.metric, func(t *testing.T) {
			var got []string
			usageChartJSON(t, rt, `ledCategories({by:{provider:`+rows+`}}, "provider", "`+tt.metric+`").top.map(x=>x.color)`, &got)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ranked brand colours %v, want %v", got, tt.want)
			}
		})
	}
	for _, tt := range []struct {
		split, id, icon, want string
	}{
		{"model", "opus", "claude-color", "var(--usage-, var(--c1))"},
		{"modelAt", "opus", "claude-color", "var(--usage-claude-color, var(--c1))"},
		{"agent", "session-unknown", "future", "var(--usage-local, var(--c1))"},
		{"provider", "future", "future-brand", "var(--usage-future-brand, var(--c1))"},
		{"provider", "unsafe", "../brand", `var(--usage-\.\.\/brand, var(--c1))`},
	} {
		t.Run(tt.split+"/"+tt.id, func(t *testing.T) {
			input, _ := json.Marshal(map[string]any{"by": map[string]any{tt.split: []map[string]any{{"id": tt.id, "icon": tt.icon, "calls": 1}}}})
			var got string
			usageChartJSON(t, rt, `ledCategories(`+string(input)+`, "`+tt.split+`", "calls").top[0].color`, &got)
			if got != tt.want {
				t.Errorf("colour %q, want %q", got, tt.want)
			}
		})
	}
}

// Category totals and individual chart points share the non-token metrics,
// while a point's tokens are already summed in its tokens field
func TestUsageMetricValues(t *testing.T) {
	rt := usageChartRuntime(t)
	const row = `{input:10,output:20,cache_read:30,cache_write:40,tokens:7,tps:12,decode_n:1,timed:2,ttft_ms:100,cost:0.25,calls:3,up_bytes:11,down_bytes:13}`
	var got [][]float64
	usageChartJSON(t, rt, `["tokens","speed","ttft","traffic","cost","calls"].map(m=>[ledValue(m,`+row+`),ledPart(m,`+row+`)])`, &got)
	want := [][]float64{{100, 7}, {12, 12}, {50, 50}, {24, 24}, {0.25, 0.25}, {3, 3}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("category/point values %v, want %v", got, want)
	}
	var empty []float64
	usageChartJSON(t, rt, `["tokens","speed","ttft","traffic","cost","calls"].map(m=>ledPart(m,{}))`, &empty)
	if !reflect.DeepEqual(empty, []float64{0, 0, 0, 0, 0, 0}) {
		t.Errorf("empty chart points %v, want zeros", empty)
	}
	var zero float64
	usageChartJSON(t, rt, `ledPart("tokens",{input:10,output:20,cache_read:30,cache_write:40,tokens:0})`, &zero)
	if zero != 0 {
		t.Errorf("zero-token point fell back to category tokens: %v", zero)
	}
}

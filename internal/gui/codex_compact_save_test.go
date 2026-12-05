package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/agent"
	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/edit"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

// A successful save must reach Codex's effective config, or tell the caller
// which override prevents it (#9079). An apply timestamp proves no ownership
// of the compact limit, while tune's stash identifies its own previous write
func TestCodexCompactSaveWithConfigOverride(t *testing.T) {
	for _, tc := range []struct {
		name, config, stash string
		managed             bool
	}{
		{name: "unclaimed top level", config: "model_auto_compact_token_limit = 900000\n"},
		{name: "active profile", config: "profile = \"work\"\n[profiles.work]\nmodel_auto_compact_token_limit = 900000\n[profiles.other]\nmodel_auto_compact_token_limit = 800000\n"},
		{name: "tune managed", config: "model_auto_compact_token_limit = 900000\n", stash: `{"set":"900000"}`, managed: true},
		{name: "user changed tune value", config: "model_auto_compact_token_limit = 900000\n", stash: `{"set":"700000"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := sandboxHome(t)
			catalog.Reset()
			t.Cleanup(catalog.Reset)
			path := filepath.Join(home, ".codex", "config.toml")
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(tc.config), 0o600); err != nil {
				t.Fatal(err)
			}
			const base = "http://127.0.0.1:1/v1"
			if err := provider.Save(provider.Provider{ID: "fake", Name: "Fake", Key: "k", Chat: base, Models: []string{"m1"}}); err != nil {
				t.Fatal(err)
			}
			if err := catalog.SaveLive("fake", base, []catalog.Model{{ID: "m1", Context: 1000000}}); err != nil {
				t.Fatal(err)
			}
			if err := settings.Save(settings.Settings{AgentCompacts: map[string]settings.AgentCompact{"codex": {At: 900000}}}); err != nil {
				t.Fatal(err)
			}
			a, err := agent.Find("codex")
			if err != nil {
				t.Fatal(err)
			}
			if err := a.Apply("model", "fake/m1"); err != nil {
				t.Fatal(err)
			}
			if tc.stash != "" {
				b, err := json.Marshal(map[string]string{"tune.codex.compact": tc.stash})
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(settings.Dir(), "stash.json"), b, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			changed := catalog.Changed
			catalog.Changed = agent.SyncCatalog
			t.Cleanup(func() { catalog.Changed = changed })
			handler := Handler(nil, nil)
			post := func(route, body string) *httptest.ResponseRecorder {
				t.Helper()
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest("POST", route, strings.NewReader(body)))
				return rec
			}
			const route = "/api/settings/agent-compact"
			const body = `{"agent":"codex","own":true,"at":400000}`
			rec := post(route, body)
			if !tc.managed {
				if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "model_auto_compact_token_limit") || !strings.Contains(rec.Body.String(), "900000") {
					t.Fatalf("save under a 900K config override returned %d %s; want the override named and the save refused", rec.Code, rec.Body)
				}
				after, err := os.ReadFile(path)
				if err != nil || string(after) != string(before) {
					t.Fatalf("refused save changed the user's config: %v\n%s", err, after)
				}
				if got := settings.Load().ForAgent("codex").Compact(); got != 900000 {
					t.Fatalf("refused save persisted %d; want 900000", got)
				}
				pct := post("/api/settings/agent-compact-pct", `{"agent":"codex","pct":65}`)
				if pct.Code != http.StatusBadRequest || settings.Load().CompactPercent("codex") != 0 {
					t.Fatalf("percent save under the override returned %d %s", pct.Code, pct.Body)
				}
				if drop := post("/api/settings/codex-compact-held/drop", `{}`); drop.Code != http.StatusOK {
					t.Fatalf("drop returned %d %s", drop.Code, drop.Body)
				}
				rec = post(route, body)
			}
			if rec.Code != http.StatusOK {
				t.Fatalf("save returned %d %s", rec.Code, rec.Body)
			}
			if got := settings.Load().ForAgent("codex").Compact(); got != 400000 {
				t.Fatalf("saved threshold = %d; want 400000", got)
			}
			if holds := agent.CodexCompactHeld(home); len(holds) != 0 {
				t.Fatalf("400K is still overridden: %+v", holds)
			}
			if tc.name == "active profile" {
				other, err := edit.GetTOMLTable(path, "profiles.other")
				if err != nil || other["model_auto_compact_token_limit"] != "800000" {
					t.Fatalf("inactive profile changed: %v %v", other, err)
				}
			}
			b, err := os.ReadFile(filepath.Join(home, ".codex", "magpie-models.json"))
			if err != nil {
				t.Fatal(err)
			}
			var list struct {
				Models []struct {
					Slug  string `json:"slug"`
					Limit int    `json:"auto_compact_token_limit"`
				} `json:"models"`
			}
			if err := json.Unmarshal(b, &list); err != nil {
				t.Fatal(err)
			}
			for _, m := range list.Models {
				if m.Slug == "fake/m1" {
					if m.Limit != 400000 {
						t.Fatalf("persisted Codex catalog limit = %d; want 400000", m.Limit)
					}
					return
				}
			}
			t.Fatal("persisted Codex catalog has no fake/m1")
		})
	}
}

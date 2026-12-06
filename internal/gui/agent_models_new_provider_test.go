package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

// #9136: a hand-picked list stays as picked when a provider is added,
// while its models remain candidates and an untouched agent gets them
func TestAgentModelPicksKeepNewProviders(t *testing.T) {
	for _, entry := range []string{"save", "add"} {
		for _, choice := range []string{"manual", "legacy", "all", "none", "untouched", "show-new"} {
			t.Run(entry+"/"+choice, func(t *testing.T) {
				home := t.TempDir()
				t.Setenv("HOME", home)
				t.Setenv("USERPROFILE", home)
				t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
				t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
				t.Setenv("CODEX_HOME", filepath.Join(home, ".codex"))
				if err := provider.Save(provider.Provider{ID: "relay", Name: "Relay", Key: "k", Chat: "http://127.0.0.1:1/v1", Models: []string{"m1", "m2"}}); err != nil {
					t.Fatal(err)
				}
				mux := http.NewServeMux()
				agentModelsAPI(mux)
				call := func(method, body string) (out struct {
					Models []agentModelJSON
				}) {
					t.Helper()
					w := httptest.NewRecorder()
					mux.ServeHTTP(w, httptest.NewRequest(method, "/api/agent-models/codex", strings.NewReader(body)))
					if w.Code != http.StatusOK {
						t.Fatalf("%s: %d %s", method, w.Code, w.Body.String())
					}
					if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
						t.Fatal(err)
					}
					return out
				}
				switch choice {
				case "manual", "show-new":
					call("POST", `{"hidden":["relay/m2"]}`)
				case "legacy":
					// Old settings have only a blacklist and no migration marker
					if err := settings.Save(settings.Settings{HiddenModels: map[string][]string{"codex": {"relay/m2"}, "*": {"relay/m2"}}}); err != nil {
						t.Fatal(err)
					}
				case "all":
					call("POST", `{"hidden":[]}`)
				case "none":
					call("POST", `{"hidden":["relay/m1","relay/m2"]}`)
				}
				if choice == "show-new" {
					call("POST", `{"only":false}`)
				}
				shown := func(agent string) []string {
					entries, _ := provider.CatalogFor(agent)
					ids := make([]string, 0, len(entries))
					for _, e := range entries {
						ids = append(ids, e.ID)
					}
					slices.Sort(ids)
					return ids
				}
				before := shown("codex")
				p := provider.Provider{ID: "fresh", Name: "Fresh", Key: "k", Chat: "http://127.0.0.1:2/v1", Models: []string{"new"}}
				var err error
				if entry == "add" {
					_, err = provider.Add(p)
				} else {
					err = provider.Save(p)
				}
				if err != nil {
					t.Fatal(err)
				}
				kept := choice != "untouched" && choice != "show-new"
				if got := shown("codex"); kept && !slices.Equal(got, before) || !kept && !slices.Contains(got, "fresh/new") {
					t.Errorf("%s: shown %v, before %v, keep picks %v", choice, got, before, kept)
				}
				if !slices.Contains(shown("opencode"), "fresh/new") {
					t.Error("an untouched agent lost the new model")
				}
				found := false
				for _, m := range call("GET", "").Models {
					if m.ID == "fresh/new" {
						found = true
						if m.Hidden != kept {
							t.Errorf("candidate hidden %v, want %v", m.Hidden, kept)
						}
					}
				}
				if !found {
					t.Error("the new model is missing from the pick candidates")
				}
				if kept {
					call("POST", `{"show":"fresh/new"}`)
					if !slices.Contains(shown("codex"), "fresh/new") {
						t.Error("an explicit pick did not show the new model")
					}
				}
				if choice == "legacy" && !slices.Equal(settings.Load().HiddenModels["*"], []string{"relay/m2"}) {
					t.Error("the global model exclusion changed")
				}
			})
		}
	}
}

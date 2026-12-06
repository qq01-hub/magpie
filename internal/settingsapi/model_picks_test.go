package settingsapi

import (
	"slices"
	"testing"

	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

// A Settings save must keep an explicit choice to show new models (#9136)
func TestSettingsSaveKeepsShowingNewModels(t *testing.T) {
	home(t)
	if err := provider.Save(provider.Provider{ID: "relay", Name: "Relay", Key: "k", Chat: "http://127.0.0.1:1/v1", Models: []string{"m1", "m2"}}); err != nil {
		t.Fatal(err)
	}
	if err := provider.SetHiddenModels("codex", []string{"relay/m2"}); err != nil {
		t.Fatal(err)
	}
	if err := provider.SetOnlyPicked("codex", true); err != nil {
		t.Fatal(err)
	}
	if err := provider.SetOnlyPicked("codex", false); err != nil {
		t.Fatal(err)
	}
	for i, body := range []string{`{"theme":"dark"}`, `{"theme":"light","modelPicksKept":false}`} {
		if _, _, err := Apply([]byte(body), false); err != nil {
			t.Fatal(err)
		}
		model := []string{"new", "newer"}[i]
		if err := provider.Save(provider.Provider{ID: "fresh", Name: "Fresh", Key: "k", Chat: "http://127.0.0.1:2/v1", Models: []string{model}}); err != nil {
			t.Fatal(err)
		}
		shown, _ := provider.CatalogFor("codex")
		if !slices.ContainsFunc(shown, func(e provider.Entry) bool { return e.ID == "fresh/"+model }) {
			t.Fatalf("a Settings save undid the choice to show new models: %+v", shown)
		}
		if _, only := provider.PickedModels("codex"); only {
			t.Fatal("a Settings save switched the agent back to only its picks")
		}
		if !slices.Equal(settings.Load().HiddenModels["codex"], []string{"relay/m2"}) {
			t.Fatal("a Settings save changed the model taken out by hand")
		}
	}
}

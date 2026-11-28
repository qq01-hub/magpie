package provider

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yetone/magpie/internal/plugin"
	"github.com/yetone/magpie/internal/settings"
)

// The GUI's default plugin note describes AccountsFor: model listings
// take priority over the key order, with the unlisted keys kept afterward
func TestPluginKeyModelRoutingOrdersListingBeforeOthers(t *testing.T) {
	claudeHome(t)
	write := func(name string, v any) {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(settings.Dir(), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(settings.Dir(), name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	const id, spec = "key-model-fixture", "key-model-fixture-plugin"
	write("plugins.json", map[string]any{"plugins": []map[string]any{{"spec": spec}}})
	write("plugin-auth.json", map[string]map[string]any{
		id:        {"type": "api", "key": "fixture-credential-group-a", "accountId": "group-a"},
		id + "#b": {"type": "api", "key": "fixture-credential-group-b", "accountId": "group-b"},
		id + "#c": {"type": "api", "key": "fixture-credential-group-c", "accountId": "group-c"},
	})
	plugin.UseCached([]plugin.Provider{{ID: id, Spec: spec, Name: "Key fixture",
		Methods: []plugin.Method{{Type: "api"}},
		Models:  listedModels(t, `[{"id":"gpt","name":"GPT"},{"id":"claude","name":"Claude"}]`),
		Accounts: []plugin.Account{
			{Key: id, Type: "api", Models: []string{"gpt"}},
			{Key: id + "#b", Type: "api", Models: []string{"claude"}},
			{Key: id + "#c", Type: "api", Models: []string{"claude"}},
		},
	}})
	t.Cleanup(func() { plugin.UseCached(nil) })
	saveLogins(t,
		savedLogin{Agent: "plugin:" + id, User: "group-a", Home: id, On: true, Order: 1},
		savedLogin{Agent: "plugin:" + id, User: "group-b", Home: id + "#b", On: true, Order: 2},
		savedLogin{Agent: "plugin:" + id, User: "group-c", Home: id + "#c", On: true, Order: 3},
	)
	ps := pluginAccounts()
	i := slices.IndexFunc(ps, func(p Provider) bool { return p.ID == id })
	if i < 0 {
		t.Fatalf("fixture provider not found in %v", ps)
	}
	out, left, barred := ps[i].AccountsFor("claude", nil)
	if !slices.Equal(usersOf(out), []string{"group-b", "group-c"}) || !slices.Equal(usersOf(left), []string{"group-a"}) || len(barred) != 0 {
		t.Fatalf("claude routing: first %v, afterward %v, barred %v", usersOf(out), usersOf(left), usersOf(barred))
	}
	out, left, barred = ps[i].AccountsFor("new-model", nil)
	if !slices.Equal(usersOf(out), []string{"group-a", "group-b", "group-c"}) || len(left) != 0 || len(barred) != 0 {
		t.Fatalf("no account lists the new model: first %v, afterward %v, barred %v", usersOf(out), usersOf(left), usersOf(barred))
	}
}

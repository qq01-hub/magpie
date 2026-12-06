package agent

import (
	"path/filepath"
	"testing"

	"github.com/yetone/magpie/internal/edit"
)

func TestOpenCodeDiscoveryKeepsUserModelFields(t *testing.T) {
	for _, tc := range []struct{ before, after, key, pkg string }{
		{"1.3.9", "1.19.6", "provider." + magpieID, "npm"},
		{"2.0.4", "2.0.5", openCodeNativeKey, "package"},
	} {
		t.Run(tc.after, func(t *testing.T) {
			home, _ := codexHome(t, "", "")
			reasonCatalog(t)
			openCodeAt(t, tc.before)
			oc := opencode(home, filepath.Join(home, ".config"))
			if err := oc.Apply("model", "magpie/rsn/plan"); err != nil {
				t.Fatal(err)
			}
			model := tc.key + ".models.rsn/plan"
			if err := edit.SetJSON(oc.Path,
				edit.KV{Path: model + ".name", Value: "My daily model"},
				edit.KV{Path: model + "." + tc.pkg, Value: "@ai-sdk/openai-compatible"},
				edit.KV{Path: model + ".limit.context", Value: 65536},
				edit.KV{Path: model + ".limit.output", Value: 8000},
			); err != nil {
				t.Fatal(err)
			}
			openCodeAt(t, tc.after)
			for range 2 {
				if err := oc.Sync(); err != nil {
					t.Fatal(err)
				}
				for key, want := range map[string]string{
					"name": `My daily model`, tc.pkg: `@ai-sdk/openai-compatible`,
					"limit.context": "65536", "limit.output": "8000",
				} {
					if got, _ := edit.GetJSON(oc.Path, model+"."+key); got != want {
						t.Errorf("after discovery sync %s = %q, want %q", key, got, want)
					}
				}
				if modelsUnder(t, oc.Path, tc.key)["think/new"] != nil {
					t.Error("an unchanged generated model stayed in the config")
				}
				if pluginOf(oc.Path) == "" {
					t.Error("discovery plugin was not installed")
				}
			}
		})
	}
}

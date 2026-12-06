package agent

import (
	"testing"

	"github.com/yetone/magpie/internal/catalog"
	"gopkg.in/yaml.v3"
)

func TestDshPutProvidersRegroupKeepsHandMaxTokens(t *testing.T) {
	syncHome(t)
	models := []catalog.Model{
		{ID: "relay/example", Name: "Example", Context: 200000, Output: 100000},
		{ID: "relay/messages", Name: "Messages", Context: 200000, Output: 100000, APIs: []string{"anthropic"}},
	}
	providers := &yaml.Node{Kind: yaml.MappingNode}
	put := func() {
		t.Helper()
		if err := dshPutProviders(providers, true, models, "http://127.0.0.1:1"); err != nil {
			t.Fatal(err)
		}
	}
	modelNode := func(m catalog.Model) *yaml.Node {
		t.Helper()
		route := dshRouteOf(m)
		ms := yamlKey(yamlKey(providers, route), "models")
		if ms != nil {
			for _, n := range ms.Content {
				if id := yamlKey(n, "id"); id != nil && id.Value == m.ID {
					return n
				}
			}
		}
		t.Fatalf("model %s missing under route %s", m.ID, route)
		return nil
	}
	put()
	for _, m := range models {
		yamlSetKey(modelNode(m), "maxTokens", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: "12000"})
	}
	for _, grouped := range []bool{false, true, false, true} {
		for i := range models {
			models[i].Heading, models[i].HeadingKey = "", ""
			if grouped {
				models[i].Heading, models[i].HeadingKey = "Relay", "relay"
			}
		}
		put()
		for _, m := range models {
			if got := yamlKey(modelNode(m), "maxTokens"); got == nil || got.Value != "12000" {
				t.Errorf("grouped %t, %s: maxTokens = %v, want 12000", grouped, m.ID, got)
			}
		}
	}
}

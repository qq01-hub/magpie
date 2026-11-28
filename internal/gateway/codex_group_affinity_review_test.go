package gateway

import (
	"net/http/httptest"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestCodexGroupSessionAffinityClassifierConfigurationChanged(t *testing.T) {
	for _, name := range []string{"prompt", "fallback-classifiers"} {
		t.Run(name, func(t *testing.T) {
			s, _, _, c := intented(t, provider.Rule{Use: "b/big", Intent: "writing tests"})
			g, _, _ := provider.FindGroup("group/r")
			g.Affinity = provider.AffinitySession
			if err := provider.SaveGroup(g); err != nil {
				t.Fatal(err)
			}
			c.set("1", 0)
			ask := func() Route {
				t.Helper()
				rec := httptest.NewRecorder()
				s.Handler().ServeHTTP(rec, codexGroupRequest("session", `{"thread_id":"root","turn_id":"turn"}`, "", "high", `{"role":"user","content":"write a test"}`))
				if rec.Code != 200 {
					t.Fatalf("status %d: %s", rec.Code, rec.Body)
				}
				return lastRoute(s)
			}
			if r := ask(); r.Rule == nil || r.Rule.Classified == nil || r.Rule.N != 1 {
				t.Fatalf("initial rule: %+v", r.Rule)
			}
			switch name {
			case "prompt":
				g.ClassifyPrompt = "Classify only the user's stated request"
			case "fallback-classifiers":
				g.ClassifierMore = []string{"a/small"}
			}
			if err := provider.SaveGroup(g); err != nil {
				t.Fatal(err)
			}
			if r := ask(); r.Rule == nil || r.Rule.Held || r.Rule.Classified == nil {
				t.Fatalf("changed %s kept the old native-turn decision: %+v", name, r.Rule)
			}
		})
	}
}

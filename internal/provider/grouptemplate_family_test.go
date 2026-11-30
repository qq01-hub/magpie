package provider

import (
	"slices"
	"testing"
)

// A provider list can have a newer version of a family before models.dev
// prices it. Every template, and every group following one, picks the newer
// version instead of keeping the model it replaces (#8262).
func TestTemplatesRankNewerFamilyVersionFirst(t *testing.T) {
	ms := []rated{
		tm("wb", "GLM-5.3", 0, false, ""),
		tm("wb", "GLM-5.4", 0, false, ""),
		tm("wb", "GLM-5.3-Flash", 0, false, ""),
		tm("tc", "GLM-5.3", 0, false, ""),
		tm("tc", "GLM-5.4", 0, false, ""),
	}
	for i := range ms {
		ms[i].e.Provider.Billing = BillingPlan
	}
	want := map[string][]string{
		TemplateSmart:   {"wb/GLM-5.4", "wb/GLM-5.3-Flash"},
		TemplateThrifty: {"wb/GLM-5.3-Flash", "wb/GLM-5.4"},
		TemplateSteady:  {"wb/GLM-5.4", "tc/GLM-5.4"},
		TemplatePlan:    {"wb/GLM-5.4", "tc/GLM-5.4"},
		TemplateFast:    {"wb/GLM-5.4", "tc/GLM-5.4"},
		TemplateEven:    {"wb/GLM-5.4", "tc/GLM-5.4"},
	}
	for _, kind := range TemplateKinds {
		tp := templateOf(kind, ms, nil)
		if tp.Why != "" || !slices.Equal(tp.Group.Members, want[kind]) {
			t.Errorf("%s = %q %v, want %v", kind, tp.Why, tp.Group.Members, want[kind])
		}
	}

	following := followTemplate(Group{
		Template: TemplateSteady,
		Members:  []string{"wb/GLM-5.3", "tc/GLM-5.3"},
		Routing:  Ordered,
	}, ms, nil)
	if want := []string{"wb/GLM-5.4", "tc/GLM-5.4"}; !slices.Equal(following.Members, want) {
		t.Errorf("followed members = %v, want %v", following.Members, want)
	}
}

// A newer version missing its sibling's model metadata takes the older
// version's rank so it sorts just before it. A different family stays put.
func TestTemplatesInheritFamilyMetadata(t *testing.T) {
	older := tm("vendor", "glm-5.3", 50, true, "2026-11-20")
	newer := tm("relay", "glm-5.4", 0, false, "")
	peer := tm("peer", "muse-spark-5.3", 60, true, "2026-11-19")
	got := strongest([]rated{older, newer, peer})
	if want := []string{"relay/glm-5.4", "vendor/glm-5.3", "peer/muse-spark-5.3"}; !slices.Equal(idsOfRated(got), want) {
		t.Errorf("strongest = %v, want %v", idsOfRated(got), want)
	}
	if got[0].out != older.out || !got[0].maker || got[0].e.Released != older.e.Released {
		t.Errorf("newer rank = out %v maker %v released %q, want %v %v %q",
			got[0].out, got[0].maker, got[0].e.Released, older.out, older.maker, older.e.Released)
	}

	other := tm("relay", "muse-spark-5.4", 0, false, "")
	got = strongest([]rated{other, older})
	if want := []string{"vendor/glm-5.3", "relay/muse-spark-5.4"}; !slices.Equal(idsOfRated(got), want) {
		t.Errorf("different families: strongest = %v, want %v", idsOfRated(got), want)
	}
}

// Family ranks must form a strict weak ordering even when another family's
// equally ranked model sits between two versions.
func TestTemplatesInterleaveNewerFamilyVersion(t *testing.T) {
	older := tm("vendor", "glm-5.3", 0, false, "")
	unrelated := tm("peer", "muse-spark-5.3", 0, false, "")
	newer := tm("relay", "glm-5.4", 0, false, "")
	got := strongest([]rated{older, unrelated, newer})
	if want := []string{"relay/glm-5.4", "vendor/glm-5.3", "peer/muse-spark-5.3"}; !slices.Equal(idsOfRated(got), want) {
		t.Errorf("strongest = %v, want %v", idsOfRated(got), want)
	}
}

// Filling what an older version lacked never replaces a real quote. In
// particular, an expensive quote stays past tooDear and a same-version
// provider's real quote is not changed to the maker price.
func TestTemplatesKeepRealFamilyPrices(t *testing.T) {
	maker := tm("vendor", "glm-5.3", 50, true, "2026-11-20")
	sameQuote := tm("relay", "glm-5.3", 80, false, "2026-11-20")
	dearNewer := tm("dear", "glm-5.4", 200, false, "2026-11-21")
	got := strongest([]rated{maker, sameQuote, dearNewer})
	if want := []string{"vendor/glm-5.3", "relay/glm-5.3"}; !slices.Equal(idsOfRated(got), want) {
		t.Fatalf("strongest = %v, want %v", idsOfRated(got), want)
	}
	if got[1].out != sameQuote.out || got[1].maker {
		t.Errorf("same-version quote = out %v maker %v, want %v false", got[1].out, got[1].maker, sameQuote.out)
	}
}

func idsOfRated(ms []rated) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.e.ID
	}
	return out
}

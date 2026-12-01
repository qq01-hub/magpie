package plugin

import (
	"slices"
	"testing"
)

func TestKeepListedMarksTheListItKept(t *testing.T) {
	last := []Provider{{
		ID:     "office",
		Spec:   "acme",
		Models: []Model{{ID: "good"}},
		Accounts: []Account{{
			Key:    "main",
			Models: []string{"good"},
		}},
	}}

	got := keepListed([]Provider{{
		ID:       "office",
		Spec:     "acme",
		FellBack: true,
		Models:   []Model{{ID: "fallback"}},
	}}, last)
	if !got[0].ListKept {
		t.Fatal("the provider's kept list isn't marked")
	}
	if ids := modelIDs(got[0].Models); !slices.Equal(ids, []string{"good"}) {
		t.Fatalf("kept models %v", ids)
	}

	got = keepListed([]Provider{{
		ID:     "office",
		Spec:   "acme",
		Models: []Model{{ID: "good"}},
		Accounts: []Account{{
			Key:      "main",
			Models:   []string{"fallback"},
			FellBack: true,
		}},
	}}, last)
	if !got[0].Accounts[0].ListKept {
		t.Fatal("the account's kept list isn't marked")
	}
	if ids := got[0].Accounts[0].Models; !slices.Equal(ids, []string{"good"}) {
		t.Fatalf("kept account models %v", ids)
	}
}

func modelIDs(models []Model) []string {
	ids := make([]string, 0, len(models))
	for _, model := range models {
		ids = append(ids, model.ID)
	}
	return ids
}

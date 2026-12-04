package gui

import (
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestOwnNamedQuotas(t *testing.T) {
	openai, err := provider.FromPreset("openai")
	if err != nil {
		t.Fatal(err)
	}
	custom := provider.Provider{ID: "relay", Name: "My Relay", Chat: "https://relay.example/v1"}
	renamed := openai
	renamed.ID = openai.ID + "-renamed"
	renamed.Name = "My OpenAI"
	remote := provider.Provider{ID: "office", Name: "My Office", Preset: provider.RemoteMagpiePreset, Chat: "https://office.example/v1"}

	got := ownNamedQuotasOf([]provider.SubscriptionQuota{
		{Provider: custom.ID, Name: custom.Name},
		{Provider: openai.ID, Name: openai.Name},
		{Provider: renamed.ID, Name: renamed.Name},
		{Provider: remote.ID + "/" + custom.ID, Name: custom.Name},
		{Provider: "unknown", Name: "Unknown"},
	}, []provider.Provider{custom, openai, renamed, remote})

	want := []bool{true, false, true, false, false}
	for i, q := range got {
		if q.OwnName != want[i] {
			t.Errorf("quota %q ownName = %v, want %v", q.Provider, q.OwnName, want[i])
		}
	}
}

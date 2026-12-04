package gui

import (
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestProviderInfoOwnName(t *testing.T) {
	openai, err := provider.FromPreset("openai")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		p    provider.Provider
		want bool
	}{
		{name: "custom provider", p: provider.Provider{ID: "relay", Name: "My Relay", Chat: "https://relay.example/v1"}, want: true},
		{name: "preset default name", p: openai, want: false},
		{name: "renamed preset", p: provider.Provider{ID: openai.ID, Name: "My OpenAI", Preset: openai.Preset, Chat: openai.Chat}, want: true},
		{name: "remote magpie", p: provider.Provider{ID: "office", Name: "My Office", Preset: provider.RemoteMagpiePreset, Chat: "https://office.example/v1"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := providerInfo(tt.p, nil)
			if got.OwnName != tt.want {
				t.Fatalf("providerInfo(%+v).OwnName = %v, want %v", tt.p, got.OwnName, tt.want)
			}
		})
	}
}

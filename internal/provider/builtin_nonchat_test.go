package provider

import (
	"slices"
	"testing"

	"github.com/yetone/magpie/internal/settings"
)

// A built-in key can keep another API's models among its saved picks,
// but those models cannot answer a chat turn (#6970)
func TestBuiltinManualModelsLeaveNonChatOut(t *testing.T) {
	for _, p := range []Provider{
		{ID: "google-vertex", Preset: VertexPreset, Vertex: &Vertex{Project: "proj-6970"}},
		{ID: "google-ai-studio", Chat: AIStudioChat, Key: "fixture-key"},
		{ID: "relay", Chat: "http://127.0.0.1:1/v1", Key: "fixture-key", ListOff: true},
	} {
		t.Run(p.ID, func(t *testing.T) {
			oneHome(t)
			p.Models = []string{"gemini-2.5-flash", "gemini-2.5-flash-preview-tts", "gpt-4o-transcribe", "text-embedding-3-small", "vendor/bge-reranker-v2-m3", "gemini-2.5-flash-native-audio", "unknown-chat"}
			want := []string{"gemini-2.5-flash", "gemini-2.5-flash-native-audio", "unknown-chat"}
			for name, ms := range map[string][]string{
				"exposed": modelIDs(p.Exposed()),
				"kept":    modelIDs(KeptListing(p).Exposed),
			} {
				if !slices.Equal(ms, want) {
					t.Errorf("%s chat models = %v, want %v", name, ms, want)
				}
			}
			if len(p.Models) != 7 {
				t.Errorf("saved picks changed: %v", p.Models)
			}
			for _, id := range p.Models[1:5] {
				only := p
				only.Models = []string{id}
				if got := modelIDs(only.Exposed()); len(got) != 0 {
					t.Errorf("nonchat-only pick %s exposed chat models %v", id, got)
				}
			}
		})
	}
}

// A local id does not change which API a model serves, in either
// direction: a speaker renamed for chat stays out, a chat renamed tts stays
func TestBuiltinManualNonChatUsesOriginalID(t *testing.T) {
	oneHome(t)
	if err := settings.Save(settings.Settings{ModelIDs: map[string]string{
		"relay/speaker": "gemini-2.5-flash-preview-tts",
		"relay/my-tts":  "gemini-2.5-flash",
	}}); err != nil {
		t.Fatal(err)
	}
	p := Provider{ID: "relay", Chat: "http://127.0.0.1:1/v1", Key: "fixture-key", ListOff: true, Models: []string{"speaker", "my-tts"}}
	if got := modelIDs(KeptListing(p).Exposed); !slices.Equal(got, []string{"my-tts"}) {
		t.Errorf("chat models = %v, want the chat model under its local id alone", got)
	}
}

// A plugin's declared list remains its word even when a model's id
// contains embed and the user picks it by hand
func TestPluginManualChatKeepsDeclaredOutputs(t *testing.T) {
	gaiPlugin(t)
	p, err := Find("google-ai-studio")
	if err != nil {
		t.Fatal(err)
	}
	p.Models = []string{"embedder-chat"}
	if got := modelIDs(p.Exposed()); !slices.Equal(got, p.Models) {
		t.Errorf("plugin's chat pick = %v, want %v", got, p.Models)
	}
}

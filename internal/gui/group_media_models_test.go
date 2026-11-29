package gui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/plugin"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

func TestGroupEditorOffersOtherAPIsApartFromChat(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	models := []catalog.Model{
		{ID: "gpt-5.5"},
		{ID: "BAAI/bge-m3", Serves: catalog.ServesEmbedding},
		{ID: "rerank:high", Serves: catalog.ServesRerank},
		{ID: "tts-1", Serves: catalog.ServesSpeech},
		{ID: "whisper-1", Serves: catalog.ServesTranscription},
	}
	for _, p := range []provider.Provider{
		{ID: "first", Name: "First", Key: "fixture", Chat: "http://127.0.0.1:1/v1", Models: []string{"gpt-5.5"}},
		{ID: "second", Name: "Second", Key: "fixture", Chat: "http://127.0.0.1:2/v1", Models: []string{"gpt-5.5"}},
	} {
		if err := provider.Save(p); err != nil {
			t.Fatal(err)
		}
		live := slices.Clone(models)
		if p.ID == "second" {
			live[1].ID = "bge-m3"
		}
		if err := catalog.SaveLive(p.ID, p.Chat, live); err != nil {
			t.Fatal(err)
		}
	}
	read := func() (groupsJSON, []struct{ ID, Serves string }) {
		t.Helper()
		st := groupsState()
		b, err := json.Marshal(st)
		if err != nil {
			t.Fatal(err)
		}
		var wire struct{ Media []struct{ ID, Serves string } }
		if err := json.Unmarshal(b, &wire); err != nil {
			t.Fatal(err)
		}
		return st, wire.Media
	}
	st, media := read()
	if len(media) != 8 {
		t.Fatalf("the editor offers %d other-API models, want 8: %+v", len(media), media)
	}
	for _, want := range []struct{ ID, Serves string }{
		{"first/BAAI/bge-m3", catalog.ServesEmbedding},
		{"second/bge-m3", catalog.ServesEmbedding},
		{"first/rerank:high", catalog.ServesRerank},
		{"first/tts-1", catalog.ServesSpeech},
		{"first/whisper-1", catalog.ServesTranscription},
	} {
		if !slices.Contains(media, want) {
			t.Errorf("the editor omits %+v from %+v", want, media)
		}
	}
	for _, m := range st.Models {
		if m.ID != "first/gpt-5.5" && m.ID != "second/gpt-5.5" {
			t.Fatalf("another API's model leaked into the chat list: %+v", m)
		}
	}
	if err := provider.SaveGroup(provider.Group{ID: "embeddings", Name: "Embeddings", Members: []string{"first/BAAI/bge-m3", "second/bge-m3"}}); err != nil {
		t.Fatal(err)
	}
	st, _ = read()
	g := slices.IndexFunc(st.Groups, func(g groupJSON) bool { return g.ID == "embeddings" })
	if g < 0 || !st.Groups[g].Ready || len(st.Groups[g].Info) != 2 {
		t.Fatalf("the saved group is not ready: %+v", st.Groups)
	}
	for _, m := range st.Groups[g].Info {
		if !m.Ready || m.Model == "" {
			t.Errorf("an existing other-API member is shown missing: %+v", m)
		}
	}
	for _, m := range provider.Served() {
		if m.Group == "embeddings" || m.ID == "first/BAAI/bge-m3" || m.ID == "second/bge-m3" {
			t.Fatalf("an embedding model or its group is offered to agents and keys as a chat: %+v", m)
		}
	}
}

func TestGroupEditorKeepsPluginChatDeclarations(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("MAGPIE_BUN", "")
	write := func(name string, data any) {
		t.Helper()
		b, err := json.Marshal(data)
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
	spec := "@fixtures/provider"
	write("plugins.json", map[string]any{"plugins": []map[string]any{{"spec": spec}}})
	write("plugin-auth.json", map[string]map[string]any{"fixture": {"type": "api", "key": "fixture"}})
	plugin.UseCached([]plugin.Provider{{ID: "fixture", Spec: spec, Name: "Fixture", Methods: []plugin.Method{{Type: "api", Label: "API key"}},
		Accounts: []plugin.Account{{Key: "fixture", Type: "api"}}, Models: []plugin.Model{
			{ID: "embedder-chat", OutputsSaid: true, Outputs: []string{"text"}},
			{ID: "tts-chat", OutputsSaid: true, Outputs: []string{"text"}},
			{ID: "gemini-2.5-flash-native-audio", OutputsSaid: true, Outputs: []string{"text", "audio"}},
			{ID: "unknown-chat"},
		}}})
	t.Cleanup(func() { plugin.UseCached(nil) })
	p, err := provider.Find("fixture")
	if err != nil || !p.IsPlugin() {
		t.Fatalf("cached plugin provider not found: %+v %v", p, err)
	}
	if ms := provider.KeptListing(*p).Available; len(ms) != 4 {
		t.Fatalf("fixture did not load its four declared chat models: %+v", ms)
	}
	if ms := groupMediaModels(*p); len(ms) != 0 {
		t.Fatalf("a plugin's chat declaration was guessed from its ids: %+v", ms)
	}
	st := groupsState()
	if len(st.Models) != 4 || len(st.Media) != 0 {
		t.Fatalf("the group editor lost declared chat models: models=%+v media=%+v", st.Models, st.Media)
	}
}

func TestGroupEditorOtherAPIsKeepManualAndPresetModelIDs(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	if err := settings.Save(settings.Settings{ModelIDs: map[string]string{
		"manual/embedding":   "text-embedding-3-small",
		"manual/reranker":    "vendor/bge-reranker-v2-m3",
		"manual/speaker":     "gemini-2.5-flash-preview-tts",
		"manual/transcriber": "gpt-4o-transcribe",
		"manual/my-tts":      "gemini-2.5-flash",
	}, ModelNames: map[string]string{"manual/speaker": "My speaker"}}); err != nil {
		t.Fatal(err)
	}
	p := provider.Provider{ID: "manual", Key: "fixture", Chat: "http://127.0.0.1:1/v1", ListOff: true, Models: []string{"embedding", "reranker", "speaker", "transcriber", "my-tts"}}
	if err := provider.Save(p); err != nil {
		t.Fatal(err)
	}
	st := groupsState()
	for _, want := range []struct{ id, kind, name string }{
		{"manual/embedding", catalog.ServesEmbedding, "embedding"},
		{"manual/reranker", catalog.ServesRerank, "reranker"},
		{"manual/speaker", catalog.ServesSpeech, "My speaker"},
		{"manual/transcriber", catalog.ServesTranscription, "transcriber"},
	} {
		if !slices.ContainsFunc(st.Media, func(m modelRef) bool { return m.ID == want.id && m.Serves == want.kind && m.Name == want.name }) {
			t.Errorf("manual local id missing or reclassified: %+v in %+v", want, st.Media)
		}
	}
	if len(st.Media) != 4 || slices.ContainsFunc(st.Models, func(m modelRef) bool { return m.ID != "manual/my-tts" }) {
		t.Fatalf("the routing chat and media lists mixed aliases: models=%+v media=%+v", st.Models, st.Media)
	}
	for _, tc := range []struct{ preset, id, kind string }{
		{"voyage", "voyage-4", catalog.ServesEmbedding},
		{"voyage", "rerank-3", catalog.ServesRerank},
		{"qwen-token-plan", "qwen-audio-3.0-tts-plus", catalog.ServesSpeech},
		{"qwen-token-plan", "qwen-audio-3.0-asr-flash", catalog.ServesTranscription},
	} {
		ms := groupMediaModels(provider.Provider{ID: tc.preset, Preset: tc.preset, Key: "fixture"})
		if !slices.ContainsFunc(ms, func(m catalog.Model) bool { return m.ID == tc.id && m.Serves == tc.kind }) {
			t.Errorf("preset %s omits %s of %s: %+v", tc.preset, tc.id, tc.kind, ms)
		}
	}
}

func TestGroupEditorOtherAPIsKeepLiteralEffortSuffixes(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	p := provider.Provider{ID: "relay", Key: "fixture", Chat: "http://127.0.0.1:1/v1", Models: []string{"chat"}}
	if err := provider.Save(p); err != nil {
		t.Fatal(err)
	}
	if err := catalog.SaveLive(p.ID, p.Chat, []catalog.Model{{ID: "chat"}, {ID: "rerank:high", Serves: catalog.ServesRerank}}); err != nil {
		t.Fatal(err)
	}
	if err := provider.SaveGroup(provider.Group{ID: "literal", Name: "Literal", Members: []string{"relay/rerank:high"}}); err != nil {
		t.Fatal(err)
	}
	gs := groupsState().Groups
	i := slices.IndexFunc(gs, func(g groupJSON) bool { return g.ID == "literal" })
	if i < 0 {
		t.Fatal("the saved media group disappeared")
	}
	if g := gs[i]; !g.Ready || len(g.Info) != 1 || !g.Info[0].Ready || g.Info[0].Model != "rerank:high" || g.Info[0].Effort != "" {
		t.Fatalf("the saved media id was split as chat reasoning: %+v", g)
	}
	_, members, ok := provider.FindGroupAlso("group/literal", func(p provider.Provider, id string) bool {
		return slices.ContainsFunc(groupMediaModels(p), func(m catalog.Model) bool { return m.ID == id })
	})
	if !ok || len(members) != 1 || members[0].Model != "rerank:high" || members[0].Effort != "" {
		t.Fatalf("the media route lost the literal member: %+v, found=%v", members, ok)
	}
}

func TestGroupEditorOtherAPIsRespectAvailability(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	for _, p := range []provider.Provider{
		{ID: "on", Key: "fixture", Chat: "http://127.0.0.1:1/v1", Models: []string{"chat"}},
		{ID: "off", Key: "fixture", Chat: "http://127.0.0.1:1/v1", Off: true, Models: []string{"chat"}},
		{ID: "none", Key: "fixture", Chat: "http://127.0.0.1:1/v1", NoModels: true},
	} {
		if err := provider.Save(p); err != nil {
			t.Fatal(err)
		}
		if err := catalog.SaveLive(p.ID, p.Chat, []catalog.Model{{ID: "chat"}, {ID: "embed-1", Serves: catalog.ServesEmbedding}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := provider.SaveGroup(provider.Group{ID: "availability", Name: "Availability", Members: []string{"on/embed-1", "off/embed-1", "none/embed-1"}}); err != nil {
		t.Fatal(err)
	}
	check := func(wantReady bool) {
		t.Helper()
		st := groupsState()
		wantCount := 0
		if wantReady {
			wantCount = 1
		}
		if len(st.Media) != wantCount {
			t.Fatalf("the picker offers unavailable media models: %+v", st.Media)
		}
		i := slices.IndexFunc(st.Groups, func(g groupJSON) bool { return g.ID == "availability" })
		if i < 0 {
			t.Fatal("the saved media group disappeared")
		}
		g := st.Groups[i]
		if g.Ready != wantReady || len(g.Info) != 3 {
			t.Fatalf("group readiness differs from its media routes: %+v", g)
		}
		for _, m := range g.Info {
			if m.Ready != (wantReady && m.ID == "on/embed-1") {
				t.Errorf("unavailable media member is ready: %+v", m)
			}
		}
	}
	check(true)
	if err := provider.SetDisabledModels([]string{"on/embed-1"}); err != nil {
		t.Fatal(err)
	}
	check(false)
}

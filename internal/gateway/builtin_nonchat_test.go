package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

// The model picker reads /v1/models, so its list must not offer a
// manually added Gemini TTS or another nonchat model as tool-capable chat
func TestBuiltinNonChatModelsStayOutOfModelsAPI(t *testing.T) {
	s, _ := vertexSpeaker(t)
	if err := provider.Save(provider.Provider{ID: "ai-studio", Name: "AI Studio", Chat: provider.AIStudioChat, Key: "fixture-key",
		Models: []string{"gemini-2.5-flash", "gemini-2.5-flash-preview-tts", "gpt-4o-transcribe", "text-embedding-3-small", "bge-reranker-v2-m3"}}); err != nil {
		t.Fatal(err)
	}
	gw := httptest.NewServer(s.Handler())
	t.Cleanup(gw.Close)
	res, err := http.Get(gw.URL + "/v1/models")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var list struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("model list status %d", res.StatusCode)
	}
	got := map[string]bool{}
	for _, m := range list.Data {
		got[m.ID] = true
	}
	for _, id := range []string{"google-vertex/gemini-2.5-flash", "ai-studio/gemini-2.5-flash"} {
		if !got[id] {
			t.Errorf("chat model %s missing from /v1/models", id)
		}
	}
	for _, id := range []string{"google-vertex/gemini-2.5-flash-preview-tts", "ai-studio/gemini-2.5-flash-preview-tts", "ai-studio/gpt-4o-transcribe", "ai-studio/text-embedding-3-small", "ai-studio/bge-reranker-v2-m3"} {
		if got[id] {
			t.Errorf("nonchat model %s offered by /v1/models", id)
		}
	}
}

// Removing a hand-added model from chat must keep its own API's bare id
// and the pipeline quick check able to select it
func TestBuiltinManualKindsKeepTheirOwnRoutes(t *testing.T) {
	fresh(t)
	p := provider.Provider{ID: "manual", Name: "Manual", Chat: "http://127.0.0.1:1/v1", Key: "fixture-key", ListOff: true,
		Models: []string{"gemini-2.5-flash-preview-tts", "whisper-1", "text-embedding-3-small", "bge-reranker-v2-m3"}}
	if err := provider.Save(p); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ id, kind string }{
		{"gemini-2.5-flash-preview-tts", catalog.ServesSpeech},
		{"whisper-1", catalog.ServesTranscription},
		{"text-embedding-3-small", catalog.ServesEmbedding},
		{"bge-reranker-v2-m3", catalog.ServesRerank},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			got, model, ok := resolveRetrievalModel(tc.id, tc.kind)
			if !ok || got.ID != p.ID || model != tc.id {
				t.Errorf("bare %s resolves to %s/%s, %v", tc.kind, got.ID, model, ok)
			}
			if got := FirstServing(tc.kind); got != p.ID+"/"+tc.id {
				t.Errorf("quick check selected %q, want %s/%s", got, p.ID, tc.id)
			}
		})
	}
}

// Local ids keep their original model's API in routing and Quick check
func TestBuiltinManualAliasesKeepTheirOwnRoutes(t *testing.T) {
	fresh(t)
	if err := settings.Save(settings.Settings{ModelIDs: map[string]string{
		"manual/my-tts":  "gemini-2.5-flash",
		"manual/speaker": "gemini-2.5-flash-preview-tts",
		"manual/listen":  "whisper-1",
		"manual/vectors": "text-embedding-3-small",
		"manual/ranker":  "bge-reranker-v2-m3",
	}}); err != nil {
		t.Fatal(err)
	}
	p := provider.Provider{ID: "manual", Name: "Manual", Chat: "http://127.0.0.1:1/v1", Key: "fixture-key", ListOff: true,
		Models: []string{"my-tts", "speaker", "listen", "vectors", "ranker", "gemini-2.5-flash-native-audio", "unknown-chat"}}
	if err := provider.Save(p); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ id, kind string }{
		{"speaker", catalog.ServesSpeech},
		{"listen", catalog.ServesTranscription},
		{"vectors", catalog.ServesEmbedding},
		{"ranker", catalog.ServesRerank},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			got, model, ok := resolveRetrievalModel(tc.id, tc.kind)
			if !ok || got.ID != p.ID || model != tc.id {
				t.Errorf("bare alias %s resolves to %s/%s, %v", tc.kind, got.ID, model, ok)
			}
			if got := FirstServing(tc.kind); got != p.ID+"/"+tc.id {
				t.Errorf("quick check selected %q, want %s/%s", got, p.ID, tc.id)
			}
		})
	}
}

func TestBuiltinManualSpeechAliasQuickCheck(t *testing.T) {
	s, v := vertexSpeaker(t)
	if err := settings.Save(settings.Settings{ModelIDs: map[string]string{
		"google-vertex/speaker": "gemini-2.5-flash-preview-tts",
	}}); err != nil {
		t.Fatal(err)
	}
	p, err := provider.Find("google-vertex")
	if err != nil {
		t.Fatal(err)
	}
	p.Models = []string{"gemini-2.5-flash", "speaker"}
	if err := provider.Save(*p); err != nil {
		t.Fatal(err)
	}
	check := s.CheckPipeline(context.Background(), PipelineSpeech)
	if !check.OK || check.Model != "google-vertex/speaker" {
		t.Fatalf("speech alias check: %+v", check)
	}
	if got := v.last(t).path; got != "/v1/projects/proj-1/locations/global/publishers/google/models/gemini-2.5-flash-preview-tts:generateContent" {
		t.Errorf("speech alias asked %s", got)
	}
}

func TestBuiltinManualRetrievalAliasesUseOriginalID(t *testing.T) {
	s, l := shelved(t)
	if err := settings.Save(settings.Settings{ModelIDs: map[string]string{
		"lib/vectors": "embed-1",
		"lib/ranker":  "rerank-1",
	}}); err != nil {
		t.Fatal(err)
	}
	p, err := provider.Find("lib")
	if err != nil {
		t.Fatal(err)
	}
	p.Models = []string{"vectors", "ranker"}
	if err := provider.Save(*p); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ path, body, model string }{
		{"/v1/embeddings", `{"model":"vectors","input":"hi"}`, "embed-1"},
		{"/v1/rerank", `{"model":"ranker","query":"bird","documents":["a crow","a magpie"]}`, "rerank-1"},
	} {
		t.Run(tc.model, func(t *testing.T) {
			if code, body := postRetrieval(t, s, tc.path, tc.body); code != 200 {
				t.Fatalf("alias request: %d %s", code, body)
			}
			sent := l.got(tc.path)
			if len(sent) != 1 || !strings.Contains(sent[0], `"model":"`+tc.model+`"`) {
				t.Errorf("vendor was sent %v, want original model %s", sent, tc.model)
			}
		})
	}
}

package agent

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	syncatomic "sync/atomic"
	"testing"

	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/provider"
	"gopkg.in/yaml.v3"
)

func TestOmpModelsCarryImageCountBudget(t *testing.T) {
	syncHome(t)
	for _, p := range []provider.Provider{
		{ID: "caps", Name: "Caps", Key: "k", Chat: "http://127.0.0.1:1/v1", Models: []string{"wide", "tight"}, MaxImages: map[string]int{"*": 9, "tight": 4}},
		{ID: "open", Name: "Open", Key: "k", Chat: "http://127.0.0.1:1/v1", Models: []string{"plain"}},
	} {
		if err := provider.Save(p); err != nil {
			t.Fatal(err)
		}
	}
	for _, g := range []provider.Group{
		{ID: "mixed", Name: "Mixed", Members: []string{"caps/wide", "caps/tight", "open/plain"}},
		{ID: "unknown", Name: "Unknown", Members: []string{"open/plain"}},
		{ID: "nested", Name: "Nested", Members: []string{"group/mixed", "group/unknown"}},
		{ID: "off", Name: "Off", Members: []string{"caps/wide", "caps/tight"}, Off: []string{"caps/tight"}},
	} {
		if err := provider.SaveGroup(g); err != nil {
			t.Fatal(err)
		}
	}

	for _, version := range []string{"18.11.3", "19.4.0"} {
		got := ompImageCountBudgets(t, version)
		for id, want := range map[string]any{
			"caps/wide":     9,
			"caps/tight":    4,
			"open/plain":    nil,
			"group/mixed":   4,
			"group/unknown": nil,
			"group/nested":  4,
			"group/off":     9,
		} {
			if got[id] != want {
				t.Errorf("omp %s model %s: imageCountBudget %v, want %v", version, id, got[id], want)
			}
		}
	}

	for _, version := range []string{"", "18.11.2"} {
		for id, got := range ompImageCountBudgets(t, version) {
			if got != nil {
				t.Errorf("omp %q model %s: imageCountBudget %v before schema support", version, id, got)
			}
		}
	}
}

func ompImageCountBudgets(t *testing.T, version string) map[string]any {
	t.Helper()
	b, err := yaml.Marshal(ompProviderAt("http://127.0.0.1:3425", version))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Models []map[string]any `yaml:"models"`
	}
	if err := yaml.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	out := map[string]any{}
	for _, m := range f.Models {
		id, _ := m["id"].(string)
		out[id] = m["imageCountBudget"]
	}
	return out
}

func TestOmpModelsFollowLearnedImageCaps(t *testing.T) {
	syncHome(t)
	t.Cleanup(func() {
		imageCapsLearned.Lock()
		delete(imageCapsLearned.caps, imageCapKey("learnedcap", "vision-vendor"))
		imageCapsLearned.Unlock()
		builtModels.clear()
	})
	var calls syncatomic.Int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, `{"error":{"message":"Coarena: A request may carry at most 3 images."}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, `data: {"id":"c1","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant","content":"ok"}}]}`+"\n\n")
		io.WriteString(w, `data: {"id":"c1","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":5,"completion_tokens":1}}`+"\n\n")
		io.WriteString(w, "data: [DONE]\n\n")
	}))
	t.Cleanup(up.Close)
	if err := provider.Save(provider.Provider{
		ID: "learnedcap", Name: "Learned cap", Key: "k",
		Chat: up.URL + "/v1", Models: []string{"vision-vendor"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, changed, err := provider.SetModelID("learnedcap/vision-vendor", "vision"); err != nil || !changed {
		t.Fatalf("name the upstream model: changed %v, err %v", changed, err)
	}

	// Keep a list before the refusal: learning the cap must invalidate it.
	if got := ompImageCountBudgets(t, "19.4.0")["learnedcap/vision"]; got != nil {
		t.Fatalf("imageCountBudget before a refusal: %v", got)
	}
	body := `{"model":"learnedcap/vision","stream":false,"messages":[`
	for i := range 4 {
		body += `{"role":"user","content":[{"type":"text","text":"screen"},{"type":"image_url","image_url":{"url":"data:image/png;base64,AAAA` + string(rune('a'+i)) + `"}}]},` +
			`{"role":"assistant","content":"seen"},`
	}
	body += `{"role":"user","content":"what next?"}]}`
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+gateway.TokenFor("omp"))
	rec := httptest.NewRecorder()
	gateway.New().Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || calls.Load() != 2 {
		t.Fatalf("learned turn: %d after %d calls: %s", rec.Code, calls.Load(), rec.Body.String())
	}
	SyncCatalogSettled()

	if got := ompImageCountBudgets(t, "19.4.0")["learnedcap/vision"]; got != 3 {
		t.Fatalf("imageCountBudget after a learned cap: %v, want 3", got)
	}
}

package gateway

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

func TestHandmadeMediaGroupKeepsAliasedLiteralModelIDs(t *testing.T) {
	fresh(t)
	if err := settings.Save(settings.Settings{ModelIDs: map[string]string{"first/ranker:high": "vendor/rerank:high"}}); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var got []string
	for _, id := range []string{"first", "second"} {
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			mu.Lock()
			got = append(got, id+":"+r.URL.Path+":"+body["model"].(string))
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if id == "first" {
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte(`{"error":{"message":"quota exceeded"}}`))
				return
			}
			w.Write([]byte(`{"results":[{"index":0,"relevance_score":0.9}]}`))
		}))
		t.Cleanup(up.Close)
		p := provider.Provider{ID: id, Key: "fixture", Chat: up.URL + "/v1", Models: []string{"chat"}}
		if err := provider.Save(p); err != nil {
			t.Fatal(err)
		}
		model := "rerank:high"
		if id == "first" {
			model = "vendor/rerank:high"
		}
		if err := catalog.SaveLive(id, p.Chat, []catalog.Model{{ID: "chat"}, {ID: model, Serves: catalog.ServesRerank}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := provider.SaveGroup(provider.Group{ID: "ranks", Name: "Ranks", Members: []string{"first/ranker:high", "second/rerank:high"}, Routing: "order"}); err != nil {
		t.Fatal(err)
	}
	if code, raw := postRetrieval(t, New(), "/v1/rerank", `{"model":"group/ranks","query":"q","documents":["a"]}`); code != http.StatusOK || !strings.Contains(raw, `"relevance_score":0.9`) {
		t.Fatalf("the saved media group could not answer: %d %s", code, raw)
	}
	mu.Lock()
	defer mu.Unlock()
	if joined := strings.Join(got, ","); joined != "first:/v1/rerank:vendor/rerank:high,second:/v1/rerank:rerank:high" {
		t.Fatalf("the media group's members lost their literal ids or alias: %s", joined)
	}
}

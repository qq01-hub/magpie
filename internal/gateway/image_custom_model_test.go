package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestCustomOpenAIImageAPIUsesImagesRouteAndModelWire(t *testing.T) {
	fresh(t)
	var path string
	var body []byte
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":[{"b64_json":"aW1hZ2U="}]}`)
	}))
	t.Cleanup(up.Close)
	p := provider.Provider{ID: "relay", Name: "Relay", Chat: up.URL + "/v1", Key: "key", MediaAPI: provider.MediaOpenAI, Models: []string{"image-2.6"}}
	if err := provider.Save(p); err != nil {
		t.Fatal(err)
	}
	if _, _, err := provider.SetModelID("relay/image-2.6", "gpt-image-2.6"); err != nil {
		t.Fatal(err)
	}
	if err := provider.SetUpstreamName("relay/gpt-image-2.6", "image-2.6"); err != nil {
		t.Fatal(err)
	}
	s := New()
	if _, code, err := s.drawAsked(context.Background(), p, "gpt-image-2.6", drawing{Prompt: "probe", N: 1}); err != nil || code != http.StatusOK {
		t.Fatalf("drawAsked = %d, %v", code, err)
	}
	if path != "/v1/images/generations" {
		t.Fatalf("upstream path %q, want images API", path)
	}
	var got map[string]any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if got["model"] != "image-2.6" {
		t.Fatalf("upstream model %v, want image-2.6", got["model"])
	}
	if _, code, err := s.drawAsked(context.Background(), p, "image-2.6", drawing{Prompt: "direct", N: 1}); err != nil || code != http.StatusOK {
		t.Fatalf("drawAsked direct = %d, %v", code, err)
	}
	if path != "/v1/images/generations" {
		t.Fatalf("direct upstream path %q, want images API", path)
	}
	var direct map[string]any
	if err := json.Unmarshal(body, &direct); err != nil {
		t.Fatal(err)
	}
	if direct["model"] != "image-2.6" {
		t.Fatalf("direct upstream model %v, want image-2.6", direct["model"])
	}
	_, code, err := s.drawAsked(context.Background(), p, "gpt-image-2.6", drawing{
		Prompt: "edit",
		N:      1,
		Images: []picture{{Mime: "image/png", Data: []byte("png")}},
	})
	if err != nil || code != http.StatusOK {
		t.Fatalf("drawAsked edit = %d, %v", code, err)
	}
	if path != "/v1/images/edits" {
		t.Fatalf("edit upstream path %q, want images edits", path)
	}
	if !strings.Contains(string(body), "image-2.6") {
		t.Fatalf("edit body does not contain upstream model: %s", body)
	}
}

func TestCustomOpenAIMediaAPIAnd403PointToImages(t *testing.T) {
	p := provider.Provider{Chat: "https://relay.example/v1", MediaAPI: provider.MediaOpenAI}
	if got := viaFor(p, "image-2.6"); got != viaImages {
		t.Fatalf("viaFor = %v, want images API", got)
	}
	if !pointsAway(viaChat, http.StatusForbidden, errors.New("use /v1/images/generations")) {
		t.Fatal("403 pointing to images API did not trigger fallback")
	}
}

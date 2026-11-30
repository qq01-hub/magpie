package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestBoCloudPreset(t *testing.T) {
	p, err := FromPreset("bocloud")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "BoCloud" || p.Chat != "https://bomate.cn/v1" || !slices.Equal(p.Speaks(), []Protocol{Chat}) {
		t.Fatalf("want BoCloud's Chat-only API, got %q %q %v", p.Name, p.Chat, p.Speaks())
	}
	if p.Icon != "bocoder-color" {
		t.Fatalf("want the official BoCoder logo, got %q", p.Icon)
	}
	if p.Ready() {
		t.Fatal("BoCloud requires its own API key")
	}
	p.Key = "test-key"
	if !p.Ready() {
		t.Fatal("BoCloud with its own API key is not ready")
	}
}

func TestBoCloudModels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"object":"list","data":[{"id":"BoCloud-2.0"},{"id":"deepseek-v4.1-flash"},{"id":"deepseek-v4-pro"},{"id":"Tima-3.4"}]}`))
	}))
	defer srv.Close()
	p, err := FromPreset("bocloud")
	if err != nil {
		t.Fatal(err)
	}
	p.Chat = srv.URL + "/v1"
	p.Key = "test-key"
	models, err := p.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, m := range models {
		ids = append(ids, m.ID)
	}
	slices.Sort(ids)
	if !slices.Equal(ids, []string{"BoCloud-2.0", "Tima-3.4", "deepseek-v4-pro", "deepseek-v4.1-flash"}) {
		t.Fatalf("discovered models: %v", ids)
	}
	p.Key = "wrong-key"
	if _, err := p.List(context.Background()); err == nil {
		t.Fatal("an invalid key must not list models")
	}
}

package agent

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// unsetEmbed on settings with no memory object (a missing or null memory)
// must not panic: there is nothing of magpie's to put back.
func TestAlmaUnsetEmbedMissingMemory(t *testing.T) {
	syncHome(t)
	for _, settings := range []string{`{"chat":{"defaultModel":"pid:x"}}`, `{"memory":null}`, `{"memory":"no"}`} {
		srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			rw.Header().Set("Content-Type", "application/json")
			rw.Write([]byte(settings))
		}))
		old := almaAPI
		almaAPI = srv.URL
		func() {
			defer func() { almaAPI = old; srv.Close() }()
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("settings %s: unsetEmbed panicked: %v", settings, r)
				}
			}()
			if err := almaHere.unsetEmbed("pid"); err != nil {
				t.Fatalf("settings %s: %v", settings, err)
			}
		}()
	}
}

// A change to Alma's settings sends only the subtree magpie changes, as
// Alma deep-merges a PUT: another setting saved in Alma's window meanwhile
// stays.
func TestAlmaSettingsPutOnlyChangedSubtree(t *testing.T) {
	syncHome(t)
	var put map[string]any
	settings := map[string]any{
		"chat":     map[string]any{"defaultModel": "own:gpt-4o", "temperature": 0.7},
		"memory":   map[string]any{"enabled": true, "embeddingModel": "pid:emb"},
		"imageGen": map[string]any{"model": "pid:img", "aspectRatio": "16:9"},
		"general":  map[string]any{"theme": "dark"},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		if r.Method == "GET" {
			json.NewEncoder(rw).Encode(settings)
			return
		}
		put = nil
		json.NewDecoder(r.Body).Decode(&put)
		// another settings change made in Alma's window meanwhile
		settled := map[string]any{"chat": map[string]any{"defaultModel": "pid:m"}, "imageGen": map[string]any{"model": ""}, "memory": map[string]any{"embeddingModel": ""}, "general": map[string]any{"theme": "light"}}
		json.NewEncoder(rw).Encode(settled)
	}))
	t.Cleanup(srv.Close)
	old := almaAPI
	almaAPI = srv.URL
	t.Cleanup(func() { almaAPI = old })
	s := &almaSide{id: "alma", api: func(bool) string { return srv.URL }, down: errAlmaDown}
	if err := s.setDefault("pid:m"); err != nil {
		t.Fatal(err)
	}
	if b, _ := json.Marshal(put); string(b) != `{"chat":{"defaultModel":"pid:m"}}` {
		t.Fatalf("setDefault PUT %s, want only chat.defaultModel", b)
	}
	if err := s.putImage("pid:img"); err != nil {
		t.Fatal(err)
	}
	if b, _ := json.Marshal(put); string(b) != `{"imageGen":{"model":"pid:img"}}` {
		t.Fatalf("putImage PUT %s, want only imageGen.model", b)
	}
	if err := s.unsetEmbed("pid"); err != nil {
		t.Fatal(err)
	}
	if b, _ := json.Marshal(put); string(b) != `{"memory":{"embeddingModel":""}}` {
		t.Fatalf("unsetEmbed PUT %s, want only memory.embeddingModel", b)
	}
}

package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/plugin"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/testenv"
)

func TestProviderPageAfterPluginSignIn(t *testing.T) {
	bun := testenv.Bun(t)
	dir := t.TempDir()
	testenv.SetHome(t, dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, "cache"))
	t.Setenv("MAGPIE_BUN", bun)
	t.Setenv("MAGPIE_PLUGIN_MARKET", "off")
	started, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := sync.OnceFunc(func() { close(release) })
	vendor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		once.Do(func() { close(started) })
		select {
		case <-release:
			_, _ = w.Write([]byte("signed-in"))
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(vendor.Close)
	t.Cleanup(plugin.Settle)
	t.Cleanup(unblock)
	t.Setenv("FAKE_MODELS", vendor.URL)
	spec, err := filepath.Abs("../plugin/testdata/fake/index.js")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plugin.Add(t.Context(), spec); err != nil {
		t.Fatal(err)
	}
	if _, err := plugin.Providers(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.PluginAPIKey(t.Context(), "fakeco", 0, nil, "full"); err != nil {
		t.Fatal(err)
	}
	plugin.Cached()
	select {
	case <-started:
	case <-time.After(10 * time.Second):
		t.Fatal("the authenticated plugin listing never started")
	}
	mux := http.NewServeMux()
	providerRoutes(mux, nil)
	handler := held(mux)
	read := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	decode := func(w *httptest.ResponseRecorder) providersJSON {
		t.Helper()
		var s providersJSON
		if err := json.Unmarshal(w.Body.Bytes(), &s); err != nil || w.Code != 200 {
			t.Fatalf("providers response: %d, %v", w.Code, err)
		}
		return s
	}
	if !decode(read("/api/providers")).Fetching {
		t.Error("regular page read lost the outstanding plugin listing")
	}
	wait := make(chan *httptest.ResponseRecorder, 1)
	go func() { wait <- read("/api/providers?wait=1") }()
	select {
	case <-wait:
		t.Fatal("post-sign-in read returned before the model list")
	case <-time.After(150 * time.Millisecond):
	}
	unblock()
	s := decode(<-wait)
	for _, p := range s.Providers {
		if p.ID == provider.PluginID("fakeco") && slices.ContainsFunc(p.Models, func(m modelJSON) bool { return m.ID == "fake-signed-in" }) {
			return
		}
	}
	t.Fatal("first post-sign-in read did not include the signed-in account's model")
}

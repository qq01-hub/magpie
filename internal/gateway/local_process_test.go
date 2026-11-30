package gateway

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/provider"
)

// #8119: a local caller whose User-Agent says only Go-http-client keeps that
// agent for routing and usage, but its route names the program behind the
// request. The first request does not wait for the process table; the next
// on the same connection has the name. An agent in the token is left alone.
func TestRouteNamesLocalLibraryProcess(t *testing.T) {
	fresh(t)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":1}}`)
	}))
	defer up.Close()
	if err := provider.Save(provider.Provider{ID: "plan", Name: "Plan", Key: "k", Chat: up.URL + "/v1", Models: []string{"m1"}}); err != nil {
		t.Fatal(err)
	}
	var looked atomic.Int32
	processes := &ownerCache{look: func(_ context.Context, conn connOwner) string {
		looked.Add(1)
		if conn.local != netip.MustParseAddrPort("127.0.0.1:50000") ||
			conn.remote != netip.MustParseAddrPort("127.0.0.1:3425") {
			t.Errorf("connection %v -> %v", conn.local, conn.remote)
		}
		return "helper.exe"
	}}
	was := clientProcesses
	clientProcesses = processes
	t.Cleanup(func() { clientProcesses = was })
	srv := New()
	call := func(key string) Route {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(chatReq))
		req.RemoteAddr = "127.0.0.1:50000"
		req = req.WithContext(context.WithValue(req.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 3425}))
		req.Header.Set("User-Agent", "Go-http-client/1.1")
		if key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		return lastRoute(srv)
	}
	first := call("magpie")
	if first.Agent != "Go-http-client" || first.Process != "" {
		t.Fatalf("first route agent %q process %q", first.Agent, first.Process)
	}
	deadline := time.Now().Add(10 * time.Second)
	for processes.of(connOwner{
		local:  netip.MustParseAddrPort("127.0.0.1:50000"),
		remote: netip.MustParseAddrPort("127.0.0.1:3425"),
	}) == "" {
		if time.Now().After(deadline) {
			t.Fatal("process never found")
		}
		time.Sleep(5 * time.Millisecond)
	}
	second := call("magpie")
	if second.Agent != "Go-http-client" || second.Process != "helper.exe" {
		t.Fatalf("second route agent %q process %q", second.Agent, second.Process)
	}
	if named := call("magpie-helper"); named.Process != "" {
		t.Fatalf("a named agent read the process table: %q", named.Process)
	}
	if n := looked.Load(); n != 1 {
		t.Fatalf("looked up %d times", n)
	}
}

func TestLibraryOnlyCaller(t *testing.T) {
	for _, tc := range []struct {
		name, ua, key, agent string
		want                 bool
	}{
		{name: "no User-Agent", want: true},
		{name: "HTTP library", ua: "python-httpx/0.28.1", want: true},
		{name: "known agent", ua: "claude-cli/2.1.0"},
		{name: "agent token", ua: "Go-http-client/1.1", key: "magpie-helper"},
		{name: "agent path", ua: "Go-http-client/1.1", agent: "helper"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
			if tc.ua != "" {
				req.Header.Set("User-Agent", tc.ua)
			}
			if tc.key != "" {
				req.Header.Set("Authorization", "Bearer "+tc.key)
			}
			if tc.agent != "" {
				req = req.WithContext(context.WithValue(req.Context(), agentPathCtx{}, tc.agent))
			}
			if got := libraryOnlyCaller(req); got != tc.want {
				t.Fatalf("libraryOnlyCaller = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestLocalProcessOnlyLoopback(t *testing.T) {
	var looked atomic.Bool
	was := clientProcesses
	clientProcesses = &ownerCache{look: func(context.Context, connOwner) string {
		looked.Store(true)
		return "helper.exe"
	}}
	t.Cleanup(func() { clientProcesses = was })

	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	req.RemoteAddr = "192.0.2.1:50000"
	req = req.WithContext(context.WithValue(req.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 3425}))
	req.Header.Set("User-Agent", "Go-http-client/1.1")
	if got := localProcessOf(req); got != "" {
		t.Fatalf("non-loopback caller named process %q", got)
	}
	if looked.Load() {
		t.Fatal("non-loopback caller read the process table")
	}
}

func TestOwnerCacheBoundsLookups(t *testing.T) {
	started := make(chan connOwner, 1)
	release := make(chan struct{}, 2)
	cache := &ownerCache{
		look: func(_ context.Context, conn connOwner) string {
			started <- conn
			<-release
			return "helper.exe"
		},
		maxConns:   8,
		maxLookups: 1,
	}
	first := connOwner{local: netip.MustParseAddrPort("127.0.0.1:50001"), remote: netip.MustParseAddrPort("127.0.0.1:3425")}
	second := connOwner{local: netip.MustParseAddrPort("127.0.0.1:50002"), remote: netip.MustParseAddrPort("127.0.0.1:3425")}

	cache.of(first)
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("first lookup did not start")
	}
	cache.of(second)
	cache.mu.Lock()
	if cache.running != 1 || cache.m[second].looking {
		t.Fatalf("cache allowed %d lookups, second looking = %v", cache.running, cache.m[second].looking)
	}
	cache.mu.Unlock()

	release <- struct{}{}
	waitOwnerDone(t, cache, first)
	cache.of(second)
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("second lookup did not start after a slot opened")
	}
	release <- struct{}{}
	waitOwnerDone(t, cache, second)
}

func TestOwnerCacheFullKeepsOpenConnections(t *testing.T) {
	cache := &ownerCache{
		look:       func(context.Context, connOwner) string { return "helper.exe" },
		maxConns:   2,
		maxLookups: 2,
	}
	first := connOwner{local: netip.MustParseAddrPort("127.0.0.1:50001"), remote: netip.MustParseAddrPort("127.0.0.1:3425")}
	second := connOwner{local: netip.MustParseAddrPort("127.0.0.1:50002"), remote: netip.MustParseAddrPort("127.0.0.1:3425")}
	third := connOwner{local: netip.MustParseAddrPort("127.0.0.1:50003"), remote: netip.MustParseAddrPort("127.0.0.1:3425")}
	cache.of(first)
	cache.of(second)
	waitOwnerDone(t, cache, first)
	waitOwnerDone(t, cache, second)

	if got := cache.of(third); got != "" {
		t.Fatalf("full cache named a new connection %q", got)
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if _, ok := cache.m[first]; !ok {
		t.Fatal("full cache forgot the first open connection")
	}
	if _, ok := cache.m[second]; !ok {
		t.Fatal("full cache forgot the second open connection")
	}
	if _, ok := cache.m[third]; ok {
		t.Fatal("full cache kept the rejected connection")
	}
}

func TestCleanProcessNameKeepsBaseName(t *testing.T) {
	for in, want := range map[string]string{
		`C:\Program Files\Runner\helper.exe`: "helper.exe",
		"/usr/local/bin/worker":              "worker",
		"plain":                              "plain",
		"/":                                  "",
		"..":                                 "",
	} {
		if got := cleanProcessName(in); got != want {
			t.Errorf("cleanProcessName(%q) = %q, want %q", in, got, want)
		}
	}
}

func waitOwnerDone(t *testing.T, cache *ownerCache, conn connOwner) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for {
		cache.mu.Lock()
		done := cache.m[conn] != nil && cache.m[conn].done
		cache.mu.Unlock()
		if done {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("lookup did not finish")
		}
		time.Sleep(time.Millisecond)
	}
}

package agent

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	syncatomic "sync/atomic"
	"testing"
	"time"
)

// The agent package runs through testenv like every package with its own
// TestMain. A normal test therefore sees testenv's refusal before a public
// request can leave the machine.
func TestStaysOffTheNetwork(t *testing.T) {
	tr := http.DefaultTransport.(*http.Transport)
	wasDial, wasProxy := tr.DialContext, tr.Proxy
	t.Cleanup(func() { tr.DialContext, tr.Proxy = wasDial, wasProxy })

	// On code without RunIn's guard, send the request to a local proxy so
	// the red run still makes no DNS query or public request.
	guarded := false
	if tr.DialContext != nil {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_, err := tr.DialContext(ctx, "tcp", "public.example.invalid")
		guarded = err != nil && strings.Contains(err.Error(), "tests stay off the network")
	}
	var asked syncatomic.Bool
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Store(true)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(proxy.Close)
	if !guarded {
		proxyURL, err := url.Parse(proxy.URL)
		if err != nil {
			t.Fatal(err)
		}
		tr.Proxy = http.ProxyURL(proxyURL)
	}

	resp, err := (&http.Client{Timeout: 2 * time.Second}).Get("http://public.example.invalid/latest")
	if resp != nil {
		resp.Body.Close()
	}
	if err == nil || !strings.Contains(err.Error(), "tests stay off the network") {
		t.Fatalf("public host: %v, want testenv's refusal", err)
	}
	if asked.Load() {
		t.Fatal("the local proxy was asked to carry the public request")
	}
}

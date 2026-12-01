package gateway

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/usage"
)

// A usage row names the host and wire protocol of the try it records, not
// the provider id, the client's protocol or a later endpoint.
func TestGroupUsageRowsKeepEachUpstreamTarget(t *testing.T) {
	fresh(t)
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, anthropicRefusal)
	}))
	t.Cleanup(first.Close)
	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, chatOK)
	}))
	t.Cleanup(second.Close)
	if err := provider.Save(provider.Provider{ID: "a", Name: "A", Key: "k", Models: []string{"m"}, Anthropic: first.URL}); err != nil {
		t.Fatal(err)
	}
	if err := provider.Save(provider.Provider{ID: "b", Name: "B", Key: "k", Models: []string{"m"}, Chat: second.URL + "/v1"}); err != nil {
		t.Fatal(err)
	}
	refusalGroup(t, "a/m", "b/m")

	code, body := sendTo(New(), "/v1/messages", `{"model":"group/g","max_tokens":10,"messages":[{"role":"user","content":"hi"}]}`)
	if code != http.StatusOK || !strings.Contains(body, "hello") {
		t.Fatalf("%d %s", code, body)
	}
	rows := usage.Load(time.Time{})
	if len(rows) != 2 {
		t.Fatalf("usage rows: %+v", rows)
	}
	want := []struct {
		provider string
		host     string
		protocol string
		status   int
	}{
		{"a", provider.HostOf(first.URL), string(provider.Anthropic), http.StatusBadRequest},
		{"b", provider.HostOf(second.URL), string(provider.Chat), http.StatusOK},
	}
	for i, c := range want {
		row := rows[i]
		if row.Provider != c.provider || row.UpstreamHost != c.host || row.UpstreamProtocol != c.protocol || row.Status != c.status {
			t.Errorf("row %d: %+v, want provider %s, host %s, protocol %s, status %d", i, row, c.provider, c.host, c.protocol, c.status)
		}
	}
	if !rows[0].HandedOn || rows[1].HandedOn {
		t.Fatalf("handoff rows: %+v", rows)
	}
}

func TestUpstreamUsageTargetStripsURLDetails(t *testing.T) {
	one := provider.Provider{ID: "one", Chat: "https://u:p@API.Example.com:8443/v1/chat/completions?key=query#fragment"}
	two := provider.Provider{ID: "two", Chat: "https://v:q@api.example.com:8443/v1"}
	host, protocol := upstreamUsage(one, provider.Chat)
	otherHost, otherProtocol := upstreamUsage(two, provider.Chat)
	if host != "api.example.com:8443" || otherHost != host || protocol != "chat" || otherProtocol != protocol {
		t.Fatalf("one: %q %q, two: %q %q", host, protocol, otherHost, otherProtocol)
	}

	responses := provider.Provider{Responses: "https://u:p@responses.example/v1/responses?view=full#top"}
	host, protocol = upstreamUsage(responses, provider.Responses)
	if host != "responses.example" || protocol != "responses" {
		t.Fatalf("Responses: %q %q", host, protocol)
	}

	ipv6 := provider.Provider{Anthropic: "http://u:p@[2001:db8::1]:9443/v1/messages"}
	host, protocol = upstreamUsage(ipv6, provider.Anthropic)
	if host != "[2001:db8::1]:9443" || protocol != "anthropic" {
		t.Fatalf("IPv6: %q %q", host, protocol)
	}

	gemini := provider.Provider{Gemini: "https://gemini.example/gemini?key=query#top"}
	host, protocol = upstreamUsage(gemini, provider.Gemini)
	if host != "gemini.example" || protocol != "gemini" {
		t.Fatalf("Gemini: %q %q", host, protocol)
	}
}

func TestUpstreamUsageTargetStaysEmptyWhenOpaque(t *testing.T) {
	plugin := provider.PluginForTest("opaque", "opaque")
	plugin.Responses = "plugin://opaque/v1"
	host, protocol := upstreamUsage(plugin, provider.Responses)
	if host != "" || protocol != "" {
		t.Fatalf("plugin: %q %q", host, protocol)
	}

	host, protocol = upstreamTarget("https://generativelanguage.googleapis.com/v1", provider.CodeAssist)
	if host != "generativelanguage.googleapis.com" || protocol != "" {
		t.Fatalf("known host with an unsupported protocol: %q %q", host, protocol)
	}
}

package gateway

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

func TestClaudeSearchHasOneImplementation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		all      bool
		api      bool
		searcher bool
		web      bool
		tools    []string
	}{
		{name: "native by default", api: true, web: true, tools: []string{"read_file"}},
		{name: "magpie when SearchAll is on", all: true, api: true, tools: []string{"read_file", "web_search"}},
		{name: "native without magpie search", all: true, web: true, tools: []string{"read_file"}},
		{name: "native for magpies own search", all: true, api: true, searcher: true, web: true, tools: []string{"read_file"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fresh(t)
			forgetSearchKeys()
			st := settings.Load()
			st.SearchAll, st.Searcher = tc.all, "off"
			if err := settings.Save(st); err != nil {
				t.Fatal(err)
			}
			if tc.api {
				api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					t.Error("preparing a Claude turn must not call the search API")
					io.WriteString(w, `{"results":[]}`)
				}))
				defer api.Close()
				if err := provider.SetSearchAPI(provider.SearchAPI{Vendor: "tavily", Key: "test-key", URL: api.URL}); err != nil {
					t.Fatal(err)
				}
			}
			const body = `{"model":"claude-sonnet-5","max_tokens":100,"tools":[{"name":"read_file","input_schema":{"type":"object"}},{"type":"web_search_20250305","name":"web_search"}],"messages":[{"role":"user","content":"Search for the latest Go release"}]}`
			s := New()
			t.Cleanup(s.subscription.abortAll)
			var prepared *Request
			start := func(_ context.Context, req *Request) (*subscriptionRun, <-chan Event, error) {
				prepared = req
				events := make(chan Event, 3)
				events <- Event{Kind: KStart, MsgID: "m", Model: "claude-sonnet-5"}
				events <- Event{Kind: KText, Text: "answer"}
				events <- Event{Kind: KStop, Stop: "stop"}
				close(events)
				return &subscriptionRun{bridge: s.subscription}, events, nil
			}
			ctx := context.Background()
			if tc.searcher {
				ctx = context.WithValue(ctx, searchingKey{}, true)
			}
			r := httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader(body)).WithContext(ctx)
			w := httptest.NewRecorder()
			if code, msg := s.serveSubscription(w, r, provider.Anthropic, "Claude Code", "claude-sonnet-5", "", []byte(body), &Usage{}, start); code != http.StatusOK {
				t.Fatalf("Claude turn: %d %s", code, msg)
			}
			if prepared == nil || !strings.Contains(w.Body.String(), "answer") {
				t.Fatalf("Claude turn was not answered: %s", w.Body)
			}
			var names []string
			for _, tool := range bridgeTools(prepared) {
				names = append(names, tool.Name)
			}
			if prepared.WebSearch != tc.web || !slices.Equal(names, tc.tools) {
				t.Fatalf("WebSearch=%v MCP tools=%v, want %v and %v", prepared.WebSearch, names, tc.web, tc.tools)
			}
			args := claudeCLIArgs(prepared.Model, "{}", "", prepared.WebSearch)
			i := slices.Index(args, "--tools")
			want := ""
			if tc.web {
				want = "WebSearch"
			}
			if i < 0 || i+1 >= len(args) || args[i+1] != want {
				t.Fatalf("Claude CLI tools: %v, want --tools %q", args, want)
			}
		})
	}
}

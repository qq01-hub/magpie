package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/access"
	"github.com/yetone/magpie/internal/plugin"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

func TestAgySearchHistoryScopeAndExpiry(t *testing.T) {
	fresh(t)
	r := httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
	r.Header.Set("session_id", "original-session")
	r = r.WithContext(access.WithIdentity(r.Context(), access.Identity{KeyID: "original-key"}))
	p := provider.PluginForTest("original-provider", "agy-cli")
	h := agySearchHistory(r, p, "original-model")
	h.dir = t.TempDir()
	events := []Event{{Kind: KSearch, Text: "query"}}
	h.save([]Part{{Kind: ToolCall, ID: "toolu_search", Name: "web_search", Args: json.RawMessage(`{"query":"query"}`)}},
		[]Part{{Kind: ToolResult, CallID: "toolu_search", Text: "full original result"}}, events)
	raw, err := json.Marshal(responsesSearchItem(events[0].ID, "query", nil))
	if err != nil {
		t.Fatal(err)
	}
	var item rItem
	if err := json.Unmarshal(raw, &item); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, model string
		change      func(*http.Request, *provider.Provider) *http.Request
	}{
		{"session", "original-model", func(r *http.Request, _ *provider.Provider) *http.Request {
			r.Header.Set("session_id", "different-session")
			return r
		}},
		{"subagent", "original-model", func(r *http.Request, _ *provider.Provider) *http.Request {
			r.Header.Set("x-claude-code-agent-id", "different-subagent")
			return r
		}},
		{"caller key", "original-model", func(r *http.Request, _ *provider.Provider) *http.Request {
			return r.WithContext(access.WithIdentity(r.Context(), access.Identity{KeyID: "different-key"}))
		}},
		{"provider", "original-model", func(r *http.Request, p *provider.Provider) *http.Request { p.ID = "different-provider"; return r }},
		{"model", "different-model", func(r *http.Request, _ *provider.Provider) *http.Request { return r }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := p
			otherRequest := tc.change(r.Clone(r.Context()), &p)
			other := agySearchHistory(otherRequest, p, tc.model)
			other.dir = h.dir
			if _, n := other.restore([]rItem{item}); n != 0 {
				t.Fatal("restored another scope's search")
			}
		})
	}
	files, err := os.ReadDir(h.dir)
	if err != nil || len(files) != 1 {
		t.Fatalf("cache files = %d, %v", len(files), err)
	}
	path := filepath.Join(h.dir, files[0].Name())
	expired := time.Now().Add(-7 * time.Hour)
	if err := os.Chtimes(path, expired, expired); err != nil {
		t.Fatal(err)
	}
	if _, n := h.restore([]rItem{item}); n != 0 {
		t.Fatal("restored an expired but valid encrypted record")
	}
	now := time.Now()
	if err := os.Chtimes(path, now, now); err != nil {
		t.Fatal(err)
	}
	if got, n := h.restore([]rItem{item}); n != 1 || got[1].Parts[0].Text != "full original result" {
		t.Fatalf("the live original scope lost its result: %v, %d", got, n)
	}
}

func TestAgySearchHistoryAccountScope(t *testing.T) {
	fresh(t)
	const spec = "@example/agy-history-fixture"
	if err := os.MkdirAll(settings.Dir(), 0700); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]any{
		"plugins.json": map[string]any{"plugins": []map[string]string{{"spec": spec}}},
		"plugin-auth.json": map[string]map[string]string{
			"agy-cli": {"type": "api", "key": "fixture-one"}, "agy-cli#2": {"type": "api", "key": "fixture-two"},
		},
		"logins.json": []map[string]any{
			{"agent": "plugin:agy-cli", "user": "first", "home": "agy-cli", "on": true},
			{"agent": "plugin:agy-cli", "user": "second", "home": "agy-cli#2", "on": true},
		},
	} {
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(settings.Dir(), name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	plugin.UseCached([]plugin.Provider{{ID: "agy-cli", Spec: spec, Name: "AGY fixture", Methods: []plugin.Method{{Type: "api"}},
		Accounts: []plugin.Account{{Key: "agy-cli", Type: "api"}, {Key: "agy-cli#2", Type: "api"}}}})
	t.Cleanup(func() { plugin.UseCached(nil) })
	var accounts []provider.AccountOn
	for _, p := range provider.All() {
		if p.PluginProvider() == "agy-cli" {
			accounts = p.AccountsOn()
			break
		}
	}
	if len(accounts) != 2 || accounts[0].ID != accounts[1].ID || accounts[0].PluginAccountKey() == "" || accounts[0].PluginAccountKey() == accounts[1].PluginAccountKey() {
		t.Fatalf("fixture did not create distinct plugin account keys: %+v", accounts)
	}
	r := httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
	r.Header.Set("session_id", "same-session")
	h := agySearchHistory(r, accounts[0].Provider, "same-model")
	h.dir = t.TempDir()
	events := []Event{{Kind: KSearch, Text: "query"}}
	h.save([]Part{{Kind: ToolCall, ID: "toolu_search", Name: "web_search", Args: json.RawMessage(`{"query":"query"}`)}},
		[]Part{{Kind: ToolResult, CallID: "toolu_search", Text: "account-specific result"}}, events)
	raw, _ := json.Marshal(responsesSearchItem(events[0].ID, "query", nil))
	var item rItem
	if err := json.Unmarshal(raw, &item); err != nil {
		t.Fatal(err)
	}
	other := agySearchHistory(r, accounts[1].Provider, "same-model")
	other.dir = h.dir
	if _, n := other.restore([]rItem{item}); n != 0 {
		t.Fatal("restored a search from another account of the same provider")
	}
	if got, n := h.restore([]rItem{item}); n != 1 || got[1].Parts[0].Text != "account-specific result" {
		t.Fatalf("original account lost its search: %+v, %d", got, n)
	}
}

// A real search round, including text before parallel calls, must be the
// same prefix when a Responses client returns only search references
func TestAgySearchHistorySearchRoundsReconnect(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(map[bool]string{false: "whole", true: "stream"}[stream], func(t *testing.T) {
			fresh(t)
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			arrived := make(chan string, 2)
			release := make(chan struct{})
			search := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				query := r.URL.Query().Get("q")
				arrived <- query
				select {
				case <-release:
				case <-r.Context().Done():
					return
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"results":[{"title":%q,"url":"https://example.org/%s","content":%q}]}`, query, query, "original snippet for "+query)
			}))
			defer search.Close()
			if err := provider.SetSearchAPI(provider.SearchAPI{Vendor: "searxng", URL: search.URL}); err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest(http.MethodPost, "/v1/responses", nil).WithContext(ctx)
			r.Header.Set("session_id", "parallel-search-turn")
			p := provider.PluginForTest("agy", "agy-cli")
			p.Name, p.Anthropic = "Scripted AGY", "http://agy.invalid"
			const initial = `{"model":"model","input":[{"role":"user","content":"ask"}],"tools":[{"type":"function","name":"echo","parameters":{"type":"object","properties":{}}}]}`
			q, err := readResponsesWithSearch([]byte(initial), false, false, agySearchHistory(r, p, "model"))
			if err != nil {
				t.Fatal(err)
			}
			captured := make(chan []byte, 2)
			s := New()
			s.client = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.URL.Scheme+"://"+req.URL.Host == search.URL {
					return http.DefaultTransport.RoundTrip(req)
				}
				if req.URL.Host != "agy.invalid" {
					return nil, fmt.Errorf("unexpected upstream %s", req.URL.Host)
				}
				wire, err := io.ReadAll(req.Body)
				if err != nil {
					return nil, err
				}
				captured <- bytes.Clone(wire)
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(sse(
					`data: {"type":"message_start","message":{"id":"pending","role":"assistant","model":"model","content":[],"usage":{"input_tokens":12}}}`,
					`data: {"type":"content_block_start","index":0,"content_block":{"type":"tool_use","id":"toolu_pending","name":"echo","input":{}}}`,
					`data: {"type":"content_block_stop","index":0}`,
					`data: {"type":"message_delta","delta":{"stop_reason":"tool_use"},"usage":{"output_tokens":1}}`,
					`data: {"type":"message_stop"}`,
				)))}, nil
			})}
			in := make(chan Event, 8)
			for _, ev := range []Event{
				{Kind: KStart, MsgID: "parallel"},
				{Kind: KText, Text: "I will check both sources"},
				{Kind: KToolStart, ID: "toolu_first", Name: "web_search"},
				{Kind: KToolArgs, Text: `{"query":"first","num_results":7}`},
				{Kind: KToolStart, ID: "toolu_second", Name: "web_search"},
				{Kind: KToolArgs, Text: `{"query":"second","num_results":3}`},
				{Kind: KStop, Stop: "tool"},
			} {
				in <- ev
			}
			close(in)
			out := make(chan Event, 32)
			done := make(chan struct{})
			go func() {
				defer close(done)
				defer close(out)
				s.searchRounds(ctx, q, "web_search", in, s.askTranslated(p, provider.Anthropic, "model", r.Header, http.Header{}), out)
			}()
			queries := map[string]bool{}
			for range 2 {
				select {
				case query := <-arrived:
					queries[query] = true
				case <-ctx.Done():
					t.Fatal("parallel search calls did not both reach the local API")
				}
			}
			close(release)
			<-done
			if !queries["first"] || !queries["second"] {
				t.Fatalf("parallel search queries changed: %v", queries)
			}
			var events []Event
			for ev := range out {
				events = append(events, ev)
			}
			first, err := parseAnthropic(<-captured)
			if err != nil || len(first.Messages) != 3 || len(first.Messages[1].Parts) != 3 || len(first.Messages[2].Parts) != 2 {
				t.Fatalf("first upstream search prefix changed: %+v, %v", first, err)
			}
			if first.Messages[1].Parts[0].Text != "I will check both sources" || first.Messages[1].Parts[1].ID != "toolu_first" || first.Messages[1].Parts[2].ID != "toolu_second" ||
				!strings.Contains(first.Messages[2].Parts[0].Text, "original snippet for first") || !strings.Contains(first.Messages[2].Parts[1].Text, "original snippet for second") {
				t.Fatalf("search text, calls or snippets lost their order: %+v", first.Messages)
			}
			body, _ := responsesSearchReply(t, stream, events...)
			input := []any{map[string]any{"role": "user", "content": "ask"}}
			searches := 0
			for _, output := range body["output"].([]any) {
				item := output.(map[string]any)
				if item["type"] == "web_search_call" {
					delete(item["action"].(map[string]any), "sources")
					searches++
				}
				input = append(input, item)
			}
			if searches != 2 {
				t.Fatalf("client lost a search: %v", body)
			}
			input = append(input, map[string]any{"type": "function_call_output", "call_id": "toolu_pending", "output": "unique client result"})
			resumed, err := json.Marshal(map[string]any{"model": "model", "stream": stream, "input": input})
			if err != nil {
				t.Fatal(err)
			}
			rec := httptest.NewRecorder()
			if code, msg := s.translate(rec, r, p, provider.Responses, provider.Anthropic, "model", resumed, &Usage{}); code != http.StatusOK {
				t.Fatalf("reconnect failed: %d %s", code, msg)
			}
			got, err := parseAnthropic(<-captured)
			if err != nil || len(got.Messages) != 5 {
				t.Fatalf("reconnected upstream lost the search prefix: %+v, %v", got, err)
			}
			if !reflect.DeepEqual(got.Messages[:3], first.Messages) {
				t.Fatalf("reconnected search prefix differs\ngot: %+v\nwant: %+v", got.Messages[:3], first.Messages)
			}
			if last := got.Messages[4].Parts[0]; last.CallID != "toolu_pending" || last.Text != "unique client result" {
				t.Fatalf("pending client result changed: %+v", last)
			}
		})
	}
}

func TestAgySearchHistoryPruneLimits(t *testing.T) {
	for _, tc := range []struct {
		name              string
		count, size, keep int
	}{
		{"record count", 2049, 1, 2048},
		{"total bytes", 17, 1 << 20, 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			oldest := time.Now().Add(-time.Hour)
			for i := range tc.count {
				path := filepath.Join(dir, fmt.Sprintf("%064x", i))
				f, err := os.Create(path)
				if err != nil {
					t.Fatal(err)
				}
				err = f.Truncate(int64(tc.size))
				closeErr := f.Close()
				if err != nil || closeErr != nil {
					t.Fatalf("cache fixture: %v, %v", err, closeErr)
				}
				stamp := oldest.Add(time.Duration(i) * time.Second)
				if err := os.Chtimes(path, stamp, stamp); err != nil {
					t.Fatal(err)
				}
			}
			pruneSearchRounds(dir)
			files, err := os.ReadDir(dir)
			if err != nil || len(files) != tc.keep {
				t.Fatalf("retained %d records, %v; want %d", len(files), err, tc.keep)
			}
			if _, err := os.Stat(filepath.Join(dir, fmt.Sprintf("%064x", 0))); !os.IsNotExist(err) {
				t.Fatalf("oldest over-budget record retained: %v", err)
			}
		})
	}
	t.Run("oversized round", func(t *testing.T) {
		h := &searchHistory{t.TempDir(), "caller"}
		events := []Event{{Kind: KSearch, Text: "query"}}
		h.save([]Part{{Kind: ToolCall, ID: "toolu_search", Name: "web_search", Args: json.RawMessage(`{"query":"query"}`)}},
			[]Part{{Kind: ToolResult, CallID: "toolu_search", Text: strings.Repeat("x", 1<<20)}}, events)
		files, err := os.ReadDir(h.dir)
		if err != nil || len(files) != 0 || events[0].ID != "" {
			t.Fatalf("oversized round published a reference or file: %v, %v, %q", files, err, events[0].ID)
		}
	})
}

// Exercise translate's real parse selection and the Anthropic request that
// reaches the plugin boundary, with an in-memory transport instead of Bun
func TestAgySearchHistoryTranslationRestoresOriginalRound(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(map[bool]string{false: "whole", true: "stream"}[stream], func(t *testing.T) {
			fresh(t)
			r := httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
			r.Header.Set("session_id", "live-turn")
			p := provider.PluginForTest("agy", "agy-cli")
			p.Name, p.Anthropic = "Scripted AGY", "http://agy.invalid"
			h := agySearchHistory(r, p, "model")
			events := []Event{{Kind: KSearch, Text: "query"}}
			h.save([]Part{{Kind: ToolCall, ID: "toolu_original_search", Name: "web_search", Args: json.RawMessage(`{"query":"query","num_results":7}`)}},
				[]Part{{Kind: ToolResult, CallID: "toolu_original_search", Text: "full search result, including snippets"}}, events)
			search, _ := json.Marshal(responsesSearchItem(events[0].ID, "query", nil))
			body := []byte(fmt.Sprintf(`{"model":"model","stream":%t,"input":[{"role":"user","content":"ask"},%s,{"type":"function_call","name":"echo","call_id":"toolu_pending","arguments":"{}"},{"type":"function_call_output","call_id":"toolu_pending","output":"unique client result"}],"tools":[{"type":"function","name":"echo","parameters":{"type":"object","properties":{}}}]}`, stream, search))
			captured := make(chan []byte, 1)
			s := New()
			s.client = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				wire, err := io.ReadAll(req.Body)
				if err != nil {
					return nil, err
				}
				captured <- bytes.Clone(wire)
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(sse(
					`data: {"type":"message_start","message":{"id":"resumed","role":"assistant","model":"model","content":[],"usage":{"input_tokens":12}}}`,
					`data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":"resumed"}}`,
					`data: {"type":"content_block_stop","index":0}`,
					`data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":1}}`,
					`data: {"type":"message_stop"}`,
				)))}, nil
			})}
			rec := httptest.NewRecorder()
			if code, msg := s.translate(rec, r, p, provider.Responses, provider.Anthropic, "model", body, &Usage{}); code != http.StatusOK {
				t.Fatalf("translation failed: %d %s %s", code, msg, rec.Body.String())
			}
			wire := <-captured
			q, err := parseAnthropic(wire)
			if err != nil || len(q.Messages) != 5 {
				t.Fatalf("plugin did not receive the original search round before its client result: %s, %v", wire, err)
			}
			if call := q.Messages[1].Parts[0]; call.ID != "toolu_original_search" || string(call.Args) != `{"query":"query","num_results":7}` {
				t.Fatalf("original search call changed: %+v", call)
			}
			if result := q.Messages[2].Parts[0]; result.CallID != "toolu_original_search" || result.Text != "full search result, including snippets" {
				t.Fatalf("original search result changed: %+v", result)
			}
			if result := q.Messages[4].Parts[0]; result.CallID != "toolu_pending" || result.Text != "unique client result" {
				t.Fatalf("client result changed: %+v", result)
			}
		})
	}
}

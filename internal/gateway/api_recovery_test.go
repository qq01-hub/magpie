package gateway

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/provider"
)

// #9076: a relay's transient lack of capacity must not keep Claude on
// Gemini after the provider's own probe has answered on Messages again
func TestAPIRecoveryAfterDetection(t *testing.T) {
	for _, entry := range []string{"/v1/messages", "/v1/chat/completions"} {
		for _, recovery := range []string{"one", "many", "expiry"} {
			t.Run(entry+"/"+recovery, func(t *testing.T) {
				t.Setenv("XDG_CONFIG_HOME", t.TempDir())
				t.Setenv("XDG_CACHE_HOME", t.TempDir())
				var mu sync.Mutex
				recovered := false
				var paths []string
				up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					var body struct{ Stream bool }
					json.NewDecoder(r.Body).Decode(&body)
					mu.Lock()
					paths = append(paths, r.URL.Path)
					ok := recovered
					mu.Unlock()
					w.Header().Set("Content-Type", "application/json")
					switch {
					case strings.HasSuffix(r.URL.Path, "/v1/messages") && ok && body.Stream:
						w.Header().Set("Content-Type", "text/event-stream")
						io.WriteString(w, sse(
							"event: message_start\ndata: "+`{"type":"message_start","message":{"id":"msg_recovered","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"usage":{"input_tokens":3,"output_tokens":0}}}`,
							"event: content_block_start\ndata: "+`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
							"event: content_block_delta\ndata: "+`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"recovered"}}`,
							"event: content_block_stop\ndata: "+`{"type":"content_block_stop","index":0}`,
							"event: message_delta\ndata: "+`{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":1}}`,
							"event: message_stop\ndata: "+`{"type":"message_stop"}`))
					case strings.HasSuffix(r.URL.Path, "/v1/messages") && ok:
						io.WriteString(w, `{"id":"msg_recovered","type":"message","role":"assistant","model":"claude-opus-5-5","content":[{"type":"text","text":"recovered"}],"stop_reason":"end_turn","usage":{"input_tokens":3,"output_tokens":1}}`)
					case r.URL.Path == "/v1/messages":
						w.WriteHeader(503)
						io.WriteString(w, `{"error":{"message":"模型 claude-opus-5-5 暂无可用渠道"}}`)
					case strings.HasPrefix(r.URL.Path, "/v1beta/"):
						w.WriteHeader(500)
						io.WriteString(w, `{"error":{"message":"not implemented"}}`)
					default:
						w.WriteHeader(400)
						io.WriteString(w, `{"error":{"message":"Model does not support this protocol"}}`)
					}
				}))
				t.Cleanup(up.Close)
				p := provider.Provider{ID: "recovery-relay", Name: "Recovery relay", Key: "k", BaseAPI: "anthropic",
					Chat: up.URL + "/v1", Responses: up.URL + "/v1", Anthropic: up.URL, Gemini: up.URL + "/v1beta",
					Models: []string{"claude-opus-5-5", "claude-sonnet-5-5"}}
				if err := provider.Save(p); err != nil {
					t.Fatal(err)
				}
				srv := New()
				handler := srv.Handler()
				ask := func() *httptest.ResponseRecorder {
					rec := httptest.NewRecorder()
					handler.ServeHTTP(rec, httptest.NewRequest("POST", entry, strings.NewReader(`{"model":"recovery-relay/claude-opus-5-5","max_tokens":32,"messages":[{"role":"user","content":"hi"}]}`)))
					return rec
				}
				if rec := ask(); rec.Code != 500 || !strings.Contains(rec.Body.String(), "not implemented") {
					t.Fatalf("outage: %d %s", rec.Code, rec.Body.String())
				}
				if got := srv.usable(p, "claude-opus-5-5"); !slices.Equal(got, []provider.Protocol{provider.Gemini}) {
					t.Fatalf("outage did not reproduce the Gemini route: %v", got)
				}
				// A failed detection leaves the refusal in force
				if _, err := p.Detect(context.Background(), up.URL, "claude-opus-5-5"); err != nil {
					t.Fatal(err)
				}
				if got := srv.usable(p, "claude-opus-5-5"); !slices.Equal(got, []provider.Protocol{provider.Gemini}) {
					t.Fatalf("failed detection cleared the refusal: %v", got)
				}
				mu.Lock()
				recovered = true
				mu.Unlock()
				// A successful probe at an unsaved URL cannot revive the saved one
				draft := p
				draft.Anthropic = up.URL + "/draft"
				if out, err := draft.Detect(context.Background(), up.URL, "claude-opus-5-5"); err != nil || !out[2].OK {
					t.Fatalf("draft detection: %v %v", out, err)
				}
				if got := srv.usable(p, "claude-opus-5-5"); !slices.Equal(got, []provider.Protocol{provider.Gemini}) {
					t.Fatalf("draft detection cleared the saved URL's refusal: %v", got)
				}
				if recovery == "expiry" {
					// Advance the refusal's age without sleeping or changing the clock
					srv.mu.Lock()
					for key := range srv.apiRefusals {
						srv.apiRefusals[key] = time.Now().Add(-10 * time.Minute)
					}
					srv.mu.Unlock()
				} else if recovery == "many" {
					out, _, err := p.DetectModels(context.Background(), up.URL, []string{"claude-opus-5-5"})
					if err != nil || len(out) != 1 || !out[0].Results[2].OK {
						t.Fatalf("detection: %v %v", out, err)
					}
				} else {
					out, err := p.Detect(context.Background(), up.URL, "claude-opus-5-5")
					if err != nil || !out[2].OK {
						t.Fatalf("detection: %v %v", out, err)
					}
				}
				mu.Lock()
				paths = nil
				mu.Unlock()
				if rec := ask(); rec.Code != 200 || !strings.Contains(rec.Body.String(), "recovered") {
					t.Errorf("after successful detection: %d %s", rec.Code, rec.Body.String())
				}
				mu.Lock()
				got := slices.Clone(paths)
				mu.Unlock()
				if !slices.Equal(got, []string{"/v1/messages"}) {
					t.Errorf("after detection asked %v, want only /v1/messages", got)
				}
			})
		}
	}
}

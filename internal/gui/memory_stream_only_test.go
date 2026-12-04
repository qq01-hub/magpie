package gui

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"

	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/provider"
)

// Memory distill (completeVia, memdistill.Agent) and market translation
// (translateAbout, gateway.OwnAgent) send whole Messages requests that still
// succeed against a Messages relay that refuses stream:false or answers it
// empty (#8775).
func TestCompleteAsStreamOnlyMessagesRelay(t *testing.T) {
	for _, mode := range []string{"refuse", "empty"} {
		t.Run(mode, func(t *testing.T) {
			sandboxHome(t)
			var mu sync.Mutex
			var streams []bool
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body map[string]any
				json.NewDecoder(r.Body).Decode(&body)
				stream, _ := body["stream"].(bool)
				mu.Lock()
				streams = append(streams, stream)
				mu.Unlock()
				if !stream {
					w.Header().Set("Content-Type", "application/json")
					if mode == "refuse" {
						w.WriteHeader(http.StatusBadRequest)
						io.WriteString(w, `{"type":"error","error":{"type":"invalid_request_error","message":"Stream must be set to true"}}`)
					}
					return
				}
				w.Header().Set("Content-Type", "text/event-stream")
				io.WriteString(w,
					"event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"id\":\"msg_1\",\"type\":\"message\",\"role\":\"assistant\",\"model\":\"m1\",\"content\":[],\"stop_reason\":null,\"usage\":{\"input_tokens\":10,\"output_tokens\":1}}}\n\n"+
						"event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"text\",\"text\":\"\"}}\n\n"+
						"event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"[\\\"OK\\\"]\"}}\n\n"+
						"event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":0}\n\n"+
						"event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\",\"stop_sequence\":null},\"usage\":{\"output_tokens\":3}}\n\n"+
						"event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
			}))
			t.Cleanup(up.Close)
			if err := provider.Save(provider.Provider{ID: "relay", Name: "Relay", Anthropic: up.URL, Models: []string{"m1"}, Key: "k"}); err != nil {
				t.Fatal(err)
			}
			gw := gateway.New()
			prev := served.Swap(gw)
			t.Cleanup(func() { served.Store(prev) })

			got, err := completeVia(gw, context.Background(), "relay/m1", "", "sys", "user")
			if err != nil || got != `["OK"]` {
				t.Fatalf("completeVia: %q %v", got, err)
			}
			pickTranslate(t, "relay/m1")
			tr, err := translateAbout(context.Background(), "sys", "user")
			if err != nil || tr != `["OK"]` {
				t.Fatalf("translateAbout: %q %v", tr, err)
			}
			mu.Lock()
			asked := append([]bool(nil), streams...)
			mu.Unlock()
			if !reflect.DeepEqual(asked, []bool{true, true}) {
				t.Fatalf("relay asked stream=%v, want [true true]", asked)
			}
		})
	}
}

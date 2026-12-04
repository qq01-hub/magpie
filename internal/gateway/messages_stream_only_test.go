package gateway

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/memdistill"
	"github.com/yetone/magpie/internal/provider"
)

type streamOnlyMessagesRelay struct {
	*httptest.Server
	mu      sync.Mutex
	streams []bool
	mode    string // "refuse", "refuse422", "empty", "other400"
	reply   string
}

func newStreamOnlyMessagesRelay(t *testing.T, mode, reply string) *streamOnlyMessagesRelay {
	t.Helper()
	f := &streamOnlyMessagesRelay{mode: mode, reply: reply}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		stream := gjson.GetBytes(b, "stream").Bool()
		f.mu.Lock()
		f.streams = append(f.streams, stream)
		m, text := f.mode, f.reply
		f.mu.Unlock()
		if m == "other400" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, `{"type":"error","error":{"type":"invalid_request_error","message":"input is too long"}}`)
			return
		}
		if !stream {
			switch m {
			case "refuse":
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				io.WriteString(w, `{"type":"error","error":{"type":"invalid_request_error","message":"Stream must be set to true"}}`)
			case "refuse422":
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnprocessableEntity)
				io.WriteString(w, `{"type":"error","error":{"type":"invalid_request_error","message":"only supports streaming requests"}}`)
			case "empty":
				w.Header().Set("Content-Type", "application/json")
			default:
				w.Header().Set("Content-Type", "application/json")
				body, _ := json.Marshal(map[string]any{
					"id":          "msg_whole",
					"type":        "message",
					"role":        "assistant",
					"model":       "m1",
					"content":     []map[string]any{{"type": "text", "text": text}},
					"stop_reason": "end_turn",
					"usage":       map[string]any{"input_tokens": 12, "output_tokens": 5},
				})
				w.Write(body)
			}
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		part1, part2 := text, ""
		if len(text) > 4 {
			part1, part2 = text[:4], text[4:]
		}
		delta1, _ := json.Marshal(map[string]any{"type": "content_block_delta", "index": 1, "delta": map[string]any{"type": "text_delta", "text": part1}})
		delta2, _ := json.Marshal(map[string]any{"type": "content_block_delta", "index": 1, "delta": map[string]any{"type": "text_delta", "text": part2}})
		io.WriteString(w, sse(
			`event: message_start`+"\n"+`data: {"type":"message_start","message":{"id":"msg_s1","type":"message","role":"assistant","model":"m1","content":[],"stop_reason":null,"usage":{"input_tokens":12,"output_tokens":1}}}`,
			`event: content_block_start`+"\n"+`data: {"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":"","signature":""}}`,
			`event: content_block_delta`+"\n"+`data: {"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"Checking."}}`,
			`event: content_block_delta`+"\n"+`data: {"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"sig1"}}`,
			`event: content_block_stop`+"\n"+`data: {"type":"content_block_stop","index":0}`,
			`event: content_block_start`+"\n"+`data: {"type":"content_block_start","index":1,"content_block":{"type":"text","text":""}}`,
			`event: content_block_delta`+"\n"+`data: `+string(delta1),
			`event: content_block_delta`+"\n"+`data: `+string(delta2),
			`event: content_block_stop`+"\n"+`data: {"type":"content_block_stop","index":1}`,
			`event: message_delta`+"\n"+`data: {"type":"message_delta","delta":{"stop_reason":"end_turn","stop_sequence":null},"usage":{"output_tokens":5}}`,
			`event: message_stop`+"\n"+`data: {"type":"message_stop"}`,
		))
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *streamOnlyMessagesRelay) asked() []bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]bool(nil), f.streams...)
}

// Magpie's own whole asks on Messages (advisor, review, memory distill,
// OwnAgent) ask a Messages relay streamed and gather the stream (#8775), so a
// relay that refuses stream:false or answers it with an empty 200 still serves
// them. A provider with StreamOff keeps being asked whole.
func TestOwnMessagesAsksStreamed(t *testing.T) {
	for _, mode := range []string{"refuse", "empty"} {
		t.Run("advise/"+mode, func(t *testing.T) {
			fresh(t)
			relay := newStreamOnlyMessagesRelay(t, mode, "Check the error path first.")
			if err := provider.Save(provider.Provider{ID: "relay", Name: "Relay", Key: "k", Anthropic: relay.URL, Models: []string{"m1"}}); err != nil {
				t.Fatal(err)
			}
			q := &Request{Messages: []Message{{Role: "user", Parts: []Part{{Kind: Text, Text: "how to fix?"}}}}}
			said := []Part{{Kind: Text, Text: "Let me ask the advisor."}}
			// Simulate an agent's parent request context to verify ownAsk is
			// detected even when callerCtx holds another agent.
			parent := httptest.NewRequest("POST", "/v1/messages", nil)
			parent.Header.Set("User-Agent", "claude-cli/2.1.0 (external, cli)")
			ctx := context.WithValue(context.Background(), callerCtx{}, callerFrom(parent))
			got, err := New().advise(ctx, q, said, "relay/m1")
			if err != nil {
				t.Fatalf("advise: %v", err)
			}
			if got != "Check the error path first." {
				t.Fatalf("advice %q", got)
			}
			if asks := relay.asked(); !reflect.DeepEqual(asks, []bool{true}) {
				t.Fatalf("relay asked stream=%v, want [true]", asks)
			}
		})

		t.Run("review/"+mode, func(t *testing.T) {
			fresh(t)
			relay := newStreamOnlyMessagesRelay(t, mode, "REDO: missing bounds check")
			if err := provider.Save(provider.Provider{ID: "relay", Name: "Relay", Key: "k", Anthropic: relay.URL, Models: []string{"m1"}}); err != nil {
				t.Fatal(err)
			}
			c := &Request{
				System:    "Review the assistant reply.",
				Messages:  []Message{{Role: "user", Parts: []Part{{Kind: Text, Text: "Before the assistant's last answer..."}}}},
				MaxTokens: 256,
			}
			parent := httptest.NewRequest("POST", "/v1/messages", nil)
			parent.Header.Set("User-Agent", "claude-cli/2.1.0 (external, cli)")
			ctx := context.WithValue(context.Background(), callerCtx{}, callerFrom(parent))
			redo, why, err := New().review(ctx, c, "relay/m1")
			if err != nil {
				t.Fatalf("review: %v", err)
			}
			if !redo || why != "missing bounds check" {
				t.Fatalf("verdict redo=%v why=%q", redo, why)
			}
			if asks := relay.asked(); !reflect.DeepEqual(asks, []bool{true}) {
				t.Fatalf("relay asked stream=%v, want [true]", asks)
			}
		})

		for _, agent := range []string{memdistill.Agent, OwnAgent} {
			t.Run("token_"+agent+"/"+mode, func(t *testing.T) {
				fresh(t)
				relay := newStreamOnlyMessagesRelay(t, mode, "Distilled note")
				if err := provider.Save(provider.Provider{ID: "relay", Name: "Relay", Key: "k", Anthropic: relay.URL, Models: []string{"m1"}}); err != nil {
					t.Fatal(err)
				}
				req := httptest.NewRequest("POST", "/v1/messages", strings.NewReader(`{"model":"relay/m1","max_tokens":128,"messages":[{"role":"user","content":"hi"}]}`))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("anthropic-version", "2023-06-01")
				req.Header.Set("x-api-key", TokenFor(agent))
				rec := httptest.NewRecorder()
				New().Handler().ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
				}
				if got := gjson.Get(rec.Body.String(), "content.1.text").String(); got != "Distilled note" {
					t.Fatalf("body: %s", rec.Body.String())
				}
				if asks := relay.asked(); !reflect.DeepEqual(asks, []bool{true}) {
					t.Fatalf("relay asked stream=%v, want [true]", asks)
				}
			})
		}
	}

	t.Run("stream_off_stays_whole", func(t *testing.T) {
		fresh(t)
		relay := newStreamOnlyMessagesRelay(t, "whole", "Whole reply")
		if err := provider.Save(provider.Provider{ID: "relay", Name: "Relay", Key: "k", Anthropic: relay.URL, Models: []string{"m1"}, StreamOff: true}); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", "/v1/messages", strings.NewReader(`{"model":"relay/m1","max_tokens":128,"messages":[{"role":"user","content":"hi"}]}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("anthropic-version", "2023-06-01")
		req.Header.Set("x-api-key", TokenFor(OwnAgent))
		rec := httptest.NewRecorder()
		New().Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || gjson.Get(rec.Body.String(), "content.0.text").String() != "Whole reply" {
			t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
		}
		if asks := relay.asked(); !reflect.DeepEqual(asks, []bool{false}) {
			t.Fatalf("StreamOff relay asked stream=%v, want [false]", asks)
		}
	})
}

// A Messages relay that turns an external client's stream:false request away
// with 400/422 "Stream must be set to true" is asked again streamed, gathered
// into one JSON reply, and remembered under streamOnlyRefused (#8775).
func TestMessagesWholeRefusedAsksStreamed(t *testing.T) {
	for _, mode := range []string{"refuse", "refuse422"} {
		t.Run(mode, func(t *testing.T) {
			fresh(t)
			relay := newStreamOnlyMessagesRelay(t, mode, "Gathered reply")
			if err := provider.Save(provider.Provider{ID: "relay", Name: "Relay", Key: "k", Anthropic: relay.URL, Models: []string{"m1"}}); err != nil {
				t.Fatal(err)
			}
			h := New().Handler()
			for i := range 2 {
				req := httptest.NewRequest("POST", "/v1/messages", strings.NewReader(`{"model":"relay/m1","stream":false,"max_tokens":64,"messages":[{"role":"user","content":"hi"}]}`))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("anthropic-version", "2023-06-01")
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					t.Fatalf("ask %d: HTTP %d: %s", i, rec.Code, rec.Body.String())
				}
				if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
					t.Fatalf("ask %d: content-type %q", i, ct)
				}
				if got := gjson.Get(rec.Body.String(), "content.1.text").String(); got != "Gathered reply" {
					t.Fatalf("ask %d: body %s", i, rec.Body.String())
				}
			}
			if asks := relay.asked(); !reflect.DeepEqual(asks, []bool{false, true, true}) {
				t.Fatalf("relay asked stream=%v, want [false true true]", asks)
			}
		})
	}

	t.Run("other_400_not_retried", func(t *testing.T) {
		fresh(t)
		relay := newStreamOnlyMessagesRelay(t, "other400", "")
		if err := provider.Save(provider.Provider{ID: "relay", Name: "Relay", Key: "k", Anthropic: relay.URL, Models: []string{"m1"}}); err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		New().Handler().ServeHTTP(rec, httptest.NewRequest("POST", "/v1/messages", strings.NewReader(`{"model":"relay/m1","stream":false,"max_tokens":64,"messages":[{"role":"user","content":"hi"}]}`)))
		if rec.Code != http.StatusBadRequest || len(relay.asked()) != 1 {
			t.Fatalf("HTTP %d after %v: %s", rec.Code, relay.asked(), rec.Body.String())
		}
	})

	t.Run("stream_off_not_retried", func(t *testing.T) {
		fresh(t)
		relay := newStreamOnlyMessagesRelay(t, "refuse", "nope")
		if err := provider.Save(provider.Provider{ID: "relay", Name: "Relay", Key: "k", Anthropic: relay.URL, Models: []string{"m1"}, StreamOff: true}); err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		New().Handler().ServeHTTP(rec, httptest.NewRequest("POST", "/v1/messages", strings.NewReader(`{"model":"relay/m1","stream":false,"max_tokens":64,"messages":[{"role":"user","content":"hi"}]}`)))
		if rec.Code != http.StatusBadRequest || !reflect.DeepEqual(relay.asked(), []bool{false}) {
			t.Fatalf("HTTP %d after %v: %s", rec.Code, relay.asked(), rec.Body.String())
		}
	})

	t.Run("pass_errors_not_retried", func(t *testing.T) {
		fresh(t)
		relay := newStreamOnlyMessagesRelay(t, "refuse", "nope")
		if err := provider.Save(provider.Provider{ID: "relay", Name: "Relay", Key: "k", Anthropic: relay.URL, Models: []string{"m1"}, PassErrors: true}); err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		New().Handler().ServeHTTP(rec, httptest.NewRequest("POST", "/v1/messages", strings.NewReader(`{"model":"relay/m1","stream":false,"max_tokens":64,"messages":[{"role":"user","content":"hi"}]}`)))
		if rec.Code != http.StatusBadRequest || !reflect.DeepEqual(relay.asked(), []bool{false}) {
			t.Fatalf("HTTP %d after %v: %s", rec.Code, relay.asked(), rec.Body.String())
		}
	})
}

// drawChat falls back to stream:true when a relay refuses stream:false or
// answers it with an empty 200, parses streamed image shapes, caches
// streamOnlyRefused on Chat, and stays race-free for parallel drawings (#8775).
func TestDrawChatStreamOnly(t *testing.T) {
	b64 := base64.StdEncoding.EncodeToString(pngBytes)
	half := len(b64) / 2

	for _, tc := range []struct {
		name      string
		wholeMode string // "refuse", "refuse422", "empty"
		sseBody   string
		wantText  string
		wantIn    int
		wantOut   int
	}{
		{
			name:      "refused_delta_images",
			wholeMode: "refuse",
			sseBody: sse(
				`data: {"id":"c1","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant","content":"Here "}}]}`,
				`data: {"id":"c1","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"content":"it is.","images":[{"type":"image_url","image_url":{"url":"data:image/png;base64,`+b64+`"}}]}}]}`,
				`data: {"id":"c1","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`,
				`data: {"id":"c1","object":"chat.completion.chunk","choices":[],"usage":{"prompt_tokens":11,"completion_tokens":42}}`,
				`data: [DONE]`,
			),
			wantText: "Here it is.",
			wantIn:   11,
			wantOut:  42,
		},
		{
			name:      "empty_200_markdown_split",
			wholeMode: "empty",
			sseBody: sse(
				`data: {"id":"c2","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant","content":"Drawn: ![pic](data:image/png;base64,`+b64[:half]+`"}}]}`,
				`data: {"id":"c2","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"content":"`+b64[half:]+`)"}}]}`,
				`data: {"id":"c2","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":5,"completion_tokens":20}}`,
				`data: [DONE]`,
			),
			wantIn:  5,
			wantOut: 20,
		},
		{
			name:      "refuse422_multi_mod_content",
			wholeMode: "refuse422",
			sseBody: sse(
				`data: {"id":"c3","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"content":"Gemini image","multi_mod_content":[{"inline_data":{"data":"`+b64+`","mime_type":"image/png"}}]}}]}`,
				`data: {"id":"c3","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`,
				`data: [DONE]`,
			),
			wantText: "Gemini image",
		},
		{
			name:      "multiline_data_event",
			wholeMode: "refuse",
			sseBody: sse(
				"data: {\"id\":\"c5\",\"object\":\"chat.completion.chunk\",\"choices\":[\n"+
					"data: {\"index\":0,\"delta\":{\"content\":\"Split \"}}]}",
				`data: {"id":"c5","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"content":"event","images":[{"type":"image_url","image_url":{"url":"data:image/png;base64,`+b64+`"}}]}}]}`,
				`data: [DONE]`,
			),
			wantText: "Split event",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fresh(t)
			var mu sync.Mutex
			var streams []bool
			up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				stream := gjson.GetBytes(b, "stream").Bool()
				mu.Lock()
				streams = append(streams, stream)
				mu.Unlock()
				if !stream {
					switch tc.wholeMode {
					case "refuse":
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(http.StatusBadRequest)
						io.WriteString(w, `{"error":{"message":"Stream must be set to true","type":"invalid_request_error"}}`)
					case "refuse422":
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(http.StatusUnprocessableEntity)
						io.WriteString(w, `{"error":{"message":"streaming is required","type":"invalid_request_error"}}`)
					case "empty":
						w.Header().Set("Content-Type", "application/json")
					}
					return
				}
				w.Header().Set("Content-Type", "text/event-stream")
				io.WriteString(w, tc.sseBody)
			}))
			t.Cleanup(up.Close)
			p := provider.Provider{ID: "art", Name: "Art", Chat: up.URL + "/v1", Key: "key", Models: []string{"painter-image-preview"}}
			if err := provider.Save(p); err != nil {
				t.Fatal(err)
			}
			s := New()
			for i := range 2 {
				out, code, err := s.drawChat(context.Background(), p, "painter-image-preview", drawing{N: 1, Prompt: "a blue bird"})
				if err != nil || code != http.StatusOK {
					t.Fatalf("ask %d: code=%d err=%v", i, code, err)
				}
				if len(out.Images) != 1 || !bytes.Equal(out.Images[0].Data, pngBytes) {
					t.Fatalf("ask %d: images=%d", i, len(out.Images))
				}
				if tc.wantText != "" && out.Text != tc.wantText {
					t.Fatalf("ask %d: text=%q want %q", i, out.Text, tc.wantText)
				}
				if out.Input != tc.wantIn || out.Output != tc.wantOut {
					t.Fatalf("ask %d: usage=(%d,%d) want (%d,%d)", i, out.Input, out.Output, tc.wantIn, tc.wantOut)
				}
			}
			mu.Lock()
			gotStreams := append([]bool(nil), streams...)
			mu.Unlock()
			if !reflect.DeepEqual(gotStreams, []bool{false, true, true}) {
				t.Fatalf("asked stream=%v, want [false true true]", gotStreams)
			}
		})
	}

	t.Run("stream_error_status", func(t *testing.T) {
		fresh(t)
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			if !gjson.GetBytes(b, "stream").Bool() {
				w.WriteHeader(http.StatusBadRequest)
				io.WriteString(w, `{"error":{"message":"Stream must be set to true"}}`)
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, sse(`data: {"error":{"message":"rate limit exceeded","type":"rate_limit_error"}}`))
		}))
		t.Cleanup(up.Close)
		p := provider.Provider{ID: "art", Name: "Art", Chat: up.URL + "/v1", Key: "key", Models: []string{"painter-image-preview"}}
		if err := provider.Save(p); err != nil {
			t.Fatal(err)
		}
		_, code, err := New().drawChat(context.Background(), p, "painter-image-preview", drawing{N: 1, Prompt: "a bird"})
		if err == nil || code != http.StatusTooManyRequests {
			t.Fatalf("code=%d err=%v, want 429 error", code, err)
		}
	})

	t.Run("malformed_after_partial_output_fails", func(t *testing.T) {
		fresh(t)
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			if !gjson.GetBytes(b, "stream").Bool() {
				w.WriteHeader(http.StatusBadRequest)
				io.WriteString(w, `{"error":{"message":"Stream must be set to true"}}`)
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, sse(
				`data: {"id":"c6","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"content":"partial","images":[{"type":"image_url","image_url":{"url":"data:image/png;base64,`+base64.StdEncoding.EncodeToString(pngBytes)+`"}}]}}]}`,
				`data: {malformed`,
			))
		}))
		t.Cleanup(up.Close)
		p := provider.Provider{ID: "art", Name: "Art", Chat: up.URL + "/v1", Key: "key", Models: []string{"painter-image-preview"}}
		if err := provider.Save(p); err != nil {
			t.Fatal(err)
		}
		out, code, err := New().drawChat(context.Background(), p, "painter-image-preview", drawing{N: 1, Prompt: "a bird"})
		if err == nil || code != http.StatusBadGateway || len(out.Images) != 0 {
			t.Fatalf("code=%d err=%v images=%d, want 502 with no success", code, err, len(out.Images))
		}
	})

	t.Run("stream_off_stays_whole", func(t *testing.T) {
		fresh(t)
		var mu sync.Mutex
		var streams []bool
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			mu.Lock()
			streams = append(streams, gjson.GetBytes(b, "stream").Bool())
			mu.Unlock()
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, `{"error":{"message":"Stream must be set to true"}}`)
		}))
		t.Cleanup(up.Close)
		p := provider.Provider{ID: "art", Name: "Art", Chat: up.URL + "/v1", Key: "key", Models: []string{"painter-image-preview"}, StreamOff: true}
		if err := provider.Save(p); err != nil {
			t.Fatal(err)
		}
		_, code, err := New().drawChat(context.Background(), p, "painter-image-preview", drawing{N: 1, Prompt: "a bird"})
		if err == nil || code != http.StatusBadRequest {
			t.Fatalf("code=%d err=%v, want 400", code, err)
		}
		mu.Lock()
		got := append([]bool(nil), streams...)
		mu.Unlock()
		if !reflect.DeepEqual(got, []bool{false}) {
			t.Fatalf("StreamOff asked %v, want [false]", got)
		}
	})

	t.Run("parallel_n_and_reply_headers", func(t *testing.T) {
		fresh(t)
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			if !gjson.GetBytes(b, "stream").Bool() {
				w.Header().Set("X-Trace-Token", "refused")
				w.WriteHeader(http.StatusBadRequest)
				io.WriteString(w, `{"error":{"message":"Stream must be set to true"}}`)
				return
			}
			w.Header().Set("X-Trace-Token", "streamed-ok")
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, sse(
				`data: {"id":"c4","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"images":[{"type":"image_url","image_url":{"url":"data:image/png;base64,`+b64+`"}}]}}]}`,
				`data: [DONE]`,
			))
		}))
		t.Cleanup(up.Close)
		p := provider.Provider{ID: "art", Name: "Art", Chat: up.URL + "/v1", Key: "key", Models: []string{"painter-image-preview"}, ReplyHeaders: []string{"X-Trace-Token"}}
		if err := provider.Save(p); err != nil {
			t.Fatal(err)
		}
		if err := catalog.SaveLive(p.ID, p.Chat, []catalog.Model{{ID: "painter-image-preview", Draws: true}}); err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/v1/images/generations", strings.NewReader(`{"model":"art/painter-image-preview","prompt":"a bird","n":3}`))
		r.Header.Set("Content-Type", "application/json")
		New().Handler().ServeHTTP(w, r)
		var resp struct {
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || w.Code != http.StatusOK || len(resp.Data) != 3 {
			t.Fatalf("HTTP %d (%v): %s", w.Code, err, w.Body.String())
		}
		if got := w.Header().Get("X-Trace-Token"); got != "streamed-ok" {
			t.Fatalf("X-Trace-Token=%q, want streamed-ok", got)
		}
	})
}

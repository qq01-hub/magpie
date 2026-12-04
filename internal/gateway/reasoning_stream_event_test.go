package gateway

import (
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestStreamEventReasoningVariants(t *testing.T) {
	cases := []struct {
		name string
		ev   string
		want int
	}{
		{
			name: "chat reasoning_text",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"role":"assistant","reasoning_text":"checking"}}]}`,
			want: eventThinking,
		},
		{
			name: "chat reasoning_text with reasoning_opaque",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"role":"assistant","reasoning_text":"checking","reasoning_opaque":"opaque-seal"}}]}`,
			want: eventThinking,
		},
		{
			name: "chat reasoning_opaque only",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"reasoning_opaque":"opaque-seal"}}]}`,
			want: eventThinking,
		},
		{
			name: "chat reasoning_details text",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"reasoning_details":[{"type":"reasoning.text","text":"checking"}]}}]}`,
			want: eventThinking,
		},
		{
			name: "chat reasoning_details encrypted",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"reasoning_details":[{"type":"reasoning.encrypted","data":"gAAAA"}]}}]}`,
			want: eventThinking,
		},
		{
			name: "chat empty reasoning_details lead",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"role":"assistant","reasoning_details":[]}}]}`,
			want: eventLead,
		},
		{
			name: "chat empty reasoning_details stop is empty end",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"reasoning_details":[]},"finish_reason":"stop"}]}`,
			want: eventEmptyEnd,
		},
		{
			name: "chat reasoning_text with empty tool_calls",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"role":"assistant","content":"","reasoning_text":"checking","tool_calls":[]}}]}`,
			want: eventThinking,
		},
		{
			name: "chat reasoning_text with finish_reason error",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"reasoning_text":"checking"},"finish_reason":"error"}]}`,
			want: eventError,
		},
		{
			name: "chat reasoning_text with finish_reason content_filter",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"reasoning_text":"checking"},"finish_reason":"content_filter"}]}`,
			want: eventRefusal,
		},
		{
			name: "chat reasoning_opaque with finish_reason error",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"reasoning_opaque":"opaque-seal"},"finish_reason":"error"}]}`,
			want: eventError,
		},
		{
			name: "chat reasoning_details with finish_reason content_filter",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"reasoning_details":[{"type":"reasoning.text","text":"checking"}]},"finish_reason":"content_filter"}]}`,
			want: eventRefusal,
		},
		{
			name: "chat reasoning_text with finish_reason stop stays content",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"reasoning_text":"checking"},"finish_reason":"stop"}]}`,
			want: eventContent,
		},
		{
			name: "chat reasoning_text with real content stays content",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"reasoning_text":"checking","content":"hello"}}]}`,
			want: eventContent,
		},
		{
			name: "chat reasoning_opaque with tool_calls stays content",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"reasoning_opaque":"opaque-seal","tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"read","arguments":"{}"}}]}}]}`,
			want: eventContent,
		},
		{
			name: "chat vertex extra_content google thought",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"role":"assistant","content":"thinking","extra_content":{"google":{"thought":true}}}}]}`,
			want: eventThinking,
		},
		{
			name: "chat vertex extra_content thought_signature only",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"role":"assistant","content":"","extra_content":{"google":{"thought_signature":"sig"}}}}]}`,
			want: eventLead,
		},
		{
			name: "chat vertex extra_content thought_signature with text stays content",
			ev:   `data: {"id":"c1","choices":[{"index":0,"delta":{"role":"assistant","content":"hello","extra_content":{"google":{"thought_signature":"sig"}}}}]}`,
			want: eventContent,
		},
		{
			name: "responses content_part.added reasoning_text",
			ev:   "event: response.content_part.added\n" + `data: {"type":"response.content_part.added","item_id":"rs_1","output_index":0,"content_index":0,"part":{"type":"reasoning_text","text":""}}`,
			want: eventThinking,
		},
		{
			name: "responses content_part.done reasoning_text",
			ev:   "event: response.content_part.done\n" + `data: {"type":"response.content_part.done","item_id":"rs_1","output_index":0,"content_index":0,"part":{"type":"reasoning_text","text":"checking"}}`,
			want: eventThinking,
		},
		{
			name: "responses content_part.done output_text stays content",
			ev:   "event: response.content_part.done\n" + `data: {"type":"response.content_part.done","item_id":"msg_1","output_index":1,"content_index":0,"part":{"type":"output_text","text":"hello"}}`,
			want: eventContent,
		},
		{
			name: "gemini thought signature part without text",
			ev:   `data: {"candidates":[{"content":{"parts":[{"thought":true,"thoughtSignature":"sig"}]}}]}`,
			want: eventLead,
		},
		{
			name: "gemini draft thought image part",
			ev:   `data: {"candidates":[{"content":{"parts":[{"thought":true,"inlineData":{"mimeType":"image/png","data":"ZHJhZnQ="}}]}}]}`,
			want: eventThinking,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got, _, _ := streamEvent([]byte(tc.ev)); got != tc.want {
				t.Errorf("streamEvent(%s) = %d, want %d", tc.ev, got, tc.want)
			}
		})
	}
}

// Untrusted Copilot Gemini reasoning_text + reasoning_opaque followed by
// finish_reason:"error" must be held and failed over to the next group member
// without leaking the error chunk to the client.
func TestCopilotReasoningTextFinishErrorFailsOverHeld(t *testing.T) {
	fresh(t)
	broken := sse(
		`data: {"id":"c1","model":"gemini-4-neon","choices":[{"index":0,"delta":{"role":"assistant","reasoning_text":"Checking the large context.","reasoning_opaque":"opaque-1"}}]}`,
		`data: {"id":"c1","model":"gemini-4-neon","choices":[{"index":0,"delta":{"reasoning_text":" Still reasoning."}}]}`,
		`data: {"id":"c1","model":"gemini-4-neon","choices":[{"index":0,"delta":{},"finish_reason":"error"}],"usage":{"prompt_tokens":2049,"completion_tokens":3590,"total_tokens":5639}}`,
		`data: [DONE]`,
	)
	good := sse(
		`data: {"id":"c2","model":"m","choices":[{"index":0,"delta":{"role":"assistant","content":"from fallback"}}]}`,
		`data: {"id":"c2","model":"m","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":4,"total_tokens":14}}`,
		`data: [DONE]`,
	)
	primary := &scripted{replies: []reply{{200, "text/event-stream", broken}}}
	fallback := &scripted{replies: []reply{{200, "text/event-stream", good}}}
	scriptedOn(t, "primary", provider.Chat, primary)
	pa, err := provider.Find("primary")
	if err != nil {
		t.Fatal(err)
	}
	pa.Models = []string{"gemini-4-neon"}
	if err := provider.Save(*pa); err != nil {
		t.Fatal(err)
	}
	scriptedOn(t, "fallback", provider.Chat, fallback)
	refusalGroup(t, "primary/gemini-4-neon", "fallback/m")

	srv := New()
	code, body := sendTo(srv, "/v1/chat/completions", `{"model":"group/g","stream":true,"messages":[{"role":"user","content":"hi"}]}`)
	if code != 200 || !strings.Contains(body, "from fallback") || strings.Contains(body, `"finish_reason":"error"`) || strings.Contains(body, "Checking the large context.") {
		t.Fatalf("unexpected response: %d %s", code, body)
	}
	if primary.n != 1 || fallback.n != 1 {
		t.Fatalf("primary asked %d, fallback asked %d", primary.n, fallback.n)
	}
	route := lastRoute(srv)
	if len(route.Tries) != 2 || route.Tries[0].Status != 502 || route.Tries[0].Fail != failOther || route.Tries[0].Rest != nil || !strings.Contains(route.Tries[0].Error, finishFailed) {
		t.Fatalf("tries: %+v", route.Tries)
	}
}

// Once a Gemini member is trusted (after thoughtCleanMost clean answers),
// reasoning_text streams through refusalHandover. A subsequent
// finish_reason:"error" or finish_reason:"content_filter" before any answer
// content must still hand over to the next group member in the same stream.
func TestCopilotReasoningTextTrustedHandoverOnErrorAndRefusal(t *testing.T) {
	fresh(t)
	clean := sse(
		`data: {"id":"c1","model":"gemini-4-neon","choices":[{"index":0,"delta":{"role":"assistant","reasoning_text":"Warmup thought.","reasoning_opaque":"opaque-w"}}]}`,
		`data: {"id":"c1","model":"gemini-4-neon","choices":[{"index":0,"delta":{"content":"from primary"}}]}`,
		`data: {"id":"c1","model":"gemini-4-neon","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":8,"total_tokens":18}}`,
		`data: [DONE]`,
	)
	thoughtThenError := sse(
		`data: {"id":"c2","model":"gemini-4-neon","choices":[{"index":0,"delta":{"role":"assistant","reasoning_text":"Reasoning before error.","reasoning_opaque":"opaque-e"}}]}`,
		`data: {"id":"c2","model":"gemini-4-neon","choices":[{"index":0,"delta":{},"finish_reason":"error"}],"usage":{"prompt_tokens":2049,"completion_tokens":3590,"total_tokens":5639}}`,
		`data: [DONE]`,
	)
	thoughtThenRefusal := sse(
		`data: {"id":"c3","model":"gemini-4-neon","choices":[{"index":0,"delta":{"role":"assistant","reasoning_text":"Reasoning before filter."}}]}`,
		`data: {"id":"c3","model":"gemini-4-neon","choices":[{"index":0,"delta":{},"finish_reason":"content_filter"}],"usage":{"prompt_tokens":2049,"completion_tokens":120,"total_tokens":2169}}`,
		`data: [DONE]`,
	)
	thoughtThenRefusalHeld := sse(
		`data: {"id":"c4","model":"gemini-4-neon","choices":[{"index":0,"delta":{"role":"assistant","reasoning_text":"Held after trust reset."}}]}`,
		`data: {"id":"c4","model":"gemini-4-neon","choices":[{"index":0,"delta":{},"finish_reason":"content_filter"}],"usage":{"prompt_tokens":2049,"completion_tokens":120,"total_tokens":2169}}`,
		`data: [DONE]`,
	)
	fallbackReply := func(text string) reply {
		return reply{200, "text/event-stream", sse(
			`data: {"id":"fb","model":"m","choices":[{"index":0,"delta":{"role":"assistant","content":"`+text+`"}}]}`,
			`data: {"id":"fb","model":"m","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":4,"total_tokens":14}}`,
			`data: [DONE]`,
		)}
	}

	replies := make([]reply, 0, thoughtCleanMost+3)
	for idx := 0; idx < thoughtCleanMost; idx++ {
		replies = append(replies, reply{200, "text/event-stream", clean})
	}
	replies = append(replies,
		reply{200, "text/event-stream", thoughtThenError},
		reply{200, "text/event-stream", thoughtThenRefusal},
		reply{200, "text/event-stream", thoughtThenRefusalHeld},
	)
	primary := &scripted{replies: replies}
	fallback := &scripted{replies: []reply{
		fallbackReply("from fallback after error"),
		fallbackReply("from fallback after refusal"),
		fallbackReply("from fallback held"),
	}}
	scriptedOn(t, "primary", provider.Chat, primary)
	pa, err := provider.Find("primary")
	if err != nil {
		t.Fatal(err)
	}
	pa.Models = []string{"gemini-4-neon"}
	if err := provider.Save(*pa); err != nil {
		t.Fatal(err)
	}
	scriptedOn(t, "fallback", provider.Chat, fallback)
	refusalGroup(t, "primary/gemini-4-neon", "fallback/m")

	srv := New()
	ask := `{"model":"group/g","stream":true,"messages":[{"role":"user","content":"hi"}]}`
	for idx := 0; idx < thoughtCleanMost; idx++ {
		code, body := sendTo(srv, "/v1/chat/completions", ask)
		if code != 200 || !strings.Contains(body, "from primary") || fallback.n != 0 {
			t.Fatalf("warmup %d: %d %s (fallback %d)", idx+1, code, body, fallback.n)
		}
	}

	// Trusted member streams reasoning_text through, then hands over finish_reason:"error".
	code, body := sendTo(srv, "/v1/chat/completions", ask)
	if code != 200 || !strings.Contains(body, "Reasoning before error.") || !strings.Contains(body, "from fallback after error") || strings.Contains(body, `"finish_reason":"error"`) || fallback.n != 1 {
		t.Fatalf("trusted error handover: %d %s (fallback %d)", code, body, fallback.n)
	}
	route := lastRoute(srv)
	if len(route.Tries) != 2 || route.Tries[0].Status != 502 || route.Tries[0].Fail != failOther || route.Tries[0].Rest != nil {
		t.Fatalf("error handover tries: %+v", route.Tries)
	}

	// Trusted member hands over finish_reason:"content_filter" and loses trust.
	code, body = sendTo(srv, "/v1/chat/completions", ask)
	if code != 200 || !strings.Contains(body, "Reasoning before filter.") || !strings.Contains(body, "from fallback after refusal") || strings.Contains(body, `"content_filter"`) || fallback.n != 2 {
		t.Fatalf("trusted refusal handover: %d %s (fallback %d)", code, body, fallback.n)
	}
	route = lastRoute(srv)
	if len(route.Tries) != 2 || route.Tries[0].Fail != failRefused || route.Tries[0].Rest != nil {
		t.Fatalf("refusal handover tries: %+v", route.Tries)
	}

	// After refusal resets trust, reasoning_text is held again before failover.
	code, body = sendTo(srv, "/v1/chat/completions", ask)
	if code != 200 || strings.Contains(body, "Held after trust reset.") || !strings.Contains(body, "from fallback held") || fallback.n != 3 {
		t.Fatalf("held again after refusal: %d %s (fallback %d)", code, body, fallback.n)
	}
}

// Once answer content has already streamed after reasoning_text, a late
// finish_reason:"error" must not hand over to the fallback member.
func TestCopilotReasoningTextThenContentDoesNotHandOverOnError(t *testing.T) {
	fresh(t)
	lateError := sse(
		`data: {"id":"c1","model":"gemini-4-neon","choices":[{"index":0,"delta":{"role":"assistant","reasoning_text":"Checking first."}}]}`,
		`data: {"id":"c1","model":"gemini-4-neon","choices":[{"index":0,"delta":{"content":"partial answer"}}]}`,
		`data: {"id":"c1","model":"gemini-4-neon","choices":[{"index":0,"delta":{},"finish_reason":"error"}]}`,
		`data: [DONE]`,
	)
	good := sse(
		`data: {"id":"c2","model":"m","choices":[{"index":0,"delta":{"role":"assistant","content":"from fallback"}}]}`,
		`data: {"id":"c2","model":"m","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`,
		`data: [DONE]`,
	)
	primary := &scripted{replies: []reply{{200, "text/event-stream", lateError}}}
	fallback := &scripted{replies: []reply{{200, "text/event-stream", good}}}
	scriptedOn(t, "primary", provider.Chat, primary)
	pa, err := provider.Find("primary")
	if err != nil {
		t.Fatal(err)
	}
	pa.Models = []string{"gemini-4-neon"}
	if err := provider.Save(*pa); err != nil {
		t.Fatal(err)
	}
	scriptedOn(t, "fallback", provider.Chat, fallback)
	refusalGroup(t, "primary/gemini-4-neon", "fallback/m")

	srv := New()
	code, body := sendTo(srv, "/v1/chat/completions", `{"model":"group/g","stream":true,"messages":[{"role":"user","content":"hi"}]}`)
	if code != 200 || !strings.Contains(body, "partial answer") || !strings.Contains(body, `"finish_reason":"error"`) || fallback.n != 0 {
		t.Fatalf("late error after content: %d %s (fallback %d)", code, body, fallback.n)
	}
}

// Responses reasoning_text closed via response.content_part.done before
// response.failed must stay in thinking state and fail over to the fallback.
func TestResponsesReasoningTextContentPartDoneFailsOver(t *testing.T) {
	fresh(t)
	broken := sse(
		"event: response.created\n"+`data: {"type":"response.created","response":{"id":"r1","status":"in_progress","output":[]}}`,
		"event: response.output_item.added\n"+`data: {"type":"response.output_item.added","output_index":0,"item":{"id":"rs_1","type":"reasoning","summary":[],"content":[]}}`,
		"event: response.content_part.added\n"+`data: {"type":"response.content_part.added","item_id":"rs_1","output_index":0,"content_index":0,"part":{"type":"reasoning_text","text":""}}`,
		"event: response.reasoning_text.delta\n"+`data: {"type":"response.reasoning_text.delta","item_id":"rs_1","output_index":0,"content_index":0,"delta":"checking"}`,
		"event: response.reasoning_text.done\n"+`data: {"type":"response.reasoning_text.done","item_id":"rs_1","output_index":0,"content_index":0,"text":"checking"}`,
		"event: response.content_part.done\n"+`data: {"type":"response.content_part.done","item_id":"rs_1","output_index":0,"content_index":0,"part":{"type":"reasoning_text","text":"checking"}}`,
		"event: response.output_item.done\n"+`data: {"type":"response.output_item.done","output_index":0,"item":{"id":"rs_1","type":"reasoning","summary":[],"content":[{"type":"reasoning_text","text":"checking"}]}}`,
		"event: response.failed\n"+`data: {"type":"response.failed","response":{"id":"r1","status":"failed","error":{"code":"server_error","message":"upstream boom"}}}`,
	)
	good := sse(
		"event: response.created\n"+`data: {"type":"response.created","response":{"id":"r2","status":"in_progress","output":[]}}`,
		"event: response.output_item.added\n"+`data: {"type":"response.output_item.added","output_index":0,"item":{"id":"msg_1","type":"message","role":"assistant","content":[]}}`,
		"event: response.content_part.added\n"+`data: {"type":"response.content_part.added","item_id":"msg_1","output_index":0,"content_index":0,"part":{"type":"output_text","text":""}}`,
		"event: response.output_text.delta\n"+`data: {"type":"response.output_text.delta","item_id":"msg_1","output_index":0,"content_index":0,"delta":"from fallback"}`,
		"event: response.completed\n"+`data: {"type":"response.completed","response":{"id":"r2","status":"completed","output":[{"id":"msg_1","type":"message","role":"assistant","content":[{"type":"output_text","text":"from fallback"}]}],"usage":{"input_tokens":5,"output_tokens":3,"total_tokens":8}}}`,
	)
	primary := &scripted{replies: []reply{{200, "text/event-stream", broken}}}
	fallback := &scripted{replies: []reply{{200, "text/event-stream", good}}}
	responsesOn(t, "primary", primary)
	pa, err := provider.Find("primary")
	if err != nil {
		t.Fatal(err)
	}
	pa.Models = []string{"gpt-6.1"}
	if err := provider.Save(*pa); err != nil {
		t.Fatal(err)
	}
	responsesOn(t, "fallback", fallback)
	refusalGroup(t, "primary/gpt-6.1", "fallback/m")

	srv := New()
	code, body := sendTo(srv, "/v1/responses", `{"model":"group/g","stream":true,"input":"hi"}`)
	if code != 200 || !strings.Contains(body, "from fallback") || strings.Contains(body, "upstream boom") || fallback.n != 1 {
		t.Fatalf("responses reasoning_text failover: %d %s (fallback %d)", code, body, fallback.n)
	}
}

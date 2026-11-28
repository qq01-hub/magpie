package gateway

import (
	"strings"
	"testing"
)

// A cached search's opaque reference must survive both reply modes so the
// next tool-result request can recover the original upstream search round
func TestAgySearchHistoryKeepsResponsesReference(t *testing.T) {
	const id = "ws_mg1_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	for _, stream := range []bool{false, true} {
		t.Run(map[bool]string{false: "whole", true: "stream"}[stream], func(t *testing.T) {
			body, _ := responsesSearchReply(t, stream,
				Event{Kind: KStart, MsgID: "search_before_client_tool"},
				Event{Kind: KSearch, ID: id, Text: "query"},
				Event{Kind: KToolStart, ID: "toolu_pending", Name: "echo"},
				Event{Kind: KToolArgs, Text: `{}`},
				Event{Kind: KStop, Stop: "tool"},
			)
			output, ok := body["output"].([]any)
			if !ok || len(output) != 2 {
				t.Fatalf("output lost the search or pending tool: %v", body)
			}
			search := output[0].(map[string]any)
			if search["id"] != id {
				t.Fatalf("search reference changed to %v; want %s so the client tool result resumes its original turn", search["id"], id)
			}
			call := output[1].(map[string]any)
			if call["call_id"] != "toolu_pending" || !strings.Contains(call["name"].(string), "echo") {
				t.Fatalf("pending client call changed: %v", call)
			}
		})
	}
}

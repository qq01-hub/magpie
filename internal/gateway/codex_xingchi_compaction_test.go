package gateway

import (
	"encoding/json"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/yetone/magpie/internal/provider"
)

func xingchiTurnsBodyWithNumbers(t *testing.T, model string, turns int) string {
	t.Helper()
	items := make([]map[string]any, 0, turns*2)
	for i := 1; i <= turns; i++ {
		items = append(items, map[string]any{"type": "message", "role": "user", "content": "turn " + strconv.Itoa(i)})
		if i != turns {
			items = append(items, map[string]any{"type": "message", "role": "assistant", "content": "reply"})
		}
	}
	body, err := json.Marshal(map[string]any{"model": model, "stream": true, "input": items})
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func xingchiSetup(t *testing.T, f *fake) string {
	t.Helper()
	noRests()
	t.Cleanup(noRests)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	up := httptest.NewServer(f)
	t.Cleanup(up.Close)
	if err := provider.Save(provider.Provider{ID: "https-xingchiapi-com", Name: "Xingchi", Key: "k",
		Models: []string{"m1"}, Responses: up.URL + "/v1"}); err != nil {
		t.Fatal(err)
	}
	return "https-xingchiapi-com/m1"
}

func TestXingchiAutoCompactsAtEightyTurns(t *testing.T) {
	for _, turns := range []int{80, 81, 105, 161} {
		t.Run(strconv.Itoa(turns), func(t *testing.T) {
			f := &fake{t: t, reply: sse(`data: {"type":"response.completed","response":{"id":"upstream","status":"completed","output":[]}}`)}
			model := xingchiSetup(t, f)
			request := xingchiTurnsBodyWithNumbers(t, model, turns)
			code, body := codexPost(t, request)
			if code != 200 || f.calls != 1 || !strings.Contains(body, "response.completed") || strings.Contains(body, `"type":"compaction"`) {
				t.Fatalf("%d calls=%d %s", code, f.calls, body)
			}
			items := gjson.GetBytes(f.got, "input").Array()
			if len(items) < 2 || len(items) >= 159 || !strings.Contains(items[0].Raw, "turn 1") || !strings.Contains(items[len(items)-1].Raw, "turn "+strconv.Itoa(turns)) {
				t.Fatalf("unexpected upstream history (%d items): %.500s", len(items), f.got)
			}
		})
	}
}

func TestXingchiAutoCompactionThresholdAndOtherProviders(t *testing.T) {
	t.Run("79 turns continue upstream", func(t *testing.T) {
		f := &fake{t: t, reply: sse(`data: {"type":"response.completed","response":{"id":"upstream"}}`)}
		model := xingchiSetup(t, f)
		code, body := post(t, "/v1/responses", xingchiTurnsBodyWithNumbers(t, model, xingchiAutoCompactionTurns-1))
		if code != 200 || strings.Contains(body, `"type":"compaction"`) || f.calls != 1 || len(compactInput(f.got)) < 157 {
			t.Fatalf("79-turn request: code=%d calls=%d body=%s", code, f.calls, body)
		}
	})

	t.Run("other provider continues upstream", func(t *testing.T) {
		f := &fake{t: t, reply: sse(`data: {"type":"response.completed","response":{"id":"upstream"}}`)}
		setup(t, provider.Responses, f)
		code, body := post(t, "/v1/responses", xingchiTurnsBodyWithNumbers(t, "fake/m1", xingchiAutoCompactionTurns))
		if code != 200 || strings.Contains(body, `"type":"compaction"`) || f.calls != 1 || len(compactInput(f.got)) < 157 {
			t.Fatalf("other provider request: code=%d calls=%d body=%s", code, f.calls, body)
		}
	})
}

func TestCodexConversationTurnsResetAfterCompaction(t *testing.T) {
	items := []map[string]any{
		{"type": "message", "role": "user", "content": "old"},
		{"type": "compaction", "encrypted_content": "sealed"},
		{"type": "message", "role": "user", "content": codexSummaryPrefix + "\nsummary"},
		{"type": "message", "role": "user", "content": "current"},
		{"type": "message", "role": "user", "content": "<system-reminder>context</system-reminder>"},
	}
	body, err := json.Marshal(map[string]any{"input": items})
	if err != nil {
		t.Fatal(err)
	}
	if got := len(xingchiTurns(compactInput(body))); got != 1 {
		t.Fatalf("turn count after compaction = %d, want 1", got)
	}
}

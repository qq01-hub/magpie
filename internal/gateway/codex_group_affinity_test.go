package gateway

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestCodexGroupSessionAffinityUsesNativeThread(t *testing.T) {
	rule := provider.Rule{Use: "b/big", Tokens: 20000}
	s, a, _ := ruled(t, rule)
	if err := provider.SaveGroup(provider.Group{Name: "R", Members: []string{"a/small", "b/big"},
		Routing: provider.Ordered, Affinity: provider.AffinitySession, Rules: []provider.Rule{rule}}); err != nil {
		t.Fatal(err)
	}
	post := func(thread, turn, opening, want string) {
		t.Helper()
		meta := fmt.Sprintf(`{"thread_id":%q,"turn_id":%q}`, thread, turn)
		body := fmt.Sprintf(`{"model":"group/r","input":[{"role":"user","content":%q}]}`, opening)
		req := httptest.NewRequest("POST", "/v1/responses", strings.NewReader(body))
		req.Header.Set("originator", "codex_cli_rs")
		req.Header.Set("session_id", "shared-session")
		req.Header.Set("x-codex-turn-metadata", meta)
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), "from "+want) {
			t.Errorf("thread %s turn %s: status %d, response %s, want vendor %s",
				thread, turn, rec.Code, rec.Body, want)
		}
	}

	a.mu.Lock()
	a.fail = http.StatusServiceUnavailable
	a.mu.Unlock()
	post("root-thread", "turn-1", "original opening", "kb")
	a.mu.Lock()
	a.fail = 0
	a.mu.Unlock()
	noRests()

	post("new-thread", "turn-2", "original opening", "ka")
	post("root-thread", "turn-1", "opening after transcript replacement", "kb")
}

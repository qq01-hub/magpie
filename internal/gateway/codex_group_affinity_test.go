package gateway

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/provider"
)

func codexGroupRequest(session, metadata, threadHeader, effort, input string) *http.Request {
	body := fmt.Sprintf(`{"model":"group/r","stream":true,"reasoning":{"effort":%q},"input":[%s]`, effort, input)
	if metadata != "" {
		body += fmt.Sprintf(`,"client_metadata":{"x-codex-turn-metadata":%q}`, metadata)
	}
	req := httptest.NewRequest("POST", "/v1/responses", strings.NewReader(body+"}"))
	req.Header.Set("originator", "codex_cli_rs")
	req.Header.Set("session_id", session)
	req.Header.Set("thread-id", threadHeader)
	return req
}

func TestCodexGroupSessionAffinityRuleSurvivesRestart(t *testing.T) {
	rules := []provider.Rule{
		{Use: "b/big", Effort: "high", UseEffort: "high", Where: []provider.Cond{{Field: "message", Op: "contains", Value: "original task"}}},
		{Use: "b/big", Effort: "medium", UseEffort: "medium"},
	}
	s, a, b := ruled(t, rules...)
	group := provider.Group{Name: "R", Members: []string{"a/small", "b/big"}, Routing: provider.Ordered,
		Affinity: provider.AffinitySession, Rules: rules}
	if err := provider.SaveGroup(group); err != nil {
		t.Fatal(err)
	}
	for _, model := range group.Members {
		if err := provider.SetModelEfforts(model, []string{"medium", "high"}); err != nil {
			t.Fatal(err)
		}
	}
	setFailure := func(up *ruleUp, status int) {
		up.mu.Lock()
		up.fail = status
		up.mu.Unlock()
	}
	restart := func() {
		saveSticks()
		sticks.Lock()
		sticks.m, sticks.opening, sticks.from, sticks.mod = map[string]stick{}, map[string]stick{}, "", time.Time{}
		sticks.Unlock()
		turnRules.Lock()
		turnRules.m = map[string]turnRule{}
		turnRules.Unlock()
		noRests()
		s = New()
	}
	ask := func(step, turn, effort, message, key, model string, rule int, held bool) {
		t.Helper()
		meta := fmt.Sprintf(`{"thread_id":"root","turn_id":%q}`, turn)
		input := fmt.Sprintf(`{"role":"user","content":%q}`, message)
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, codexGroupRequest("single-session", meta, "", effort, input))
		r := lastRoute(s)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), "from "+key) {
			t.Errorf("%s: status %d, want response from %s", step, rec.Code, key)
		}
		if r.Rule == nil || r.Rule.N != rule || r.Rule.Held != held {
			t.Errorf("%s: want rule %d (held %v)", step, rule, held)
		}
		if len(r.Tries) == 0 || r.Tries[len(r.Tries)-1].Model != model || r.Tries[len(r.Tries)-1].Effort != effort {
			t.Errorf("%s: want final attempt on %s at %s", step, model, effort)
		}
	}
	setFailure(b, http.StatusServiceUnavailable)
	ask("seed fallback", "t1", "high", "original task", "ka", "small", 1, false)
	setFailure(b, 0)
	restart()
	ask("same turn with compacted transcript", "t1", "high", "summary", "ka", "small", 1, true)
	restart()
	ask("new turn matches same rule", "t2", "high", "original task continued", "ka", "small", 1, false)
	restart()
	ask("effort change", "t2", "medium", "summary", "kb", "big", 2, false)
	setFailure(b, http.StatusServiceUnavailable)
	ask("fresh fallback", "t3", "high", "original task", "ka", "small", 1, false)
	setFailure(b, 0)
	restart()
	setFailure(a, http.StatusServiceUnavailable)
	ask("restored fallback now fails", "t3", "high", "summary", "kb", "big", 1, true)
	setFailure(a, 0)
	restart()
	rules[0].Use = "a/small"
	if err := provider.SaveGroup(group); err != nil {
		t.Fatal(err)
	}
	ask("edited rule", "t3", "high", "original task", "ka", "small", 1, false)
}

func TestCodexGroupSessionAffinityKeepsMatchedRuleFallback(t *testing.T) {
	rules := []provider.Rule{
		{Use: "b/big", Effort: "high", UseEffort: "high"},
		{Use: "b/big", Effort: "medium", UseEffort: "medium"},
	}
	s, a, b := ruled(t, rules...)
	if err := provider.SaveGroup(provider.Group{Name: "R", Members: []string{"a/small", "b/big"},
		Routing: provider.Ordered, Affinity: provider.AffinitySession, Rules: rules}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a/small", "b/big"} {
		if err := provider.SetModelEfforts(name, []string{"low", "medium", "high"}); err != nil {
			t.Fatal(err)
		}
	}
	setFailure := func(up *ruleUp, status int) {
		up.mu.Lock()
		up.fail = status
		up.mu.Unlock()
	}
	ask := func(step, session, metadata, threadHeader, effort, input, key, model string, rule, tries int, held bool) {
		t.Helper()
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, codexGroupRequest(session, metadata, threadHeader, effort, input))
		r := lastRoute(s)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), "from "+key) {
			t.Errorf("%s: status %d, want response from %s", step, rec.Code, key)
		}
		if r.Rule == nil || r.Rule.N != rule || r.Rule.UseEffort != effort || r.Rule.Held != held {
			t.Errorf("%s: want rule %d at %s (held %v)", step, rule, effort, held)
		}
		if len(r.Tries) != tries || r.Tries[len(r.Tries)-1].Model != model || r.Tries[len(r.Tries)-1].Effort != effort {
			t.Errorf("%s: tries %+v, want %d ending on %s at %s", step, r.Tries, tries, model, effort)
		}
	}
	const root = `{"thread_id":"root","turn_id":"turn-1"}`
	const next = `{"thread_id":"root","turn_id":"turn-2"}`
	const child = `{"thread_id":"worker","turn_id":"turn-1","thread_source":"subagent","parent_thread_id":"root"}`
	const opening = `{"role":"user","content":"earlier request"},{"role":"assistant","content":"earlier reply"},{"role":"user","content":"original task"}`
	const summary = `{"role":"user","content":"summary replacing the original task"}`
	setFailure(b, http.StatusServiceUnavailable)
	ask("first fallback", "session", root, "", "high", opening, "ka", "small", 1, 2, false)
	setFailure(b, 0)
	noRests()
	ask("summary continuation", "session", root, "", "high", summary, "ka", "small", 1, 1, true)
	ask("new subthread", "session", child, "", "high", opening, "kb", "big", 1, 1, false)
	ask("another session", "another-session", root, "", "high", opening, "kb", "big", 1, 1, false)
	ask("next turn matches the same rule", "session", next, "", "high", summary, "ka", "small", 1, 1, false)
	ask("effort change", "session", next, "", "medium", summary+`,{"type":"configuration_update","reasoning":{"effort":"medium"}}`,
		"kb", "big", 2, 1, false)
	setFailure(b, http.StatusServiceUnavailable)
	ask("bound provider now fails", "session", next, "", "medium", summary, "ka", "small", 2, 3, true)
	setFailure(b, 0)
	noRests()
	setFailure(a, http.StatusServiceUnavailable)
	ask("backup now fails", "session", next, "", "medium", summary, "kb", "big", 2, 3, true)
}

func TestCodexGroupSessionAffinityValidThreadHeaderFallback(t *testing.T) {
	s, a, _ := ruled(t)
	if err := provider.SaveGroup(provider.Group{Name: "R", Members: []string{"a/small", "b/big"},
		Routing: provider.Ordered, Affinity: provider.AffinitySession}); err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	a.fail = http.StatusServiceUnavailable
	a.mu.Unlock()
	for _, row := range []struct{ name, session, metadata, header, want string }{
		{"seed backup", "session", "", "root", "kb"},
		{"body before header", "session", `{"thread_id":"root"}`, "unrelated", "kb"},
		{"valid header after invalid metadata", "session", `{"thread_id":"invalid|id"}`, "root", "kb"},
		{"same thread in another session", "another-session", `{"thread_id":"root"}`, "", "ka"},
		{"invalid thread ID", "session", `{"thread_id":"invalid|id"}`, "", "ka"},
		{"missing thread ID", "session", "", "", "ka"},
	} {
		t.Run(row.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			s.Handler().ServeHTTP(rec, codexGroupRequest(row.session, row.metadata, row.header, "high", leadAsk))
			if rec.Code != 200 || !strings.Contains(rec.Body.String(), "from "+row.want) {
				t.Errorf("status %d, want response from %s", rec.Code, row.want)
			}
			a.mu.Lock()
			a.fail = 0
			a.mu.Unlock()
			noRests()
		})
	}
}

func TestCodexGroupSessionAffinitySealedTaskStaysOnLeadAccount(t *testing.T) {
	var mu sync.Mutex
	var tried []string
	var limited atomic.Bool
	chatgpt(t, func(w http.ResponseWriter, r *http.Request) {
		input, _ := io.ReadAll(r.Body)
		account := r.Header.Get("chatgpt-account-id")
		if strings.HasSuffix(r.URL.Path, "/responses") {
			mu.Lock()
			tried = append(tried, account)
			mu.Unlock()
		}
		if limited.Load() && strings.Contains(string(input), `"type":"agent_message"`) && account == "acct-2" {
			w.WriteHeader(http.StatusTooManyRequests)
			io.WriteString(w, `{"error":{"message":"rate limited","type":"rate_limit_error"}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, sse(`data: {"type":"response.output_text.delta","delta":"on it"}`,
			`data: {"type":"response.completed","response":{"id":"r1","status":"completed","output":[]}}`))
	})
	codexSignedIn(t, "spare@example.com")
	if err := provider.SaveGroup(provider.Group{Name: "R", Members: []string{"codex/gpt-5.5"},
		Routing: provider.Ordered, Affinity: provider.AffinitySession}); err != nil {
		t.Fatal(err)
	}
	s := New()
	lead := codexGroupRequest("shared", `{"thread_id":"lead","turn_id":"turn-1"}`, "", "high", leadAsk)
	lead.Header.Set(AccountHeader, "spare@example.com")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, lead)
	if rec.Code != 200 {
		t.Fatalf("lead: %d %s", rec.Code, rec.Body)
	}
	ask := func(session, metadata string) int {
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, codexGroupRequest(session, metadata, "", "high", sealedTaskFernet))
		return rec.Code
	}
	const child = `{"thread_id":"worker","turn_id":"turn-2","parent_thread_id":"lead"}`
	if code := ask("different-session", child); code != http.StatusBadRequest {
		t.Errorf("foreign lead: status %d, want 400", code)
	}
	if code := ask("shared", child); code != 200 {
		t.Errorf("sealed child: status %d, want 200", code)
	}
	if code := ask("shared", `{"parent_thread_id":"lead"}`); code != 200 {
		t.Errorf("sealed child with only a parent ID: status %d, want 200", code)
	}
	limited.Store(true)
	code := ask("shared", child)
	mu.Lock()
	got := slices.Clone(tried)
	mu.Unlock()
	if code != http.StatusTooManyRequests || len(got) < 3 || slices.ContainsFunc(got, func(account string) bool { return account != "acct-2" }) {
		t.Fatalf("rate-limited child: status %d, accounts %v, want only the lead's account", code, got)
	}
}

func TestCodexGroupSessionAffinityLeavesOtherRoutingAlone(t *testing.T) {
	for _, row := range []struct{ mode, originator string }{
		{provider.AffinitySession, "other"},
		{provider.AffinityStrict, "codex_cli_rs"},
	} {
		t.Run(row.mode, func(t *testing.T) {
			s, a, _ := ruled(t)
			if err := provider.SaveGroup(provider.Group{Name: "R", Members: []string{"a/small", "b/big"},
				Routing: provider.Ordered, Affinity: row.mode}); err != nil {
				t.Fatal(err)
			}
			a.mu.Lock()
			a.fail = http.StatusServiceUnavailable
			a.mu.Unlock()
			for _, thread := range []string{"root", "worker"} {
				rec := httptest.NewRecorder()
				req := codexGroupRequest("session", "", thread, "high", leadAsk)
				req.Header.Set("originator", row.originator)
				s.Handler().ServeHTTP(rec, req)
				if rec.Code != 200 || !strings.Contains(rec.Body.String(), "from kb") {
					t.Errorf("%s: status %d, want the legacy session's backup", thread, rec.Code)
				}
				a.mu.Lock()
				a.fail = 0
				a.mu.Unlock()
				noRests()
			}
		})
	}
}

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

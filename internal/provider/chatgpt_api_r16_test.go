package provider

import (
	"encoding/json"
	"testing"
	"time"
)

// A fit whose line meets zero past what a float64→Duration conversion can
// hold (more than ~292 years) is not turned into a negative time and said as
// "ran out now": it names no runs-out time.
func TestBalanceTrendHugeDaysNoRunsOut(t *testing.T) {
	now := time.Date(2026, 10, 5, 12, 0, 0, 0, time.UTC)
	h := func(n float64) time.Time { return now.Add(time.Duration(-n * float64(time.Hour))) }
	// 0.009 a day over two days: the line meets zero ~111,000 days out,
	// past the ~292 years a time.Duration holds
	pts := []BalancePoint{{h(48), 1000}, {h(24), 999.991}, {h(0), 999.982}}
	tr := balanceTrend(pts, now)
	if tr == nil || tr.PerDay <= 0 {
		t.Fatalf("trend = %+v", tr)
	}
	if tr.RunsOut != nil {
		t.Fatalf("runs out %v, want none for a line meeting zero past 365 days", tr.RunsOut)
	}
}

// The ID token's exp claim is required: a token without one (or with a
// non-numeric one) is not accepted as unexpired.
func TestSIWCCheckIDRequiresExp(t *testing.T) {
	now := time.Now()
	base := func(exp any) map[string]any {
		m := map[string]any{
			"iss":   siwcIssuer,
			"aud":   "client",
			"nonce": "n1",
		}
		if exp != nil {
			m["exp"] = exp
		}
		return m
	}
	if err := siwcCheckID(base(float64(now.Add(time.Hour).Unix())), "client", "n1"); err != nil {
		t.Fatalf("valid ID token refused: %v", err)
	}
	if err := siwcCheckID(base(nil), "client", "n1"); err == nil {
		t.Fatal("ID token without exp was accepted")
	}
	if err := siwcCheckID(base("2030-01-01T00:00:00Z"), "client", "n1"); err == nil {
		t.Fatal("ID token with a string exp was accepted")
	}
	if err := siwcCheckID(base(float64(now.Add(-time.Hour).Unix())), "client", "n1"); err == nil {
		t.Fatal("expired ID token was accepted")
	}
}

// A forced refresh whose token was already rotated by another request takes
// the newer credentials as they are, even when their lifetime is shorter
// than the normal margin, instead of sending the used refresh token again.
func TestSIWCRefreshReusesRotatedToken(t *testing.T) {
	claudeHome(t)
	f := newFakeOpenAI(t)
	if st := signInVia(t, f, "oaiapp_9", same); st.State != "done" {
		t.Fatalf("sign-in %+v", st)
	}
	user := "me@example.com"
	before := len(f.forms)
	// credentials another request just refreshed: inside the normal margin
	// (3m) of expiry, not expired
	if err := editSideLogin(ChatGPTAPIID, user, func(ls []savedLogin, i int) ([]savedLogin, error) {
		c, _ := siwcSaved(ls[i])
		c.Access, c.Refresh = "at-rotated", "rt-rotated"
		c.Expires = time.Now().Add(2 * time.Minute).UTC()
		ls[i].Auth, _ = json.Marshal(c)
		return ls, nil
	}); err != nil {
		t.Fatal(err)
	}
	// the credentials this caller read before the other request's refresh
	stale, ok := siwcLookup(user)
	if !ok {
		t.Fatal("account not kept")
	}
	stale.Access, stale.Refresh = "at-1", "rt-1"
	siwcRefreshing.Lock()
	got, err := siwcRefreshLocked(t.Context(), user, true, stale)
	siwcRefreshing.Unlock()
	if err != nil {
		t.Fatalf("forced refresh: %v", err)
	}
	if got.Refresh != "rt-rotated" || got.Access != "at-rotated" {
		t.Fatalf("got %+v, want the rotated credentials", got)
	}
	if len(f.forms) != before {
		t.Fatalf("a rotated, unexpired refresh token was sent again (%d forms)", len(f.forms)-before)
	}
}

// A tool_choice naming a hosted tool (or a hosted-tool type) that siwcBody
// removed from tools is dropped with it, so OpenAI doesn't refuse the request.
func TestSIWCBodyToolChoiceOfRemovedHostedTool(t *testing.T) {
	for _, in := range []string{
		`{"model":"gpt-5.5","input":"hi","tools":[{"type":"image_generation"},{"type":"function","name":"foo"}],"tool_choice":{"type":"image_generation"}}`,
		`{"model":"gpt-5.5","input":"hi","tools":[{"type":"function","name":"foo"}],"tool_choice":{"type":"mcp","server_label":"x"}}`,
	} {
		var m map[string]any
		if err := json.Unmarshal(siwcBody([]byte(in)), &m); err != nil {
			t.Fatal(err)
		}
		if _, ok := m["tool_choice"]; ok {
			t.Errorf("%s left tool_choice %v", in, m["tool_choice"])
		}
	}
	// an owned tool's choice stays
	var m map[string]any
	_ = json.Unmarshal(siwcBody([]byte(`{"model":"gpt-5.5","input":"hi","tools":[{"type":"image_generation"},{"type":"function","name":"foo"}],"tool_choice":{"type":"function","name":"foo"}}`)), &m)
	if m["tool_choice"] == nil {
		t.Error("tool_choice of a kept function tool was dropped")
	}
}

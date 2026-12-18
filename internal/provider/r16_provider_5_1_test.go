package provider

import (
	"testing"
	"time"
)

// R16 provider-5-1#3: BytePlus ModelArk's host is Ark's too.
func TestTakesVolcAccessKeyBytePlus(t *testing.T) {
	bp := Provider{ID: "byteplus", Chat: "https://ark.ap-southeast.bytepluses.com/api/coding/v3"}
	if !TakesVolcAccessKey(bp) {
		t.Fatal("BytePlus ModelArk host not taken as Ark")
	}
	if action, plan, region, ok := volcPlanOf(bp); !ok || action != "GetCodingPlanUsage" || plan != "Coding Plan" || region != "ap-southeast" {
		t.Fatalf("volcPlanOf(byteplus coding) = %q %q %q %v", action, plan, region, ok)
	}
	bp.Chat = "https://ark.ap-southeast.bytepluses.com/api/plan/v3"
	if action, plan, region, ok := volcPlanOf(bp); !ok || action != "GetAFPUsage" || plan != "Agent Plan" || region != "ap-southeast" {
		t.Fatalf("volcPlanOf(byteplus plan) = %q %q %q %v", action, plan, region, ok)
	}
	// pay-as-you-go is still not a plan
	bp.Chat = "https://ark.ap-southeast.bytepluses.com/api/v3"
	if _, _, _, ok := volcPlanOf(bp); ok {
		t.Fatal("pay-as-you-go read as a plan")
	}
	// another vendor is not Ark
	if TakesVolcAccessKey(Provider{Chat: "https://ark.example.com/api/coding/v3"}) {
		t.Fatal("non-Ark host taken as Ark")
	}
}

// R16 provider-5-1#5: a percent group with a limit of 0 or less is an
// error, not a card with Limit 0 and a negative amount.
func TestQuotaGroupPercentLimitAboveZero(t *testing.T) {
	g := QuotaGroup{Name: "share", Used: "data.used%", Limit: "data.total"}
	for _, body := range []string{`{"data":{"used":0.2,"total":0}}`, `{"data":{"used":0.2,"total":-3}}`} {
		if w, err := quotaGroupWindow(g, []byte(body), time.Now()); err == nil {
			t.Errorf("%s: got %+v, want error", body, w)
		}
	}
	w, err := quotaGroupWindow(g, []byte(`{"data":{"used":0.25,"total":200}}`), time.Now())
	if err != nil || w.Limit != 200 || w.Amount != 50 || w.Used != 25 {
		t.Fatalf("valid: %+v %v", w, err)
	}
}

// R16 provider-5-1#6: a window whose length the vendor doesn't give
// (Ollama's legacy session, Span 0) still counts as running while its
// reset is ahead, and is idle once the reset has passed.
func TestWindowsRunningSpanZero(t *testing.T) {
	now := time.Now()
	reset := now.Add(2 * time.Hour)
	running := QuotaWindow{Name: "Session limit", Used: 30, ResetsAt: &reset}
	if !windowsRunning(SubscriptionQuota{Windows: []QuotaWindow{running}}, now) {
		t.Fatal("a session with its reset ahead counts as not running")
	}
	past := now.Add(-time.Minute)
	if windowsRunning(SubscriptionQuota{Windows: []QuotaWindow{{Name: "Session limit", Used: 30, ResetsAt: &past}}}, now) {
		t.Fatal("a session whose reset has passed counts as running")
	}
	if windowsRunning(SubscriptionQuota{Windows: []QuotaWindow{{Name: "Session limit", Used: 30}}}, now) {
		t.Fatal("a session with no reset counts as running")
	}
}

// R16 provider-5-1#7: a 5-hour limit said without "session" or "5-hour"
// ("resets 5pm") is read as a 5-hour span, a weekly one as 7 days.
func TestClaudeSaidResetSpanWithoutKeywords(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	// 5pm UTC with no window word: would be read as 7 days before the fix
	got, ok := claudeSaidResetAt("You've hit your limit · resets 5pm (UTC)", now)
	if !ok || !got.Equal(time.Date(2026, 12, 18, 17, 0, 0, 0, time.UTC)) {
		t.Fatalf("5pm reset = %v %v", got, ok)
	}
	got, ok = claudeSaidResetAt("You've hit your weekly limit · resets Dec 24 at 5pm (UTC)", now)
	if !ok || !got.Equal(time.Date(2026, 12, 24, 17, 0, 0, 0, time.UTC)) {
		t.Fatalf("weekly reset = %v %v", got, ok)
	}
}

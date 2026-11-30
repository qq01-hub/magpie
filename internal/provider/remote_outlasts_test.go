package provider

import (
	"context"
	"math"
	"testing"
	"time"
)

// A remote that tells Routing but predates Outlasts cannot distinguish
// "nothing outlasts the reset" from "the field was not told". Its card
// must stay out of routing instead of charging every credit at the reset.
// A remote that sends the capability even when Outlasts is zero remains a
// routable card.
func TestRemoteOutlastsCapability(t *testing.T) {
	now := time.Date(2026, 11, 30, 10, 26, 0, 0, time.UTC)
	reset := time.Date(2026, 11, 30, 15, 59, 59, 0, time.UTC)
	runsOut := time.Date(2026, 12, 1, 12, 23, 57, 0, time.UTC)
	window := QuotaWindow{
		Name:      "Total credits",
		Used:      100 * 725.6 / 5000,
		Amount:    725.6,
		Limit:     5000,
		Unit:      "credits",
		Span:      31 * 24 * time.Hour,
		ResetsAt:  &reset,
		RunsOutAt: &runsOut,
		RunsOut:   1274.4,
		Outlasts:  4274.4,
	}
	card := SubscriptionQuota{
		Provider: "workbuddy",
		Name:     "WorkBuddy",
		User:     "me@example.com",
		Kind:     "subscription",
		Windows:  []QuotaWindow{window},
	}

	t.Run("old routing", func(t *testing.T) {
		oldWindow := window
		oldWindow.Outlasts = 0
		old := card
		old.Windows = []QuotaWindow{oldWindow}
		old.Routing = []lastWindow{{Span: window.Span}}
		peer := &fakePeer{cards: []SubscriptionQuota{old}}
		remoteQuotaHome(t, peer)
		RemoteCards(context.Background())
		p, err := Find("office")
		if err != nil {
			t.Fatal(err)
		}
		if a, _, ok := RemoteAllowance(*p, "workbuddy/glm-5.1", false); ok {
			t.Fatalf("routing without the Outlasts capability was weighed: %+v", a)
		}
	})

	t.Run("new routing", func(t *testing.T) {
		peer := &fakePeer{cards: ToldRouting([]SubscriptionQuota{card})}
		remoteQuotaHome(t, peer)
		RemoteCards(context.Background())
		p, err := Find("office")
		if err != nil {
			t.Fatal(err)
		}
		a, _, ok := RemoteAllowance(*p, "workbuddy/glm-5.1", false)
		if !ok {
			t.Fatal("a card with the Outlasts capability was not weighed")
		}
		pace, due := a.Pace("glm-5.1", now)
		want := 100 * window.RunsOut / window.Limit / runsOut.Sub(now).Hours()
		if math.Abs(pace-want) > 1e-9 || !due.Equal(runsOut) {
			t.Fatalf("pace %v by %v, want %v by %v", pace, due, want, runsOut)
		}
	})
}

// Passing on a card does not turn an old peer's missing capability into
// a zero that a later magpie reads as exact.
func TestToldRoutingKeepsOutlastsUnknown(t *testing.T) {
	old := SubscriptionQuota{
		Provider: "workbuddy",
		From:     "home",
		Windows:  []QuotaWindow{{Name: "Total credits", Span: 31 * 24 * time.Hour}},
	}
	if got := ToldRouting([]SubscriptionQuota{old}); got[0].Routing != nil {
		t.Fatalf("an old remote's card was told as new: %+v", got[0].Routing)
	}

	known := old
	known.routable = true
	got := ToldRouting([]SubscriptionQuota{known})[0].Routing
	if len(got) != 1 || got[0].Outlasts == nil || *got[0].Outlasts != 0 {
		t.Fatalf("a known zero was not told: %+v", got)
	}
}

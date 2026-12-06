package usage

import (
	"testing"
	"time"

	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/settings"
)

func listedWindowHome(t *testing.T) {
	t.Helper()
	sessionHome(t)
	st := settings.Load()
	st.ModelIDs = map[string]string{"relay/claude-opus-5.5": "openrouter-4o", "api/opus": "openrouter-4o"}
	if err := settings.Save(st); err != nil {
		t.Fatal(err)
	}
}

// The ledger counts listed ids against the vendor's window, preserves a
// quota group's listed scope, and excludes calls outside either scope
func TestListedWindowHolds(t *testing.T) {
	listedWindowHome(t)
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	reset := now.Add(3 * 24 * time.Hour)
	windows := []provider.QuotaWindow{
		{Name: "Week", Model: "openrouter-4o", Used: 50, Span: 7 * 24 * time.Hour, ResetsAt: &reset},
		{Name: "Group", Group: true, Model: "claude-opus-5.5", Used: 50, Span: 7 * 24 * time.Hour, ResetsAt: &reset},
	}
	qs := []provider.SubscriptionQuota{{Provider: "relay", User: "one", Windows: windows}}
	records := []Record{
		{Time: now.Add(-2 * time.Hour), Provider: "relay", ProviderAccount: "one", Model: "claude-opus-5.5", Input: 1000, Output: 500, Status: 200},
		{Time: now.Add(-time.Hour), Provider: "relay", ProviderAccount: "one", Model: "openrouter-mini", Input: 9000, Status: 200},
		{Time: now.Add(-time.Hour), Provider: "api", ProviderAccount: "two", Model: "opus", Input: 1000, Status: 200},
	}
	read := func(fn func(Record)) {
		for _, r := range records {
			fn(r)
		}
	}
	price := func(Record) *catalog.Price { return nil }
	same := map[string]string{"api\x00two": "relay\x00one"}
	got := windowHolds(qs, now, now.Add(-30*24*time.Hour), price, provider.Renames{}, same, nil, read)
	for i, want := range []int64{2500, 1500} {
		w := got[0].Windows[i]
		if w.Holds == nil || w.Holds.Routed.Tokens != want {
			t.Errorf("%s: holds=%+v why=%q, want %d routed tokens", w.Name, w.Holds, w.HoldsWhy, want)
		}
	}
	// A successful call after the scoped week ran dry may have used credits
	dry := map[string][]dryRun{"relay\x00one": {{lastLeft: now.Add(-5 * time.Hour), firstDry: now.Add(-4 * time.Hour), line: "Week"}}}
	got = windowHolds(qs, now, now.Add(-30*24*time.Hour), price, provider.Renames{}, same, dry, read)
	for _, w := range got[0].Windows {
		if w.Holds != nil || w.HoldsWhy != provider.HoldsCredits {
			t.Errorf("%s after a dry week: holds=%+v why=%q, want %q", w.Name, w.Holds, w.HoldsWhy, provider.HoldsCredits)
		}
	}
	// A dry window for a different model does not make these calls paid
	windows[0].Model = "openrouter-max"
	got = windowHolds(qs, now, now.Add(-30*24*time.Hour), price, provider.Renames{}, same, dry, read)
	if w := got[0].Windows[1]; w.Holds == nil || w.Holds.Routed.Tokens != 1500 {
		t.Errorf("unrelated dry week affected group: holds=%+v why=%q", w.Holds, w.HoldsWhy)
	}
}

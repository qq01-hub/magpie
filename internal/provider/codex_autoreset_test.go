package provider

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/settings"
)

// Only the week's window being used up counts: the five hours pass on
// their own, and a window whose end went by says nothing.
func TestWeekUsedUp(t *testing.T) {
	now := time.Now()
	later, gone := now.Add(48*time.Hour), now.Add(-time.Minute)
	five := QuotaWindow{Span: 5 * time.Hour, Used: 100, ResetsAt: &later}
	week := func(used float64, at *time.Time) QuotaWindow {
		return QuotaWindow{Span: 7 * 24 * time.Hour, Used: used, ResetsAt: at}
	}
	for name, c := range map[string]struct {
		ws   []QuotaWindow
		want bool
	}{
		"week used up":        {[]QuotaWindow{five, week(100, &later)}, true},
		"five hours only":     {[]QuotaWindow{five, week(99.5, &later)}, false},
		"week ended":          {[]QuotaWindow{week(100, &gone)}, false},
		"week end not known":  {[]QuotaWindow{week(100, nil)}, false},
		"on-demand, not week": {[]QuotaWindow{{Span: 30 * 24 * time.Hour, Used: 100, ResetsAt: &later, Aside: true}}, false},
	} {
		if got := weekUsedUp(c.ws, now) != nil; got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// The setting is kept by account, whatever its case, and turned off again.
func TestSetCodexAutoReset(t *testing.T) {
	signIn(t)
	if err := SetCodexAutoReset(" Me@Example.com ", true); err != nil {
		t.Fatal(err)
	}
	if got := settings.Load().CodexAutoReset; !slices.Equal(got, []string{"me@example.com"}) {
		t.Fatalf("kept %v", got)
	}
	if !CodexAutoReset("ME@example.com") || CodexAutoReset("other@example.com") || CodexAutoReset("") {
		t.Fatal("read back wrong")
	}
	if err := SetCodexAutoReset("me@example.com", false); err != nil {
		t.Fatal(err)
	}
	if CodexAutoReset("me@example.com") || len(settings.Load().CodexAutoReset) != 0 {
		t.Fatal("still on")
	}
}

// #2078 (alanwalk): each of the two times is its own switch. An account
// kept from before the two were split uses one at both; turning one off
// keeps the other, and with both off the account is gone from the list.
// Kept to the one about to expire, a used-up week spends none, and kept
// to the week, routing doesn't count on the one about to run out.
func TestCodexAutoResetCases(t *testing.T) {
	signIn(t)
	s := settings.Load()
	s.CodexAutoReset = []string{"me@example.com"} // as written before the split
	if err := settings.Save(s); err != nil {
		t.Fatal(err)
	}
	if week, expiring := CodexAutoResetWhen("Me@example.com"); !week || !expiring {
		t.Fatalf("kept from before: week %v expiring %v, want both", week, expiring)
	}
	if err := SetCodexAutoResetCase("Me@example.com", ResetCaseWeek, false); err != nil {
		t.Fatal(err)
	}
	if week, expiring := CodexAutoResetWhen("me@example.com"); week || !expiring {
		t.Fatalf("week off: week %v expiring %v", week, expiring)
	}
	if got := settings.Load().CodexAutoResetOnly; got["me@example.com"] != ResetCaseExpiring {
		t.Fatalf("kept %v", got)
	}
	if !AutoResets("codex", "me@example.com") || AutoResetsWeek("codex", "me@example.com") {
		t.Fatal("AutoResets is either time, AutoResetsWeek the week's only")
	}

	// kept to the one about to expire: a used-up week spends none
	consumed := fakeWeekUsedUp(t)
	if out, err := AutoUseCodexReset(t.Context(), "me@example.com"); err != nil || out.Code != "" {
		t.Fatalf("the week used up, kept to the one about to expire: %+v %v", out, err)
	}
	if consumed.Load() != 0 {
		t.Fatalf("consumed %d", consumed.Load())
	}
	until := time.Now().Add(time.Hour)
	used := []QuotaWindow{{Span: 5 * time.Hour, Used: 30}}
	if got := resetRunsOut("codex", "me@example.com", used, &ResetCredits{Count: 1, Until: &until}); !got.Equal(until) {
		t.Fatalf("routing doesn't count on the one about to run out: %v", got)
	}

	// the week on and the expiring off: the other way round
	if err := SetCodexAutoResetCase("me@example.com", ResetCaseWeek, true); err != nil {
		t.Fatal(err)
	}
	if err := SetCodexAutoResetCase("me@example.com", ResetCaseExpiring, false); err != nil {
		t.Fatal(err)
	}
	if week, expiring := CodexAutoResetWhen("me@example.com"); !week || expiring {
		t.Fatalf("week only: week %v expiring %v", week, expiring)
	}
	if got := resetRunsOut("codex", "me@example.com", used, &ResetCredits{Count: 1, Until: &until}); !got.IsZero() {
		t.Fatalf("kept to the week, routing counts on the one about to run out: %v", got)
	}
	if out, err := AutoUseCodexReset(t.Context(), "me@example.com"); err != nil || out.Code != "reset" {
		t.Fatalf("the week used up, kept to the week: %+v %v", out, err)
	}

	// both off: gone from the list; both on again: nothing kept narrowing it
	if err := SetCodexAutoResetCase("me@example.com", ResetCaseWeek, false); err != nil {
		t.Fatal(err)
	}
	if s := settings.Load(); len(s.CodexAutoReset) != 0 || len(s.CodexAutoResetOnly) != 0 || CodexAutoReset("me@example.com") {
		t.Fatalf("both off: %v %v", s.CodexAutoReset, s.CodexAutoResetOnly)
	}
	if err := SetCodexAutoResetCase("me@example.com", "sometimes", true); err == nil {
		t.Fatal("an unknown time was taken")
	}
	if err := SetCodexAutoReset("me@example.com", true); err != nil {
		t.Fatal(err)
	}
	if s := settings.Load(); !slices.Equal(s.CodexAutoReset, []string{"me@example.com"}) || len(s.CodexAutoResetOnly) != 0 {
		t.Fatalf("both on: %v %v", s.CodexAutoReset, s.CodexAutoResetOnly)
	}
}

// A reset spent by itself is kept past a restart: none is spent again
// until the week it was spent in ends.
func TestAutoResetKeptPastRestart(t *testing.T) {
	signIn(t)
	if err := SetCodexAutoReset("me@example.com", true); err != nil {
		t.Fatal(err)
	}
	a := &autoReset
	a.Lock()
	a.path = "" // read afresh
	a.load()
	a.spent["me@example.com"] = autoResetSpent{Until: time.Now().Add(72 * time.Hour), At: time.Now().Add(-time.Hour), Out: ResetOutcome{Code: "reset", Windows: 2}}
	a.save()
	a.path = "" // as a new magpie would
	a.Unlock()
	fakeCodexResets(t, 1, nil) // would say the week is not used up, if asked
	out, err := AutoUseCodexReset(t.Context(), "me@example.com")
	if err != nil || out.Code != "" {
		t.Fatalf("%+v %v", out, err)
	}
	a.Lock()
	_, kept := a.spent["me@example.com"]
	a.Unlock()
	if !kept {
		t.Fatal("what was spent was forgotten")
	}
}

// A codex-autoreset.json a crash left unreadable (#1505's zeroed file, or
// a half-written one) is copied aside before a use is written over it, as
// codex-resets-used.json's is: read as none it would have the week's
// auto-use spend a second reset, and the write would take the evidence
// with it. The use itself is still kept.
func TestAutoResetUnreadableKeptAside(t *testing.T) {
	signIn(t)
	if err := SetCodexAutoReset("me@example.com", true); err != nil {
		t.Fatal(err)
	}
	p := autoReset.where()
	os.MkdirAll(filepath.Dir(p), 0o755)
	bad := strings.Repeat("\x00", 64) // what a hard power-off left of #1505's files
	if err := os.WriteFile(p, []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	a := &autoReset
	a.Lock()
	a.path = "" // read afresh, as a new magpie would
	a.Unlock()

	consumed := fakeWeekUsedUp(t)

	if out, err := AutoUseCodexReset(t.Context(), "me@example.com"); err != nil || out.Code != "reset" {
		t.Fatalf("the week used up: %+v %v", out, err)
	}
	aside, _ := filepath.Glob(p + ".bad-*")
	if len(aside) != 1 {
		t.Fatalf("the unreadable file was written over with nothing kept aside: %v", aside)
	}
	if kept, _ := os.ReadFile(aside[0]); string(kept) != bad {
		t.Fatalf("the copy holds %q, want the unreadable bytes", kept)
	}
	// and the use itself is kept: read afresh, no second one this week
	a.Lock()
	a.path = "" // as a new magpie would
	a.load()
	_, ok := a.spent["me@example.com"]
	a.Unlock()
	if !ok {
		t.Fatal("what was spent was forgotten")
	}
	fakeCodexResets(t, 2, nil) // would say the week is not used up, if asked
	if out, err := AutoUseCodexReset(t.Context(), "me@example.com"); err != nil || out.Code != "" {
		t.Fatalf("a second one the same week: %+v %v", out, err)
	}
	if consumed.Load() != 1 {
		t.Fatalf("consumed %d resets, want 1", consumed.Load())
	}
}

// fakeWeekUsedUp stands in for ChatGPT with an account whose week is used
// up and that holds resets; it counts the resets spent.
func fakeWeekUsedUp(t *testing.T) *atomic.Int32 {
	soon := time.Now().Add(20 * time.Minute).UTC().Format(time.RFC3339)
	var consumed atomic.Int32
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/backend-api/wham/usage":
			json.NewEncoder(w).Encode(map[string]any{"plan_type": "pro",
				"rate_limit": map[string]any{
					"primary_window":   map[string]any{"used_percent": 10, "limit_window_seconds": 18000},
					"secondary_window": map[string]any{"used_percent": 100, "limit_window_seconds": 604800, "reset_at": time.Now().Add(72 * time.Hour).Unix()},
				},
				"rate_limit_reset_credits": map[string]any{"available_count": 2}})
		case "/backend-api/wham/rate-limit-reset-credits":
			json.NewEncoder(w).Encode(map[string]any{"available_count": 2, "credits": []any{
				map[string]any{"id": "soon", "status": "available", "expires_at": soon},
			}})
		case "/backend-api/wham/rate-limit-reset-credits/consume":
			consumed.Add(1)
			json.NewEncoder(w).Encode(map[string]any{"code": "reset", "windows_reset": 2})
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(fake.Close)
	oldBase := CodexBase
	CodexBase = fake.URL + "/backend-api/codex"
	t.Cleanup(func() { CodexBase = oldBase })
	return &consumed
}

// unreadableAutoReset leaves codex-autoreset.json as #1505's crash left
// its files, zeroed at full length, for a new magpie to read.
func unreadableAutoReset(t *testing.T) {
	p := autoReset.where()
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, make([]byte, 64), 0o644); err != nil {
		t.Fatal(err)
	}
	autoReset.Lock()
	autoReset.path = ""
	autoReset.Unlock()
}

// A codex-autoreset.json that can't be read is not "none spent" (#2017):
// a reset auto-use spent this week, kept in codex-resets-used.json, still
// holds off a second one the same week, while one from a week ago, or one
// used by hand, doesn't.
func TestAutoResetUnreadableReadsResetsUsed(t *testing.T) {
	for name, c := range map[string]struct {
		uses  []ResetUse
		spent int32
	}{
		"auto-used an hour ago": {[]ResetUse{{User: "Me@example.com", At: time.Now().Add(-time.Hour), Why: ResetUsedWeek, Windows: 2}}, 0},
		"auto-used 8 days ago":  {[]ResetUse{{User: "me@example.com", At: time.Now().Add(-8 * 24 * time.Hour), Why: ResetUsedWeek}}, 1},
		"used by hand":          {[]ResetUse{{User: "me@example.com", At: time.Now().Add(-time.Hour), Why: ResetUsedByHand}}, 1},
		"another account's use": {[]ResetUse{{User: "other@example.com", At: time.Now().Add(-time.Hour), Why: ResetUsedWeek}}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			signIn(t)
			if err := SetCodexAutoReset("me@example.com", true); err != nil {
				t.Fatal(err)
			}
			b, _ := json.Marshal(c.uses)
			os.MkdirAll(filepath.Dir(resetsUsedPath()), 0o755)
			if err := os.WriteFile(resetsUsedPath(), b, 0o600); err != nil {
				t.Fatal(err)
			}
			unreadableAutoReset(t)
			consumed := fakeWeekUsedUp(t)
			if _, err := AutoUseCodexReset(t.Context(), "me@example.com"); err != nil {
				t.Fatal(err)
			}
			if consumed.Load() != c.spent {
				t.Fatalf("spent %d resets, want %d", consumed.Load(), c.spent)
			}
		})
	}
}

// When codex-resets-used.json can't be read either, no account spends a
// reset by itself, past a restart too, until a week has gone by.
func TestAutoResetNothingKnownSpendsNone(t *testing.T) {
	signIn(t)
	if err := SetCodexAutoReset("me@example.com", true); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Dir(resetsUsedPath()), 0o755)
	if err := os.WriteFile(resetsUsedPath(), make([]byte, 32), 0o600); err != nil {
		t.Fatal(err)
	}
	unreadableAutoReset(t)
	consumed := fakeWeekUsedUp(t)
	for range 2 {
		if _, err := AutoUseCodexReset(t.Context(), "me@example.com"); err != nil {
			t.Fatal(err)
		}
		autoReset.Lock()
		autoReset.path = "" // as a new magpie would
		autoReset.Unlock()
	}
	if consumed.Load() != 0 {
		t.Fatalf("spent %d resets with nothing known of the week", consumed.Load())
	}
	autoReset.Lock()
	autoReset.load()
	s := autoReset.spent[autoResetAny]
	autoReset.Unlock()
	if d := time.Until(s.Until); d < 6*24*time.Hour || d > autoResetWeek {
		t.Fatalf("held off until %v", s.Until)
	}
}

// use runs look and spend without holding autoReset's lock on the maps
// (R16): a slow look for one account doesn't hold up the other's check
// or the expiring spend's hold, and a second look for the same account
// waits for the first rather than overlapping it.
func TestAutoResetUseLookOutsideLock(t *testing.T) {
	a := &autoResets{file: "codex-autoreset.json"}
	a.path = a.where() // an unreadable file isn't wanted here: read once
	a.spent, a.next = map[string]autoResetSpent{}, map[string]time.Time{}
	inLook := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = a.use(t.Context(), "slow@example.com", func(time.Time) (*time.Time, bool, error) {
			close(inLook)
			<-release
			return nil, false, nil
		}, func() (ResetOutcome, error) { return ResetOutcome{}, nil })
	}()
	<-inLook
	// the maps' lock is free while look runs
	locked := make(chan struct{})
	go func() { a.Lock(); a.Unlock(); close(locked) }()
	select {
	case <-locked:
	case <-time.After(5 * time.Second):
		t.Fatal("autoReset locked across the look")
	}
	// another account's use proceeds at once
	other := make(chan struct{})
	go func() {
		_, _ = a.use(t.Context(), "other@example.com", func(time.Time) (*time.Time, bool, error) { return nil, false, nil },
			func() (ResetOutcome, error) { return ResetOutcome{}, nil })
		close(other)
	}()
	select {
	case <-other:
	case <-time.After(5 * time.Second):
		t.Fatal("another account blocked behind a slow look")
	}
	// the same account waits for its turn: a second look doesn't start
	second := make(chan struct{})
	go func() {
		defer close(second)
		_, _ = a.use(t.Context(), "slow@example.com", func(time.Time) (*time.Time, bool, error) { return nil, false, nil },
			func() (ResetOutcome, error) { return ResetOutcome{}, nil })
	}()
	select {
	case <-second:
		t.Fatal("a second look for the same account ran alongside the first")
	case <-time.After(100 * time.Millisecond):
	}
	// the expiring spend's hold on the same account waits for it too
	held := make(chan struct{})
	go func() {
		releaseHold, err := a.hold(t.Context(), "slow@example.com")
		if err == nil {
			releaseHold()
		}
		close(held)
	}()
	select {
	case <-held:
		t.Fatal("the expiring hold ran alongside the turn")
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	<-done
	select {
	case <-second:
	case <-time.After(5 * time.Second):
		t.Fatal("second look didn't run once the first ended")
	}
	select {
	case <-held:
	case <-time.After(5 * time.Second):
		t.Fatal("hold didn't run once the turn ended")
	}
}

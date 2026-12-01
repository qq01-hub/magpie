package library

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestRemoteLibraryTimeoutBacksOff(t *testing.T) {
	wasNow := borrowRetries.now
	borrowRetries.now = func() time.Time {
		return time.Date(2026, 12, 2, 8, 0, 0, 0, time.UTC)
	}
	t.Cleanup(func() {
		borrowRetries.now = wasNow
		borrowRetries.succeeded("office")
		setBorrowNote("office", "")
	})
	borrowRetries.succeeded("office")
	retryNow := func() {
		borrowRetries.Lock()
		state := borrowRetries.retries["office"]
		state.next = time.Time{}
		borrowRetries.retries["office"] = state
		borrowRetries.Unlock()
	}

	calls := 0
	wasUse := useRemoteLibrary
	useRemoteLibrary = func(context.Context, string) (*BorrowResult, error) {
		calls++
		return nil, fmt.Errorf("couldn't reach the remote magpie: %w", context.DeadlineExceeded)
	}
	t.Cleanup(func() { useRemoteLibrary = wasUse })

	borrowRemoteIfDue(context.Background(), "office")
	if calls != 1 {
		t.Fatalf("%d reads, want 1", calls)
	}
	if note := BorrowNote("office"); !strings.Contains(note, "next automatic retry in 5m0s") {
		t.Fatalf("the timeout warning isn't in the provider note: %q", note)
	}

	borrowRemoteIfDue(context.Background(), "office")
	if calls != 1 {
		t.Fatalf("a timed-out Library was read again during its backoff: %d reads", calls)
	}

	var waits []time.Duration
	for range 6 {
		if wait := borrowRetries.paused("office"); wait <= 0 {
			t.Fatal("the failed Library isn't waiting")
		} else {
			waits = append(waits, wait)
		}
		retryNow()
		borrowRemoteIfDue(context.Background(), "office")
	}
	want := []time.Duration{
		5 * time.Minute,
		30 * time.Minute,
		3 * time.Hour,
		18 * time.Hour,
		24 * time.Hour,
		24 * time.Hour,
	}
	if !slices.Equal(waits, want) {
		t.Fatalf("backoff %v, want %v", waits, want)
	}

	retryNow()
	useRemoteLibrary = func(context.Context, string) (*BorrowResult, error) {
		calls++
		return &BorrowResult{}, nil
	}
	borrowRemoteIfDue(context.Background(), "office")
	if wait := borrowRetries.paused("office"); wait != 0 {
		t.Fatalf("a recovered Library is still waiting: %v", wait)
	}
	if note := BorrowNote("office"); note != "" {
		t.Fatalf("a recovered Library still warns: %q", note)
	}
	if calls != 8 {
		t.Fatalf("%d reads, want 8", calls)
	}

	calls = 0
	useRemoteLibrary = func(context.Context, string) (*BorrowResult, error) {
		calls++
		return nil, errors.New("remote refused the key")
	}
	borrowRemoteIfDue(context.Background(), "office")
	borrowRemoteIfDue(context.Background(), "office")
	if calls != 2 {
		t.Fatalf("a non-timeout error was backed off: %d reads", calls)
	}
	if wait := borrowRetries.paused("office"); wait != 0 {
		t.Fatalf("a non-timeout error waits %v", wait)
	}
}

package usageapi

import (
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yetone/magpie/internal/usage"
)

// A page opened by many readers while the ledger is being written works out
// one summary, and the next few seconds reuse it. They don't each fold the
// whole period while usage.jsonl keeps changing.
func TestPageSummaryCacheCoalescesAndExpires(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		old := summarizePage
		t.Cleanup(func() { summarizePage = old })
		clearPageSummaries()
		t.Cleanup(clearPageSummaries)
		var calls atomic.Int32
		release := make(chan struct{})
		summarizePage = func(usage.Period, int, *time.Location) usage.Summary {
			calls.Add(1)
			<-release
			return usage.Summary{Totals: usage.Totals{Calls: 1}}
		}

		const readers = 12
		var wg sync.WaitGroup
		for range readers {
			wg.Go(func() {
				PageIn(usage.Today, time.UTC)
			})
		}
		synctest.Wait()
		during := calls.Load()
		close(release)
		wg.Wait()
		if during != 1 {
			t.Fatalf("%d concurrent readers worked out %d summaries, want 1", readers, during)
		}

		PageIn(usage.Today, time.UTC)
		if got := calls.Load(); got != 1 {
			t.Fatalf("the next read within the TTL worked out another summary: %d calls", got)
		}
		time.Sleep(usagePageSummaryTTL - time.Nanosecond)
		PageIn(usage.Today, time.UTC)
		if got := calls.Load(); got != 1 {
			t.Fatalf("a read just before the TTL worked out another summary: %d calls", got)
		}
		time.Sleep(time.Nanosecond)
		PageIn(usage.Today, time.UTC)
		if got := calls.Load(); got != 2 {
			t.Fatalf("a read after the TTL used the old summary: %d calls", got)
		}
	})
}

func TestPageSummaryCacheSeparatesKeys(t *testing.T) {
	var cache usagePageSummaryCache
	shanghai := time.FixedZone("test-shanghai", 8*60*60)
	newYork := time.FixedZone("test-new-york", -5*60*60)
	keys := []usagePageSummaryKey{
		{root: "/one/usage.jsonl", period: usage.Today, zone: shanghai},
		{root: "/two/usage.jsonl", period: usage.Today, zone: shanghai},
		{root: "/one/usage.jsonl", period: usage.All, zone: shanghai},
		{root: "/one/usage.jsonl", period: usage.Today, zone: newYork},
	}
	calls := 0
	for i, key := range keys {
		for range 2 {
			got := cache.get(key, func() usage.Summary {
				calls++
				return usage.Summary{Totals: usage.Totals{Calls: calls}}
			})
			if got.Calls != i+1 {
				t.Fatalf("key %d got calls %d, want %d", i, got.Calls, i+1)
			}
		}
	}
	if calls != len(keys) {
		t.Fatalf("four keys worked out %d summaries, want %d", calls, len(keys))
	}
}

func clearPageSummaries() {
	pageSummaries.Lock()
	pageSummaries.entries = nil
	pageSummaries.flights = nil
	pageSummaries.Unlock()
}

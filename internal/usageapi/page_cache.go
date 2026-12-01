package usageapi

import (
	"sync"
	"time"

	"github.com/yetone/magpie/internal/usage"
)

const usagePageSummaryEntries = 64

type usagePageSummaryKey struct {
	root   string
	period usage.Period
	zone   *time.Location
}

type usagePageSummaryEntry struct {
	value usage.Summary
	until time.Time
}

type usagePageSummaryFlight struct {
	done  chan struct{}
	value usage.Summary
	ok    bool
}

type usagePageSummaryCache struct {
	sync.Mutex
	entries map[usagePageSummaryKey]usagePageSummaryEntry
	flights map[usagePageSummaryKey]*usagePageSummaryFlight
}

var pageSummaries usagePageSummaryCache

// pageSummary is the Usage page's summary for this log, period and reader's
// zone. While the log is written several times a second, the page and the
// panel ask together: one read works it out and the next two seconds reuse
// that value instead of folding the whole period for every caller.
func pageSummary(p usage.Period, zone *time.Location) usage.Summary {
	key := usagePageSummaryKey{root: usage.Path(), period: p, zone: zone}
	return pageSummaries.get(key, func() usage.Summary {
		return summarizePage(p, PageSessions, zone)
	})
}

func (c *usagePageSummaryCache) get(key usagePageSummaryKey, work func() usage.Summary) (value usage.Summary) {
	for {
		now := time.Now()
		c.Lock()
		if entry, ok := c.entries[key]; ok {
			if now.Before(entry.until) {
				c.Unlock()
				return entry.value
			}
			delete(c.entries, key)
		}
		if flight := c.flights[key]; flight != nil {
			c.Unlock()
			<-flight.done
			if flight.ok {
				return flight.value
			}
			continue
		}
		if c.flights == nil {
			c.flights = map[usagePageSummaryKey]*usagePageSummaryFlight{}
		}
		flight := &usagePageSummaryFlight{done: make(chan struct{})}
		c.flights[key] = flight
		c.Unlock()

		panicked := true
		defer func() {
			if !panicked {
				return
			}
			c.Lock()
			if c.flights[key] == flight {
				delete(c.flights, key)
			}
			close(flight.done)
			c.Unlock()
		}()
		value = work()
		panicked = false

		now = time.Now()
		c.Lock()
		flight.value, flight.ok = value, true
		if c.entries == nil || len(c.entries) >= usagePageSummaryEntries {
			c.entries = map[usagePageSummaryKey]usagePageSummaryEntry{}
		}
		c.entries[key] = usagePageSummaryEntry{value: value, until: now.Add(usagePageSummaryTTL)}
		if c.flights[key] == flight {
			delete(c.flights, key)
		}
		close(flight.done)
		c.Unlock()
		return value
	}
}

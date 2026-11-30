package gateway

import (
	"context"
	"testing"
	"time"
)

// A loaded full-suite run can keep the usage read from coming back within
// the old five-second deadline. Keep it deliberately blocked past that
// deadline: the wait follows the reading's state, not an independent timer.
func TestNearCapUsageWaitsPastTheOldTimeout(t *testing.T) {
	was := readUsageNow
	t.Cleanup(func() { readUsageNow = was })

	release := make(chan struct{})
	timer := time.AfterFunc(5*time.Second+500*time.Millisecond, func() { close(release) })
	t.Cleanup(func() { timer.Stop() })
	readUsageNow = func(ctx context.Context, _ string, _ ...string) bool {
		select {
		case <-release:
			return true
		case <-ctx.Done():
			return false
		}
	}

	readNearCapUsage(t, "me@example.com")
}

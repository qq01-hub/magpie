package sessions

import (
	"testing"
	"time"
)

func TestCrossDayCarryovers(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	loc := time.FixedZone("UTC+8", 8*60*60)
	now := time.Date(2026, 11, 21, 0, 1, 0, 0, loc)
	task := Carryover{Agent: "codex", Session: "s1", Key: "export", Title: "Verify export", Next: "Run it"}
	save := func(task Carryover, done bool, at time.Time) {
		t.Helper()
		if err := UpdateCarryover(task, done, at); err != nil {
			t.Fatal(err)
		}
	}
	list := func(at time.Time) []Carryover {
		t.Helper()
		got, err := CrossDayCarryovers(at)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	save(task, false, now.Add(-2*time.Minute))
	if got := list(now.Add(-2 * time.Minute)); len(got) != 0 {
		t.Fatalf("same-day task shown: %+v", got)
	}
	task.Next = "Check the result"
	save(task, false, now)
	second := task
	second.Key = "review"
	save(second, false, now)
	if got := list(now); len(got) != 1 || got[0].Next != task.Next || got[0].Key != task.Key {
		t.Fatalf("previous day's task lost, duplicated, or stale: %+v", got)
	}
	save(task, true, now)
	save(task, true, now)
	if got := list(now); len(got) != 0 {
		t.Fatalf("completed task shown: %+v", got)
	}
	if got := list(now.AddDate(0, 0, 1)); len(got) != 1 || got[0].Key != second.Key {
		t.Fatalf("unrelated task lost: %+v", got)
	}
}

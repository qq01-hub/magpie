package cli

import (
	"testing"
	"time"

	"github.com/yetone/magpie/internal/sessions"
)

func TestSessionsTask(t *testing.T) {
	sessionsHome(t)
	if err := sessionsCmd([]string{"sessions", "task", "set", "claude:missing", "export", "Verify export", "Run it"}); err == nil {
		t.Fatal("a task must name an existing session")
	}
	if err := sessionsCmd([]string{"sessions", "task", "set", fixClaude, "export", "Verify export", "Run it"}); err != nil {
		t.Fatal(err)
	}
	tomorrow := time.Now().AddDate(0, 0, 1)
	got, err := sessions.CrossDayCarryovers(tomorrow)
	if err != nil || len(got) != 1 || got[0].Agent+":"+got[0].Session != fixClaude || got[0].Next != "Run it" {
		t.Fatalf("recorded tasks: %+v, %v", got, err)
	}
	if err := sessionsCmd([]string{"sessions", "task", "done", fixClaude, "export"}); err != nil {
		t.Fatal(err)
	}
	got, err = sessions.CrossDayCarryovers(tomorrow)
	if err != nil || len(got) != 0 {
		t.Fatalf("closed task still listed: %+v, %v", got, err)
	}
}

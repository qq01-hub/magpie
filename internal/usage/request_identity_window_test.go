package usage

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/sessions"
)

func TestRequestStateReadsCodexIdentitiesSinceThePeriod(t *testing.T) {
	pageHome(t)
	now := holdClock(t, time.Date(2026, 9, 30, 12, 0, 0, 0, time.Local))
	write := func(id string, at time.Time) {
		t.Helper()
		path := filepath.Join(sessions.CodexDir(), "sessions", "rollout-2026-09-30T00-00-00-"+id+".jsonl")
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		line := fmt.Sprintf(`{"timestamp":%q,"type":"session_meta","payload":{"id":%q,"model_provider":"custom"}}`+"\n", at.Format(time.RFC3339Nano), id)
		if err := os.WriteFile(path, []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	write("old-thread", now.AddDate(0, 0, -2))
	write("today-thread", now.Add(-time.Minute))

	ids := readRequestStateSince(now, Today.Since(now)).codexIdentities
	if _, ok := ids["old-thread"]; ok {
		t.Fatal("today's request state read an old Codex identity")
	}
	if _, ok := ids["today-thread"]; !ok {
		t.Fatal("today's request state omitted a recent Codex identity")
	}
}

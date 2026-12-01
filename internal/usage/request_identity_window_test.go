package usage

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/sessions"
)

func TestRequestStateReadsCodexIdentitiesSinceThePeriod(t *testing.T) {
	pageHome(t)
	now := holdClock(t, time.Date(2026, 9, 30, 12, 0, 0, 0, time.Local))
	write := func(id, source string, at time.Time) {
		t.Helper()
		path := filepath.Join(sessions.CodexDir(), "sessions", "rollout-2026-09-30T00-00-00-"+id+".jsonl")
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		line := fmt.Sprintf(`{"timestamp":%q,"type":"session_meta","payload":{"id":%q,"model_provider":"custom","source":%s}}`+"\n", at.Format(time.RFC3339Nano), id, source)
		if err := os.WriteFile(path, []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	parent := func(id string) string {
		return fmt.Sprintf(`{"subagent":{"thread_spawn":{"parent_thread_id":%q}}}`, id)
	}
	write("earlier-root", `"cli"`, now.AddDate(0, 0, -2))
	write("yesterday-parent", parent("earlier-root"), now.AddDate(0, 0, -1))
	write("today-child", parent("yesterday-parent"), now.Add(-time.Minute))
	write("old-unrelated", `"exec"`, now.AddDate(0, 0, -3))

	window := readRequestStateSince(now, Today.Since(now)).codexIdentities
	if _, ok := window["old-unrelated"]; ok {
		t.Fatal("today's request state read an unrelated old Codex identity")
	}
	all := readRequestState(now).codexIdentities
	for _, id := range []string{"today-child", "yesterday-parent", "earlier-root"} {
		if !reflect.DeepEqual(window[id], all[id]) {
			t.Errorf("%s in today's request state = %+v, want its whole-ledger identity %+v", id, window[id], all[id])
		}
	}
	if got := window["today-child"]; got.Role != "subagent" || got.ParentSession != "yesterday-parent" || got.RootSession != "earlier-root" {
		t.Errorf("today child identity = %+v", got)
	}
}

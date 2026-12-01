package sessions

import (
	"testing"
	"time"
)

func TestCallSourcesAndCodexIdentitiesSinceFiltersWSL(t *testing.T) {
	wslDistro(t)
	List(0)
	wslSettle()
	if len(wslFiles("codex")) == 0 {
		t.Fatal("the distro listed no Codex rollout")
	}
	if _, ids := CallSourcesAndCodexIdentities(); len(ids) == 0 {
		t.Fatal("the distro's Codex identity was not read")
	}
	if _, ids := CallSourcesAndCodexIdentitiesSince(time.Now().Add(time.Hour)); len(ids) != 0 {
		t.Fatalf("a future window read %d old WSL Codex identities", len(ids))
	}
}

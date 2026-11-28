package sessions

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// Cindy's getDesktopCodexHome keeps Codex's native rollouts under each
// build's userData/codex-home, not the user's default Codex folder (#4651)
func TestCindyCodexSessions(t *testing.T) {
	d := setupCalls(t)
	config := filepath.Join(filepath.Dir(d.codex), "config")
	t.Setenv("APPDATA", config)
	t.Setenv("XDG_CONFIG_HOME", config)
	config, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	const original = "01a0bdc9-b5fd-7e63-9658-68bc8dce5ecd"
	data, err := os.ReadFile(filepath.Join("testdata", "codex", "sessions", "2026", "09", "20", "rollout-2026-09-20T15-48-28-"+original+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	type located struct{ home, id, app, folder string }
	locations := []located{
		{d.codex, original, "", "sessions"},
		{filepath.Join(config, "Cindy", "codex-home"), "01a0bdc9-b5fd-7e63-9658-68bc8dce5ece", "cindy", "sessions"},
		{filepath.Join(config, "CindyGlobal", "codex-home"), "01a0bdc9-b5fd-7e63-9658-68bc8dce5ecf", "cindy", "archived_sessions"},
	}
	for _, where := range locations {
		path := filepath.Join(where.home, where.folder, "2026", "09", "20", "rollout-2026-09-20T15-48-28-"+where.id+".jsonl")
		writeLines(t, path, strings.ReplaceAll(string(data), original, where.id))
	}
	Reset()
	listed := List(All)
	if len(listed) != 3 {
		t.Fatalf("listed %d sessions, want default Codex and both Cindy builds: %+v", len(listed), listed)
	}
	for _, where := range locations {
		s := find(t, listed, "codex", where.id)
		if s.App != where.app || s.Title != "Add a README" || s.Tokens != (Tokens{Input: 8000, Output: 500, CacheRead: 14000}) {
			t.Fatalf("%s session: %+v", where.home, s)
		}
		tr, err := TranscriptOf(s)
		if err != nil || !slices.ContainsFunc(tr.Parts, func(p Part) bool { return p.Text == "Add a README" }) {
			t.Fatalf("%s transcript: %+v, %v", where.home, tr, err)
		}
	}
	st, native := StatsAndNative(0)
	counts := map[string]int{}
	for _, s := range st.Sessions {
		counts[s.Agent]++
	}
	if counts["cindy"] != 2 || counts["codex"] != 1 || !native["cindy|"+locations[1].id] || native["cindy|"+original] {
		t.Fatalf("summaries by app %v, native %v", counts, native)
	}
	usage := map[string]Tokens{}
	for _, day := range st.Days {
		for _, u := range day.Usage {
			if u.Agent != "codex" && u.Agent != "cindy" {
				t.Fatalf("usage attributed to %q", u.Agent)
			}
			total := usage[u.Agent]
			total.add(u.Tokens)
			usage[u.Agent] = total
		}
	}
	if usage["codex"] != (Tokens{Input: 8000, Output: 500, CacheRead: 14000}) || usage["cindy"] != (Tokens{Input: 16000, Output: 1000, CacheRead: 28000}) {
		t.Fatalf("usage totals by app: %+v", usage)
	}
	for agent, want := range map[string]int{"codex": 2, "cindy": 4} {
		calls := AgentCalls(time.Time{}, agent)
		if len(calls) != want {
			t.Fatalf("%s has %d calls, want %d", agent, len(calls), want)
		}
		readPrompt := false
		for _, c := range calls {
			if c.Agent != agent {
				t.Fatalf("%s's call attributed to %q", agent, c.Agent)
			}
			content, err := ContentOf(c)
			if err != nil {
				t.Fatalf("%s's call content: %v", agent, err)
			}
			readPrompt = readPrompt || slices.ContainsFunc(content.Input, func(p Part) bool { return p.Text == "Add a README" })
		}
		if !readPrompt {
			t.Fatalf("%s's call content lost the Codex prompt", agent)
		}
	}
	for _, src := range CallSources() {
		for _, c := range ReadCallSource(src) {
			want := "codex"
			if c.Session != original {
				want = "cindy"
			}
			if c.Agent != want {
				t.Fatalf("source call attributed to %q, want %q", c.Agent, want)
			}
		}
	}
	merged := MergeExternal(listed, []ExternalSession{{Agent: "cindy", ID: locations[1].id}, {Agent: "cindy", ID: locations[2].id}})
	if len(merged) != 3 {
		t.Fatalf("Cindy gateway sessions counted twice: %+v", merged)
	}
}

func TestCindyCodexReadPermission(t *testing.T) {
	d := consentHome(t)
	config := filepath.Join(filepath.Dir(d.codex), "config")
	t.Setenv("APPDATA", config)
	t.Setenv("XDG_CONFIG_HOME", config)
	config, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	const original = "01a0bdc9-b5fd-7e63-9658-68bc8dce5ecd"
	data, err := os.ReadFile(filepath.Join("testdata", "codex", "sessions", "2026", "09", "20", "rollout-2026-09-20T15-48-28-"+original+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	homes := []string{d.codex, filepath.Join(config, "Cindy", "codex-home")}
	ids := []string{original, "01a0bdc9-b5fd-7e63-9658-68bc8dce5ece"}
	owners := map[string]string{}
	for i, home := range homes {
		path := filepath.Join(home, "sessions", "rollout-2026-09-20T15-48-28-"+ids[i]+".jsonl")
		owners[path] = []string{"codex", "cindy"}[i]
		writeLines(t, path, strings.ReplaceAll(string(data), original, ids[i]))
	}
	var kept []Session
	var sources []CallSource
	var keptCalls []Call
	for _, mode := range []struct {
		name         string
		codex, cindy bool
	}{
		{"both", true, true},
		{"codex only", true, false},
		{"cindy only", false, true},
		{"neither", false, false},
	} {
		t.Run(mode.name, func(t *testing.T) {
			if mode.name == "cindy only" {
				writeLines(t, filepath.Join(d.codex, "session_index.jsonl"), `{"id":"`+ids[1]+`","thread_name":"unallowed Codex title"}`)
			}
			if err := SetReads(new(bool), map[string]bool{"codex": mode.codex, "cindy": mode.cindy}); err != nil {
				t.Fatal(err)
			}
			want := map[string]bool{"codex": mode.codex, "cindy": mode.cindy}
			listed := List(All)
			got := map[string]int{}
			for _, s := range listed {
				a := s.Agent
				if s.App != "" {
					a = s.App
				}
				got[a]++
				if a == "cindy" && s.Title != "Add a README" {
					t.Errorf("Cindy title read from the forbidden Codex index: %q", s.Title)
				}
			}
			for a, on := range want {
				n := 0
				if on {
					n = 1
				}
				if got[a] != n {
					t.Errorf("%s listed %d sessions, want %d", a, got[a], n)
				}
			}
			for _, f := range traceLineFiles() {
				if !want[owners[f.path]] {
					t.Errorf("listed a forbidden trace file: %s", f.path)
				}
			}
			for _, s := range saidSessions() {
				if !want[owners[s.s.Path]] {
					t.Errorf("listed a forbidden search session: %s", s.s.Path)
				}
			}
			st, _ := StatsAndNative(0)
			for _, s := range st.Sessions {
				if !want[s.Agent] {
					t.Errorf("counted a forbidden %s summary", s.Agent)
				}
			}
			calls := Calls(time.Time{})
			for _, c := range calls {
				if !want[c.Agent] {
					t.Errorf("read a forbidden %s call", c.Agent)
				}
			}
			for a, on := range want {
				n := 0
				if on {
					n = 2
				}
				if got := len(AgentCalls(time.Time{}, a)); got != n {
					t.Errorf("%s has %d calls, want %d", a, got, n)
				}
			}
			for _, s := range CallSources() {
				a := owners[s.Path]
				if !want[a] {
					t.Errorf("listed a forbidden %s call source", a)
				}
				if len(ReadCallSource(s)) != 2 {
					t.Errorf("allowed %s source has no calls", a)
				}
			}
			if mode.name == "both" {
				kept, sources = listed, CallSources()
				keptCalls = calls
			}
			for _, s := range kept {
				a := "codex"
				if s.App != "" {
					a = s.App
				}
				_, err := TranscriptOf(s)
				if errors.Is(err, ErrNotRead) == want[a] {
					t.Errorf("%s transcript permission: %v", a, err)
				}
				_, _, err = SearchSession(t.Context(), s, "README")
				if errors.Is(err, ErrNotRead) == want[a] {
					t.Errorf("%s search permission: %v", a, err)
				}
			}
			for _, s := range sources {
				a := owners[s.Path]
				if got := len(ReadCallSource(s)); (got != 0) != want[a] {
					t.Errorf("kept %s call source read %d calls", a, got)
				}
			}
			for _, c := range keptCalls {
				a := c.Agent
				// A previous magpie returned the raw parser's agent
				if a == "cindy" {
					c.Agent = "codex"
				}
				_, err := ContentOf(c)
				if errors.Is(err, ErrNotRead) == want[a] {
					t.Errorf("kept %s call content permission: %v", a, err)
				}
			}
			native := NativeIDs(map[string]bool{"cindy": true})
			if native["cindy"][ids[1]] != mode.cindy || native["cindy"][ids[0]] {
				t.Errorf("Cindy's native ids: %v", native)
			}
		})
	}
	if err := os.RemoveAll(homes[0]); err != nil {
		t.Fatal(err)
	}
	found := Found()
	if !slices.Contains(found, "cindy") || slices.Contains(found, "codex") {
		t.Fatalf("Cindy-only home offered permissions for %v", found)
	}
}

func TestCindyCodexWindowsHomeCase(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows path casing")
	}
	setupCalls(t)
	t.Setenv("APPDATA", t.TempDir())
	home := filepath.Join(CindyDirs()[0], "codex-home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(filepath.Dir(home), "CODEX-HOME", "sessions", "rollout.jsonl")
	if got := codexApp(path); got != "cindy" {
		t.Fatalf("case variant belongs to %q", got)
	}
}

func TestCindyCodexOwnershipBatch(t *testing.T) {
	d := setupCalls(t)
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cindy := filepath.Join(CindyDirs()[0], "codex-home")
	for _, home := range []string{d.codex, cindy} {
		if err := os.MkdirAll(home, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var paths []string
	var files []file
	for i := range 256 {
		for _, home := range []string{d.codex, cindy} {
			path := filepath.Join(home, "sessions", fmt.Sprintf("rollout-%d.jsonl", i))
			paths = append(paths, path)
			files = append(files, file{agent: "codex", path: path, key: path, main: true})
		}
	}
	owner := readAgents()
	check := func() {
		for i, path := range paths {
			want := []string{"codex", "cindy"}[i%2]
			if got := owner("codex", path); got != want {
				t.Fatalf("owner %q, want %q", got, want)
			}
		}
	}
	check()
	// A batch resolves each home once, rather than statting it for every
	// rollout or every call in it
	// filepath.Dir itself allocates on Windows, twice for these paths
	// Leave room for that, but not for filesystem reads per rollout
	if n := testing.AllocsPerRun(3, check); n > 3*float64(len(paths)) {
		t.Errorf("ownership of 512 rollouts allocated %.0f times after their homes were resolved", n)
	} else {
		t.Logf("ownership of 512 rollouts after home resolution: %.0f allocations", n)
	}
	for _, batch := range []struct {
		name string
		run  func()
	}{
		{"allowed", func() {
			if len(allowed(files)) != 512 {
				t.Fatal("an allowed batch lost files")
			}
		}},
		{"appsOf", func() {
			if len(appsOf(files)) != 256 {
				t.Fatal("batch app attribution")
			}
		}},
	} {
		if n := testing.AllocsPerRun(3, batch.run); n > 3*float64(len(paths)) {
			t.Errorf("%s of 512 rollouts allocated %.0f times", batch.name, n)
		} else {
			t.Logf("%s of 512 rollouts: %.0f allocations", batch.name, n)
		}
	}
	alias := filepath.Join(filepath.Dir(d.codex), "linked-codex")
	linkFolder(t, d.codex, alias)
	path := filepath.Join(alias, "sessions", "rollout.jsonl")
	if got := readAgents()("codex", path); got != "codex" {
		t.Fatalf("ordinary linked home belongs to %q", got)
	}
	if err := os.Remove(alias); err != nil {
		t.Fatal(err)
	}
	linkFolder(t, cindy, alias)
	if got := readAgents()("codex", path); got != "cindy" {
		t.Fatalf("retargeted linked home belongs to %q", got)
	}
}

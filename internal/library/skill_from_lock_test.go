package library

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
)

// A dated name in the lock is a candidate only for the shared folder or a
// recorded hand-over, never for a library-created skill of the same name
func TestSkillLockCandidateKeepsOwnership(t *testing.T) {
	h := sandbox(t)
	shared := filepath.Join(h, ".agents", "skills", "grill-me")
	skill(t, shared, "grill-me", "mine")
	write(t, filepath.Join(h, ".agents", ".skill-lock.json"), `{"version":3,"skills":{"grill-me":{"source":"other/skills","sourceType":"github","updatedAt":"2020-01-01T00:00:00Z"}}}`)
	for _, tc := range []struct {
		name string
		src  *Source
		home *SkillHome
		want bool
	}{
		{name: "shared folder", src: &Source{Kind: "folder", Dir: shared}, want: true},
		{name: "recorded hand-over", home: &SkillHome{Dir: shared}, want: true},
		{name: "created in library"},
		{name: "imported from elsewhere", home: &SkillHome{Dir: filepath.Join(h, "mine")}},
		{name: "unknown source kind", src: &Source{Kind: "other", Dir: shared}},
		{name: "folder elsewhere", src: &Source{Kind: "folder", Dir: filepath.Join(h, "mine")}},
		{name: "already remote", src: &Source{Kind: "github", Repo: "mine/repo"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, got := lockCandidate(&Skill{Name: "grill-me", Source: tc.src, Home: tc.home})
			if got != tc.want {
				t.Errorf("lock candidate = %v, want %v", got, tc.want)
			}
		})
	}
}

// A source that cannot confirm a local candidate never marks it gone,
// including when its lock or folder changes while the repository is fetched
func TestSkillLockAdoptionMissingSkillKeepsLocalState(t *testing.T) {
	for _, drift := range []string{"none", "lock during fetch", "folder during fetch"} {
		t.Run(drift, func(t *testing.T) {
			h := sandbox(t)
			noGoose(t, h)
			checks.Lock()
			was := checks.m
			checks.m = map[string]SkillCheck{}
			checks.Unlock()
			t.Cleanup(func() {
				checks.Lock()
				checks.m = was
				checks.Unlock()
			})
			shared := filepath.Join(h, ".agents", "skills", "grill-me")
			skill(t, shared, "grill-me", "mine")
			lock := filepath.Join(h, ".agents", ".skill-lock.json")
			lockBody := func(repo string) string {
				return `{"version":3,"skills":{"grill-me":{"source":"` + repo + `","sourceType":"github","updatedAt":"2020-01-01T00:00:00Z"}}}`
			}
			write(t, lock, lockBody("other/skills"))
			ok(t)(ImportSkills([]string{"grill-me"}))
			src, found := SkillLockCandidate("grill-me")
			if !found {
				t.Fatal("the shared folder has no candidate")
			}
			before, sharedBefore := hashDir(skillDir("grill-me")), hashDir(shared)
			checks.Lock()
			count := len(checks.m)
			_, checked := checks.m["grill-me"]
			checks.Unlock()
			if checked {
				t.Fatal("the imported candidate already has a check")
			}
			pack := tarball(t, map[string]string{"skills/another/SKILL.md": "---\nname: another\ndescription: sibling only\n---\n"})
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(pack) }))
			t.Cleanup(srv.Close)
			old := tarballURL
			var saveErr error
			tarballURL = func(repo, ref string) string {
				if drift == "lock during fetch" {
					write(t, lock, lockBody("new/skills"))
				}
				if drift == "folder during fetch" {
					mu.Lock()
					l, err := load()
					if err == nil {
						l.skill("grill-me").Source = &Source{Kind: "folder", Dir: filepath.Join(h, "mine")}
						err = l.save()
					}
					mu.Unlock()
					saveErr = err
				}
				return srv.URL
			}
			t.Cleanup(func() { tarballURL = old })
			_, err := UpdateSkillFrom("grill-me", true, &src)
			var gone *GoneError
			if err == nil || errors.As(err, &gone) {
				t.Errorf("an unconfirmed local candidate must get an ordinary error, got %v", err)
			}
			if saveErr != nil {
				t.Fatal(saveErr)
			}
			if hashDir(skillDir("grill-me")) != before || hashDir(shared) != sharedBefore {
				t.Error("a missing source skill changed the candidate's files")
			}
			s := mustLoad(t).skill("grill-me")
			if s.Source == nil || s.Source.Kind != "folder" || s.Source.Repo != "" || s.Gone != "" {
				t.Errorf("a missing source skill adopted or marked the local candidate gone: %+v", s)
			}
			checks.Lock()
			defer checks.Unlock()
			if len(checks.m) != count || checks.m["grill-me"].Name != "" {
				t.Error("a missing source skill added an update check for the local candidate")
			}
		})
	}
}

// A caller cannot turn an arbitrary source pointer into authority to fetch
// and replace a local skill, even with explicit replacement of edits
func TestSkillLockAdoptionRejectsUnconfirmedSource(t *testing.T) {
	h := sandbox(t)
	noGoose(t, h)
	ok(t)(CreateSkill("grill-me", "mine", nil))
	before := hashDir(skillDir("grill-me"))
	var calls atomic.Int32
	pack := tarball(t, map[string]string{"skills/grill-me/SKILL.md": "---\nname: grill-me\ndescription: fetched\n---\n"})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Write(pack)
	}))
	t.Cleanup(srv.Close)
	old := tarballURL
	tarballURL = func(repo, ref string) string { return srv.URL }
	t.Cleanup(func() { tarballURL = old })
	if _, err := UpdateSkillFrom("grill-me", true, &Source{Kind: "github", Repo: "unconfirmed/skills"}); err == nil {
		t.Error("an unconfirmed source replaced the library-created skill")
	}
	if calls.Load() != 0 {
		t.Error("an unconfirmed source was fetched")
	}
	if hashDir(skillDir("grill-me")) != before || mustLoad(t).skill("grill-me").Source != nil {
		t.Error("the local skill changed without a shared-folder lock candidate")
	}
}

// Both confirmation and apply recheck the ownership they rely on: the lock
// or the folder can change while the caller confirms or the fetch runs
func TestSkillLockAdoptionRevalidates(t *testing.T) {
	for _, drift := range []string{"lock before fetch", "lock during fetch", "folder during fetch"} {
		t.Run(drift, func(t *testing.T) {
			h := sandbox(t)
			noGoose(t, h)
			skill(t, filepath.Join(h, ".agents", "skills", "grill-me"), "grill-me", "mine")
			lock := filepath.Join(h, ".agents", ".skill-lock.json")
			body := func(repo string) string {
				return `{"version":3,"skills":{"grill-me":{"source":"` + repo + `","sourceType":"github","updatedAt":"2020-01-01T00:00:00Z"}}}`
			}
			write(t, lock, body("other/skills"))
			ok(t)(ImportSkills([]string{"grill-me"}))
			src, found := SkillLockCandidate("grill-me")
			if !found {
				t.Fatal("the shared folder has no candidate")
			}
			before := hashDir(skillDir("grill-me"))
			pack := tarball(t, map[string]string{"skills/grill-me/SKILL.md": "---\nname: grill-me\ndescription: fetched\n---\n"})
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(pack) }))
			t.Cleanup(srv.Close)
			old := tarballURL
			var saveErr error
			tarballURL = func(repo, ref string) string {
				if drift == "lock during fetch" {
					write(t, lock, body("new/skills"))
				}
				if drift == "folder during fetch" {
					mu.Lock()
					l, err := load()
					if err == nil {
						l.skill("grill-me").Source = &Source{Kind: "folder", Dir: filepath.Join(h, "mine")}
						err = l.save()
					}
					mu.Unlock()
					saveErr = err
				}
				return srv.URL
			}
			t.Cleanup(func() { tarballURL = old })
			if drift == "lock before fetch" {
				write(t, lock, body("new/skills"))
			}
			if _, err := UpdateSkillFrom("grill-me", true, &src); err == nil {
				t.Error("a changed lock or folder ownership was adopted")
			}
			if saveErr != nil {
				t.Fatal(saveErr)
			}
			if hashDir(skillDir("grill-me")) != before {
				t.Error("the skill files changed after ownership drifted")
			}
		})
	}
}

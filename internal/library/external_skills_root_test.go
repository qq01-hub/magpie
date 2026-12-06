package library

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// #9167: a skills root linked into an external repository must not let sync
// replace the repository's own skill folders, even with identical contents
func TestSyncReportsExternalSkillsRootConflict(t *testing.T) {
	for _, how := range []string{HowLink, HowCopy} {
		for _, desc := range []string{"Library", "The user's skill"} {
			t.Run(how+"/"+desc, func(t *testing.T) {
				h := sandbox(t)
				ok(t)(SetSkillHow("claude", how))
				external := filepath.Join(h, "dotfiles", "skills")
				p := filepath.Join(external, "mine")
				skill(t, p, "mine", desc)
				before, err := os.Lstat(p)
				if err != nil {
					t.Fatal(err)
				}
				contents := read(t, filepath.Join(p, "SKILL.md"))
				root := filepath.Join(h, ".claude", "skills")
				if err := dirLink(external, root); err != nil {
					t.Skipf("no directory links here: %v", err)
				}
				// Sync & backup restores through Put, then later syncs again
				bundle := &Bundle{Skills: []*CarriedSkill{{
					Name: "mine", Agents: []string{"claude", "codex"},
					Files: map[string][]byte{
						"SKILL.md":       []byte("---\nname: mine\ndescription: Library\n---\n\n# mine\n"),
						"scripts/run.sh": []byte("echo hi\n"),
					},
				}}}
				res, err := Put(bundle)
				for tick := 0; tick < 3; tick++ {
					if err != nil {
						t.Fatal(err)
					}
					after, err := os.Lstat(p)
					if err != nil {
						t.Fatal(err)
					}
					if !after.IsDir() || linkEntry(after) || !os.SameFile(before, after) {
						t.Fatal("sync replaced the external repository's own skill directory")
					}
					if got := read(t, filepath.Join(p, "SKILL.md")); got != contents {
						t.Fatalf("external skill changed: %q", got)
					}
					if !slices.ContainsFunc(res.Problems, func(p Problem) bool {
						return p.Agent == "claude" && p.What == "skill:mine" && p.Own
					}) {
						t.Fatalf("sync did not report the user's own skill: %+v", res.Problems)
					}
					if !ours(filepath.Join(h, ".codex", "skills", "mine"), "mine") {
						t.Fatal("the conflict stopped another agent getting its skill")
					}
					if tick < 2 {
						res, err = Sync()
					}
				}
			})
		}
	}
}

// A linked root still syncs entries magpie owns, as a real root does
func TestSyncManagedSkillsWithLinkedRoot(t *testing.T) {
	for _, rootKind := range []string{"real", "linked"} {
		for _, how := range []string{HowLink, HowCopy} {
			t.Run(rootKind+"/"+how, func(t *testing.T) {
				h := sandbox(t)
				ok(t)(SetSkillHow("claude", how))
				root := filepath.Join(h, ".claude", "skills")
				if rootKind == "linked" {
					external := filepath.Join(h, "dotfiles", "skills")
					if err := os.MkdirAll(external, 0o755); err != nil {
						t.Fatal(err)
					}
					if err := dirLink(external, root); err != nil {
						t.Skipf("no directory links here: %v", err)
					}
				}
				ok(t)(CreateSkill("mine", "Library", []string{"claude"}))
				p := filepath.Join(root, "mine")
				if !ours(p, "mine") {
					t.Fatal("the agent did not get magpie's skill")
				}
				write(t, filepath.Join(skillDir("mine"), "notes.md"), "Updated in the library\n")
				ok(t)(Sync())
				if got := read(t, filepath.Join(p, "notes.md")); got != "Updated in the library\n" {
					t.Fatalf("magpie's skill did not update: %q", got)
				}
				if !ours(p, "mine") || how == HowCopy && linked(p) {
					t.Fatal("sync lost the managed entry or its copy setting")
				}
				ok(t)(SkillAgents("mine", nil))
				if _, err := os.Lstat(p); !os.IsNotExist(err) {
					t.Fatalf("magpie's skill was not removed after unticking: %v", err)
				}
			})
		}
	}
}

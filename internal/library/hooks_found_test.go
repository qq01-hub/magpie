package library

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func foundHooks(t *testing.T) []FoundHook {
	t.Helper()
	v, err := Read(nil)
	if err != nil {
		t.Fatal(err)
	}
	return v.FoundHooks
}

func foundBy(fs []FoundHook, agent, cmd string) *FoundHook {
	for i := range fs {
		if fs[i].Agent == agent && strings.Join(fs[i].Commands, "\n") == cmd {
			return &fs[i]
		}
	}
	return nil
}

// keptCopies is the copies of a file named base in magpie's backups.
func keptCopies(t *testing.T, base string) []string {
	t.Helper()
	var out []string
	filepath.WalkDir(BackupDir(), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && filepath.Base(p) == base {
			b, _ := os.ReadFile(p)
			out = append(out, string(b))
		}
		return nil
	})
	return out
}

// The hooks an agent already runs that magpie didn't give it are listed
// (@InkCoalW on X), each as what it runs and where; the ones magpie wrote
// aren't, nor are RTK's (the RTK tab's), and one the library can't keep as
// written is said so, to be removed only.
func TestFoundHooksListed(t *testing.T) {
	h := sandbox(t)
	settings := filepath.Join(h, ".claude/settings.json")
	write(t, settings, `{
  // the user's own
  "model": "opus",
  "hooks": {
    "Stop": [
      {"hooks": [{"type": "command", "command": "say done", "timeout": 5}]},
      {"hooks": [{"type": "command", "command": "bg-job", "async": true}]}
    ],
    "PostToolUse": [
      {"matcher": "Edit|Write|MultiEdit", "hooks": [{"type": "command", "command": "prettier --write ."}]},
      {"matcher": "Bash", "hooks": [{"type": "command", "command": "a"}, {"type": "command", "command": "b"}]}
    ],
    "PreToolUse": [{"matcher": "Bash", "hooks": [{"type": "command", "command": "rtk hook claude"}]}],
    "Notification": [{"hooks": [{"type": "prompt", "prompt": "is it done?"}]}]
  }
}
`)
	write(t, filepath.Join(h, ".codex/hooks.json"), `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"/usr/local/bin/notify-me.sh --loud"}]}]}}`)
	ok(t)(SaveHook("", Hook{Name: "bark", Event: "turn-end", Command: "bark", Agents: []string{"claude"}}))

	fs := foundHooks(t)
	if f := foundBy(fs, "claude", "bark"); f != nil {
		t.Errorf("the hook magpie wrote is listed as found: %+v", f)
	}
	say := foundBy(fs, "claude", "say done")
	if say == nil || say.Event != "Stop" || say.Timeout != 5 || say.File != settings || say.Hook == nil ||
		say.Hook.Event != "turn-end" || say.Hook.Name != "say" || say.Hook.Timeout != 5 {
		t.Fatalf("say done: %+v (%+v)", say, fs)
	}
	if f := foundBy(fs, "claude", "prettier --write ."); f == nil || f.Hook == nil || f.Hook.Event != "after-tool" || f.Hook.Matcher != "edit" {
		t.Errorf("prettier, a portable after-tool on edit: %+v", f)
	}
	if f := foundBy(fs, "claude", "a\nb"); f == nil || f.Hook != nil || f.Why != "several" || f.Matcher != "Bash" {
		t.Errorf("a group of two commands: %+v", f)
	}
	// async isn't a thing a library hook has: brought in, the next write
	// would drop it
	if f := foundBy(fs, "claude", "bg-job"); f == nil || f.Hook != nil || f.Why != "shape" {
		t.Errorf("an async hook: %+v", f)
	}
	if f := foundBy(fs, "claude", "(prompt)"); f == nil || f.Hook != nil || f.Why != "type" {
		t.Errorf("a prompt hook: %+v", f)
	}
	if f := foundBy(fs, "claude", "rtk hook claude"); f == nil || f.Own != "rtk" {
		t.Errorf("RTK's hook: %+v", f)
	}
	if f := foundBy(fs, "codex", "/usr/local/bin/notify-me.sh --loud"); f == nil || f.Hook == nil || f.Hook.Name != "notify-me" {
		t.Errorf("codex's: %+v", f)
	}
	keys := map[string]bool{}
	for _, f := range fs {
		if keys[f.Key] || f.Key == "" {
			t.Errorf("key %q twice or empty", f.Key)
		}
		keys[f.Key] = true
	}
}

// Brought into the library, a found hook is magpie's like one it wrote:
// the entry stays as it is, given to the other agents it lands in their
// files, and unticked it comes out of the file it was found in, the user's
// other hooks left. One the same as a library hook joins it.
func TestFoundHooksBroughtIn(t *testing.T) {
	h := sandbox(t)
	settings := filepath.Join(h, ".claude/settings.json")
	mine := `{"model":"opus","hooks":{"Stop":[{"hooks":[{"type":"command","command":"say done"}]}],"Notification":[{"hooks":[{"type":"command","command":"keep-me"}]}]}}`
	write(t, settings, mine)
	codexHooks := filepath.Join(h, ".codex/hooks.json")
	write(t, codexHooks, `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"say done"}]}]}}`)

	fs := foundHooks(t)
	cl, cx := foundBy(fs, "claude", "say done"), foundBy(fs, "codex", "say done")
	if cl == nil || cx == nil {
		t.Fatalf("found: %+v", fs)
	}
	ok(t)(ImportHooks([]string{cl.Key, cx.Key}))
	if got := read(t, settings); got != mine {
		t.Errorf("bringing it in changed the file:\n%s", got)
	}
	v, _ := Read(nil)
	if len(v.Hooks) != 1 || v.Hooks[0].Name != "say" || v.Hooks[0].Event != "turn-end" || strings.Join(v.Hooks[0].Agents, ",") != "claude,codex" {
		t.Fatalf("library hooks: %+v", v.Hooks)
	}
	if f := foundBy(v.FoundHooks, "claude", "say done"); f != nil {
		t.Errorf("still found after it was brought in: %+v", f)
	}
	if f := foundBy(v.FoundHooks, "claude", "keep-me"); f == nil {
		t.Errorf("the one not brought in is no longer found")
	}
	// given to Gemini too, it lands there
	ok(t)(HookAgents("say", []string{"claude", "codex", "gemini"}))
	if got := hooksOf(t, filepath.Join(h, ".gemini/settings.json"), "AfterAgent"); len(got) != 1 || !strings.Contains(got[0], "say done") {
		t.Errorf("gemini AfterAgent: %v", got)
	}
	// unticked for Claude, it comes out of the file it was found in alone
	ok(t)(HookAgents("say", []string{"codex", "gemini"}))
	if got := hooksOf(t, settings, "Stop"); len(got) != 0 {
		t.Errorf("claude Stop after unticking: %v", got)
	}
	if got := hooksOf(t, settings, "Notification"); len(got) != 1 {
		t.Errorf("the user's other hook went: %v", got)
	}
}

// Removed, a found hook comes out of its agent's file and nothing else
// does: the user's other hooks, their comments and settings stay, the
// file is copied to the backups first, and Codex's trust of the hooks
// after it moves with them.
func TestFoundHooksRemoved(t *testing.T) {
	h := sandbox(t)
	settings := filepath.Join(h, ".claude/settings.json")
	before := `{
  // the user's own
  "model": "opus",
  "hooks": {
    "Stop": [
      {"hooks": [{"type": "command", "command": "old-thing"}]},
      {"hooks": [{"type": "command", "command": "say done"}]}
    ]
  }
}
`
	write(t, settings, before)
	ok(t)(SaveHook("", Hook{Name: "bark", Event: "turn-end", Command: "bark", Agents: []string{"claude", "codex"}}))
	codexHooks := filepath.Join(h, ".codex/hooks.json")
	cfg := filepath.Join(h, ".codex/config.toml")
	// the user's two of their own, the first to go, after magpie's: the
	// second's trust moves to the first's place
	write(t, codexHooks, `{"hooks":{"Stop":[{"hooks":[{"command":"bark","type":"command"}]},{"hooks":[{"type":"command","command":"gone-soon"}]},{"hooks":[{"type":"command","command":"mine"}]}]}}`)
	key := func(g int) string { return codexKey(codexHooks + ":stop:" + string(rune('0'+g)) + ":0") }
	write(t, cfg, "model = \"gpt-5\"\n\n[hooks.state]\n\n[hooks.state."+key(1)+"]\ntrusted_hash = \"sha256:aaa\"\n\n[hooks.state."+key(2)+"]\ntrusted_hash = \"sha256:bbb\"\n")

	fs := foundHooks(t)
	old, gone := foundBy(fs, "claude", "old-thing"), foundBy(fs, "codex", "gone-soon")
	if old == nil || gone == nil {
		t.Fatalf("found: %+v", fs)
	}
	ok(t)(RemoveFoundHooks([]string{old.Key, gone.Key}))

	got := read(t, settings)
	if !strings.Contains(got, "// the user's own") || !strings.Contains(got, `"model": "opus"`) || strings.Contains(got, "old-thing") || !strings.Contains(got, "say done") {
		t.Errorf("claude's settings after:\n%s", got)
	}
	if s := hooksOf(t, settings, "Stop"); len(s) != 2 || !strings.Contains(s[1], `"bark"`) {
		t.Errorf("claude Stop after (say done, then magpie's bark): %v", s)
	}
	if b := keptCopies(t, "settings.json"); len(b) == 0 || !strings.Contains(strings.Join(b, ""), "old-thing") {
		t.Errorf("claude's settings weren't backed up first: %q", b)
	}
	if s := hooksOf(t, codexHooks, "Stop"); len(s) != 2 || !strings.Contains(s[0], "bark") || !strings.Contains(s[1], "mine") {
		t.Errorf("codex Stop after: %v", s)
	}
	if b := keptCopies(t, "hooks.json"); len(b) == 0 || !strings.Contains(strings.Join(b, ""), "gone-soon") {
		t.Errorf("codex's hooks weren't backed up first: %q", b)
	}
	if c, want := read(t, cfg), "model = \"gpt-5\"\n\n[hooks.state]\n\n[hooks.state."+key(1)+"]\ntrusted_hash = \"sha256:bbb\"\n"; c != want {
		t.Errorf("codex config.toml after:\n%s\nwant:\n%s", c, want)
	}
	// magpie's own hook is magpie's still: unticking it takes it out
	ok(t)(RemoveHooks([]string{"bark"}))
	if s := hooksOf(t, settings, "Stop"); len(s) != 1 || !strings.Contains(s[0], "say done") {
		t.Errorf("claude Stop after bark went: %v", s)
	}
	// a key the file no longer has is said, not taken as done
	if _, err := RemoveFoundHooks([]string{old.Key}); err == nil {
		t.Errorf("a found hook gone already was removed again without a word")
	}
}

// Of two entries the same, removing one leaves the other; a Grok block
// comes out of its config.toml alone.
func TestFoundHooksTwinsAndGrok(t *testing.T) {
	h := sandbox(t)
	settings := filepath.Join(h, ".claude/settings.json")
	write(t, settings, `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"twin"}]},{"hooks":[{"type":"command","command":"twin"}]}]}}`)
	build := filepath.Join(h, ".grok/config.toml")
	write(t, build, "model = \"grok-4.7\"\n\n[[hooks.Stop]]\n  [[hooks.Stop.hooks]]\n  type = \"command\"\n  command = \"say grok done\"\n\n[[hooks.Stop]]\n  [[hooks.Stop.hooks]]\n  type = \"command\"\n  command = \"stays\"\n")

	fs := foundHooks(t)
	var twins []FoundHook
	for _, f := range fs {
		if f.Agent == "claude" {
			twins = append(twins, f)
		}
	}
	if len(twins) != 2 || twins[0].Key == twins[1].Key {
		t.Fatalf("twins: %+v", twins)
	}
	g := foundBy(fs, "grok", "say grok done")
	if g == nil || g.Hook == nil || g.Hook.Event != "turn-end" {
		t.Fatalf("grok: %+v", fs)
	}
	ok(t)(RemoveFoundHooks([]string{twins[1].Key, g.Key}))
	if s := hooksOf(t, settings, "Stop"); len(s) != 1 {
		t.Errorf("claude Stop after one twin went: %v", s)
	}
	if b := grokBlocks(t, build, "Stop"); len(b) != 1 || !strings.Contains(b[0], "stays") {
		t.Errorf("grok Stop after: %q", b)
	}
	if s := read(t, build); !strings.HasPrefix(s, "model = \"grok-4.7\"\n") {
		t.Errorf("grok config after:\n%s", s)
	}
}

// #8787 (qinyuanj): Claude Code hook groups with a top-level string
// description can be brought into the library, carry the normalized
// description into Hook.Description, and stay intact in settings.json across
// import, Sync, description-only edits, and renames.
func TestFoundHookDescriptionBroughtIn(t *testing.T) {
	home := sandbox(t)
	settings := filepath.Join(home, ".claude/settings.json")
	before := `{
  "hooks": {
    "Stop": [
      {
        "matcher": "*",
        "description": "  [teamai]\nHook   dispatch stop ",
        "hooks": [
          {
            "type": "command",
            "command": "teamai hook-dispatch stop"
          }
        ]
      },
      {
        "description": "Notify on turn end",
        "hooks": [
          {
            "type": "command",
            "command": "say done"
          }
        ]
      }
    ],
    "SessionStart": [
      {
        "matcher": "*",
        "description": "[teamai] Hook dispatch session-start",
        "hooks": [
          {
            "type": "command",
            "command": "teamai hook-dispatch session-start"
          }
        ]
      }
    ],
    "Notification": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "keep-me"
          }
        ]
      }
    ]
  }
}
`
	write(t, settings, before)

	found := foundHooks(t)
	stopHook := foundBy(found, "claude", "teamai hook-dispatch stop")
	if stopHook == nil {
		t.Fatalf("teamai stop hook not found: %+v", found)
	}
	if stopHook.Hook == nil {
		t.Fatalf("the description made the hook unimportable: %s", stopHook.Why)
	}
	if stopHook.Hook.Event != "claude:Stop" || stopHook.Hook.Matcher != "*" || stopHook.Hook.Description != "[teamai] Hook dispatch stop" {
		t.Fatalf("adopted stop hook: %+v", stopHook.Hook)
	}
	portableHook := foundBy(found, "claude", "say done")
	if portableHook == nil || portableHook.Hook == nil || portableHook.Hook.Event != "turn-end" || portableHook.Hook.Description != "Notify on turn end" {
		t.Fatalf("adopted portable hook: %+v", portableHook)
	}
	sessionHook := foundBy(found, "claude", "teamai hook-dispatch session-start")
	if sessionHook == nil || sessionHook.Hook == nil || sessionHook.Hook.Event != "claude:SessionStart" || sessionHook.Hook.Matcher != "*" || sessionHook.Hook.Description != "[teamai] Hook dispatch session-start" {
		t.Fatalf("adopted session-start hook: %+v", sessionHook)
	}

	ok(t)(ImportHooks([]string{stopHook.Key, portableHook.Key, sessionHook.Key}))
	if got := read(t, settings); got != before {
		t.Fatalf("bringing hooks in changed settings.json:\n%s", got)
	}
	ok(t)(Sync())
	if got := read(t, settings); got != before {
		t.Fatalf("Sync changed settings.json:\n%s", got)
	}

	view, err := Read(nil)
	if err != nil {
		t.Fatal(err)
	}
	if f := foundBy(view.FoundHooks, "claude", "teamai hook-dispatch stop"); f != nil {
		t.Errorf("still listed as found after import: %+v", f)
	}
	if f := foundBy(view.FoundHooks, "claude", "keep-me"); f == nil {
		t.Errorf("unimported hook vanished from found hooks")
	}
	var importedStop, importedSay *Hook
	for _, hv := range view.Hooks {
		switch hv.Command {
		case "teamai hook-dispatch stop":
			importedStop = hv.Hook
		case "say done":
			importedSay = hv.Hook
		}
	}
	if importedStop == nil || importedStop.Description != "[teamai] Hook dispatch stop" {
		t.Fatalf("library stop hook: %+v", importedStop)
	}
	if importedSay == nil || importedSay.Description != "Notify on turn end" {
		t.Fatalf("library portable hook: %+v", importedSay)
	}

	// Editing only the library description or renaming the hook leaves the
	// original Claude entry intact.
	renamed := *importedStop
	renamed.Name = "teamai-stop"
	renamed.Description = "Updated library note"
	ok(t)(SaveHook(importedStop.Name, renamed))
	if got := read(t, settings); got != before {
		t.Fatalf("renaming or editing description changed settings.json:\n%s", got)
	}

	// Giving the portable hook to Codex writes Codex's standard entry without
	// description while keeping Claude's original entry intact.
	ok(t)(HookAgents(importedSay.Name, []string{"claude", "codex"}))
	if got := read(t, settings); got != before {
		t.Fatalf("adding codex changed claude settings.json:\n%s", got)
	}
	codexFile := filepath.Join(home, ".codex/hooks.json")
	if got := read(t, codexFile); !strings.Contains(got, `"say done"`) || strings.Contains(got, "description") {
		t.Fatalf("codex hooks.json: %s", got)
	}

	// Changing the command replaces the old Claude entry; unticking removes it.
	updated := renamed
	updated.Command = "teamai hook-dispatch stop --v2"
	ok(t)(SaveHook(renamed.Name, updated))
	if got := hooksOf(t, settings, "Stop"); len(got) != 2 || !strings.Contains(strings.Join(got, "\n"), "teamai hook-dispatch stop --v2") || strings.Contains(strings.Join(got, "\n"), "[teamai]") {
		t.Fatalf("claude Stop after command edit: %v", got)
	}
	ok(t)(HookAgents(updated.Name, []string{}))
	if got := hooksOf(t, settings, "Stop"); len(got) != 1 || !strings.Contains(got[0], "say done") {
		t.Fatalf("claude Stop after unticking updated hook: %v", got)
	}
	ok(t)(HookAgents(importedSay.Name, []string{"codex"}))
	if got := hooksOf(t, settings, "Stop"); len(got) != 0 {
		t.Fatalf("claude Stop after unticking portable hook: %v", got)
	}
	if got := hooksOf(t, settings, "Notification"); len(got) != 1 {
		t.Fatalf("the user's other hook went: %v", got)
	}
}

// Joining an existing undescribed hook from another agent carries Claude's
// description without overwriting an existing one, and a user-owned Claude
// entry with a string description isn't duplicated by SaveHook or after a
// manual edit.
func TestFoundHookDescriptionJoinAndNoDuplicate(t *testing.T) {
	home := sandbox(t)
	settings := filepath.Join(home, ".claude/settings.json")
	codexFile := filepath.Join(home, ".codex/hooks.json")
	write(t, codexFile, `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"say done"}]},{"hooks":[{"type":"command","command":"say kept"}]}]}}`)
	claudeBefore := `{"hooks":{"Stop":[{"description":"Tell me when done","hooks":[{"type":"command","command":"say done"}]},{"description":"Claude note","hooks":[{"type":"command","command":"say kept"}]}]}}`
	write(t, settings, claudeBefore)

	found := foundHooks(t)
	cx := foundBy(found, "codex", "say done")
	cl := foundBy(found, "claude", "say done")
	if cx == nil || cl == nil || cl.Hook == nil {
		t.Fatalf("found: %+v", found)
	}
	ok(t)(ImportHooks([]string{cx.Key}))
	found = foundHooks(t)
	cl = foundBy(found, "claude", "say done")
	if cl == nil || cl.Hook == nil || cl.Joins != "say" {
		t.Fatalf("claude join candidate: %+v", cl)
	}
	ok(t)(ImportHooks([]string{cl.Key}))
	if got := read(t, settings); got != claudeBefore {
		t.Fatalf("joining changed claude settings.json:\n%s", got)
	}
	if desc := mustLoad(t).hook("say").Description; desc != "Tell me when done" {
		t.Fatalf("joined library hook description = %q, want %q", desc, "Tell me when done")
	}

	// Joining a hook that already has a library description preserves the
	// existing library description while leaving Claude's entry untouched.
	ok(t)(SaveHook("", Hook{Name: "kept", Description: "Keep library note", Event: "turn-end", Command: "say kept", Agents: []string{"codex"}}))
	found = foundHooks(t)
	clKept := foundBy(found, "claude", "say kept")
	if clKept == nil || clKept.Hook == nil || clKept.Joins != "kept" {
		t.Fatalf("claude kept join candidate: %+v", clKept)
	}
	ok(t)(ImportHooks([]string{clKept.Key}))
	if desc := mustLoad(t).hook("kept").Description; desc != "Keep library note" {
		t.Fatalf("existing library hook description was overwritten: %q", desc)
	}
	if got := read(t, settings); got != claudeBefore {
		t.Fatalf("joining kept changed claude settings.json:\n%s", got)
	}

	// Editing description directly in settings.json transfers ownership back to
	// the user without duplicating the entry on Sync.
	edited := strings.Replace(claudeBefore, "Tell me when done", "My own note", 1)
	write(t, settings, edited)
	ok(t)(Sync())
	if got := read(t, settings); got != edited {
		t.Fatalf("Sync modified or duplicated user-edited entry:\n%s", got)
	}
	ok(t)(RemoveHooks([]string{"say"}))
	if got := read(t, settings); got != edited {
		t.Fatalf("RemoveHooks removed user-edited entry:\n%s", got)
	}
}

// Non-string descriptions, overlong descriptions, extra fields, handler-level
// descriptions, and descriptions on non-Claude agents stay unimportable.
func TestFoundHookDescriptionStrictLimits(t *testing.T) {
	home := sandbox(t)
	settings := filepath.Join(home, ".claude/settings.json")
	ok200 := strings.Repeat("a", maxHookDescription)
	tooLong := strings.Repeat("a", maxHookDescription+1)
	write(t, settings, `{
  "hooks": {
    "Stop": [
      {"description": 123, "hooks": [{"type": "command", "command": "bad-num"}]},
      {"description": true, "hooks": [{"type": "command", "command": "bad-bool"}]},
      {"description": null, "hooks": [{"type": "command", "command": "bad-null"}]},
      {"description": ["x"], "hooks": [{"type": "command", "command": "bad-arr"}]},
      {"description": "`+tooLong+`", "hooks": [{"type": "command", "command": "bad-long"}]},
      {"description": "`+ok200+`", "hooks": [{"type": "command", "command": "ok-200"}]},
      {"description": "   ", "hooks": [{"type": "command", "command": "ok-blank"}]},
      {"description": "ok", "extra": "nope", "hooks": [{"type": "command", "command": "bad-extra"}]},
      {"description": "ok", "hooks": [{"type": "command", "command": "bad-async", "async": true}]},
      {"hooks": [{"type": "command", "command": "bad-inner", "description": "inside"}]}
    ]
  }
}`)
	write(t, filepath.Join(home, ".codex/hooks.json"), `{"hooks":{"Stop":[{"description":"codex note","hooks":[{"type":"command","command":"codex-desc"}]}]}}`)
	write(t, filepath.Join(home, ".gemini/settings.json"), `{"hooks":{"AfterAgent":[{"description":"gemini note","hooks":[{"type":"command","command":"gemini-desc"}]}]}}`)
	write(t, filepath.Join(home, ".cursor/hooks.json"), `{"version":1,"hooks":{"stop":[{"description":"cursor note","command":"cursor-desc"}]}}`)

	found := foundHooks(t)
	for _, cmd := range []string{"bad-num", "bad-bool", "bad-null", "bad-arr", "bad-long", "bad-extra", "bad-async", "bad-inner"} {
		if f := foundBy(found, "claude", cmd); f == nil || f.Hook != nil || f.Why != "shape" {
			t.Errorf("claude %s: got %+v, want unimportable shape", cmd, f)
		}
	}
	for _, tc := range []struct{ agent, cmd string }{
		{"codex", "codex-desc"},
		{"gemini", "gemini-desc"},
		{"cursor", "cursor-desc"},
	} {
		if f := foundBy(found, tc.agent, tc.cmd); f == nil || f.Hook != nil || f.Why != "shape" {
			t.Errorf("%s %s: got %+v, want unimportable shape", tc.agent, tc.cmd, f)
		}
	}
	if f := foundBy(found, "claude", "ok-200"); f == nil || f.Hook == nil || f.Hook.Description != ok200 {
		t.Errorf("claude ok-200: got %+v", f)
	}
	blank := foundBy(found, "claude", "ok-blank")
	if blank == nil || blank.Hook == nil || blank.Hook.Description != "" {
		t.Fatalf("claude ok-blank: got %+v", blank)
	}
	before := read(t, settings)
	ok(t)(ImportHooks([]string{blank.Key}))
	ok(t)(Sync())
	if got := read(t, settings); got != before {
		t.Errorf("importing blank description hook changed settings.json:\n%s", got)
	}
}

package appdir

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCindyCodexHomes(t *testing.T) {
	home := t.TempDir()
	config := filepath.Join(home, "config")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", config)
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("CODEX_HOME", "")
	config, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	cn := filepath.Join(config, "Cindy", "codex-home")
	global := filepath.Join(config, "CindyGlobal", "codex-home")
	unused := filepath.Join(config, "CindyPreview", "codex-home")
	for _, p := range []string{filepath.Join(cn, "sessions"), filepath.Join(global, "archived_sessions"), filepath.Join(unused, "sessions")} {
		mkdir(t, p)
	}
	got := CodexHomesIn(home)
	if len(got) != 3 || got[0] != filepath.Join(home, ".codex") || !slices.Contains(got, cn) || !slices.Contains(got, global) || slices.Contains(got, unused) {
		t.Fatalf("Cindy Codex homes: %v", got)
	}
	// A Cindy home selected by CODEX_HOME stays first and is not listed twice
	t.Setenv("CODEX_HOME", global)
	got = CodexHomesIn(home)
	if len(got) != 2 || got[0] != global || !slices.Contains(got, cn) {
		t.Fatalf("Cindy CODEX_HOME duplicated or reordered: %v", got)
	}
	if err := os.Remove(filepath.Join(cn, "sessions")); err != nil {
		t.Fatal(err)
	}
	got = CodexHomesIn(home)
	if len(got) != 1 || got[0] != global {
		t.Fatalf("empty Cindy home was treated as a Codex home: %v", got)
	}
}

package appdir

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestMkdirAllKeepsAgentFolderBoundaries(t *testing.T) {
	root := t.TempDir()
	named := filepath.Join(root, "moved-data", "codex")
	t.Setenv("CODEX_HOME", named)
	var gone *GoneError
	if err := MkdirAll(filepath.Join(named, "skills"), 0o700); !errors.As(err, &gone) || gone.Var != "CODEX_HOME" || gone.Dir != named {
		t.Fatalf("deleted named home: %v", err)
	}
	if _, err := os.Stat(filepath.Dir(named)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("deleted parent was made: %v", err)
	}
	if err := os.Mkdir(filepath.Dir(named), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{filepath.Join(named, "skills"), filepath.Join(named, "skills")} {
		if err := MkdirAll(dir, 0o700); err != nil {
			t.Fatalf("first-run or existing directory: %v", err)
		}
	}
	for _, dir := range []string{filepath.Join(root, "default", ".codex"), named + "-other"} {
		if err := MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("unrelated directory: %v", err)
		}
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			t.Fatalf("directory not made: %v", err)
		}
	}
}

func TestMkdirAllKeepsFilesystemErrors(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file")
	if err := os.WriteFile(file, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEX_HOME", filepath.Join(file, "codex"))
	for _, dir := range []string{file, filepath.Join(file, "codex", "skills")} {
		want := os.MkdirAll(dir, 0o700)
		got := MkdirAll(dir, 0o700)
		var wantPath, gotPath *os.PathError
		var gone *GoneError
		if !errors.As(want, &wantPath) || !errors.As(got, &gotPath) || !errors.Is(gotPath.Err, wantPath.Err) || errors.As(got, &gone) {
			t.Errorf("MkdirAll(%q) = %v, want filesystem error %v", dir, got, want)
		}
	}
	if b, err := os.ReadFile(file); err != nil || string(b) != "keep" {
		t.Fatalf("blocking file changed: %q, %v", b, err)
	}
}

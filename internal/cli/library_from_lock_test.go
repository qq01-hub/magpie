package cli

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/yetone/magpie/internal/library"
)

// A refused explicit lock adoption is a command failure, so scripts do not
// report an update that never happened as successful
func TestLibrarySkillFromLockRefusalIsAnError(t *testing.T) {
	h := t.TempDir()
	for k, v := range map[string]string{"HOME": h, "USERPROFILE": h, "XDG_CONFIG_HOME": filepath.Join(h, ".config"), "CLAUDE_CONFIG_DIR": "", "CODEX_HOME": "", "APPDATA": "", "LOCALAPPDATA": "", "PATH": filepath.Join(h, "bin")} {
		t.Setenv(k, v)
	}
	for _, flags := range [][]string{{"--from-lock"}, {"--from-lock", "--replace-edits"}, {"--replace-edits", "--from-lock"}, {"--from-lock", "--unknown"}} {
		args := append([]string{"library", "skill", "update", "missing"}, flags...)
		if err := libraryCmd(args); err == nil {
			t.Errorf("%v reported success without a lock candidate", flags)
		}
	}
}

type skillLockTransport []byte

func (pack skillLockTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(pack)), Request: r}, nil
}

// The actual command accepts the explicit flag and persists the fetched
// source, while an ordinary update still refuses the rewritten folder
func TestLibrarySkillFromLockUpdatesRewrittenFolder(t *testing.T) {
	h := t.TempDir()
	for k, v := range map[string]string{"HOME": h, "USERPROFILE": h, "XDG_CONFIG_HOME": filepath.Join(h, ".config"), "XDG_STATE_HOME": "", "CLAUDE_CONFIG_DIR": "", "CODEX_HOME": "", "APPDATA": "", "LOCALAPPDATA": "", "PATH": filepath.Join(h, "bin")} {
		t.Setenv(k, v)
	}
	dir := filepath.Join(h, ".agents", "skills", "grill-me")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: grill-me\ndescription: mine\n---\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h, ".agents", ".skill-lock.json"), []byte(`{"version":3,"skills":{"grill-me":{"source":"other/skills","sourceType":"github","updatedAt":"2020-01-01T00:00:00Z"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := library.ImportSkills([]string{"grill-me"}); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	body := "---\nname: grill-me\ndescription: fetched\n---\n"
	if err := tw.WriteHeader(&tar.Header{Name: "repo/skills/grill-me/SKILL.md", Mode: 0600, Size: int64(len(body))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(body)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	old := http.DefaultTransport
	http.DefaultTransport = skillLockTransport(buf.Bytes())
	t.Cleanup(func() { http.DefaultTransport = old })
	if err := libraryCmd([]string{"library", "skill", "update", "grill-me"}); err == nil {
		t.Fatal("an ordinary update adopted the rewritten folder")
	}
	if err := libraryCmd([]string{"library", "skill", "update", "grill-me", "--from-lock", "--replace-edits"}); err != nil {
		t.Fatal(err)
	}
	v, err := library.Read(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Skills) != 1 || v.Skills[0].Kind != "github" || v.Skills[0].Repo != "other/skills" {
		t.Fatalf("the command did not persist the confirmed GitHub source: %+v", v.Skills)
	}
	b, err := os.ReadFile(filepath.Join(library.Dir(), "skills", "grill-me", "SKILL.md"))
	if err != nil || !bytes.Contains(b, []byte("fetched")) {
		t.Fatalf("the command did not replace the skill: %q %v", b, err)
	}
}

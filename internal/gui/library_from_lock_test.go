package gui

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yetone/magpie/internal/library"
)

type skillLockRoundTrip func(*http.Request) (*http.Response, error)

func (f skillLockRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// The existing Update action still answers with Gone when a successfully
// fetched repository removed its skill, instead of returning an API error
func TestSkillUpdateGoneAfterLockRouteAdded(t *testing.T) {
	sandboxHome(t)
	pack := func(name string) []byte {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		body := "---\nname: " + name + "\ndescription: fixture\n---\n"
		if err := tw.WriteHeader(&tar.Header{Name: "repo/skills/" + name + "/SKILL.md", Mode: 0600, Size: int64(len(body))}); err != nil {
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
		return buf.Bytes()
	}
	before, after := pack("grill-me"), pack("another")
	var removed atomic.Bool
	old := http.DefaultTransport
	http.DefaultTransport = skillLockRoundTrip(func(r *http.Request) (*http.Response, error) {
		body := before
		if removed.Load() {
			body = after
		}
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(body)), Request: r}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = old })
	if _, err := library.InstallSkills("owner/skill-lock-gone", []string{"skills/grill-me"}, nil); err != nil {
		t.Fatal(err)
	}
	removed.Store(true)
	rec := httptest.NewRecorder()
	Handler(nil, nil).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/library/skills/update", strings.NewReader(`{"name":"grill-me"}`)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"gone":["grill-me"]`) {
		t.Fatalf("the ordinary Update action lost its Gone result: %d %s", rec.Code, rec.Body)
	}
}

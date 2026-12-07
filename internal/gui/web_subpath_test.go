package gui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/artifact"
)

// The proxy strips the public mount before passing requests to webHandler
// Both the signed-in link and an expired token must navigate within it
func TestWebArtifactRedirectMount(t *testing.T) {
	for _, c := range []struct{ name, web, prefix string }{
		{"root", "", ""},
		{"subpath", "https://page.example/magpie", "/magpie"},
		{"absolute", "http://page.example:666/nested/magpie/", "/nested/magpie"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			was := artifact.Dir
			artifact.Dir = func() string { return dir }
			t.Cleanup(func() { artifact.Dir = was })
			a, err := artifact.PublishPage(artifact.Publish{Page: []byte("<p>x")})
			if err != nil {
				t.Fatal(err)
			}
			t.Setenv("MAGPIE_WEB_URL", c.web)
			t.Setenv("MAGPIE_PUBLIC_URL", "")
			t.Setenv("LAZYCAT_APP_DOMAIN", "")
			h := webHandler("3430", "fixture-key", "", nil, http.NotFoundHandler())
			for _, p := range []string{"/a/" + a.ID + "@1/app.js", "/_magpie/a/expired/" + a.ID + "@1/app.js"} {
				r := httptest.NewRequest(http.MethodGet, p, nil)
				r.Header.Set("Sec-Fetch-Mode", "navigate")
				r.AddCookie(&http.Cookie{Name: "magpie_web_3430", Value: "fixture-key"})
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				want := c.prefix + "/a/" + a.ID + "@1/app.js"
				if strings.HasPrefix(p, "/a/") {
					want = c.prefix + "/_magpie/a/" + webArtifactToken(a.ID) + "/" + a.ID + "@1/app.js"
				}
				if w.Code != http.StatusFound || w.Header().Get("Location") != want {
					t.Errorf("%s: status %d, Location %q, want %q", p, w.Code, w.Header().Get("Location"), want)
				}
			}
		})
	}
}

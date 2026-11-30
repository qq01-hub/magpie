package gui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBoCoderIconServed(t *testing.T) {
	w := httptest.NewRecorder()
	http.FileServer(http.FS(staticFS())).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/icons/bocoder-color.svg", nil))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/svg+xml" || !strings.Contains(w.Body.String(), "<title>BoCoder</title>") {
		t.Fatalf("BoCoder embedded icon response = %d %q", w.Code, w.Header().Get("Content-Type"))
	}
}

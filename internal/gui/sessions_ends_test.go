package gui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/sessions"
)

// Opening a native session for the sheet reads both ends in one request.
// Expanding its middle reads only the omitted range, and Markdown export
// still reads the whole session file.
func TestSessionTranscriptEndsAndMiddleRoutes(t *testing.T) {
	h := sandboxHome(t)
	sessions.Reset()
	t.Cleanup(sessions.Reset)
	const id, turns = "11111111-2222-3333-4444-888888888888", 12
	proj := filepath.Join(h, ".claude", "projects", "-work-app")
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}
	var body strings.Builder
	for i := range turns {
		ask, answer := fmt.Sprintf("ask %d", i), fmt.Sprintf("answer %d", i)
		if i == turns-1 {
			answer = "LAST-ANSWER"
		}
		fmt.Fprintf(&body, `{"type":"user","message":{"role":"user","content":%q},"uuid":"u%d","timestamp":"2026-09-20T10:%02d:00.000Z","cwd":"/work/app","sessionId":%q}`+"\n",
			ask, i, i, id)
		fmt.Fprintf(&body, `{"type":"assistant","message":{"model":"claude-opus-5-5","id":"m%d","type":"message","role":"assistant","content":[{"type":"text","text":%q}],"usage":{"input_tokens":1,"output_tokens":1}},"uuid":"a%d","timestamp":"2026-09-20T10:%02d:30.000Z","cwd":"/work/app","sessionId":%q}`+"\n",
			i, answer, i, i, id)
	}
	if err := os.WriteFile(filepath.Join(proj, id+".jsonl"), []byte(body.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	sessionRoutes(mux, folderOnly{})
	sessionManageRoutes(mux, folderOnly{})
	get := func(path string) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/sessions/manage?agent=claude", nil))

	first := get("/api/sessions/transcript?agent=claude&id=" + id + "&ends=1")
	var tr sessions.Transcript
	if err := json.Unmarshal(first.Body.Bytes(), &tr); first.Code != http.StatusOK || err != nil {
		t.Fatalf("ends: %d %v %.300s", first.Code, err, first.Body)
	}
	if tr.Gap == nil || tr.Gap.To <= tr.Gap.From || tr.Turns != turns || !tr.Cut {
		t.Fatalf("ends: gap %+v, turns %d, cut %v", tr.Gap, tr.Turns, tr.Cut)
	}
	if len(tr.Parts) == 0 || tr.Parts[0].Text != "ask 0" || tr.Parts[len(tr.Parts)-1].Text != "LAST-ANSWER" {
		t.Fatalf("ends are %.20q ... %.20q", tr.Parts[0].Text, tr.Parts[len(tr.Parts)-1].Text)
	}

	middle := get(fmt.Sprintf("/api/sessions/transcript?agent=claude&id=%s&middle=1&after=%d&before=%d", id, tr.Gap.From, tr.Gap.To))
	var mid sessions.Transcript
	if err := json.Unmarshal(middle.Body.Bytes(), &mid); middle.Code != http.StatusOK || err != nil {
		t.Fatalf("middle: %d %v %.300s", middle.Code, err, middle.Body)
	}
	if mid.From != tr.Gap.From || mid.Cut || len(mid.Parts) != tr.Gap.To-tr.Gap.From {
		t.Fatalf("middle: from %d, cut %v, %d parts; want %d from %d", mid.From, mid.Cut, len(mid.Parts), tr.Gap.To-tr.Gap.From, tr.Gap.From)
	}
	all := append(append(append([]sessions.Part{}, tr.Parts[:tr.Gap.From]...), mid.Parts...), tr.Parts[tr.Gap.From:]...)
	if len(all) != turns*2 || all[0].Text != "ask 0" || all[len(all)-1].Text != "LAST-ANSWER" {
		t.Fatalf("%d parts after expansion, %.20q ... %.20q", len(all), all[0].Text, all[len(all)-1].Text)
	}

	md := get("/api/sessions/markdown?agent=claude&id=" + id)
	if md.Code != http.StatusOK || !strings.Contains(md.Body.String(), "LAST-ANSWER") {
		t.Fatalf("markdown: %d %.300s", md.Code, md.Body)
	}

	if err := sessions.SetReads(nil, map[string]bool{"claude": false}); err != nil {
		t.Fatal(err)
	}
	denied := get("/api/sessions/transcript?agent=claude&id=" + id + "&ends=1")
	if denied.Code == http.StatusOK || strings.Contains(denied.Body.String(), "LAST-ANSWER") || strings.Contains(denied.Body.String(), "ask 0") {
		t.Fatalf("unread session: %d %.300s", denied.Code, denied.Body)
	}
}

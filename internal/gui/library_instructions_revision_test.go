package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/library"
)

func TestInstructionSaveEndpointRefusesStaleDraft(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(h, ".config"))
	t.Setenv("PATH", "")

	baseline := "# Baseline"
	if _, err := library.SaveInstructions(library.InstructionsChange{Shared: &baseline}); err != nil {
		t.Fatal(err)
	}
	before, err := library.ReadInstructions()
	if err != nil {
		t.Fatal(err)
	}
	newer := "# Newer CLI revision"
	if _, err := library.SaveInstructions(library.InstructionsChange{Shared: &newer}); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	libraryRoutes(mux, nil)
	body, err := json.Marshal(map[string]any{
		"texts":     map[string]string{"default": "# Baseline\nUI draft from the baseline"},
		"revisions": map[string]string{"default": before.Sets[0].Revision},
	})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/library/instructions/save", strings.NewReader(string(body))))
	if rec.Code != http.StatusConflict {
		t.Fatalf("stale save status = %d, want 409: %s", rec.Code, rec.Body)
	}
	var answer struct {
		Code string   `json:"code"`
		Sets []string `json:"sets"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	if answer.Code != "instructions_changed" || len(answer.Sets) != 1 || answer.Sets[0] != "default" {
		t.Fatalf("stale save answer = %+v", answer)
	}
	after, err := library.ReadInstructions()
	if err != nil {
		t.Fatal(err)
	}
	if after.Shared != newer {
		t.Fatalf("stale save overwrote the CLI text: %q", after.Shared)
	}
}

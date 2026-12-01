package gui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

// The StepFun editor offers step-5's compatibility request on the
// official Chat endpoint alone (#8408). A Save that leaves it out keeps a
// value set elsewhere, and toggling it saves either value.
func TestProviderSaveStepFunReasoningFormat(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	mux := http.NewServeMux()
	providerRoutes(mux, nil)
	post := func(body string) {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/provider/save", strings.NewReader(body)))
		if w.Code != http.StatusOK {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
	}
	info := func(id string) providerJSON {
		t.Helper()
		p, err := provider.Find(id)
		if err != nil {
			t.Fatal(err)
		}
		in := providerInfo(*p, nil)
		if in.StepFunReasoningFormatOff != p.StepFunReasoningFormatOff {
			t.Fatalf("%s: editor off=%v, saved off=%v", id, in.StepFunReasoningFormatOff, p.StepFunReasoningFormatOff)
		}
		return in
	}

	stepfun := provider.Provider{
		ID: "stepfun", Name: "StepFun", Key: "sk-step", Chat: "https://api.stepfun.com/v1",
		Models: []string{"step-5", "step-5-preview"}, StepFunReasoningFormatOff: true,
	}
	if err := provider.Save(stepfun); err != nil {
		t.Fatal(err)
	}
	if got := info("stepfun"); !got.TakesStepFunReasoningFormat || !got.StepFunReasoningFormatOff {
		t.Fatalf("official StepFun set off elsewhere: offered %v, shown off %v", got.TakesStepFunReasoningFormat, got.StepFunReasoningFormatOff)
	}
	edit := `{"id":"stepfun","from":"stepfun","name":"StepFun","key":"","chat":"https://api.stepfun.com/v1","icon":"generic","models":["step-5"]`
	post(edit + `}`)
	if !info("stepfun").StepFunReasoningFormatOff {
		t.Fatal("a Save that left it out turned the setting back on")
	}
	post(edit + `,"stepFunReasoningFormatOff":false}`)
	if info("stepfun").StepFunReasoningFormatOff {
		t.Fatal("turned on in the editor, still saved off")
	}
	post(edit + `,"stepFunReasoningFormatOff":true}`)
	if !info("stepfun").StepFunReasoningFormatOff {
		t.Fatal("turned off in the editor, still saved on")
	}

	// host case and a port are the same official API; a lookalike is not
	post(`{"id":"stepfun-ai","name":"StepFun AI","key":"sk-ai","chat":"https://API.STEPFUN.AI:443/v1","icon":"generic","new":true,"models":["step-5"]}`)
	if got := info("stepfun-ai"); !got.TakesStepFunReasoningFormat {
		t.Fatal("the official StepFun host with its port isn't offered the setting")
	}
	for _, body := range []string{
		`{"id":"near","name":"Near","key":"sk-n","chat":"https://api.stepfun.com.example.com/v1","icon":"generic","new":true,"models":["step-5"]}`,
		`{"id":"relay","name":"Relay","key":"sk-r","chat":"https://relay.example.com/v1","icon":"generic","new":true,"models":["step-5"]}`,
	} {
		post(body)
	}
	for _, id := range []string{"near", "relay"} {
		if info(id).TakesStepFunReasoningFormat {
			t.Errorf("%s isn't StepFun's official Chat API, yet offered the compatibility setting", id)
		}
	}
}

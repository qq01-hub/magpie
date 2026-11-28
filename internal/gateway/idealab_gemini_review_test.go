package gateway

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/yetone/magpie/internal/provider"
)

// Dropping a nameless call must carry its direct signature to the next
// named call, while keeping a signature the named call already carries
func TestIdeaLabGeminiNamelessDirectSignature(t *testing.T) {
	signatureField := func(field, signature string) string {
		if field == "extra_content" {
			return fmt.Sprintf(`"extra_content":{"google":{"thought_signature":%q}}`, signature)
		}
		return fmt.Sprintf(`%q:%q`, field, signature)
	}
	for _, field := range []string{"thoughtSignature", "thought_signature", "extra_content"} {
		for _, own := range []string{"", "thoughtSignature", "thought_signature", "extra_content"} {
			t.Run(fmt.Sprintf("%s/own-%s", field, own), func(t *testing.T) {
				fresh(t)
				if err := provider.Save(provider.Provider{ID: "idealab", Name: "IdeaLab", Key: "fixture", Chat: "https://idealab.alibaba-inc.com/v1", Models: []string{"gemini-4-neon"}}); err != nil {
					t.Fatal(err)
				}
				var sent []byte
				s := New()
				s.client = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					var err error
					sent, err = io.ReadAll(r.Body)
					if err != nil {
						return nil, err
					}
					rec := httptest.NewRecorder()
					sigReply(rec, gjson.GetBytes(sent, "stream").Bool(), map[string]any{"role": "assistant", "content": "OK"}, "stop")
					return rec.Result(), nil
				})}
				named, want := "", "original-nameless-seal"
				if own != "" {
					want = "original-named-seal"
					named = "," + signatureField(own, want)
				}
				body := fmt.Sprintf(`{"model":"idealab/gemini-4-neon","messages":[{"role":"user","content":"ask"},{"role":"assistant","tool_calls":[{"id":"call_nameless","type":"function","function":{"name":"","arguments":"{}"},%s},{"id":"call_named","type":"function","function":{"name":"lookup","arguments":"{}"}%s}]},{"role":"tool","tool_call_id":"call_nameless","content":"nameless output"},{"role":"tool","tool_call_id":"call_named","content":"named output"}],"tools":[{"type":"function","function":{"name":"lookup","parameters":{"type":"object","properties":{}}}}]}`, signatureField(field, "original-nameless-seal"), named)
				rec := httptest.NewRecorder()
				s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(body)))
				if rec.Code != http.StatusOK {
					t.Fatalf("history rejected: %d %s", rec.Code, rec.Body.String())
				}
				call := gjson.GetBytes(sent, "messages.1.tool_calls.0")
				if call.Get("thoughtSignature").String() != want {
					t.Fatalf("named call lost its step's direct signature: %s; want %s", call.Raw, want)
				}
				if gjson.GetBytes(sent, "messages.1.tool_calls.#").Int() != 1 || call.Get("id").String() != "call_named" ||
					gjson.GetBytes(sent, "messages.2.tool_call_id").String() != "call_named" || strings.Contains(string(sent), "nameless output") {
					t.Fatalf("the nameless call or result changed the surviving call: %s", sent)
				}
			})
		}
	}
}

func TestChatMixedForeignSignaturesStayScoped(t *testing.T) {
	fresh(t)
	const own = "synthetic-own-provider-signature"
	const foreign = "synthetic-foreign-provider-signature"
	noteSigner(own, "destination")
	noteSigner(foreign, "other-provider")
	for _, fields := range []string{
		`"extra_content":{"google":{"thought_signature":"` + own + `"}},"thought_signature":"` + foreign + `"`,
		`"extra_content":{"google":{"thought_signature":"` + own + `"}},"thoughtSignature":"` + foreign + `"`,
		`"thought_signature":"` + own + `","thoughtSignature":"` + foreign + `"`,
		`"extra_content":{"google":{"thought_signature":"` + foreign + `"}},"thought_signature":"` + own + `"`,
		`"extra_content":{"google":{"thought_signature":"` + foreign + `"}},"thoughtSignature":"` + own + `"`,
		`"thought_signature":"` + foreign + `","thoughtSignature":"` + own + `"`,
	} {
		for _, gemini := range []bool{false, true} {
			for _, keep := range []bool{false, true} {
				body := []byte(`{"messages":[{"role":"assistant","tool_calls":[{"id":"call_own","type":"function","function":{"name":"lookup","arguments":"{}"},` + fields + `}]}]}`)
				out := chatCallSignatures(body, gemini, "destination", keep)
				if strings.Contains(string(out), foreign) {
					t.Errorf("foreign signature leaked with gemini=%t keep=%t: %s", gemini, keep, out)
				}
				if strings.Contains(string(out), own) != keep {
					t.Errorf("own signature was not kept=%t with gemini=%t: %s", keep, gemini, out)
				}
			}
		}
	}
}

func TestChatMixedSignaturesReachOnlyTheirProvider(t *testing.T) {
	const own = "synthetic-own-relay-signature"
	const foreign = "synthetic-foreign-relay-signature"
	for _, host := range []string{"relay.test", "idealab.alibaba-inc.com"} {
		for _, reverse := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/reverse-%t", host, reverse), func(t *testing.T) {
				fresh(t)
				noteSigner(own, "destination")
				noteSigner(foreign, "other-provider")
				if err := provider.Save(provider.Provider{ID: "destination", Name: "Destination", Key: "fixture", Chat: "https://" + host + "/v1", Models: []string{"gemini-4-neon"}}); err != nil {
					t.Fatal(err)
				}
				var sent []byte
				s := New()
				s.client = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					var err error
					sent, err = io.ReadAll(r.Body)
					if err != nil {
						return nil, err
					}
					rec := httptest.NewRecorder()
					sigReply(rec, gjson.GetBytes(sent, "stream").Bool(), map[string]any{"role": "assistant", "content": "OK"}, "stop")
					return rec.Result(), nil
				})}
				extra, direct := own, foreign
				if reverse {
					extra, direct = foreign, own
				}
				body := fmt.Sprintf(`{"model":"destination/gemini-4-neon","messages":[{"role":"user","content":"ask"},{"role":"assistant","tool_calls":[{"id":"call_own","type":"function","function":{"name":"lookup","arguments":"{}"},"extra_content":{"google":{"thought_signature":%q}},"thoughtSignature":%q}]},{"role":"tool","tool_call_id":"call_own","content":"OK"}]}`, extra, direct)
				sigPost(t, s, "/v1/chat/completions", body)
				if strings.Contains(string(sent), foreign) || gjson.GetBytes(sent, "messages.1.tool_calls.0.extra_content.google.thought_signature").String() != own {
					t.Fatalf("the destination received mixed provider signatures: %s", sent)
				}
			})
		}
	}
}

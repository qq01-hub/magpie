package gateway

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/yetone/magpie/internal/provider"
)

func TestIdeaLabGeminiUnsignedHistory(t *testing.T) {
	for _, test := range []struct {
		name  string
		host  string
		model string
		skip  bool
	}{
		{"idealab", "idealab.alibaba-inc.com", "gemini-4-neon", true},
		{"prefixed-model", "idealab.alibaba-inc.com", "google/gemini-4-neon", true},
		{"other-model", "idealab.alibaba-inc.com", "gpt-5.5", false},
		{"other-relay", "relay.test", "gemini-4-neon", false},
		{"other-host", "idealab.alibaba-inc.com.relay.test", "gemini-4-neon", false},
	} {
		for _, route := range []struct {
			path string
			body string
		}{
			{"/v1/chat/completions", `"messages":[{"role":"user","content":"Get the greeting."},{"role":"assistant","content":null,"tool_calls":[{"id":"call_previous","type":"function","function":{"name":"lookup","arguments":"{}"}}]},{"role":"tool","tool_call_id":"call_previous","content":"OK"}],"tools":[{"type":"function","function":{"name":"lookup","parameters":{"type":"object","properties":{}}}}]`},
			{"/v1/responses", `"input":[{"role":"user","content":"Get the greeting."},{"type":"function_call","call_id":"call_previous","name":"lookup","arguments":"{}"},{"type":"function_call_output","call_id":"call_previous","output":"OK"}],"tools":[{"type":"function","name":"lookup","parameters":{"type":"object","properties":{}}}]`},
			{"/v1/messages", `"max_tokens":1000,"messages":[{"role":"user","content":"Get the greeting."},{"role":"assistant","content":[{"type":"tool_use","id":"call_previous","name":"lookup","input":{}}]},{"role":"user","content":[{"type":"tool_result","tool_use_id":"call_previous","content":"OK"}]}],"tools":[{"name":"lookup","input_schema":{"type":"object","properties":{}}}]`},
		} {
			t.Run(test.name+route.path, func(t *testing.T) {
				fresh(t)
				if err := provider.Save(provider.Provider{ID: "test-relay", Name: "Test relay", Key: "fixture", Chat: "https://" + test.host + "/v1", Models: []string{test.model}}); err != nil {
					t.Fatal(err)
				}
				var sent []byte
				server := New()
				server.client = &http.Client{Transport: countTransport(func(request *http.Request) (*http.Response, error) {
					var err error
					sent, err = io.ReadAll(request.Body)
					if err != nil {
						return nil, err
					}
					recorder := httptest.NewRecorder()
					if test.skip && !gjson.GetBytes(sent, "messages.1.tool_calls.0.thoughtSignature").Exists() {
						recorder.Header().Set("Content-Type", "application/json")
						recorder.WriteHeader(http.StatusBadRequest)
						io.WriteString(recorder, `{"error":{"code":400,"message":"Function call is missing a thought_signature in functionCall parts.","status":"INVALID_ARGUMENT"}}`)
					} else {
						sigReply(recorder, gjson.GetBytes(sent, "stream").Bool(), map[string]any{"role": "assistant", "content": "OK"}, "stop")
					}
					return recorder.Result(), nil
				})}
				body := fmt.Sprintf(`{"model":%q,"stream":false,%s}`, "test-relay/"+test.model, route.body)
				response := httptest.NewRecorder()
				server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodPost, route.path, strings.NewReader(body)))
				if response.Code != http.StatusOK {
					t.Fatalf("history rejected: %d %s", response.Code, response.Body)
				}
				call := gjson.GetBytes(sent, "messages.1.tool_calls.0")
				if call.Get("id").String() != "call_previous" || gjson.GetBytes(sent, "messages.2.tool_call_id").String() != "call_previous" {
					t.Fatalf("history call and result were not preserved: %s", sent)
				}
				if signature := call.Get("extra_content.google.thought_signature"); test.skip && signature.String() != skipSignature || !test.skip && signature.Exists() {
					t.Errorf("sent signature %q, skip expected: %t", signature.String(), test.skip)
				}
				if signature := call.Get("thoughtSignature"); test.skip && signature.String() != skipSignature || !test.skip && signature.Exists() {
					t.Errorf("sent direct signature %q, skip expected: %t", signature.String(), test.skip)
				}
				if gjson.GetBytes(sent, "extra_body.google.thinking_config").Exists() {
					t.Errorf("the relay was unexpectedly sent thinking_config: %s", sent)
				}
			})
		}
	}
}

func TestIdeaLabGeminiSignatureRoundTrip(t *testing.T) {
	const signature = "synthetic-idealab-signature"
	for _, route := range []struct {
		path    string
		history string
	}{
		{"/v1/chat/completions", `"messages":[{"role":"user","content":"Get the greeting."},{"role":"assistant","content":null,"tool_calls":[{"id":"%s","type":"function","function":{"name":"lookup","arguments":"{}"}}]},{"role":"tool","tool_call_id":"%s","content":"OK"}]`},
		{"/v1/responses", `"input":[{"role":"user","content":"Get the greeting."},{"type":"function_call","call_id":"%s","name":"lookup","arguments":"{}"},{"type":"function_call_output","call_id":"%s","output":"OK"}]`},
		{"/v1/messages", `"messages":[{"role":"user","content":"Get the greeting."},{"role":"assistant","content":[{"type":"tool_use","id":"%s","name":"lookup","input":{}}]},{"role":"user","content":[{"type":"tool_result","tool_use_id":"%s","content":"OK"}]}]`},
	} {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/stream-%t", route.path, stream), func(t *testing.T) {
				fresh(t)
				if err := provider.Save(provider.Provider{ID: "test-relay", Name: "Test relay", Key: "fixture", Chat: "https://idealab.alibaba-inc.com/v1", Models: []string{"gemini-4-neon"}}); err != nil {
					t.Fatal(err)
				}
				var sent []byte
				server := New()
				server.client = &http.Client{Transport: countTransport(func(request *http.Request) (*http.Response, error) {
					sent, _ = io.ReadAll(request.Body)
					recorder := httptest.NewRecorder()
					if gjson.GetBytes(sent, "messages.#").Int() == 1 {
						call := map[string]any{"id": "call_previous", "type": "function", "function": map[string]any{"name": "lookup", "arguments": "{}"}, "thoughtSignature": signature}
						sigReply(recorder, gjson.GetBytes(sent, "stream").Bool(), map[string]any{"role": "assistant", "tool_calls": []any{call}}, "tool_calls")
					} else {
						sigReply(recorder, gjson.GetBytes(sent, "stream").Bool(), map[string]any{"role": "assistant", "content": "OK"}, "stop")
					}
					return recorder.Result(), nil
				})}
				first := `"messages":[{"role":"user","content":"Get the greeting."}]`
				if route.path == "/v1/responses" {
					first = `"input":"Get the greeting."`
				}
				out := sigPost(t, server, route.path, fmt.Sprintf(`{"model":"test-relay/gemini-4-neon","max_tokens":1000,"stream":%t,%s}`, stream, first))
				match := regexp.MustCompile(`"(?:id|call_id)":"(call_previous[^"]*)"`).FindStringSubmatch(out)
				if match == nil {
					t.Fatalf("no tool call in %s", out)
				}
				if _, got := unsignedID(match[1]); got != signature {
					t.Fatalf("the tool call lost its direct signature: %s", out)
				}
				sigPost(t, server, route.path, fmt.Sprintf(`{"model":"test-relay/gemini-4-neon","max_tokens":1000,"stream":%t,%s}`, stream, fmt.Sprintf(route.history, match[1], match[1])))
				if got := gjson.GetBytes(sent, "messages.1.tool_calls.0.thoughtSignature").String(); got != signature {
					t.Errorf("returned direct signature %q, want %q", got, signature)
				}
				if gjson.GetBytes(sent, "messages.1.tool_calls.0.id").String() != "call_previous" || gjson.GetBytes(sent, "messages.2.tool_call_id").String() != "call_previous" {
					t.Errorf("call/result IDs changed: %s", sent)
				}
			})
		}
	}
}

func TestIdeaLabGeminiToolUnions(t *testing.T) {
	const parameters = `{"type":"object","properties":{"read_paths":{"anyOf":[{"type":"array","items":{"type":"string"}},{"type":"null"}],"default":null},"click":{"anyOf":[{"type":"array","items":{"type":"object","properties":{"recency":{"anyOf":[{"type":"integer"},{"type":"null"}]}},"required":["recency"]}},{"type":"null"}]},"unchanged":{"anyOf":[{"type":"string"},{"type":"integer"}]}}}`
	for _, test := range []struct {
		name  string
		host  string
		model string
		keep  bool
	}{
		{"idealab", "idealab.alibaba-inc.com", "gemini-4-neon", true},
		{"prefixed-model", "idealab.alibaba-inc.com", "google/gemini-4-neon", true},
		{"other-model", "idealab.alibaba-inc.com", "gpt-5.5", true},
		{"other-relay", "relay.test", "gemini-4-neon", false},
		{"other-host", "idealab.alibaba-inc.com.relay.test", "gemini-4-neon", false},
	} {
		for _, route := range []struct {
			path string
			body string
		}{
			{"/v1/chat/completions", `"messages":[{"role":"user","content":"Reply OK only."}],"tools":[{"type":"function","function":{"name":"lookup","parameters":%s}}]`},
			{"/v1/responses", `"input":"Reply OK only.","tools":[{"type":"function","name":"lookup","parameters":%s}]`},
			{"/v1/messages", `"max_tokens":1000,"messages":[{"role":"user","content":"Reply OK only."}],"tools":[{"name":"lookup","input_schema":%s}]`},
		} {
			t.Run(test.name+route.path, func(t *testing.T) {
				fresh(t)
				if err := provider.Save(provider.Provider{ID: "test-relay", Name: "Test relay", Key: "fixture", Chat: "https://" + test.host + "/v1", Models: []string{test.model}}); err != nil {
					t.Fatal(err)
				}
				var sent []byte
				server := New()
				server.client = &http.Client{Transport: countTransport(func(request *http.Request) (*http.Response, error) {
					var err error
					sent, err = io.ReadAll(request.Body)
					if err != nil {
						return nil, err
					}
					recorder := httptest.NewRecorder()
					sigReply(recorder, gjson.GetBytes(sent, "stream").Bool(), map[string]any{"role": "assistant", "content": "OK"}, "stop")
					return recorder.Result(), nil
				})}
				body := fmt.Sprintf(`{"model":%q,"stream":false,%s}`, "test-relay/"+test.model, fmt.Sprintf(route.body, parameters))
				response := httptest.NewRecorder()
				server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodPost, route.path, strings.NewReader(body)))
				if response.Code != http.StatusOK {
					t.Fatalf("request rejected: %d %s", response.Code, response.Body)
				}
				want := parameters
				if !test.keep {
					want = strings.NewReplacer(`{"anyOf":[{"type":"array"`, `{"type":"array","anyOf":[{"type":"array"`, `{"anyOf":[{"type":"integer"`, `{"type":"integer","anyOf":[{"type":"integer"`).Replace(want)
				}
				if schema := gjson.GetBytes(sent, "tools.0.function.parameters").Raw; schema != want {
					t.Errorf("sent schema %s, want %s", schema, want)
				}
			})
		}
	}
}

func TestIdeaLabGeminiForeignDirectSignature(t *testing.T) {
	fresh(t)
	const signature = "synthetic-signature-from-another-provider"
	noteSigner(signature, "original-provider")
	for _, field := range []string{"thoughtSignature", "thought_signature"} {
		body := []byte(fmt.Sprintf(`{"messages":[{"role":"assistant","tool_calls":[{"id":"call_previous","type":"function","function":{"name":"lookup","arguments":"{}"},%q:%q}]},{"role":"tool","tool_call_id":"call_previous","content":"OK"}]}`, field, signature))
		for _, gemini := range []bool{false, true} {
			out := chatCallSignatures(body, gemini, "other-provider", true)
			if strings.Contains(string(out), signature) {
				t.Errorf("another provider received the %s signature: %s", field, out)
			}
			if gemini && gjson.GetBytes(out, "messages.0.tool_calls.0.extra_content.google.thought_signature").String() != skipSignature {
				t.Errorf("unsigned Gemini history was not marked: %s", out)
			}
		}
	}
}

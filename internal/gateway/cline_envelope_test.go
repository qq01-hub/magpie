package gateway

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

// Cline's API answers a request that isn't streamed with the completion in
// {"success":true,"data":…} (6094S on Discord: Alma's tool-model calls read
// no choices and failed). An agent gets the completion itself;
// {"success":false} is an error in the agent's API's shape; a stream and
// another provider's reply pass as they came. (A translated request is
// asked of Cline as a stream, which comes plain.)
func TestClineEnvelopeUnwrapped(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	cline, err := provider.FromPreset("clinepass")
	if err != nil {
		t.Fatal(err)
	}
	cline.ID, cline.Key, cline.Models = "cline", "clp_key", []string{"deepseek/deepseek-v4.1-flash"}
	other := provider.Provider{ID: "other", Name: "Other", Key: "k", Chat: "https://other.test/v1", Models: []string{"deepseek/deepseek-v4.1-flash"}}
	for _, p := range []provider.Provider{cline, other} {
		if err := provider.Save(p); err != nil {
			t.Fatal(err)
		}
	}
	const completion = `{"id":"gen_1","object":"chat.completion","model":"deepseek/deepseek-v4.1-flash","choices":[{"index":0,"message":{"role":"assistant","content":"pong"},"finish_reason":"stop"}],"usage":{"prompt_tokens":5,"completion_tokens":1,"total_tokens":6}}`
	reply := `{"success":true,"data":` + completion + `}`
	ctype := "application/json; charset=utf-8"
	s := New()
	s.client = &http.Client{Transport: countTransport(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {ctype}},
			Body: io.NopCloser(strings.NewReader(reply))}, nil
	})}
	ask := func(path, body string) (int, string) {
		t.Helper()
		req := httptest.NewRequest("POST", path, strings.NewReader(body))
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	chat := func(id string) string {
		return `{"model":"` + id + `/deepseek/deepseek-v4.1-flash","stream":false,"messages":[{"role":"user","content":"Say pong"}]}`
	}

	code, body := ask("/v1/chat/completions", chat("cline"))
	var got struct {
		Object  string `json:"object"`
		Choices []struct {
			Message struct{ Content string } `json:"message"`
		} `json:"choices"`
		Success *bool `json:"success"`
	}
	if err := json.Unmarshal([]byte(body), &got); code != 200 || err != nil || got.Success != nil || got.Object != "chat.completion" ||
		len(got.Choices) != 1 || got.Choices[0].Message.Content != "pong" {
		t.Fatalf("chat: %d %s", code, body)
	}

	// another provider's body is its own
	if code, body = ask("/v1/chat/completions", chat("other")); code != 200 || body != reply {
		t.Fatalf("other: %d %s", code, body)
	}

	// a refusal in the envelope
	reply = `{"success":false,"error":"Insufficient balance"}`
	code, body = ask("/v1/chat/completions", chat("cline"))
	if code != 502 || !strings.Contains(body, "Insufficient balance") || !strings.Contains(body, `"error"`) || strings.Contains(body, `"success"`) {
		t.Fatalf("refused: %d %s", code, body)
	}

	// a stream passes as it came (one that carried no reply at all would
	// be an empty one, chat_empty_passthrough_test.go)
	reply = "data: {\"success\":true,\"data\":{}}\n\n" +
		"data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"pong\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n"
	ctype = "text/event-stream"
	code, body = ask("/v1/chat/completions", `{"model":"cline/deepseek/deepseek-v4.1-flash","stream":true,"messages":[{"role":"user","content":"Say pong"}]}`)
	if code != 200 || !strings.Contains(body, `"success":true`) {
		t.Fatalf("stream: %d %s", code, body)
	}
}

// A reply over the 64MiB read limit, and a body that fails mid-read, are
// both a 502 error, never the half-read body passed on as a 200 reply.
func TestClineEnvelopeReadFailureIs502(t *testing.T) {
	fresh(t)
	cline, err := provider.FromPreset("clinepass")
	if err != nil {
		t.Fatal(err)
	}
	cline.ID, cline.Key, cline.Models = "cline", "clp_key", []string{"deepseek/deepseek-v4.1-flash"}
	if err := provider.Save(cline); err != nil {
		t.Fatal(err)
	}
	big := `{"success":true,"data":{"id":"x","choices":[]}}`
	res := &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(big))}
	// a body past the limit: a reader that never ends before 64MiB+1
	over := &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(io.LimitReader(clineZeroReader{}, (64<<20)+10))}
	got := clineUnwrapped(cline, over)
	b, _ := io.ReadAll(got.Body)
	if got.StatusCode != 502 || !strings.Contains(string(b), `"error"`) || !strings.Contains(string(b), "too large") {
		t.Fatalf("over limit: %d %s", got.StatusCode, b)
	}
	// a body that fails mid-read
	fail := &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(&clineFailReader{data: []byte(`{"success":true,"data":{"id":"x"`), err: io.ErrUnexpectedEOF})}
	got = clineUnwrapped(cline, fail)
	b, _ = io.ReadAll(got.Body)
	if got.StatusCode != 502 || !strings.Contains(string(b), `"error"`) || !strings.Contains(string(b), "could not be read") {
		t.Fatalf("read error: %d %s", got.StatusCode, b)
	}
	// the normal path still works
	got = clineUnwrapped(cline, res)
	b, _ = io.ReadAll(got.Body)
	if got.StatusCode != 200 || strings.Contains(string(b), `"success"`) || !strings.Contains(string(b), `"choices"`) {
		t.Fatalf("normal: %d %s", got.StatusCode, b)
	}
}

type clineZeroReader struct{}

func (clineZeroReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'a'
	}
	return len(p), nil
}

type clineFailReader struct {
	data []byte
	err  error
}

func (r *clineFailReader) Read(p []byte) (int, error) {
	if len(r.data) > 0 {
		n := copy(p, r.data)
		r.data = r.data[n:]
		return n, nil
	}
	return 0, r.err
}

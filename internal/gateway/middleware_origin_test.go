package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/yetone/magpie/internal/gwmw"
	"github.com/yetone/magpie/internal/middleware"
	"github.com/yetone/magpie/internal/provider"
)

func TestTriedOnWithoutMiddlewareKeepsBody(t *testing.T) {
	body := bytes.Repeat([]byte("x"), 8<<20)
	ctx := context.WithValue(context.Background(), triedKey{}, mwRuns{})
	s := New()
	p := provider.Provider{ID: "no-hook", Name: "No hook"}
	got := s.triedOn(ctx, p, provider.Chat, "m", body)
	if len(got) != len(body) || &got[0] != &body[0] {
		t.Fatal("a request without onProvider was copied")
	}
	if allocs := testing.AllocsPerRun(10, func() {
		out := s.triedOn(ctx, p, provider.Chat, "m", body)
		if len(out) != len(body) || &out[0] != &body[0] {
			t.Fatal("a request without onProvider was copied")
		}
	}); allocs != 0 {
		t.Fatalf("a request without onProvider allocated %v times", allocs)
	}
}

type originVendor struct {
	mu      sync.Mutex
	systems []string
	status  int
}

func (v *originVendor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	var body struct {
		Messages []struct {
			Content any `json:"content"`
		} `json:"messages"`
	}
	json.Unmarshal(raw, &body)
	var content []byte
	if len(body.Messages) > 0 {
		content, _ = json.Marshal(body.Messages[0].Content)
	}
	v.mu.Lock()
	v.systems = append(v.systems, string(content))
	v.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if v.status != 0 && v.status != http.StatusOK {
		w.WriteHeader(v.status)
		io.WriteString(w, `{"type":"error","error":{"type":"api_error","message":"try the next provider"}}`)
		return
	}
	io.WriteString(w, rhAnthropicJSON)
}

func (v *originVendor) seen() []string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]string(nil), v.systems...)
}

type originTry struct {
	to gwmw.To
}

func (r *originTry) Tried(body []byte, to gwmw.To) []byte {
	r.to = to
	return body
}

type originProtocolVendor struct {
	mu      sync.Mutex
	methods []string
	paths   []string
	texts   []string
	chat    bool
}

func (v *originProtocolVendor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	v.mu.Lock()
	v.methods = append(v.methods, r.Method)
	v.paths = append(v.paths, r.URL.Path)
	v.mu.Unlock()
	if r.Method == http.MethodGet {
		if v.chat {
			io.WriteString(w, `{"data":[]}`)
		} else {
			io.WriteString(w, `{"models":[]}`)
		}
		return
	}
	raw, _ := io.ReadAll(r.Body)
	var body struct {
		Messages []struct {
			Content any `json:"content"`
		} `json:"messages"`
		Contents []struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"contents"`
	}
	json.Unmarshal(raw, &body)
	var text []byte
	if len(body.Messages) > 0 {
		text, _ = json.Marshal(body.Messages[0].Content)
	} else if len(body.Contents) > 0 && len(body.Contents[0].Parts) > 0 {
		text = []byte(body.Contents[0].Parts[0].Text)
	}
	v.mu.Lock()
	v.texts = append(v.texts, string(text))
	v.mu.Unlock()
	if v.chat {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, rhChatJSON)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	io.WriteString(w, sse(`data: {"candidates":[{"content":{"role":"model","parts":[{"text":"ok"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":1,"candidatesTokenCount":1,"totalTokenCount":2}}`))
}

func (v *originProtocolVendor) captured() (methods, paths, texts []string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]string(nil), v.methods...), append([]string(nil), v.paths...), append([]string(nil), v.texts...)
}

type actualSendVendor struct {
	mu          sync.Mutex
	posts       []string
	status      int
	contentType string
	reply       string
}

func (v *actualSendVendor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	if r.Method == http.MethodPost {
		v.mu.Lock()
		v.posts = append(v.posts, string(raw))
		v.mu.Unlock()
	}
	if v.status >= 400 {
		http.Error(w, v.reply, v.status)
		return
	}
	w.Header().Set("Content-Type", v.contentType)
	io.WriteString(w, v.reply)
}

func (v *actualSendVendor) captured() []string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]string(nil), v.posts...)
}

func dirtyAnthropicBase(t *testing.T, raw, marker string) (string, string) {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	origin := strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Host)
	u.User = url.UserPassword("user-"+marker, "secret")
	u.Path = "/route/" + marker
	u.RawQuery = "api_key={{SECRET_u5o3bjov}}"
	u.Fragment = "fragment-" + marker
	return u.String(), origin
}

func TestMiddlewareProviderOrigin(t *testing.T) {
	t.Run("aliases and secrets", func(t *testing.T) {
		fresh(t)
		v := &originVendor{}
		up := httptest.NewServer(v)
		t.Cleanup(up.Close)
		first, origin := dirtyAnthropicBase(t, up.URL, "first")
		second, _ := dirtyAnthropicBase(t, up.URL, "second")
		for id, base := range map[string]string{"origin-alias-one": first, "origin-alias-two": second} {
			if err := provider.Save(provider.Provider{
				ID: id, Name: id, Key: "k", Models: []string{"m"}, Anthropic: base,
			}); err != nil {
				t.Fatal(err)
			}
		}
		onMiddleware(t, `
export function onProvider(body, ctx) {
  body.messages[0].content = "origin=" + (ctx.provider.origin || "");
  return body;
}`)
		for _, id := range []string{"origin-alias-one", "origin-alias-two"} {
			code, body := post(t, "/v1/messages", `{"model":"`+id+`/m","max_tokens":8,"messages":[{"role":"user","content":"hi"}]}`)
			if code != http.StatusOK {
				t.Fatalf("%s: %d %s", id, code, body)
			}
		}
		seen := v.seen()
		if len(seen) != 2 {
			t.Fatalf("upstream saw %d requests, want 2: %q", len(seen), seen)
		}
		for _, system := range seen {
			if !strings.Contains(system, "origin="+origin) {
				t.Errorf("middleware origin %q, want %q", system, "origin="+origin)
			}
			for _, secret := range []string{"secret", "{{SECRET_u5o3bjov}}", "/route/", "fragment-", "user-first", "user-second"} {
				if strings.Contains(system, secret) {
					t.Errorf("middleware origin leaked %q: %q", secret, system)
				}
			}
		}
	})

	t.Run("routing group members", func(t *testing.T) {
		fresh(t)
		first := &originVendor{status: http.StatusInternalServerError}
		second := &originVendor{}
		firstUp := httptest.NewServer(first)
		secondUp := httptest.NewServer(second)
		t.Cleanup(firstUp.Close)
		t.Cleanup(secondUp.Close)
		firstOrigin := strings.ToLower(strings.TrimPrefix(firstUp.URL, "http://"))
		secondOrigin := strings.ToLower(strings.TrimPrefix(secondUp.URL, "http://"))
		firstOrigin = "http://" + firstOrigin
		secondOrigin = "http://" + secondOrigin
		for _, p := range []provider.Provider{
			{ID: "origin-group-first", Name: "First", Key: "k", Models: []string{"m"}, Anthropic: firstUp.URL},
			{ID: "origin-group-second", Name: "Second", Key: "k", Models: []string{"m"}, Anthropic: secondUp.URL},
		} {
			if err := provider.Save(p); err != nil {
				t.Fatal(err)
			}
		}
		if err := provider.SaveGroup(provider.Group{
			Name: "origin-group", Members: []string{"origin-group-first/m", "origin-group-second/m"}, Routing: provider.Ordered,
		}); err != nil {
			t.Fatal(err)
		}
		onMiddleware(t, `
export function onProvider(body, ctx) {
  body.messages[0].content = "origin=" + (ctx.provider.origin || "");
  return body;
}`)
		code, body := post(t, "/v1/messages", `{"model":"group/origin-group","max_tokens":8,"messages":[{"role":"user","content":"hi"}]}`)
		if code != http.StatusOK {
			t.Fatalf("%d %s", code, body)
		}
		if got := first.seen(); len(got) != 1 || !strings.Contains(got[0], "origin="+firstOrigin) {
			t.Errorf("first member saw %q, want %q", got, "origin="+firstOrigin)
		}
		if got := second.seen(); len(got) != 1 || !strings.Contains(got[0], "origin="+secondOrigin) {
			t.Errorf("second member saw %q, want %q", got, "origin="+secondOrigin)
		}
	})

	t.Run("selected upstream protocol", func(t *testing.T) {
		fresh(t)
		chat := &originVendor{status: http.StatusInternalServerError}
		anthropic := &originVendor{}
		chatUp := httptest.NewServer(chat)
		anthropicUp := httptest.NewServer(anthropic)
		t.Cleanup(chatUp.Close)
		t.Cleanup(anthropicUp.Close)
		anthropicOrigin := "http://" + strings.ToLower(strings.TrimPrefix(anthropicUp.URL, "http://"))
		if err := provider.Save(provider.Provider{
			ID: "origin-protocol", Name: "Protocol", Key: "k", Models: []string{"claude-test"},
			Chat: chatUp.URL + "/v1", Anthropic: anthropicUp.URL,
		}); err != nil {
			t.Fatal(err)
		}
		onMiddleware(t, `
export function onProvider(body, ctx) {
  body.messages[0].content = "origin=" + (ctx.provider.origin || "");
  return body;
}`)
		code, body := post(t, "/v1/chat/completions", `{"model":"origin-protocol/claude-test","max_tokens":8,"messages":[{"role":"user","content":"hi"}]}`)
		if code != http.StatusOK {
			t.Fatalf("%d %s", code, body)
		}
		if got := chat.seen(); len(got) != 0 {
			t.Errorf("client protocol was asked after the better upstream was selected: %q", got)
		}
		if got := anthropic.seen(); len(got) != 1 || !strings.Contains(got[0], "origin="+anthropicOrigin) {
			t.Errorf("selected upstream saw %q, want %q", got, "origin="+anthropicOrigin)
		}
	})

	t.Run("gemini fallback protocol and dual hosts", func(t *testing.T) {
		fresh(t)
		chat := &originProtocolVendor{chat: true}
		gemini := &originProtocolVendor{}
		chatUp := httptest.NewServer(chat)
		geminiUp := httptest.NewServer(gemini)
		t.Cleanup(chatUp.Close)
		t.Cleanup(geminiUp.Close)
		for _, endpoint := range []string{chatUp.URL + "/v1/models", geminiUp.URL + "/v1beta/models"} {
			resp, err := http.Get(endpoint)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("GET %s: %s", endpoint, resp.Status)
			}
		}
		if err := provider.Save(provider.Provider{
			ID: "origin-gemini", Name: "Gemini", Key: "k", Models: []string{"gemini-test"},
			Chat: chatUp.URL + "/v1", Gemini: geminiUp.URL + "/v1beta",
		}); err != nil {
			t.Fatal(err)
		}
		mw := onMiddleware(t, `
export function onProvider(body, ctx) {
  body.contents[0].parts[0].text = "origin=" + (ctx.provider.origin || "");
  return body;
}`)
		code, body := post(t, "/v1beta/models/origin-gemini/gemini-test:generateContent",
			`{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`)
		if code != http.StatusOK {
			t.Fatalf("no imageConfig: %d %s", code, body)
		}
		code, body = post(t, "/v1beta/models/origin-gemini/gemini-test:generateContent",
			`{"contents":[{"role":"user","parts":[{"text":"hi"}]}],"generationConfig":{"imageConfig":{"aspectRatio":"16:9"}}}`)
		if code != http.StatusOK {
			t.Fatalf("imageConfig: %d %s", code, body)
		}
		chatOrigin := "http://" + strings.ToLower(strings.TrimPrefix(chatUp.URL, "http://"))
		geminiOrigin := "http://" + strings.ToLower(strings.TrimPrefix(geminiUp.URL, "http://"))
		chatMethods, chatPaths, chatTexts := chat.captured()
		geminiMethods, geminiPaths, geminiTexts := gemini.captured()
		if !slices.Contains(chatMethods, http.MethodGet) || !slices.Contains(chatMethods, http.MethodPost) ||
			!slices.Contains(geminiMethods, http.MethodGet) || !slices.Contains(geminiMethods, http.MethodPost) {
			t.Fatalf("fixture methods chat=%v gemini=%v, want GET and POST on both", chatMethods, geminiMethods)
		}
		if len(chatPaths) != 2 || chatPaths[1] != "/v1/chat/completions" {
			t.Errorf("no imageConfig paths %v, want the Chat upstream after GET", chatPaths)
		}
		if len(geminiPaths) != 2 || !strings.HasSuffix(geminiPaths[1], ":streamGenerateContent") {
			t.Errorf("imageConfig paths %v, want Gemini streamGenerateContent after GET", geminiPaths)
		}
		if len(chatTexts) != 1 || !strings.Contains(chatTexts[0], "origin="+chatOrigin) {
			t.Errorf("no imageConfig middleware text %q, want Chat origin %q", chatTexts, chatOrigin)
		}
		if len(geminiTexts) != 1 || !strings.Contains(geminiTexts[0], "origin="+geminiOrigin) {
			t.Errorf("imageConfig middleware text %q, want Gemini origin %q", geminiTexts, geminiOrigin)
		}
		if st := middleware.States()[mw]; st.Calls != 2 || st.Failures != 0 {
			t.Errorf("middleware state %+v, want two requests and two onProvider calls", st)
		}
	})

	t.Run("native relay failure then translated host", func(t *testing.T) {
		fresh(t)
		native := &actualSendVendor{
			status:      http.StatusBadRequest,
			contentType: "application/json",
			reply:       `{"type":"error","error":{"type":"invalid_request_error","message":"Model does not support this protocol."}}`,
		}
		translated := &actualSendVendor{
			contentType: "application/json",
			reply:       rhChatJSON,
		}
		nativeUp := httptest.NewServer(native)
		translatedUp := httptest.NewServer(translated)
		t.Cleanup(nativeUp.Close)
		t.Cleanup(translatedUp.Close)
		if err := provider.Save(provider.Provider{
			ID: "origin-fallback", Name: "Fallback", Key: "k", Models: []string{"m1"},
			Anthropic: nativeUp.URL, Chat: translatedUp.URL + "/v1",
		}); err != nil {
			t.Fatal(err)
		}
		const modelSystem = "MODEL SYSTEM FROM SETTINGS"
		if err := provider.SetModelSystemPrompt("origin-fallback/m1", modelSystem); err != nil {
			t.Fatal(err)
		}
		mw := onMiddleware(t, `
export function onProvider(body, ctx) {
  const origin = ctx.provider.origin || "";
  const before = body.system === undefined ? "" : body.system;
  body.system = "middleware saw " + JSON.stringify(before);
  body.system = body.system.replace("MODEL SYSTEM FROM SETTINGS", "");
  body.messages[0].content = "content=" + origin + " saw=" + body.messages[0].content;
  return body;
}`)
		code, body := post(t, "/v1/messages",
			`{"model":"origin-fallback/m1","max_tokens":8,"system":"AGENT","messages":[{"role":"user","content":"hi"}]}`)
		if code != http.StatusOK {
			t.Fatalf("%d %s", code, body)
		}
		nativeOrigin := "http://" + strings.ToLower(strings.TrimPrefix(nativeUp.URL, "http://"))
		translatedOrigin := "http://" + strings.ToLower(strings.TrimPrefix(translatedUp.URL, "http://"))
		nativePosts, translatedPosts := native.captured(), translated.captured()
		if len(nativePosts) != 1 || len(translatedPosts) != 1 {
			t.Fatalf("native posts %v, translated posts %v", nativePosts, translatedPosts)
		}
		for name, sent := range map[string]string{"native": nativePosts[0], "translated": translatedPosts[0]} {
			if got := strings.Count(sent, modelSystem); got != 1 {
				t.Errorf("%s request has the model system prompt %d times, want once: %s", name, got, sent)
			}
		}
		if !strings.Contains(nativePosts[0], "content="+nativeOrigin+" saw=hi") {
			t.Errorf("native body %s, want its origin and original content", nativePosts[0])
		}
		if !strings.Contains(translatedPosts[0], "content="+translatedOrigin+" saw=hi") {
			t.Errorf("translated body %s, want its own origin and original content", translatedPosts[0])
		}
		if st := middleware.States()[mw]; st.Calls != 2 || st.Failures != 0 {
			t.Errorf("middleware state %+v, want two actual sends and two onProvider calls", st)
		}
	})

	t.Run("opaque plugin transport", func(t *testing.T) {
		p := provider.PluginForTest("origin-plugin", "origin-plugin")
		p.Chat = "plugin://origin-plugin/v1"
		got := &originTry{}
		ctx := context.WithValue(context.Background(), triedKey{}, mwRuns{tried: []gwmw.Tried{got}})
		New().triedOn(ctx, p, provider.Chat, "m", []byte(`{}`))
		if got.to.Origin != "" {
			t.Fatalf("opaque plugin origin %q, want empty", got.to.Origin)
		}
		encoded, err := json.Marshal(got.to)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(encoded), `"origin"`) {
			t.Fatalf("empty plugin origin was serialized: %s", encoded)
		}
	})
}

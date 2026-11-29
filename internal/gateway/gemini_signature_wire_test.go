package gateway

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/yetone/magpie/internal/provider"
)

type strictGeminiPart struct {
	Text         string          `json:"text,omitempty"`
	Thought      bool            `json:"thought,omitempty"`
	FunctionCall json.RawMessage `json:"functionCall,omitempty"`
	Signature    []byte          `json:"thoughtSignature,omitempty"`
}

// A strict Gemini client decodes thoughtSignature as bytes. A relay's
// foreign envelope must remain readable and return unchanged to its giver
func TestGeminiForeignSignatureStrictClient(t *testing.T) {
	for _, tc := range []struct {
		name, sig string
		unchanged bool
	}{
		{"foreign", "anthropic-thinking-v1:eyJ0aGlua2luZyI6ImhtIiwic2lnbmF0dXJlIjoiIiwidHlwZSI6InRoaW5raW5nIn0=", false},
		{"standard", "CiQBc2lnbmF0dXJlKysvLw==", true},
		{"url-safe", "_-8=", false},
		{"unpadded", "YQ", false},
		{"noncanonical-bits", "YR==", false},
		{"linebreak", "YQ==\r\n", false},
		{"empty", "", true},
		{"marker-collision", base64.StdEncoding.EncodeToString([]byte("magpie:thought-signature:v1:original")), false},
		{"long", strings.Repeat("foreign-envelope:", 4096), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testGeminiSignatureClient(t, tc.sig, tc.unchanged)
		})
	}
}

func testGeminiSignatureClient(t *testing.T, sig string, unchanged bool) {
	t.Helper()
	for _, proto := range []provider.Protocol{provider.Chat, provider.Gemini} {
		for _, stream := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/stream=%v", proto, stream), func(t *testing.T) {
				fresh(t)
				var mu sync.Mutex
				var returned string
				up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					var body map[string]any
					json.NewDecoder(r.Body).Decode(&body)
					raw, _ := json.Marshal(body)
					if strings.Contains(string(raw), "functionResponse") || strings.Contains(string(raw), `"role":"tool"`) {
						mu.Lock()
						returned = string(raw)
						mu.Unlock()
						if proto == provider.Chat {
							streamed, _ := body["stream"].(bool)
							sigReply(w, streamed, map[string]any{"role": "assistant", "content": "done"}, "stop")
						} else {
							const done = `{"candidates":[{"content":{"role":"model","parts":[{"text":"done"}]},"finishReason":"STOP"}]}`
							if strings.Contains(r.URL.Path, ":streamGenerateContent") {
								w.Header().Set("Content-Type", "text/event-stream")
								fmt.Fprintf(w, "data: %s\n\n", done)
							} else {
								w.Header().Set("Content-Type", "application/json")
								io.WriteString(w, done)
							}
						}
						return
					}
					if proto == provider.Chat {
						streamed, _ := body["stream"].(bool)
						args, _ := json.Marshal(map[string]any{"thoughtSignature": sig, "thought_signature": sig})
						call := map[string]any{"id": "call_one", "type": "function", "index": 0,
							"function":      map[string]any{"name": "read_file", "arguments": string(args)},
							"extra_content": googleExtra(sig)}
						sigReply(w, streamed, map[string]any{"role": "assistant", "tool_calls": []any{call}}, "tool_calls")
						return
					}
					part := map[string]any{"functionCall": map[string]any{"id": "call_one", "name": "read_file", "args": map[string]any{"thoughtSignature": sig, "thought_signature": sig}}, "thoughtSignature": sig}
					parts := []any{map[string]any{"text": "hm", "thought": true, "thoughtSignature": sig}, map[string]any{"text": "answer", "thoughtSignature": sig}, part}
					reply := map[string]any{"candidates": []any{map[string]any{"content": map[string]any{"role": "model", "parts": parts}, "finishReason": "STOP"}}}
					if strings.Contains(r.URL.Path, ":streamGenerateContent") {
						w.Header().Set("Content-Type", "text/event-stream")
						b, _ := json.Marshal(reply)
						fmt.Fprintf(w, "data: %s\n\n", b)
					} else {
						w.Header().Set("Content-Type", "application/json")
						json.NewEncoder(w).Encode(reply)
					}
				}))
				defer up.Close()
				p := provider.Provider{ID: "fixture", Name: "Fixture", Key: "fixture", Models: []string{"gemini-3.8-flash"}}
				if proto == provider.Chat {
					p.Chat = up.URL
				} else {
					p.Gemini = up.URL + "/v1beta"
				}
				if err := provider.Save(p); err != nil {
					t.Fatal(err)
				}
				s := New()
				path := "/v1beta/models/fixture/gemini-3.8-flash:generateContent"
				if stream {
					path = "/v1beta/models/fixture/gemini-3.8-flash:streamGenerateContent?alt=sse"
				}
				out := sigPost(t, s, path, `{"contents":[{"role":"user","parts":[{"text":"read fixture"}]}],"tools":[{"functionDeclarations":[{"name":"read_file","parameters":{"type":"object","properties":{"Path":{"type":"string"}}}}]}]}`)
				var kept []strictGeminiPart
				var signedPart *strictGeminiPart
				check := func(data string) {
					var strict struct {
						Candidates []struct {
							Content struct {
								Parts []strictGeminiPart `json:"parts"`
							} `json:"content"`
						} `json:"candidates"`
					}
					if err := json.Unmarshal([]byte(data), &strict); err != nil {
						t.Fatalf("strict Gemini client rejected the turn: %v", err)
					}
					for _, c := range strict.Candidates {
						for _, part := range c.Content.Parts {
							kept = append(kept, part)
							if len(part.FunctionCall) > 0 {
								p := part
								signedPart = &p
							}
							if unchanged && len(part.Signature) > 0 && base64.StdEncoding.EncodeToString(part.Signature) != sig {
								t.Fatalf("canonical signature changed on the wire")
							}
						}
					}
				}
				if stream {
					if err := readSSE(strings.NewReader(out), func(_, data string) error { check(data); return nil }); err != nil {
						t.Fatal(err)
					}
				} else {
					check(out)
				}
				if signedPart == nil || sig != "" && len(signedPart.Signature) == 0 {
					t.Fatal("no signed call reached the client")
				}
				for _, key := range []string{"thoughtSignature", "thought_signature"} {
					if gjson.GetBytes(signedPart.FunctionCall, "args."+key).String() != sig {
						t.Fatalf("tool argument %s was rewritten", key)
					}
				}
				next, _ := json.Marshal(map[string]any{"contents": []any{
					map[string]any{"role": "user", "parts": []any{map[string]any{"text": "read fixture"}}},
					map[string]any{"role": "model", "parts": kept},
					map[string]any{"role": "user", "parts": []any{map[string]any{"functionResponse": map[string]any{"id": "call_one", "name": "read_file", "response": map[string]any{"result": "fixture text"}}}}},
				}})
				out = sigPost(t, s, "/v1beta/models/fixture/gemini-3.8-flash:generateContent", string(next))
				mu.Lock()
				got := returned
				mu.Unlock()
				checkReturned := func(body string, own bool) {
					t.Helper()
					var gotSig, args string
					if proto == provider.Chat {
						for _, msg := range gjson.Get(body, "messages").Array() {
							for _, call := range msg.Get("tool_calls").Array() {
								gotSig = call.Get("extra_content.google.thought_signature").String()
								args = call.Get("function.arguments").String()
							}
						}
					} else {
						for _, content := range gjson.Get(body, "contents").Array() {
							for _, part := range content.Get("parts").Array() {
								if part.Get("functionCall").Exists() {
									gotSig = part.Get("thoughtSignature").String()
									args = part.Get("functionCall.args").Raw
								} else if own && part.Get("thoughtSignature").Exists() && part.Get("thoughtSignature").String() != sig {
									t.Fatal("text signature did not return byte for byte")
								} else if !own && part.Get("thoughtSignature").Exists() {
									t.Fatal("foreign text signature reached another provider")
								}
							}
						}
					}
					if own && gotSig != sig && !(sig == "" && gotSig == skipSignature) {
						t.Fatalf("signature did not return byte for byte: got %q, want %q", gotSig, sig)
					}
					if !own && gotSig != "" && gotSig != skipSignature {
						t.Fatal("foreign call signature reached another provider")
					}
					for _, key := range []string{"thoughtSignature", "thought_signature"} {
						if gjson.Get(args, key).String() != sig {
							t.Fatalf("replayed tool argument %s was rewritten", key)
						}
					}
				}
				checkReturned(got, true)
				if !strings.Contains(out, "done") {
					t.Fatal("second turn did not finish")
				}
				if sig != "" {
					p.ID = "other"
					if err := provider.Save(p); err != nil {
						t.Fatal(err)
					}
					sigPost(t, s, "/v1beta/models/other/gemini-3.8-flash:generateContent", string(next))
					mu.Lock()
					got = returned
					mu.Unlock()
					checkReturned(got, false)
				}
			})
		}
	}
}

// Native JSON can arrive split anywhere, including inside a signature or
// escaped field name, without holding ordinary text until the reply ends
func TestGeminiNativeSignatureIncremental(t *testing.T) {
	fresh(t)
	const sig = "anthropic-thinking-v1:opaque\\\"原文"
	quoted, _ := json.Marshal(sig)
	const prefix = `{"candidates":[{"content":{"parts":[{"text":"`
	const middle = `"},{"functionCall":{"name":"read_file","args":{"thoughtSignature":`
	body := prefix + strings.Repeat("plain text ", 10000) + middle + string(quoted) + `}},"thought\u0053ignature":` + string(quoted) + `}]}}]}`
	for _, split := range []int{1, 7, 32768} {
		t.Run(fmt.Sprint(split), func(t *testing.T) {
			tidy := &sigTidy{native: true, by: "fixture"}
			var out []byte
			for at := 0; at < len(body); at += split {
				end := min(at+split, len(body))
				out = append(out, tidy.write([]byte(body[at:end]))...)
				if end < len(prefix)+1000 && len(out) != end {
					t.Fatal("ordinary text was held until the end of a reply")
				}
			}
			out = append(out, tidy.flush()...)
			var reply struct {
				Candidates []struct {
					Content struct {
						Parts []strictGeminiPart `json:"parts"`
					} `json:"content"`
				} `json:"candidates"`
			}
			if err := json.Unmarshal(out, &reply); err != nil {
				t.Fatalf("strict client rejected split %d: %v", split, err)
			}
			parts := reply.Candidates[0].Content.Parts
			if len(parts) != 2 || parts[0].Text != strings.Repeat("plain text ", 10000) || gjson.GetBytes(parts[1].FunctionCall, "args.thoughtSignature").String() != sig {
				t.Fatal("ordinary text or tool argument changed")
			}
			next, _ := json.Marshal(map[string]any{"contents": []any{map[string]any{"role": "model", "parts": parts}}})
			back := geminiBodySignatures(next, "fixture", true)
			if gjson.GetBytes(back, "contents.0.parts.1.thoughtSignature").String() != sig || signerOf(sig) != "fixture" {
				t.Fatal("split signature lost its original bytes or giver")
			}
		})
	}
}

// KTextSig and whole translated text parts use the same wire representation
// as native Gemini parts, not the opaque envelope supplied by the relay
func TestGeminiTranslatedTextSignatureStrictClient(t *testing.T) {
	fresh(t)
	const sig = "anthropic-thinking-v1:opaque"
	chunk := `{"response":{"candidates":[{"content":{"role":"model","parts":[{"text":"answer","thoughtSignature":"` + sig + `"}]},"finishReason":"STOP"}]}}`
	for _, stream := range []bool{true, false} {
		var replies []map[string]any
		if stream {
			replies = translateStream(t, provider.CodeAssist, provider.Gemini, chunk)
		} else {
			replies = []map[string]any{translateWhole(t, provider.CodeAssist, provider.Gemini, chunk)}
		}
		var kept []strictGeminiPart
		for _, p := range geminiReplyParts(replies...) {
			b, _ := json.Marshal(p)
			var strict strictGeminiPart
			if err := json.Unmarshal(b, &strict); err != nil {
				t.Fatalf("stream=%v: strict text client rejected the turn: %v", stream, err)
			}
			kept = append(kept, strict)
		}
		next, _ := json.Marshal(map[string]any{"contents": []any{map[string]any{"role": "model", "parts": kept}}})
		req, err := parseGemini(next)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, m := range req.Messages {
			for _, p := range m.Parts {
				found = found || p.Signature == sig
			}
		}
		if !found {
			t.Fatalf("stream=%v: translated text signature was lost on return", stream)
		}
	}
}

// Several complete Gemini events keep their boundaries when writes split
// signatures, JSON-array replies and Code Assist's response envelope alike
func TestGeminiNativeSignatureFrames(t *testing.T) {
	fresh(t)
	const sig = "anthropic-thinking-v1:frames"
	const reply = `{"candidates":[{"content":{"parts":[{"text":"answer","thoughtSignature":"` + sig + `"}]}}]}`
	for _, tc := range []struct {
		name, first, rest string
		sse               bool
	}{
		{"array", "[" + reply + ",", reply + "]", false},
		{"response", `{"response":` + reply, "}", false},
		{"sse", ": fixture comment\r\ndata: " + reply + "\r\n\r\n", "data: " + reply + "\r\n\r\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tidy := &sigTidy{native: true, sse: tc.sse, by: "fixture"}
			out := tidy.write([]byte(tc.first))
			if len(out) == 0 {
				t.Fatal("a complete event or ordinary JSON was held for the reply's end")
			}
			for at := 0; at < len(tc.rest); at += 3 {
				out = append(out, tidy.write([]byte(tc.rest[at:min(at+3, len(tc.rest))]))...)
			}
			out = append(out, tidy.flush()...)
			count := 0
			check := func(data []byte) {
				t.Helper()
				var r struct {
					Candidates []struct {
						Content struct {
							Parts []strictGeminiPart `json:"parts"`
						} `json:"content"`
					} `json:"candidates"`
				}
				if err := json.Unmarshal(data, &r); err != nil {
					t.Fatalf("strict frame consumer: %v", err)
				}
				if len(r.Candidates) != 1 || len(r.Candidates[0].Content.Parts) != 1 {
					t.Fatal("frame content was lost")
				}
				next, _ := json.Marshal(map[string]any{"contents": []any{map[string]any{"role": "model", "parts": r.Candidates[0].Content.Parts}}})
				if gjson.GetBytes(geminiBodySignatures(next, "fixture", true), "contents.0.parts.0.thoughtSignature").String() != sig {
					t.Fatal("frame signature did not return unchanged")
				}
				count++
			}
			if tc.sse {
				if strings.Count(string(out), "\r\n") != 5 || !strings.HasPrefix(string(out), ": fixture comment\r\n") {
					t.Fatal("SSE comments or CRLF boundaries changed")
				}
				if err := readSSE(strings.NewReader(string(out)), func(_, data string) error { check([]byte(data)); return nil }); err != nil {
					t.Fatal(err)
				}
			} else if tc.name == "array" {
				var replies []json.RawMessage
				if err := json.Unmarshal(out, &replies); err != nil {
					t.Fatal(err)
				}
				for _, r := range replies {
					check(r)
				}
			} else {
				check([]byte(gjson.GetBytes(out, "response").Raw))
			}
			if want := map[string]int{"array": 2, "response": 1, "sse": 2}[tc.name]; count != want {
				t.Fatalf("got %d complete frames, want %d", count, want)
			}
		})
	}
}

// One SSE event can hold several data lines of a single JSON value, with
// comments between them, while a blank line starts a fresh JSON context
func TestGeminiNativeSignatureMultilineSSE(t *testing.T) {
	const sig = "anthropic-thinking-v1:multiline"
	const part = `{"text":"answer","thoughtSignature":"` + sig + `","functionCall":{"name":"read_file","args":{"thoughtSignature":"` + sig + `","thought_signature":"` + sig + `"}}}`
	const reply = `{"candidates":[{"content":{"parts":[` + part + `]}}]}`
	for _, size := range []int{1, 32768} {
		for _, newline := range []string{"\n", "\r\n"} {
			t.Run(fmt.Sprintf("split=%d/crlf=%v", size, newline == "\r\n"), func(t *testing.T) {
				fresh(t)
				lines := []string{
					`event: message`,
					`data: {"candidates":[{"content":{"parts":[`,
					`: fixture comment`,
					`data: ` + part,
					`data: ]}}]}`,
					``,
					// The malformed event must not carry its path into the next one
					`data: {"candidates":[{"content":{"parts":[`,
					``,
					`data: {"thoughtSignature":"outside-part"}`,
					``,
					`data: ` + reply,
					``, ``,
				}
				body := strings.Join(lines, newline)
				tidy := &sigTidy{native: true, sse: true, by: "fixture"}
				var out []byte
				for at := 0; at < len(body); at += size {
					out = append(out, tidy.write([]byte(body[at:min(at+size, len(body))]))...)
				}
				out = append(out, tidy.flush()...)
				if strings.Count(string(out), newline) != len(lines)-1 || !strings.Contains(string(out), ": fixture comment"+newline) {
					t.Fatal("SSE line boundaries or comments changed")
				}
				count := 0
				err := readSSE(strings.NewReader(string(out)), func(event, data string) error {
					count++
					if count == 2 {
						if data != lines[6][6:] {
							t.Fatal("malformed event changed")
						}
						return nil
					}
					if count == 3 {
						if data != `{"thoughtSignature":"outside-part"}` {
							t.Fatal("signature context escaped its SSE event")
						}
						return nil
					}
					if count == 1 && event != "message" {
						t.Fatal("SSE event name changed")
					}
					var strict struct {
						Candidates []struct {
							Content struct {
								Parts []strictGeminiPart `json:"parts"`
							} `json:"content"`
						} `json:"candidates"`
					}
					if err := json.Unmarshal([]byte(data), &strict); err != nil {
						t.Fatalf("strict multiline SSE consumer rejected event %d: %v", count, err)
					}
					if len(strict.Candidates) != 1 || len(strict.Candidates[0].Content.Parts) != 1 {
						t.Fatal("multiline event lost its part")
					}
					p := strict.Candidates[0].Content.Parts[0]
					if p.Text != "answer" || gjson.GetBytes(p.FunctionCall, "args.thoughtSignature").String() != sig || gjson.GetBytes(p.FunctionCall, "args.thought_signature").String() != sig {
						t.Fatal("multiline event changed text or tool arguments")
					}
					next, _ := json.Marshal(map[string]any{"contents": []any{map[string]any{"role": "model", "parts": []strictGeminiPart{p}}}})
					if gjson.GetBytes(geminiBodySignatures(next, "fixture", true), "contents.0.parts.0.thoughtSignature").String() != sig || signerOf(sig) != "fixture" {
						t.Fatal("multiline signature lost its original bytes or owner")
					}
					if gjson.GetBytes(geminiBodySignatures(next, "other", true), "contents.0.parts.0.thoughtSignature").String() != skipSignature {
						t.Fatal("multiline signature reached another provider")
					}
					return nil
				})
				if err != nil || count != 4 {
					t.Fatalf("SSE read = %v, events = %d, want 4", err, count)
				}
			})
		}
	}
}

func TestGeminiNativeSignatureMalformedSSE(t *testing.T) {
	const prefix = `{"candidates":[{"content":{"parts":[{"text":"answer",`
	for _, token := range []string{
		`"thoughtSignat` + "\ndata: " + `ure":"anthropic-thinking-v1:opaque"`,
		`"thoughtSignature":"anthropic-` + "\ndata: " + `thinking-v1:opaque"`,
	} {
		t.Run(token, func(t *testing.T) {
			body := "data: " + prefix + token + "}]}}]}\n\n"
			tidy := &sigTidy{native: true, sse: true, by: "fixture"}
			var out []byte
			for _, b := range []byte(body) {
				out = append(out, tidy.write([]byte{b})...)
			}
			out = append(out, tidy.flush()...)
			if string(out) != body {
				t.Fatalf("malformed SSE bytes changed: got %q, want %q", out, body)
			}
			count := 0
			if err := readSSE(strings.NewReader(string(out)), func(_, data string) error {
				count++
				var strict struct {
					Candidates []struct {
						Content struct {
							Parts []strictGeminiPart `json:"parts"`
						} `json:"content"`
					} `json:"candidates"`
				}
				if json.Unmarshal([]byte(data), &strict) == nil {
					t.Fatal("malformed JSON was repaired into a client turn")
				}
				return nil
			}); err != nil || count != 1 {
				t.Fatalf("SSE read = %v, events = %d, want 1", err, count)
			}
		})
	}
}

// A bad or unfinished signature token stays the upstream's bytes; no
// fabricated complete signature or changed tool argument goes to the client
func TestGeminiNativeSignatureMalformed(t *testing.T) {
	fresh(t)
	const prefix = `{"candidates":[{"content":{"parts":[{"text":"answer","thoughtSignature":`
	for _, token := range []string{`"unfinished`, `"bad\qescape"`, `null`, `7`, `{"thoughtSignature":"nested"}`} {
		t.Run(token, func(t *testing.T) {
			body := prefix + token
			if token != `"unfinished` {
				body += `}]}}]}`
			}
			tidy := &sigTidy{native: true, by: "fixture"}
			var got []byte
			for _, b := range []byte(body) {
				got = append(got, tidy.write([]byte{b})...)
			}
			got = append(got, tidy.flush()...)
			if string(got) != body {
				t.Fatalf("malformed upstream bytes changed: got %s, want %s", got, body)
			}
		})
	}
}

package gateway

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/yetone/magpie/internal/codexsummary"
	"github.com/yetone/magpie/internal/provider"
)

func r13Shot(n int) string {
	im := image.NewRGBA(image.Rect(0, 0, 48, 48))
	x := uint32(n + 1)
	for y := range 48 {
		for xx := range 48 {
			x = x*1664525 + 1013904223
			im.SetRGBA(xx, y, color.RGBA{uint8(x), uint8(x >> 8), uint8(x >> 16), 255})
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, im)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
}

func r13Input(t *testing.T, compact bool, current int) []byte {
	t.Helper()
	var input []map[string]any
	for i := range 12 {
		input = append(input, map[string]any{"role": "user", "content": []map[string]any{{"type": "input_text", "text": fmt.Sprintf("historical screenshot %d", i)}, {"type": "input_image", "image_url": r13Shot(i)}}})
		if !compact {
			input = append(input, map[string]any{"role": "assistant", "content": []map[string]any{{"type": "output_text", "text": "seen"}}})
		}
	}
	content := []map[string]any{{"type": "input_text", "text": "current human request"}}
	for i := range current {
		content = append(content, map[string]any{"type": "input_image", "image_url": r13Shot(90 + i)})
	}
	input = append(input, map[string]any{"role": "user", "content": content})
	if compact {
		input = append(input, map[string]any{"type": "compaction", "encrypted_content": codexsummary.Encrypted("continue from the earlier screenshots")})
	}
	b, err := json.Marshal(map[string]any{"model": "r13image/m1", "input": input, "stream": false})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func r13Chat(t *testing.T, raw []byte) ([]byte, *Request) {
	t.Helper()
	normalized, _ := codexInput(raw, true)
	r, err := readResponsesFor(normalized, false, false)
	if err != nil {
		t.Fatal(err)
	}
	return buildChat(r, "m1", "example.invalid", false), r
}

func r13Save(t *testing.T, name string, b []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(t.TempDir(), name), b, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestR13ImageCapObserved(t *testing.T) {
	for _, compact := range []bool{false, true} {
		for _, current := range []int{0, 1} {
			t.Run(fmt.Sprintf("compact=%v/current=%d", compact, current), func(t *testing.T) {
				raw := r13Input(t, compact, current)
				chat, r := r13Chat(t, raw)
				out, left, ok := withoutImagesOver(provider.Chat, chat, 10)
				all := len(bodyImages(provider.Chat, chat, 0, true, imageOverCap))
				hist := len(bodyImages(provider.Chat, chat, 0, false, imageOverCap))
				t.Logf("IR messages=%d wire messages=%d images=%d history images=%d trim ok=%v left=%d output images=%d", len(r.Messages), len(gjson.GetBytes(chat, "messages").Array()), all, hist, ok, left, len(bodyImages(provider.Chat, out, 0, true, imageOverCap)))
				if compact {
					if !ok || left != 2+current || hist != 12 || len(bodyImages(provider.Chat, out, 0, true, imageOverCap)) != 10 {
						t.Fatalf("compacted history must trim old images: ok=%v left=%d history=%d output=%d", ok, left, hist, len(bodyImages(provider.Chat, out, 0, true, imageOverCap)))
					}
				} else if !ok || left != all-10 {
					t.Fatal("control must fit to ten")
				}
				if current == 1 && !bytes.Contains(out, []byte(r13Shot(90))) {
					t.Fatal("current image missing")
				}
				_, byteLeft, byteOK := withoutOldImages(provider.Chat, chat, len(chat)-4000)
				t.Logf("byte-cap ok=%v left=%d", byteOK, byteLeft)
				if compact && (!byteOK || byteLeft < 1) {
					t.Fatal("compacted history must trim old images under the byte cap")
				}
				if !compact && (!byteOK || byteLeft < 1) {
					t.Fatal("byte-cap control must trim history")
				}
				prefix := fmt.Sprintf("fixture-compact-%v-current-%d", compact, current)
				r13Save(t, prefix+"-responses.json", raw)
				r13Save(t, prefix+"-chat.json", chat)
			})
		}
	}
}

func TestR13ToolCarrierObserved(t *testing.T) {
	r := &Request{Messages: []Message{
		{Role: "user", Parts: []Part{{Kind: Text, Text: "current human"}, {Kind: Image, URL: r13Shot(90)}}},
		{Role: "assistant", Parts: []Part{{Kind: ToolCall, ID: "c1", Name: "screen", Args: json.RawMessage(`{}`)}}},
		{Role: "user", Parts: []Part{{Kind: ToolResult, CallID: "c1", Text: "tool screenshots"}}},
	}}
	for i := range 10 {
		r.Messages[2].Parts[0].Images = append(r.Messages[2].Parts[0].Images, Part{Kind: Image, URL: r13Shot(i)})
	}
	b := buildChat(r, "m1", "example.invalid", false)
	out, left, ok := withoutImagesOver(provider.Chat, b, 10)
	t.Logf("trailing tool carrier: trim ok=%v left=%d current human retained=%v", ok, left, bytes.Contains(out, []byte(r13Shot(90))))
	if !ok || left != 1 || !bytes.Contains(out, []byte(r13Shot(90))) || bytes.Contains(out, []byte(r13Shot(0))) {
		t.Fatal("expected current human image to survive while the oldest tool carrier image is trimmed")
	}
}

func TestR13ImageCapServerObserved(t *testing.T) {
	fresh(t)
	var calls, over atomic.Int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		calls.Add(1)
		if len(bodyImages(provider.Chat, b, 0, true, imageOverCap)) > 10 {
			over.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			io.WriteString(w, `{"error":{"message":"Coarena: A request may carry at most 10 images."}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, sse(`data: {"id":"c1","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"content":"ok"}}]}`, `data: {"id":"c1","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`, `data: [DONE]`))
	}))
	t.Cleanup(up.Close)
	if err := provider.Save(provider.Provider{ID: "r13image", Name: "r13image", Key: "fixture-only", Chat: up.URL + "/v1", Models: []string{"m1"}, MaxImages: map[string]int{"*": 10}}); err != nil {
		t.Fatal(err)
	}
	s := New()
	for _, compact := range []bool{false, true, true} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/v1/responses", bytes.NewReader(r13Input(t, compact, 1)))
		req.Header.Set("Content-Type", "application/json")
		s.Handler().ServeHTTP(rec, req)
		t.Logf("compact=%v status=%d calls=%d over-cap uploads=%d response=%s", compact, rec.Code, calls.Load(), over.Load(), strings.TrimSpace(rec.Body.String()))
		if !compact && rec.Code != 200 {
			t.Fatal("normal history must succeed")
		}
		if compact && rec.Code != 200 {
			t.Fatal("compacted history must be fitted before the vendor request")
		}
	}
	if over.Load() != 0 {
		t.Fatalf("vendor must never receive an over-cap request: %d", over.Load())
	}
}

func TestR13ImageCapDesired(t *testing.T) {
	b, _ := r13Chat(t, r13Input(t, true, 1))
	out, left, ok := withoutImagesOver(provider.Chat, b, 10)
	if !ok || left != 3 || len(bodyImages(provider.Chat, out, 0, true, imageOverCap)) != 10 || !bytes.Contains(out, []byte(r13Shot(90))) {
		t.Fatalf("compacted history must fit ten while protecting current human image: ok=%v left=%d images=%d", ok, left, len(bodyImages(provider.Chat, out, 0, true, imageOverCap)))
	}
}

func TestR13InformationLossObserved(t *testing.T) {
	raw := r13Input(t, true, 1)
	normalized, _ := codexInput(raw, true)
	var q map[string]json.RawMessage
	if err := json.Unmarshal(normalized, &q); err != nil {
		t.Fatal(err)
	}
	var items []map[string]any
	if err := json.Unmarshal(q["input"], &items); err != nil {
		t.Fatal(err)
	}
	var joined []any
	for _, item := range items {
		if item["role"] != "user" {
			t.Fatal("fixture must consist of users after compaction expansion")
		}
		joined = append(joined, item["content"].([]any)...)
	}
	q["input"], _ = json.Marshal([]map[string]any{{"role": "user", "content": joined}})
	singleRaw, _ := json.Marshal(q)
	compactChat, _ := r13Chat(t, raw)
	singleChat, _ := r13Chat(t, singleRaw)
	if bytes.Equal(compactChat, singleChat) {
		t.Fatal("source boundaries must remain visible to image-cap accounting")
	}
	r13Save(t, "fixture-single-human-13-responses.json", singleRaw)
	r13Save(t, "fixture-single-human-13-chat.json", singleChat)
	t.Logf("compacted history preserves source boundaries versus one merged user with 13 images (%d bytes)", len(singleChat))
}

package gateway

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestJSONTextStatsMatchDecodedText(t *testing.T) {
	values := []string{
		"",
		"plain ASCII",
		"quotes \" slashes /\\ controls \b\f\n\r\t",
		"汉字 and emoji 😀",
		strings.Repeat("four bytes nearly a token ", 40),
	}
	for _, want := range values {
		raw, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		tokens, size, text := jsonTextStats(raw, false)
		if tokens != tokensOf(want) || size != len(want) || text != "" {
			t.Errorf("%q: got tokens %d size %d text %q", want, tokens, size, text)
		}
		tokens, size, text = jsonTextStats(raw, true)
		if tokens != tokensOf(want) || size != len(want) || text != want {
			t.Errorf("%q kept: got tokens %d size %d text %q", want, tokens, size, text)
		}
	}
	for _, raw := range [][]byte{
		[]byte(`"\uD83D\uDE00"`),
		[]byte(`"\uD83D"`),
		[]byte(`"\uDE00"`),
		[]byte{'"', 'a', 0xff, 'b', '"'},
	} {
		var want string
		if err := json.Unmarshal(raw, &want); err != nil {
			t.Fatal(err)
		}
		tokens, size, text := jsonTextStats(raw, false)
		if tokens != tokensOf(want) || size != len(want) || text != "" {
			t.Errorf("%s: got tokens %d size %d text %q", raw, tokens, size, text)
		}
	}
	if tokens, size, ok := jsonTextSize([]byte(`"\q"`)); ok || tokens != 0 || size != 0 {
		t.Fatalf("invalid escape read as %d %d %v", tokens, size, ok)
	}
}

func TestPromptOfSizeOnlyMatchesKeptPieces(t *testing.T) {
	sealed := strings.Repeat("A", 5000)
	cases := []struct {
		name string
		from provider.Protocol
		body string
	}{
		{
			name: "Anthropic",
			from: provider.Anthropic,
			body: `{"model":"m","system":{"type":"text","text":"system\n汉字"},
				"messages":[
					{"role":"user","content":[{"type":"text","text":"read it"}]},
					{"role":"assistant","content":[
						{"type":"thinking","thinking":"think\n😀"},
						{"type":"redacted_thinking","data":"` + sealed + `"},
						{"type":"text","text":"one\ntwo"},
						{"type":"tool_use","id":"c1","name":"Read","input":{"file_path":"a.go"}}]},
					{"role":"user","content":[{"type":"tool_result","tool_use_id":"c1","content":[
						{"type":"text","text":"first\n"},{"type":"text","text":"second"}]}]}]}`,
		},
		{
			name: "Responses",
			from: provider.Responses,
			body: `{"model":"m","input":[
				{"type":"message","role":"user","content":[{"type":"input_text","text":"read it"}]},
				{"type":"reasoning","summary":[{"type":"summary_text","text":"think\n😀"}],"encrypted_content":"` + sealed + `"},
				{"type":"message","role":"assistant","content":[{"type":"output_text","text":"one"},{"type":"output_text","text":"two"}]},
				{"type":"function_call","call_id":"c1","name":"exec_command","arguments":"{\"cmd\":\"cat a.go b.go\"}"},
				{"type":"function_call_output","call_id":"c1","output":"first\nsecond"}]}`,
		},
		{
			name: "Chat",
			from: provider.Chat,
			body: `{"model":"m","messages":[
				{"role":"system","content":"system\n汉字"},
				{"role":"user","content":"read it"},
				{"role":"assistant","reasoning_content":"think\n😀","content":[{"type":"text","text":"one"},{"type":"text","text":"two"}],
					"tool_calls":[{"id":"c1","type":"function","function":{"name":"exec_command","arguments":"{\"cmd\":\"cat a.go b.go\"}"}}]},
				{"role":"tool","tool_call_id":"c1","content":[{"type":"text","text":"first\n"},{"type":"text","text":"second"}]}]}`,
		},
		{
			name: "Gemini",
			from: provider.Gemini,
			body: `{"systemInstruction":{"parts":[{"text":"system\n汉字"}]},"contents":[
				{"role":"user","parts":[{"text":"read it"}]},
				{"role":"model","parts":[
					{"text":"think\n😀","thought":true},
					{"text":"one\ntwo"},
					{"functionCall":{"id":"c1","name":"read_file","args":{"path":"a.go"}}}]},
				{"role":"user","parts":[{"functionResponse":{"id":"c1","name":"read_file","response":{"text":"first\nsecond"}}}]}]}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			body := []byte(c.body)
			sizeOnly := promptOf(c.from, body)
			kept, ok := promptPieces(c.from, body)
			if sizeOnly == nil || !ok {
				t.Fatal("prompt wasn't read")
			}
			if want := kept.prompt(); !reflect.DeepEqual(sizeOnly, want) {
				t.Fatalf("size-only prompt differs:\n got %#v\nwant %#v", sizeOnly, want)
			}
		})
	}
}

func TestCallOfScansWithoutChangingReads(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"x", `{}`},
		{"exec_command", `{"command":"cat a.go b.go"}`},
		{"exec_command", `{"cmd":"head -n 20 a.go"}`},
		{"exec_command", `{"command":["cat","a.go","b.go"]}`},
		{"Read", `{"path":"b.go","file_path":"a.go"}`},
		{"Read", `{"file_path":"","path":"b.go"}`},
		{"exec_command", `{"command":"cat a.go","command":"cat b.go"}`},
		{"exec_command", `{"comm\u0061nd":"cat a.go"}`},
		{"exec_command", `{"a":1,"b":2,"c":3,"d":4,"e":5,"f":6,"g":7,"h":8,"i":9,"j":10,"k":11,"l":12,"m":13,"n":14,"o":15,"p":16,"q":17,"command":"cat a.go"}`},
		{"exec", `text(await tools.exec_command({cmd:"cat x.go"}))`},
	}
	for _, c := range cases {
		input := []byte(c.input)
		got := callOf(c.name, input)
		want := callOfReference(c.name, input)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s %s: got %+v, want %+v", c.name, c.input, got, want)
		}
	}
}

func TestCallOfObjectDoesNotDecodeAMap(t *testing.T) {
	input := []byte(`{"unrelated":"value"}`)
	allocs := testing.AllocsPerRun(100, func() {
		callOf("x", input)
	})
	reference := testing.AllocsPerRun(100, func() {
		callOfReference("x", input)
	})
	if allocs > 1 || allocs >= reference {
		t.Fatalf("scanned object allocated %.1f times per call, map decode %.1f", allocs, reference)
	}
}

func callOfReference(name string, input []byte) toolCall {
	c := toolCall{name: name}
	var args map[string]json.RawMessage
	_ = decodeJSONView(input, &args)
	str := func(k string) string {
		var s string
		if decodeJSONView(args[k], &s) == nil {
			return s
		}
		return ""
	}
	if readTools[name] {
		for _, k := range pathKeys {
			if s := str(k); s != "" {
				c.files = []string{s}
				return c
			}
		}
	}
	cmd := str("command")
	if cmd == "" {
		cmd = str("cmd")
	}
	if cmd == "" {
		var argv []string
		if decodeJSONView(args["command"], &argv) == nil {
			cmd = strings.Join(argv, " ")
		}
	}
	if cmd == "" && args == nil {
		s := string(input)
		if m := toolOfJS.FindStringSubmatch(s); m != nil {
			c.name = m[1]
		}
		if m := cmdOfExec.FindStringSubmatch(s); m != nil {
			cmd, _ = strconv.Unquote(`"` + m[1] + `"`)
		}
	}
	if cmd != "" {
		c.files = filesOfCommand(cmd)
	}
	return c
}

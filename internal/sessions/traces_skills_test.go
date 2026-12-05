package sessions

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func TestCodexSkillTraceReads(t *testing.T) {
	for _, tc := range []struct {
		name, tool, arguments, output string
		loads                         int
	}{
		{"shell", "shell", `{"command":["cat","/a/skills/pdf/SKILL.md"]}`, `"skill body"`, 1},
		{"code mode", "exec", `const r = await tools.exec_command({cmd:"cat /a/skills/pdf/SKILL.md /a/skills/docx/SKILL.md"}); text(r.output)`, `"Process exited with code 0\nFinal output:\nskill bodies"`, 2},
		{"patch", "apply_patch", "*** Begin Patch\n*** Add File: /a/skills/pdf/SKILL.md\n+body\n*** End Patch", `"success"`, 0},
		{"redirect", "exec_command", `{"cmd":"cat > /a/skills/pdf/SKILL.md"}`, `"success"`, 0},
		{"failed structured", "exec_command", `{"cmd":"cat /a/skills/pdf/SKILL.md"}`, `{"output":"missing","metadata":{"exit_code":1}}`, 0},
		{"failed tool", "exec_command", `{"cmd":"cat /a/skills/pdf/SKILL.md"}`, `{"is_error":true,"content":"denied"}`, 0},
		{"running", "exec_command", `{"cmd":"cat /a/skills/pdf/SKILL.md"}`, `"Process running with session ID 123"`, 0},
		{"empty", "exec_command", `{"cmd":"cat /a/skills/pdf/SKILL.md"}`, `""`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := traceTestCursor("codex")
			at := time.Now().UTC()
			traceLine(t, c, at, "session_meta", map[string]any{"id": "session"}, false)
			traceLine(t, c, at, "turn_context", map[string]any{"turn_id": "turn"}, false)
			typ := "function_call"
			if tc.tool == "exec" || tc.tool == "apply_patch" {
				typ = "custom_tool_call"
			}
			traceLine(t, c, at, "response_item", map[string]any{"type": typ, "call_id": "call", "name": tc.tool, "arguments": tc.arguments, "input": tc.arguments}, false)
			spans := traceLine(t, c, at.Add(time.Second), "response_item", map[string]any{"type": typ + "_output", "call_id": "call", "output": json.RawMessage(tc.output)}, false)
			loads := 0
			ids := map[string]bool{}
			for _, span := range spans {
				if ids[span.ID] || span.Parent == span.ID {
					t.Fatal("skill loads have duplicate IDs or cyclic ancestry")
				}
				ids[span.ID] = true
				if span.Input != "" || span.Output != "" {
					t.Fatal("disabled bodies retained by skill parser")
				}
				if span.Name == "loadSkill" {
					loads++
				}
			}
			if loads != tc.loads {
				t.Fatalf("compatible skill loads = %d, want %d", loads, tc.loads)
			}
		})
	}
}

func TestCodexNativeSkillTraceRead(t *testing.T) {
	for _, exit := range []int{0, 1} {
		c := traceTestCursor("codex")
		at := time.Now().UTC()
		traceLine(t, c, at, "session_meta", map[string]any{"id": "session"}, false)
		traceLine(t, c, at, "turn_context", map[string]any{"turn_id": "turn"}, false)
		spans := traceLine(t, c, at, "event_msg", map[string]any{"type": "item_completed", "item": map[string]any{"type": "CommandExecution", "id": "native", "command": "cat /a/skills/pdf/SKILL.md", "exit_code": exit, "aggregated_output": "PRIVATE body"}}, false)
		if len(spans) != 1 || (spans[0].Name == "loadSkill") != (exit == 0) {
			t.Fatalf("exit %d: %+v", exit, spans)
		}
	}
}

func TestPiSkillTracePromptAndRead(t *testing.T) {
	c := traceTestCursor("pi")
	spans := clientTraceFeed(t, c, false,
		`{"type":"session","id":"session","timestamp":"2026-12-05T00:00:00Z"}`,
		`{"type":"message","id":"user","timestamp":"2026-12-05T00:00:01Z","message":{"role":"user","content":"<skill name=\"pdf-tools\" location=\"/a/skills/pdf-tools/SKILL.md\">PRIVATE body</skill>"}}`,
		`{"type":"message","id":"assistant","timestamp":"2026-12-05T00:00:02Z","message":{"role":"assistant","model":"model","content":[{"type":"toolCall","id":"read","name":"read","arguments":{"path":"/a/skills/pdf-tools/SKILL.md"}}]}}`,
		`{"type":"message","id":"result","timestamp":"2026-12-05T00:00:03Z","message":{"role":"toolResult","toolCallId":"read","content":[{"type":"text","text":"PRIVATE body"}]}}`,
		`{"type":"message","id":"final","timestamp":"2026-12-05T00:00:04Z","message":{"role":"assistant","model":"model","content":[{"type":"text","text":"done"}]}}`,
	)
	models, loads := 0, 0
	for _, s := range spans {
		if s.Name == "loadSkill" {
			loads++
			if s.OriginalTool != "read" || s.SkillName != "pdf-tools" {
				t.Fatalf("skill load identity lost: %+v", s)
			}
		}
		if s.Kind != "generation" {
			continue
		}
		models++
		b, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		if len(s.SkillsAvailable) != 1 || s.SkillsAvailable[0].Name != "pdf-tools" || strings.Contains(string(b), "PRIVATE") {
			t.Fatalf("prompt skill unavailable or counted twice: %s", b)
		}
	}
	if models != 2 || loads != 1 {
		t.Fatalf("models = %d, loads = %d", models, loads)
	}
}

func TestCodexSkillTraceManifest(t *testing.T) {
	data, err := os.ReadFile("testdata/carry/codex-tools.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	c := traceTestCursor("codex")
	for _, line := range strings.Split(string(data), "\n")[:6] {
		c.line([]byte(line), false)
	}
	at := time.Now().UTC()
	traceLine(t, c, at, "turn_context", map[string]any{"turn_id": "manifest", "model": "model"}, false)
	spans := traceLine(t, c, at, "token_usage_record", map[string]any{"response_id": "response"}, false)
	if len(spans) != 1 {
		t.Fatalf("model response missing: %+v", spans)
	}
	b, _ := json.Marshal(spans[0])
	if len(spans[0].SkillsAvailable) != 4 || spans[0].SkillsAvailable[0].Name != "imagegen" {
		t.Fatalf("recorded Codex manifest unavailable: %s", b)
	}
}

func TestCodexSkillTraceTurnOrdering(t *testing.T) {
	c := traceTestCursor("codex")
	at := time.Now().UTC()
	feed := func(typ string, p map[string]any) []TraceSpan {
		at = at.Add(time.Millisecond)
		return traceLine(t, c, at, typ, p, false)
	}
	manifest := func(name string) {
		feed("response_item", map[string]any{"type": "message", "role": "developer", "content": []any{map[string]string{"type": "input_text", "text": "### Available skills\n- " + name + ": description (file: /skills/" + name + "/SKILL.md)"}}})
	}
	feed("session_meta", map[string]any{"id": "session"})
	// Real Codex rollouts record the manifest before their first turn_context
	manifest("first")
	feed("turn_context", map[string]any{"turn_id": "one"})
	first := feed("token_usage_record", map[string]any{"response_id": "first"})[0]
	if len(first.SkillsAvailable) != 1 || first.SkillsAvailable[0].Name != "first" {
		t.Fatalf("manifest before turn lost: %+v", first.SkillsAvailable)
	}
	manifest("second")
	feed("turn_context", map[string]any{"turn_id": "one"})
	second := feed("token_usage_record", map[string]any{"response_id": "second"})[0]
	if len(second.SkillsAvailable) != 1 || second.SkillsAvailable[0].Name != "second" {
		t.Fatalf("repeated context reset or merged the new manifest: %+v", second.SkillsAvailable)
	}
	if len(first.SkillsAvailable) != 1 || first.SkillsAvailable[0].Name != "first" {
		t.Fatal("later context mutated an earlier generation")
	}
	feed("event_msg", map[string]any{"type": "task_complete"})
	feed("turn_context", map[string]any{"turn_id": "two"})
	third := feed("token_usage_record", map[string]any{"response_id": "third"})[0]
	if len(third.SkillsAvailable) != 1 || third.SkillsAvailable[0].Name != "second" {
		t.Fatalf("known manifest lost across turns: %+v", third.SkillsAvailable)
	}
}

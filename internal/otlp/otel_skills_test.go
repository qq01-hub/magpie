package otlp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/sessions"
	"github.com/yetone/magpie/internal/settings"
	"github.com/yetone/magpie/internal/testenv"
)

func TestSessionSkillsLangfuseWire(t *testing.T) {
	for _, agent := range []string{"codex", "pi", "omp"} {
		for _, bodies := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/bodies=%t", agent, bodies), func(t *testing.T) {
				spans := skillSessionSpans(t, agent, bodies)
				e := newOTelExporter()
				defer e.cancel()
				wire, err := json.Marshal(e.traces(sessionItems(settings.OTel{Bodies: bodies}, spans...)))
				if err != nil {
					t.Fatal(err)
				}
				if !bodies && strings.Contains(string(wire), "PRIVATE") {
					t.Fatal("skill metadata exported private bodies")
				}
				if !bodies {
					for _, private := range []string{"C:/skills/", `C:\\skills\\`, "skill://", "Get-Content", "SKILL.md", "description"} {
						if strings.Contains(string(wire), private) {
							t.Fatalf("disabled bodies exported %q", private)
						}
					}
				}
				var envelope struct {
					ResourceSpans []struct {
						ScopeSpans []struct {
							Spans []struct {
								Name       string
								Attributes []otelAttribute
							}
						}
					}
				}
				if err := json.Unmarshal(wire, &envelope); err != nil {
					t.Fatal(err)
				}
				models, loads := 0, 0
				for _, resource := range envelope.ResourceSpans {
					for _, scope := range resource.ScopeSpans {
						for _, span := range scope.Spans {
							a := map[string]map[string]any{}
							for _, attr := range span.Attributes {
								a[attr.Key] = attr.Value
							}
							catalog := a["langfuse.observation.skills_available"]
							switch a["langfuse.observation.type"]["stringValue"] {
							case "generation":
								models++
								if models == 1 && agent != "codex" {
									if catalog != nil {
										t.Fatal("future read invented availability for an earlier model call")
									}
									continue
								}
							case "tool":
								if span.Name != "loadSkill" {
									if catalog != nil {
										t.Fatal("failed or empty tool result recorded as a skill load")
									}
									if !bodies && (a["langfuse.observation.input"] != nil || a["langfuse.observation.output"] != nil) {
										t.Fatal("ordinary tool bodies exported with bodies disabled")
									}
									continue
								}
								loads++
								original := "read"
								if agent == "codex" {
									original = "exec_command"
								}
								if a["magpie.tool.name"]["stringValue"] != original || a["langfuse.observation.input"]["stringValue"] != `{"name":"pdf-tools"}` || a["langfuse.observation.output"]["stringValue"] == nil {
									t.Fatalf("incompatible skill load: %+v", span)
								}
								if !bodies && a["langfuse.observation.output"]["stringValue"] != "true" {
									t.Fatal("skill body exported instead of success metadata")
								}
							default:
								if catalog != nil {
									t.Fatal("skill catalog attached to interaction root")
								}
								continue
							}
							var got []map[string]any
							text, ok := catalog["stringValue"].(string)
							if !ok || len(catalog) != 1 || json.Unmarshal([]byte(text), &got) != nil {
								t.Fatalf("missing JSON-string skills_available on %s", span.Name)
							}
							want := []map[string]any{{"name": "pdf-tools"}}
							if agent == "codex" {
								want = append(want, map[string]any{"name": "available-only"})
							}
							if !reflect.DeepEqual(got, want) {
								t.Fatalf("available skills = %#v, want %#v", got, want)
							}
						}
					}
				}
				if models != 2 || loads != 1 {
					t.Fatalf("models = %d, compatible skill loads = %d", models, loads)
				}
			})
		}
	}
}

func skillSessionSpans(t *testing.T, agent string, bodies bool) []sessions.TraceSpan {
	t.Helper()
	root := t.TempDir()
	testenv.SetHome(t, root)
	t.Setenv("CODEX_HOME", filepath.Join(root, "codex"))
	t.Setenv("PI_CODING_AGENT_DIR", filepath.Join(root, "pi"))
	t.Setenv("PI_CODING_AGENT_SESSION_DIR", "")
	const session = "019d186b-a100-7aaa-8bbb-cccdddeeefff"
	at := time.Now().UTC()
	var data []byte
	appendLine := func(o map[string]any) {
		o["timestamp"] = at
		at = at.Add(time.Millisecond)
		b, err := json.Marshal(o)
		if err != nil {
			t.Fatal(err)
		}
		data = append(data, append(b, '\n')...)
	}
	codex := func(typ string, p map[string]any) { appendLine(map[string]any{"type": typ, "payload": p}) }
	pi := func(id, role string, content any, extra map[string]any) {
		m := map[string]any{"role": role, "content": content, "model": "model"}
		for k, v := range extra {
			m[k] = v
		}
		appendLine(map[string]any{"type": "message", "id": id, "message": m})
	}
	if agent == "codex" {
		codex("session_meta", map[string]any{"id": session})
		codex("turn_context", map[string]any{"turn_id": "turn", "model": "model"})
		codex("response_item", map[string]any{"type": "message", "role": "developer", "content": []any{map[string]string{"type": "input_text", "text": "### Available skills\n- pdf-tools: PRIVATE description (file: C:/skills/pdf-tools/SKILL.md)\n- available-only: PRIVATE description (file: r0/available-only/SKILL.md)\n### How to use skills\n- unrelated: PRIVATE (file: r0/unrelated/SKILL.md)"}}})
		codex("token_usage_record", map[string]any{"response_id": "before"})
		for _, tool := range []struct {
			id, skill string
			output    any
		}{
			{"success", "pdf-tools", "Process exited with code 0\nFinal output:\nPRIVATE skill body"},
			{"failed", "missing", "Process exited with code 1\nFinal output:\nPRIVATE error"},
			{"empty", "empty", nil},
		} {
			arguments, _ := json.Marshal(map[string]string{"cmd": `Get-Content 'C:\skills\` + tool.skill + `\SKILL.md'`})
			codex("response_item", map[string]any{"type": "function_call", "call_id": tool.id, "name": "exec_command", "arguments": string(arguments)})
			codex("response_item", map[string]any{"type": "function_call_output", "call_id": tool.id, "output": tool.output})
		}
		codex("token_usage_record", map[string]any{"response_id": "after"})
		codex("event_msg", map[string]any{"type": "task_complete"})
	} else {
		appendLine(map[string]any{"type": "session", "id": session})
		pi("user", "user", "PRIVATE question", nil)
		calls := []any{}
		for _, name := range []string{"pdf-tools", "missing", "empty"} {
			path := `C:\skills\` + name + `\SKILL.md`
			if agent == "omp" {
				path = "skill://" + name + "/SKILL.md"
			}
			calls = append(calls, map[string]any{"type": "toolCall", "id": name, "name": "read", "arguments": map[string]string{"path": path}})
		}
		pi("before", "assistant", calls, map[string]any{"stopReason": "toolUse"})
		pi("success", "toolResult", []any{map[string]string{"type": "text", "text": "PRIVATE skill body"}}, map[string]any{"toolCallId": "pdf-tools"})
		pi("failed", "toolResult", "PRIVATE error", map[string]any{"toolCallId": "missing", "isError": true})
		pi("empty", "toolResult", nil, map[string]any{"toolCallId": "empty"})
		pi("after", "assistant", "PRIVATE answer", map[string]any{"stopReason": "stop"})
	}
	path := filepath.Join(root, "pi", "sessions", "work", "2026-12-05T00-00-00-000Z_"+session+".jsonl")
	if agent == "codex" {
		path = filepath.Join(root, "codex", "sessions", "2026", "12", "05", "rollout-2026-12-05T00-00-00-"+session+".jsonl")
	} else if agent == "omp" {
		path = filepath.Join(sessions.OmpDir(), "sessions", "work", "2026-12-05T00-00-00-000Z_"+session+".jsonl")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return sessions.NewTraceReader(at.Add(-time.Second)).Poll(bodies)
}

func TestSessionSkillsVersionAndEmptyWire(t *testing.T) {
	for _, tc := range []struct{ skills, want string }{
		{`[{"name":"pdf-tools","version":2},{"name":"local"}]`, `[{"name":"pdf-tools","version":2},{"name":"local"}]`},
		{`[{"name":"unversioned","version":0}]`, `[{"name":"unversioned"}]`},
		{`[]`, ""},
	} {
		s := sessions.TraceSpan{Kind: "generation"}
		if err := json.Unmarshal([]byte(tc.skills), &s.SkillsAvailable); err != nil {
			t.Fatal(err)
		}
		s.Start, s.End = time.Now(), time.Now()
		e := newOTelExporter()
		wire, _ := json.Marshal(e.traces(sessionItems(settings.OTel{}, s)))
		e.cancel()
		var value string
		var walk func(any)
		walk = func(v any) {
			switch v := v.(type) {
			case map[string]any:
				if v["key"] == "langfuse.observation.skills_available" {
					value, _ = v["value"].(map[string]any)["stringValue"].(string)
				}
				for _, child := range v {
					walk(child)
				}
			case []any:
				for _, child := range v {
					walk(child)
				}
			}
		}
		var decoded any
		json.Unmarshal(wire, &decoded)
		walk(decoded)
		if value != tc.want {
			t.Fatalf("skills_available = %q, want %q", value, tc.want)
		}
	}
}

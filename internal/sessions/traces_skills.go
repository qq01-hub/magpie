package sessions

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/tidwall/gjson"
)

// TraceSkill names a skill observed in the agent's context
// Version is a Langfuse version only when the source supplies one
type TraceSkill struct {
	Name    string `json:"name"`
	Version int    `json:"version,omitempty"`
}

// traceSkillManifest reads Codex's recorded catalog, keeping names only
// The boolean distinguishes an empty catalog from an unrelated message
func traceSkillManifest(text string) ([]TraceSkill, bool) {
	var skills []TraceSkill
	listed, found := false, false
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			listed = strings.TrimSpace(strings.TrimLeft(line, "#")) == "Available skills"
			found = found || listed
			continue
		}
		if !listed || !strings.HasSuffix(line, "/SKILL.md)") && !strings.HasSuffix(line, `\SKILL.md)`) || !strings.Contains(line, "(file: ") {
			continue
		}
		entry, ok := strings.CutPrefix(line, "- ")
		if !ok {
			continue
		}
		name, _, ok := strings.Cut(entry, ": ")
		if ok {
			addTraceSkill(&skills, name)
		}
	}
	return skills, found
}

func addTraceSkill(skills *[]TraceSkill, name string) {
	if name == "" || utf8.RuneCountInString(name) > 128 || slices.ContainsFunc(*skills, func(skill TraceSkill) bool { return skill.Name == name }) {
		return
	}
	*skills = append(*skills, TraceSkill{Name: strings.Clone(name)})
}

// loadedSkills normalizes only confirmed reads using the existing agent parsers
// Batch reads keep deterministic sibling IDs and the original tool name
func (c *traceCursor) loadedSkills(s TraceSpan, output json.RawMessage) []TraceSpan {
	if len(s.skillReads) == 0 || s.Error {
		return []TraceSpan{s}
	}
	value := gjson.ParseBytes(output)
	text := resultText(output)
	if value.IsObject() && value.Get("output").Exists() {
		text = value.Get("output").String()
	}
	failed := value.Get("is_error").Bool() || value.Get("isError").Bool() || value.Get("error").Exists()
	for _, key := range []string{"exit_code", "metadata.exit_code"} {
		if code := value.Get(key); code.Exists() && code.Type == gjson.Number && code.Int() != 0 {
			failed = true
		}
	}
	header, body, wrapped := strings.Cut(text, "\nFinal output:\n")
	for line := range strings.SplitSeq(header, "\n") {
		if code, ok := strings.CutPrefix(strings.TrimSpace(line), "Process exited with code "); ok {
			n, err := strconv.Atoi(strings.TrimSpace(code))
			failed = failed || err != nil || n != 0
		}
	}
	if failed {
		s.Error = true
		return []TraceSpan{s}
	}
	if !value.Exists() || strings.TrimSpace(text) == "" || text == "null" || text == "[]" || strings.Contains(header, "Process running with session ID ") || wrapped && strings.TrimSpace(body) == "" {
		return []TraceSpan{s}
	}
	t := c.turns[s.Turn]
	if t == nil {
		return []TraceSpan{s}
	}
	for _, name := range s.skillReads {
		addTraceSkill(&c.skills, name)
		addTraceSkill(&t.skills, name)
	}
	var spans []TraceSpan
	for i, name := range s.skillReads {
		load := s
		load.OriginalTool, load.SkillName, load.Name = s.Name, name, "loadSkill"
		load.SkillsAvailable = slices.Clone(t.skills)
		load.skillReads = nil
		if i > 0 {
			load.ID = traceSpanID(s.ID, "skill", name)
		}
		spans = append(spans, load)
	}
	return spans
}

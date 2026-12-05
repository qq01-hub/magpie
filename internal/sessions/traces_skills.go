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
// Aggregate output cannot confirm which files in a batch supplied skill bodies
func (c *traceCursor) loadedSkills(s TraceSpan, output json.RawMessage) []TraceSpan {
	if len(s.skillReads) == 0 || s.Error {
		return []TraceSpan{s}
	}
	value := gjson.ParseBytes(output)
	text := resultText(output)
	if value.IsObject() {
		text = ""
		for _, key := range []string{"output", "content"} {
			if content := value.Get(key); content.Exists() {
				text = resultText(json.RawMessage(content.Raw))
				break
			}
		}
	}
	failed := value.Get("is_error").Bool() || value.Get("isError").Bool() || value.Get("error").Exists()
	completed, pending := false, false
	for _, key := range []string{"exit_code", "metadata.exit_code"} {
		if code := value.Get(key); code.Exists() {
			n, err := strconv.Atoi(code.String())
			pending = pending || err != nil
			completed = completed || err == nil
			failed = failed || err == nil && n != 0
		}
	}
	for _, key := range []string{"session_id", "metadata.session_id"} {
		pending = pending || value.Get(key).Exists() && !completed
	}
	header, body, wrapped := strings.Cut(text, "\nFinal output:\n")
	if !wrapped {
		header, body, wrapped = strings.Cut(text, "\nOutput:\n")
	}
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
	if pending || len(s.skillReads) != 1 || !value.Exists() || strings.TrimSpace(text) == "" || text == "null" || text == "[]" || strings.Contains(header, "Process running with session ID ") || wrapped && strings.TrimSpace(body) == "" {
		return []TraceSpan{s}
	}
	t := c.turns[s.Turn]
	if t == nil {
		return []TraceSpan{s}
	}
	name := s.skillReads[0]
	addTraceSkill(&c.skills, name)
	addTraceSkill(&t.skills, name)
	s.OriginalTool, s.SkillName, s.Name = s.Name, name, "loadSkill"
	s.SkillsAvailable = slices.Clone(t.skills)
	s.skillReads = nil
	return []TraceSpan{s}
}

package sessions

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func edgeSession(t *testing.T, turns int, filler int) (Session, []string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "edges.jsonl")
	var lines []string
	var want []string
	for i := range turns {
		ask := fmt.Sprintf("ask %d", i)
		answer := fmt.Sprintf("answer %d", i)
		if i == turns-1 {
			answer = "LAST-ANSWER"
		}
		if filler > 0 {
			answer += " " + strings.Repeat("x", filler)
		}
		lines = append(lines,
			claudeUser(i*2, fmt.Sprintf("%q", ask)),
			claudeBlocks(fmt.Sprintf("m%d", i), i*2+1, fmt.Sprintf(`{"type":"text","text":%q}`, answer)),
		)
		want = append(want, ask, answer)
	}
	writeLines(t, file, lines...)
	return Session{Agent: "claude", ID: "edges", Path: file}, want
}

// A long session's first read keeps both ends and names the part range in
// between. Expanding that range puts every part back once, in file order.
func TestTranscriptEndsKeepsBothEndsWithoutOverlap(t *testing.T) {
	const turns = 10
	s, want := edgeSession(t, turns, 0)
	got, err := TranscriptEnds(s)
	if err != nil {
		t.Fatal(err)
	}
	if got.Gap == nil {
		t.Fatal("ten turns were read without a middle")
	}
	if got.Gap.To <= got.Gap.From {
		t.Fatalf("middle from %d to %d overlaps", got.Gap.From, got.Gap.To)
	}
	if got.Turns != turns || !got.Cut {
		t.Fatalf("turns %d, cut %v; want %d, true", got.Turns, got.Cut, turns)
	}
	if len(got.Parts) == 0 || got.Parts[0].Text != "ask 0" || got.Parts[len(got.Parts)-1].Text != "LAST-ANSWER" {
		t.Fatalf("ends are %.20q ... %.20q", got.Parts[0].Text, got.Parts[len(got.Parts)-1].Text)
	}

	middle, err := TranscriptBetween(s, got.Gap.From, got.Gap.To)
	if err != nil {
		t.Fatal(err)
	}
	if middle.Cut {
		t.Fatal("the middle of this test session was cut")
	}
	all := append(append(append([]Part{}, got.Parts[:got.Gap.From]...), middle.Parts...), got.Parts[got.Gap.From:]...)
	if len(all) != len(want) {
		t.Fatalf("%d parts after expansion, want %d", len(all), len(want))
	}
	for i, p := range all {
		if p.Text != want[i] {
			t.Fatalf("part %d is %.20q, want %.20q", i, p.Text, want[i])
		}
	}
}

// The first read already has the real last reply, even when the file is
// past transcriptMax and the old sheet showed only its first part.
func TestTranscriptEndsKeepsTheLastReplyPastTheCut(t *testing.T) {
	s, _ := edgeSession(t, transcriptMax/7000+40, 7000)
	first, err := TranscriptOf(s)
	if err != nil {
		t.Fatal(err)
	}
	if !first.Cut || slicesContainPrefix(first.Parts, "LAST-ANSWER") {
		t.Fatalf("old read: cut %v, last reply kept %v", first.Cut, slicesContainPrefix(first.Parts, "LAST-ANSWER"))
	}
	ends, err := TranscriptEnds(s)
	if err != nil {
		t.Fatal(err)
	}
	if ends.Gap == nil || ends.Gap.To <= ends.Gap.From {
		t.Fatalf("gap %+v", ends.Gap)
	}
	if !slicesContainPrefix(ends.Parts, "LAST-ANSWER") {
		t.Fatalf("last reply is not in the first read of %d parts", len(ends.Parts))
	}
}

// A session no longer than the two ends is still one whole read.
func TestTranscriptEndsLeavesAShortSessionWhole(t *testing.T) {
	const turns = transcriptEndTurns + 1
	s, want := edgeSession(t, turns, 0)
	got, err := TranscriptEnds(s)
	if err != nil {
		t.Fatal(err)
	}
	if got.Gap != nil || got.Cut || got.Turns != turns {
		t.Fatalf("gap %+v, cut %v, turns %d", got.Gap, got.Cut, got.Turns)
	}
	if len(got.Parts) != len(want) {
		t.Fatalf("%d parts, want %d", len(got.Parts), len(want))
	}
	for i, p := range got.Parts {
		if p.Text != want[i] {
			t.Fatalf("part %d is %.20q, want %.20q", i, p.Text, want[i])
		}
	}
}

// A few extremely large turns do not make either end unbounded. The latest
// reply stays in the latest side after older parts of those turns are left
// for the middle.
func TestTranscriptEndsBoundsLargeTurns(t *testing.T) {
	file := filepath.Join(t.TempDir(), "large-edge.jsonl")
	var lines []string
	for i := range transcriptEndTurns*2 + 1 {
		lines = append(lines, claudeUser(i*3, fmt.Sprintf("%q", fmt.Sprintf("ask %d", i))))
		if i != transcriptEndTurns*2 {
			lines = append(lines, claudeBlocks(fmt.Sprintf("m%d", i), i*3+1, fmt.Sprintf(`{"type":"text","text":"answer %d"}`, i)))
			continue
		}
		for j := range 18 {
			lines = append(lines, claudeBlocks(fmt.Sprintf("t%d", j), i*3+j+1, fmt.Sprintf(`{"type":"tool_use","id":"t%d","name":"Bash","input":{"command":%q}}`, j, strings.Repeat("x", 7000))))
		}
		lines = append(lines, claudeBlocks("last", i*3+20, `{"type":"text","text":"LAST-ANSWER"}`))
	}
	writeLines(t, file, lines...)
	s := Session{Agent: "claude", ID: "large-edge", Path: file}
	got, err := TranscriptEnds(s)
	if err != nil {
		t.Fatal(err)
	}
	if got.Gap == nil || got.Gap.To <= got.Gap.From || !slicesContainPrefix(got.Parts, "LAST-ANSWER") {
		t.Fatalf("gap %+v, last reply kept %v", got.Gap, slicesContainPrefix(got.Parts, "LAST-ANSWER"))
	}
	size := func(parts []Part) (n int) {
		for _, p := range parts {
			n += len(p.Text)
		}
		return n
	}
	if n := size(got.Parts[:got.Gap.From]); n > transcriptEndMax+partMax {
		t.Fatalf("opening is %d characters, bound %d", n, transcriptEndMax+partMax)
	}
	if n := size(got.Parts[got.Gap.From:]); n > transcriptEndMax+partMax {
		t.Fatalf("latest side is %d characters, bound %d", n, transcriptEndMax+partMax)
	}
}

// A long subagent conversation uses the same two-ended first read and
// range-by-range middle.
func TestSubagentTranscriptEndsKeepsBothEnds(t *testing.T) {
	s, _ := edgeSession(t, 10, 0)
	s.Subagents = []Subagent{{ID: "a1", Path: s.Path}}
	got, err := SubagentTranscriptEnds(s, "a1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Gap == nil || got.Gap.To <= got.Gap.From || !slicesContainPrefix(got.Parts, "LAST-ANSWER") {
		t.Fatalf("gap %+v, %.20q ... %.20q", got.Gap, got.Parts[0].Text, got.Parts[len(got.Parts)-1].Text)
	}
	middle, err := SubagentTranscriptBetween(s, "a1", got.Gap.From, got.Gap.To)
	if err != nil {
		t.Fatal(err)
	}
	if middle.Cut || len(middle.Parts) != got.Gap.To-got.Gap.From {
		t.Fatalf("middle: cut %v, %d parts", middle.Cut, len(middle.Parts))
	}
}

// New read shapes pass through the same permission gate as TranscriptOf,
// before a session file is opened.
func TestTranscriptEndsRefusesAnUnreadAgent(t *testing.T) {
	if err := SetReads(nil, map[string]bool{"claude": false}); err != nil {
		t.Fatal(err)
	}
	s := Session{Agent: "claude", ID: "unread", Path: filepath.Join(t.TempDir(), "does-not-exist.jsonl")}
	if _, err := TranscriptEnds(s); !errors.Is(err, ErrNotRead) {
		t.Fatalf("ends: %v", err)
	}
	if _, err := TranscriptBetween(s, 0, 1); !errors.Is(err, ErrNotRead) {
		t.Fatalf("between: %v", err)
	}
}

func slicesContain(parts []Part, text string) bool {
	for _, p := range parts {
		if p.Text == text {
			return true
		}
	}
	return false
}

func slicesContainPrefix(parts []Part, text string) bool {
	for _, p := range parts {
		if strings.HasPrefix(p.Text, text) {
			return true
		}
	}
	return false
}

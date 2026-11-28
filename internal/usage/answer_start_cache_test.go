package usage

import (
	"crypto/sha256"
	"fmt"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/sessions"
)

func TestAnswerStartMemoryIsCounted(t *testing.T) {
	start := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	makeChunk := func(resumed bool) *rowChunk {
		c := &rowChunk{}
		for i := range 64 {
			r := Row{Record: Record{Time: start.Add(time.Duration(i) * time.Second), FirstText: 3200}}
			if resumed {
				r.AnswerStart = 17000
			}
			c.add(r, "", int64(i), false)
		}
		return c
	}
	plain, resumed := makeChunk(false), makeChunk(true)
	for _, tc := range []struct {
		name        string
		base, timed *rowChunk
	}{
		{"added", plain, resumed},
		{"unpacked", plain.pack().unpack(), resumed.pack().unpack()},
		{"clipped", plain.within(start.Add(32*time.Second), start.Add(time.Minute)), resumed.within(start.Add(32*time.Second), start.Add(time.Minute))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A retained row index and int32 timing need at least 12 bytes,
			// before the sparse map's own allocation and bookkeeping.
			if extra := tc.timed.Bytes - tc.base.Bytes; extra < int64(len(tc.timed.Rows))*12 {
				t.Errorf("resumed timings retain memory outside Bytes: %d bytes for %d rows", extra, len(tc.timed.Rows))
			}
		})
	}
	if packed := resumed.pack(); packed.answerStarts != nil {
		t.Fatal("packed chunk retains the unpacked timings beside its archive")
	}
}

func TestAnswerStartSurvivesColdDisk(t *testing.T) {
	pageHome(t)
	start := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	c := &rowChunk{Source: sessions.CallSource{Path: "synthetic-session", Key: "synthetic-key", Agent: "codex"}}
	for i := range 2 {
		r := Record{Time: start.Add(time.Duration(i) * time.Second), FirstText: 3200, AnswerStart: 17000,
			TTFT: 2700, Millis: 21000, Output: 1239, Reasoning: 609, ReasoningHidden: true, Status: 200}
		if i == 1 {
			r.FirstReasoning = 4000
		}
		c.add(Row{Record: r}, "", int64(i), false)
	}
	if err := toDisk("synthetic-root", "synthetic-meta", map[string]*rowChunk{c.Source.Path: c}, nil); err != nil {
		t.Fatal(err)
	}
	var read *rowChunk
	readDiskEntries(requestDiskPath(), requestDiskBinary(), "synthetic-root", "synthetic-meta", func(raw []byte, _ *diskMapping) bool {
		var err error
		read, err = readDiskEntry(raw)
		if err != nil {
			t.Fatal(err)
		}
		return true
	})
	if read == nil {
		t.Fatal("cold disk cache has no chunk")
	}
	back := read.unpack()
	if back == nil || len(back.Rows) != 2 {
		t.Fatal("cold disk cache did not decode its rows")
	}
	for i := range 2 {
		row, before := back.row(i), c.row(i)
		if row.FirstText != 3200 || row.AnswerStart != 17000 {
			t.Fatalf("cold row %d lost its timing: %+v", i, row)
		}
		n, ms := row.Decode()
		wn, wms := before.Decode()
		if n != wn || ms != wms || i == 0 && (n != 0 || ms != 0) || i == 1 && n != 1239 {
			t.Errorf("cold row %d changed speed: %d/%d, want %d/%d", i, n, ms, wn, wms)
		}
	}
	reads := 0
	readDiskEntries(requestDiskPath(), "source previous-timing-code", "synthetic-root", "synthetic-meta", func([]byte, *diskMapping) bool {
		reads++
		return true
	})
	if reads != 0 {
		t.Fatalf("read %d chunks under a different timing-code key", reads)
	}
}

func TestAnswerStartChangesSettledRowsKey(t *testing.T) {
	key := func(answerStart int64) string {
		c := &rowChunk{}
		c.add(Row{Record: Record{FirstText: 3200, AnswerStart: answerStart}}, "", 0, false)
		h := sha256.New()
		hashRows(h, c)
		return fmt.Sprintf("%x", h.Sum(nil))
	}
	if key(0) == key(17000) {
		t.Fatal("settled caches reuse speed from rows with different resumed-output times")
	}
}

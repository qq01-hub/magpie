package pii

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestProcessWritersKeepEachOthersCacheAnswers(t *testing.T) {
	fastSaves(t, time.Hour)
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	write := func(b *backend, text string) {
		t.Helper()
		if _, err := b.find(ctx, []string{text}); err != nil {
			t.Fatal(err)
		}
		if err := b.flushCache(); err != nil {
			t.Fatal(err)
		}
	}
	const childPath = "MAGPIE_7148_CHILD_CACHE"
	if path := os.Getenv(childPath); path != "" {
		write(newCacheBackend(t, path, 32, nil), "child Alice")
		return
	}
	path := filepath.Join(t.TempDir(), "found.bin")
	parent := newCacheBackend(t, path, 32, nil)
	write(parent, "first Alice")
	base := statOpened(t, path)
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestProcessWritersKeepEachOthersCacheAnswers$")
	cmd.Env = append(os.Environ(), childPath+"="+path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("child writer: %v\n%s", err, out)
	}
	write(parent, "parent Alice")
	if !os.SameFile(base, statOpened(t, path)) {
		t.Fatal("alternating writers replaced the snapshot below its compaction limit")
	}
	var misses atomic.Int32
	reloaded := newCacheBackend(t, path, 32, &misses)
	for _, text := range []string{"first Alice", "child Alice", "parent Alice"} {
		if _, err := reloaded.find(ctx, []string{text}); err != nil {
			t.Fatal(err)
		}
		if misses.Load() != 0 {
			t.Fatalf("another writer's flush lost %q on disk", text)
		}
	}
}

func TestStaleWriterAfterEqualSizeCompaction(t *testing.T) {
	fastSaves(t, time.Hour)
	p := filepath.Join(t.TempDir(), "found.bin")
	a := newCacheBackend(t, p, 4, nil)
	b := newCacheBackend(t, p, 4, nil)
	find := func(b *backend, texts ...string) {
		t.Helper()
		for _, text := range texts {
			if _, err := b.find(context.Background(), []string{text}); err != nil {
				t.Fatal(err)
			}
		}
	}
	find(a, "a1", "a2", "a3", "a4")
	if err := a.saveCache(); err != nil {
		t.Fatal(err)
	}
	first := statOpened(t, p)
	b.loadCache()
	find(a, "b1", "b2", "b3", "b4")
	if err := a.saveCache(); err != nil {
		t.Fatal(err)
	}
	replaced := statOpened(t, p)
	if os.SameFile(first, replaced) || first.Size() != replaced.Size() {
		t.Fatal("expected an equal-size replacement snapshot")
	}
	find(b, "c1")
	if err := b.saveCache(); err != nil {
		t.Fatal(err)
	}
	var misses atomic.Int32
	reloaded := newCacheBackend(t, p, 4, &misses)
	for _, text := range []string{"b2", "b3", "b4", "c1"} {
		find(reloaded, text)
		if misses.Load() != 0 {
			t.Fatalf("stale writer lost %q after compaction", text)
		}
	}
}

func TestTwoColdCacheWriters(t *testing.T) {
	fastSaves(t, time.Hour)
	p := filepath.Join(t.TempDir(), "found.bin")
	writers := []*backend{newCacheBackend(t, p, 8, nil), newCacheBackend(t, p, 8, nil)}
	texts := []string{"first Alice", "second Alice"}
	for i, w := range writers {
		if _, err := w.find(context.Background(), texts[i:i+1]); err != nil {
			t.Fatal(err)
		}
	}
	start := make(chan struct{})
	results := make(chan error, len(writers))
	for _, w := range writers {
		go func() { <-start; results <- w.flushCache() }()
	}
	close(start)
	for range writers {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	var misses atomic.Int32
	reloaded := newCacheBackend(t, p, 8, &misses)
	if _, err := reloaded.find(context.Background(), texts); err != nil || misses.Load() != 0 {
		t.Fatalf("cold writers: %v, misses %d", err, misses.Load())
	}
}

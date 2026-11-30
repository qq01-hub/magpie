package maskrec

import (
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yetone/magpie/internal/filelock"
)

// A second writer reaches the day after archiveDay's last stat, before
// the rename and removal, and its record must survive on disk
func TestArchiveSerializesLateAppend(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		now := time.Date(2026, 10, 20, 15, 0, 0, 0, time.Local)
		dir := sandbox(t, now)
		store.pruned = now
		yesterday := now.AddDate(0, 0, -1)
		old := Record{Key: yesterday.UnixNano(), Time: yesterday, N: 1}
		path := filepath.Join(dir, yesterday.Format(dayForm)+".jsonl")
		writeRecords(t, path, old)

		was := renameArchive
		defer func() { renameArchive = was }()
		written := make(chan Record, 1)
		renameArchive = func(from, to string) error {
			go func() {
				written <- Add(Record{Time: yesterday.Add(time.Minute), N: 1})
			}()
			// Wait for the writer to finish or sleep waiting for the day's
			// file lock, with no wall-clock deadline or scheduler guess
			synctest.Wait()
			if len(written) != 0 {
				t.Error("late append completed between the last stat and removal")
			}
			return was(from, to)
		}
		if !archiveDay(path) {
			t.Fatal("completed day was not archived")
		}
		late := <-written
		store.snips, store.days = nil, nil
		for _, key := range []int64{old.Key, late.Key} {
			if _, ok := Get(key); !ok {
				t.Errorf("record %d lost from disk after archive and late append", key)
			}
		}
		if sum := Sum(2); sum.Requests != 2 {
			t.Errorf("archive and late append have %d records, want 2", sum.Requests)
		}
		if _, err := os.Stat(path); err != nil {
			t.Errorf("late append did not recreate the plain day: %v", err)
		}
	})
}

// A writer already holding the day finishes before the archive snapshots it
func TestArchiveWaitsForAppend(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		now := time.Date(2026, 10, 20, 15, 0, 0, 0, time.Local)
		dir := sandbox(t, now)
		yesterday := now.AddDate(0, 0, -1)
		old := Record{Key: yesterday.UnixNano(), Time: yesterday, N: 1}
		late := Record{Key: old.Key + 1, Time: yesterday, N: 1}
		path := filepath.Join(dir, yesterday.Format(dayForm)+".jsonl")
		writeRecords(t, path, old)
		unlock, held := filelock.Lock(path+".lock", 0)
		if !held {
			t.Fatal("writer could not lock its day")
		}
		defer func() {
			if unlock != nil {
				unlock()
			}
		}()
		archived := make(chan bool, 1)
		go func() { archived <- archiveDay(path) }()
		synctest.Wait()
		if len(archived) != 0 {
			t.Error("archive completed while the writer still held its day")
		}
		writeRecords(t, path, old, late)
		unlock()
		unlock = nil
		if !<-archived {
			t.Fatal("day was not archived after the writer finished")
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("plain day kept after the completed append was archived: %v", err)
		}
		for _, key := range []int64{old.Key, late.Key} {
			if _, ok := Get(key); !ok {
				t.Errorf("record %d lost while waiting for the append", key)
			}
		}
	})
}

func TestArchiveLockFailureKeepsPlain(t *testing.T) {
	now := time.Date(2026, 10, 20, 15, 0, 0, 0, time.Local)
	dir := sandbox(t, now)
	yesterday := now.AddDate(0, 0, -1)
	r := Record{Key: yesterday.UnixNano(), Time: yesterday, N: 1}
	path := filepath.Join(dir, yesterday.Format(dayForm)+".jsonl")
	writeRecords(t, path, r)
	if err := os.Mkdir(path+".lock", 0o700); err != nil {
		t.Fatal(err)
	}
	if archiveDay(path) {
		t.Error("archived a day whose lock could not be taken")
	}
	if _, err := os.Stat(path + ".gz"); !os.IsNotExist(err) {
		t.Errorf("archive was changed without the day lock: %v", err)
	}
	if _, ok := Get(r.Key); !ok {
		t.Error("plain record lost when its lock could not be taken")
	}
}

// The real settle -> prune -> archiveDay path holds store.mu through the
// rename, so another settle in this process cannot reach the append yet
func TestArchiveFromSettleHoldsStoreLock(t *testing.T) {
	now := time.Date(2026, 10, 20, 15, 0, 0, 0, time.Local)
	dir := sandbox(t, now)
	yesterday := now.AddDate(0, 0, -1)
	old := Record{Key: yesterday.UnixNano(), Time: yesterday, N: 1}
	path := filepath.Join(dir, yesterday.Format(dayForm)+".jsonl")
	writeRecords(t, path, old)
	late, done := Hold(Record{Time: yesterday.Add(time.Minute), N: 1})
	was := renameArchive
	defer func() { renameArchive = was }()
	called := false
	renameArchive = func(from, to string) error {
		called = true
		if store.mu.TryLock() {
			store.mu.Unlock()
			t.Error("settle released the store lock before archive removal")
		}
		return was(from, to)
	}
	Add(Record{Time: now, N: 1})
	if !called {
		t.Fatal("settle did not archive the completed day")
	}
	done("", "")
	store.snips, store.days = nil, nil
	for _, key := range []int64{old.Key, late.Key} {
		if _, ok := Get(key); !ok {
			t.Errorf("settled record %d lost from disk", key)
		}
	}
}

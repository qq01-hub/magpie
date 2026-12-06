package sqlitedb

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestReadOnlySnapshotClosesAfterReaders(t *testing.T) {
	path := filepath.Join(t.TempDir(), "writer.db")
	writer, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	for _, query := range []string{"PRAGMA journal_mode=WAL", "CREATE TABLE notes (body TEXT)", "INSERT INTO notes VALUES ('committed')"} {
		if _, err := writer.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	orphan := filepath.Join(t.TempDir(), "orphan.db")
	for _, suffix := range []string{"", "-wal"} {
		data, err := os.ReadFile(path + suffix)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(orphan+suffix, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	tmp := t.TempDir()
	for _, name := range []string{"TMPDIR", "TEMP", "TMP"} {
		t.Setenv(name, tmp)
	}
	db, err := OpenReadOnly(orphan)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	const readers = 8
	ready := make(chan error, readers)
	errs := make(chan error, readers)
	release := make(chan struct{})
	var done sync.WaitGroup
	for range readers {
		done.Add(1)
		go func() {
			defer done.Done()
			rows, err := db.Query("SELECT body FROM notes")
			ready <- err
			if err != nil {
				return
			}
			defer rows.Close()
			<-release
			var bodies []string
			for rows.Next() {
				var body string
				if err := rows.Scan(&body); err != nil {
					errs <- err
					return
				}
				bodies = append(bodies, body)
			}
			if err := rows.Err(); err != nil {
				errs <- err
			} else if len(bodies) != 1 || bodies[0] != "committed" {
				errs <- fmt.Errorf("snapshot rows after Close: %q", bodies)
			}
		}()
	}
	for range readers {
		if err := <-ready; err != nil {
			t.Error(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Error(err)
	}
	close(release)
	done.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if entries, err := os.ReadDir(tmp); err != nil || len(entries) != 0 {
		t.Errorf("snapshot survived the last reader: %v, %v", entries, err)
	}
	if _, err := os.Stat(orphan + "-shm"); !os.IsNotExist(err) {
		t.Errorf("read created a source index: %v", err)
	}
}

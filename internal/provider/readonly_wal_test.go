package provider

import (
	"context"
	"database/sql"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func readonlyFixture(t *testing.T, dir, mode string) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(dir, "app #1.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1)
	for _, query := range []string{
		"PRAGMA journal_mode = " + mode,
		"PRAGMA wal_autocheckpoint = 0",
		"CREATE TABLE notes (body TEXT)",
		"INSERT INTO notes VALUES ('committed')",
	} {
		if _, err := db.Exec(query); err != nil {
			t.Fatalf("fixture %s: %v", query, err)
		}
	}
	return db, path
}

func readonlyFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name()] = string(data) + "\x00" + info.ModTime().String()
		// A live WAL reader uses read marks in the existing shared index
		if strings.HasSuffix(entry.Name(), "-shm") {
			files[entry.Name()] = ""
		}
	}
	return files
}

// Plain mode=ro creates sidecars for a stopped WAL database (#8652)
// The reader must preserve the source and still include committed WAL rows
func TestReadOnlyWALDatabaseLeavesSourceUntouched(t *testing.T) {
	for _, state := range []string{"stopped", "empty WAL", "running", "orphan WAL", "rollback journal"} {
		t.Run(state, func(t *testing.T) {
			dir := t.TempDir()
			mode := "WAL"
			if state == "rollback journal" {
				mode = "DELETE"
			}
			writer, path := readonlyFixture(t, dir, mode)
			want := 1
			switch state {
			case "stopped", "empty WAL", "rollback journal":
				if err := writer.Close(); err != nil {
					t.Fatal(err)
				}
				if state == "empty WAL" {
					if err := os.WriteFile(path+"-wal", nil, 0o600); err != nil {
						t.Fatal(err)
					}
				}
			case "running", "orphan WAL":
				if _, err := writer.Exec("PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
					t.Fatal(err)
				}
				if _, err := writer.Exec("INSERT INTO notes VALUES ('only in WAL')"); err != nil {
					t.Fatal(err)
				}
				want = 2
				if state == "orphan WAL" {
					copyDir := t.TempDir()
					for _, suffix := range []string{"", "-wal"} {
						data, err := os.ReadFile(path + suffix)
						if err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(filepath.Join(copyDir, filepath.Base(path))+suffix, data, 0o600); err != nil {
							t.Fatal(err)
						}
					}
					dir, path = copyDir, filepath.Join(copyDir, filepath.Base(path))
				}
			}
			tmp := t.TempDir()
			for _, name := range []string{"TEMP", "TMP", "TMPDIR"} {
				t.Setenv(name, tmp)
			}
			before := readonlyFiles(t, dir)
			db, err := OpenReadOnly(path)
			if err != nil {
				t.Fatalf("open %s: %v", state, err)
			}
			var got int
			err = db.QueryRow("SELECT count(*) FROM notes").Scan(&got)
			if err != nil {
				db.Close()
				t.Fatalf("read %s: %v", state, err)
			}
			if _, err := db.Exec("INSERT INTO notes VALUES ('reader wrote')"); err == nil {
				t.Error("read-only handle accepted a write")
			}
			tx, err := db.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: true})
			if err != nil {
				db.Close()
				t.Fatalf("read-only transaction: %v", err)
			}
			if err := tx.QueryRow("SELECT count(*) FROM notes").Scan(&got); err != nil {
				t.Error(err)
			}
			if err := tx.Rollback(); err != nil {
				t.Error(err)
			}
			// Close may precede Rows.Close; an orphan WAL copy stays alive
			// until the final reader lets it go, including on Windows
			rows, err := db.Query("SELECT body FROM notes")
			if err != nil {
				db.Close()
				t.Fatal(err)
			}
			if err := db.Close(); err != nil {
				rows.Close()
				t.Fatal(err)
			}
			count := 0
			for rows.Next() {
				count++
			}
			readErr := rows.Err()
			rows.Close()
			if count != want || readErr != nil {
				t.Fatalf("active rows after Close: %d, %v; want %d", count, readErr, want)
			}
			if got != want {
				t.Errorf("read %d committed rows, want %d", got, want)
			}
			if after := readonlyFiles(t, dir); !maps.Equal(before, after) {
				t.Errorf("read changed source files: before=%v after=%v", slices.Sorted(maps.Keys(before)), slices.Sorted(maps.Keys(after)))
			}
			if files, err := os.ReadDir(tmp); err != nil || len(files) != 0 {
				t.Errorf("temporary database survived Close: %v, %v", files, err)
			}
		})
	}
}

// Immutable must only be used for WAL databases: it ignores rollback locks
func TestReadOnlyRespectsRollbackJournalWriter(t *testing.T) {
	writer, path := readonlyFixture(t, t.TempDir(), "DELETE")
	for _, query := range []string{
		"WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i<400) INSERT INTO notes SELECT hex(zeroblob(1500)) FROM n",
		"PRAGMA cache_size=1",
		"BEGIN IMMEDIATE",
		"UPDATE notes SET body='uncommitted ' || body",
	} {
		if _, err := writer.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	defer writer.Exec("ROLLBACK")
	db, err := OpenReadOnly(path)
	if err == nil {
		defer db.Close()
		var count int
		err = db.QueryRow("SELECT count(*) FROM notes WHERE body LIKE 'uncommitted %'").Scan(&count)
		if err == nil {
			t.Fatalf("read bypassed the writer's lock and saw %d uncommitted rows", count)
		}
	}
	if !strings.Contains(err.Error(), "locked") && !strings.Contains(err.Error(), "busy") {
		t.Fatalf("want a lock error, got %v", err)
	}
}

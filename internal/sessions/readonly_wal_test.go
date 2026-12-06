package sessions

import (
	"database/sql"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func readonlyCodexFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		info, err := entry.Info()
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name()] = string(data) + "\x00" + info.ModTime().String()
	}
	return files
}

func TestCodexReadOnlyWALLeavesSourceUntouched(t *testing.T) {
	for _, reader := range []string{"gone", "providers", "threads", "clients", "busy", "saved", "paged", "relabel", "move"} {
		t.Run(reader, func(t *testing.T) {
			home := t.TempDir()
			path := filepath.Join(home, "state_5.sqlite")
			rollout := filepath.Join(home, "sessions", "rollout-"+mgCX+".jsonl")
			db, err := sql.Open("sqlite", path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { db.Close() })
			if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
				t.Fatal(err)
			}
			cxExecFile(t, db, "state_5.sql")
			if _, err := db.Exec(`INSERT INTO threads (id, rollout_path, created_at, updated_at, source, model_provider, cwd, title, sandbox_policy, approval_mode, cli_version, first_user_message, preview, history_mode, originator, model) VALUES (?, ?, 1790524108, 1790524300, 'vscode', 'openai', '/work/app', 'Parser', '{}', 'on-request', '0.165.0', 'Parser', 'Parser', 'paginated', 'codex_cli_rs', 'gpt-5')`, mgCX, rollout); err != nil {
				t.Fatal(err)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			before := readonlyCodexFiles(t, home)
			switch reader {
			case "gone":
				if !codexGoneThreads(home)[mgCX] {
					t.Error("did not find the missing rollout")
				}
			case "providers":
				if !slices.Contains(CodexThreadProviders(home), "openai") {
					t.Error("did not read the provider")
				}
			case "threads":
				if !slices.Contains(codexThreadsOn(home, "openai"), mgCX) {
					t.Error("did not read the thread")
				}
			case "clients":
				got, ok := CodexThreadsBy(home, "openai")
				if !ok || got[mgCX].Originator != "codex_cli_rs" {
					t.Errorf("thread's client: %v, %v", got, ok)
				}
			case "busy":
				if CodexThreadsBusyOnBut(home, "openai", nil) {
					t.Error("a missing rollout is busy")
				}
			case "saved":
				if got := codexSavedProvider(home, mgCX, rollout); got != "openai" {
					t.Errorf("saved provider: %q", got)
				}
			case "paged":
				if got := readPagedProviders(path)[mgCX]; got != "openai" {
					t.Errorf("paginated provider: %q", got)
				}
			case "relabel":
				if ids, err := RelabelCodexThreads(home, "absent", "magpie"); err != nil || len(ids) != 0 {
					t.Fatalf("relabel with no matches: %v, %v", ids, err)
				}
			case "move":
				if ids, _, err := MoveRecentCodexThreads(home, "absent", "magpie", time.Time{}, 1<<20); err != nil || len(ids) != 0 {
					t.Fatalf("move with no matches: %v, %v", ids, err)
				}
			}
			if after := readonlyCodexFiles(t, home); !maps.Equal(before, after) {
				t.Errorf("Codex read changed source files: before=%v after=%v", slices.Sorted(maps.Keys(before)), slices.Sorted(maps.Keys(after)))
			}
		})
	}
}

func TestReadOnlyCallHandleFollowsAppWrites(t *testing.T) {
	t.Run("app running", func(t *testing.T) { readOnlyCallHandleWrites(t, false) })
	t.Run("app already quit again", func(t *testing.T) { readOnlyCallHandleWrites(t, true) })
}

func readOnlyCallHandleWrites(t *testing.T, quit bool) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "opencode.db")
	t.Cleanup(resetOCCalls)
	app, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { app.Close() })
	for _, query := range []string{"PRAGMA journal_mode=WAL", "CREATE TABLE message (id TEXT)", "INSERT INTO message VALUES ('first')"} {
		if _, err := app.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	if err := app.Close(); err != nil {
		t.Fatal(err)
	}
	var original *sql.DB
	if !withOCCallDB(path, func(db *sql.DB) {
		original = db
		var n int
		if err := db.QueryRow("SELECT count(*) FROM message").Scan(&n); err != nil || n != 1 {
			t.Fatalf("initial read: %d, %v", n, err)
		}
		if _, err := os.Stat(path + "-wal"); !os.IsNotExist(err) {
			t.Errorf("read of stopped app left a WAL: %v", err)
		}
		app, err = sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := app.Exec("INSERT INTO message VALUES ('second')"); err != nil {
			t.Fatal(err)
		}
		if quit {
			if err := app.Close(); err != nil {
				t.Fatal(err)
			}
		}
		if !withOCCallDB(path, func(next *sql.DB) {
			if err := next.QueryRow("SELECT count(*) FROM message").Scan(&n); err != nil || n != 2 {
				t.Errorf("read after app started: %d, %v; want 2", n, err)
			}
		}) {
			t.Fatal("could not reopen the running app's database")
		}
		if err := original.Ping(); err != nil {
			t.Errorf("a still-used handle was closed: %v", err)
		}
	}) {
		t.Fatal("could not open the stopped app's database")
	}
	// reset also closes the old plain-mode=ro handle on the pre-fix run
	resetOCCalls()
	if err := original.Ping(); err == nil {
		t.Fatal("released handle was not closed")
	}
}

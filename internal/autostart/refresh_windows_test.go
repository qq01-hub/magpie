package autostart

import (
	"errors"
	"testing"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// A fake Run key keeps these tests away from both Windows startup records
// The approved marker must never be reached: its disabled choice is kept
func fakeRefreshRun(t *testing.T, value *string, readErr, writeErr error) *int {
	t.Helper()
	oldOpen, oldApproved := openRunKey, openApprovedKey
	oldRead, oldWrite := readRunValue, writeRunValue
	t.Cleanup(func() {
		openRunKey, openApprovedKey = oldOpen, oldApproved
		readRunValue, writeRunValue = oldRead, oldWrite
	})
	openRunKey = func(root registry.Key, path string, access uint32) (registry.Key, error) {
		if root != registry.CURRENT_USER || path != runKey || access != registry.QUERY_VALUE && access != registry.QUERY_VALUE|registry.SET_VALUE {
			t.Fatalf("unexpected registry access: %v %q %v", root, path, access)
		}
		return 0, nil
	}
	openApprovedKey = func(registry.Key, string, uint32) (registry.Key, error) {
		t.Fatal("refresh reached Task Manager's disabled marker")
		return 0, windows.ERROR_ACCESS_DENIED
	}
	readRunValue = func(registry.Key) (string, error) { return *value, readErr }
	writes := new(int)
	writeRunValue = func(_ registry.Key, updated string) error {
		*writes++
		if writeErr == nil {
			*value = updated
		}
		return writeErr
	}
	return writes
}

func TestRefreshRepairsBesideAppAndKeepsDisabledChoice(t *testing.T) {
	const app = `C:\Users\u\AppData\Local\Programs\magpie\magpie.exe`
	for _, previous := range []string{"magpie-cli.exe", "magpie-old.exe"} {
		t.Run(previous, func(t *testing.T) {
			t.Setenv("APPIMAGE", app)
			value := `"C:\Users\u\AppData\Local\Programs\magpie\` + previous + `" tray --keep="a b"`
			writes := fakeRefreshRun(t, &value, nil, nil)
			if err := Refresh(); err != nil {
				t.Fatal(err)
			}
			if want := `"` + app + `" tray --keep="a b"`; value != want || *writes != 1 {
				t.Fatalf("login record after refresh: %q, writes %d; want %q once", value, *writes, want)
			}
			if err := Refresh(); err != nil || *writes != 1 {
				t.Fatalf("already repaired value was written again: %d, %v", *writes, err)
			}
		})
	}
}

func TestRefreshLeavesOtherLoginChoices(t *testing.T) {
	const app = `C:\Users\u\AppData\Local\Programs\magpie\magpie.exe`
	for _, original := range []string{
		`"` + app + `" tray`,
		`"C:\Tools\magpie-cli.exe" tray`,
		`magpie-cli.exe tray`,
		`"C:\Users\u\AppData\Local\Programs\magpie\magpie-cli.exe`,
		``,
	} {
		t.Run(original, func(t *testing.T) {
			t.Setenv("APPIMAGE", app)
			value := original
			writes := fakeRefreshRun(t, &value, nil, nil)
			if err := Refresh(); err != nil || value != original || *writes != 0 {
				t.Fatalf("refresh changed a login choice: %q, writes %d, error %v", value, *writes, err)
			}
		})
	}
}

func TestRefreshHandlesMissingAndUnreadableRun(t *testing.T) {
	t.Setenv("APPIMAGE", `C:\Apps\magpie\magpie.exe`)
	for _, tc := range []struct {
		name         string
		open, absent bool
	}{
		{"unreadable value", false, false},
		{"missing value", false, true},
		{"unreadable key", true, false},
		{"missing key", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := `"C:\Apps\magpie\magpie-cli.exe" tray`
			want := error(windows.ERROR_ACCESS_DENIED)
			if tc.absent {
				want = registry.ErrNotExist
			}
			writes := fakeRefreshRun(t, &value, want, nil)
			if tc.open {
				openRunKey = func(registry.Key, string, uint32) (registry.Key, error) { return 0, want }
			}
			err := Refresh()
			if tc.absent && err != nil || !tc.absent && !errors.Is(err, want) || *writes != 0 {
				t.Fatalf("error %v, writes %d", err, *writes)
			}
		})
	}
}

func TestRefreshReportsRunWriteFailure(t *testing.T) {
	t.Setenv("APPIMAGE", `C:\Apps\magpie\magpie.exe`)
	value := `"C:\Apps\magpie\magpie-cli.exe" tray`
	original := value
	writes := fakeRefreshRun(t, &value, nil, windows.ERROR_ACCESS_DENIED)
	if err := Refresh(); !errors.Is(err, windows.ERROR_ACCESS_DENIED) || value != original || *writes != 1 {
		t.Fatalf("failed Run repair: %q, writes %d, error %v", value, *writes, err)
	}
}

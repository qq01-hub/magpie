package cli

import (
	"errors"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/autostart"
)

func TestAutostartCommandRefusesBeforeWritingWithoutGUI(t *testing.T) {
	if hasGUI || runtime.GOOS == "android" {
		t.Skip("this build can write a working login record")
	}
	oldSet, oldEnabled := autostartSet, autostartEnabled
	t.Cleanup(func() { autostartSet, autostartEnabled = oldSet, oldEnabled })
	var writes []bool
	autostartSet = func(on bool) error {
		writes = append(writes, on)
		return nil
	}
	autostartEnabled = func() autostart.State { return autostart.On }
	err := autostartCmd([]string{"on"})
	if err == nil || !strings.Contains(err.Error(), "app") {
		t.Fatalf("a build without a tray accepted autostart on: %v", err)
	}
	if len(writes) != 0 {
		t.Fatalf("refused command changed the login record: %v", writes)
	}
}

func TestAutostartCommandKeepsOffAndQuery(t *testing.T) {
	oldSet, oldEnabled := autostartSet, autostartEnabled
	t.Cleanup(func() { autostartSet, autostartEnabled = oldSet, oldEnabled })
	var writes []bool
	autostartSet = func(on bool) error {
		writes = append(writes, on)
		return nil
	}
	autostartEnabled = func() autostart.State { return autostart.Off }
	if err := autostartCmd(nil); err != nil || len(writes) != 0 {
		t.Fatalf("query changed the login record: writes %v, error %v", writes, err)
	}
	if err := autostartCmd([]string{"off"}); err != nil || !slices.Equal(writes, []bool{false}) {
		t.Fatalf("off: writes %v, error %v", writes, err)
	}
	want := errors.New("the login record is not writable")
	autostartSet = func(bool) error { return want }
	if err := autostartCmd([]string{"off"}); !errors.Is(err, want) {
		t.Fatalf("off lost the system write failure: %v", err)
	}
}

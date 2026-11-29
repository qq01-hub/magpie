//go:build windows

package agent

import (
	"os"
	"testing"

	"github.com/yetone/magpie/internal/testenv"
)

func TestRegisteredWindowsAppIsNotReadInIsolatedTests(t *testing.T) {
	if os.Getenv(testenv.Marker) == "" {
		t.Fatal("the package's tests aren't isolated (testenv)")
	}
	was := registeredAppReader
	calls := 0
	registeredAppReader = func(hive, key, name string) string {
		calls++
		if hive == "HKCU" && key == `Software\dsh-guid` && name == "InstallLocation" {
			return `D:\Program Files\DeepSeek Harness`
		}
		if hive == "HKCU" && key == `Software\Microsoft\Windows\CurrentVersion\Uninstall\dsh-guid` && name == "DisplayVersion" {
			return "9.9.9"
		}
		return ""
	}
	t.Cleanup(func() { registeredAppReader = was })

	if got, version := registeredWindowsApp("dsh-guid"); got != "" || version != "" {
		t.Fatalf("isolated registered app = %q %q, want no machine registry result", got, version)
	}
	if calls != 0 {
		t.Fatalf("isolated registered app read the registry %d times", calls)
	}
}

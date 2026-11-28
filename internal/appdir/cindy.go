package appdir

import (
	"os"
	"path/filepath"
)

// CindyDirs are the userData folders of Cindy's Chinese and global builds
// Both keep their own Codex files in codex-home beneath their userData
func CindyDirs() []string {
	d, err := os.UserConfigDir()
	if err != nil {
		return nil
	}
	return []string{filepath.Join(d, "Cindy"), filepath.Join(d, "CindyGlobal")}
}

package appdir

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

// Runtimes is where downloaded runtimes survive cache cleaning on an
// installed Linux, following the config folder's data move
// Portable copies and other systems keep their existing locations
func Runtimes() string {
	if runtime.GOOS == "linux" && Portable() == "" {
		return filepath.Join(Config(), "runtimes")
	}
	return Cache()
}

var runtimeMu sync.Mutex

// Runtime keeps a downloaded runtime named name outside the Linux cache,
// bringing its old folder over on first use
// An existing destination wins, and a failed migration keeps using the old
// copy
func Runtime(name string) string {
	from, to := filepath.Join(Cache(), name), filepath.Join(Runtimes(), name)
	if from == to {
		return to
	}
	runtimeMu.Lock()
	defer runtimeMu.Unlock()
	if fi, err := os.Stat(to); err == nil && fi.IsDir() {
		return to
	}
	if err := moveRuntime(from, to); err != nil {
		if fi, serr := os.Stat(to); serr == nil && fi.IsDir() {
			return to
		}
		log.Printf("appdir: keeping runtime at %s: %v", from, err)
		return from
	}
	return to
}

func moveRuntime(from, to string) error {
	if fi, err := os.Lstat(to); err == nil {
		if fi.IsDir() {
			return nil
		}
		return fmt.Errorf("runtime destination %s is not a folder", to)
	} else if !os.IsNotExist(err) {
		return err
	}
	if _, err := os.Lstat(from); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	if err := os.Rename(from, to); err == nil {
		return nil
	}
	// Cache and config may be on different filesystems
	// Publish a complete copy before removing anything from the old folder
	tmp, err := os.MkdirTemp(filepath.Dir(to), ".runtime-move-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := copyTree(from, tmp); err != nil {
		return err
	}
	if err := os.Rename(tmp, to); err != nil {
		return err
	}
	if err := os.RemoveAll(from); err != nil {
		log.Printf("appdir: runtime moved to %s, old copy left at %s: %v", to, from, err)
	}
	return nil
}

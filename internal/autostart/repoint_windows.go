package autostart

import (
	"errors"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// repoint rewrites the magpie Run value when it opens from. Task Manager's
// switch for it is kept by the value's name, which stays.
func repoint(from, to string) error {
	k, err := openRunKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	defer k.Close()
	v, err := readRunValue(k)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	nv, ok := repointed(v, from, to)
	if !ok {
		return nil
	}
	return k.SetStringValue(name, nv)
}

// besideSelf is the program a Windows Run value opens when that is another
// file in self's own folder: magpie-cli.exe, the terminal build, written by
// `magpie autostart on` run from it. That build has no tray to open and no
// update replaces it, so the app opens in its place. ok is false for self
// itself and for any program elsewhere, which the user put there.
func besideSelf(v, self string) (from string, ok bool) {
	exe, _ := runExe(v)
	if exe == "" || !filepath.IsAbs(exe) {
		return "", false
	}
	exe, self = filepath.Clean(exe), filepath.Clean(self)
	if strings.EqualFold(exe, self) || !strings.EqualFold(filepath.Dir(exe), filepath.Dir(self)) {
		return "", false
	}
	return exe, true
}

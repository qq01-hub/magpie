package cli

import (
	"errors"
	"testing"

	"github.com/yetone/magpie/internal/agent"
)

// sungt (10-29): with nothing here to open Cindy's links, `magpie cindy
// add` said "✓ Cindy opened" while nothing opened. It says why, and hands
// nothing to the browser.
func TestImportAddSaysNothingOpensIt(t *testing.T) {
	groupsHome(t)
	var handed []string
	old := openInBrowser
	openInBrowser = func(u string) { handed = append(handed, u) }
	t.Cleanup(func() { openInBrowser = old })
	oldLink := appLink
	t.Cleanup(func() { appLink = oldLink })
	for _, id := range []string{"cindy", "aionui", "cherrystudio", "pibot"} {
		appLink = func(string, func(string) error) error {
			return &agent.NoLinkHandlerError{App: id, Scheme: id}
		}
		var nh *agent.NoLinkHandlerError
		if err := run([]string{id, "add"}); !errors.As(err, &nh) {
			t.Errorf("%s add: %v", id, err)
		}
		appLink = func(link string, open func(string) error) error { return open(link) }
		if err := run([]string{id, "add"}); err != nil {
			t.Errorf("%s add with a handler: %v", id, err)
		}
	}
	if len(handed) != 4 {
		t.Fatalf("handed to the browser: %q", handed)
	}
}

func TestPiBotAddWithoutModelsSaysAddProviderFirst(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	var nm *agent.NoModelsError
	if err := run([]string{"pibot", "add"}); !errors.As(err, &nm) || nm.Agent != "Pi Bot" {
		t.Fatalf("pibot add with no models: %v, want NoModelsError for Pi Bot", err)
	}
}

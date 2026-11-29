package catalog

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/yetone/magpie/internal/appdir"
)

// A provider's list file is named once, not on each read of the list: a
// look at the providers reads it for every model.
func TestLivePathNamedOnce(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	if got, want := LivePath("openai"), filepath.Join(cache, "magpie", "models", "openai.json"); got != want {
		t.Fatalf("LivePath = %q, want %q", got, want)
	}
	rootAllocs := testing.AllocsPerRun(20, func() { appdir.Cache() })
	liveAllocs := testing.AllocsPerRun(20, func() { LivePath("openai") })
	if liveAllocs > rootAllocs {
		t.Errorf("LivePath adds allocations beyond reading the cache root: %.0f vs %.0f", liveAllocs, rootAllocs)
	}
}

func TestLivePathTracksCacheRootChanges(t *testing.T) {
	cache1, cache2 := t.TempDir(), t.TempDir()
	home1, home2 := t.TempDir(), t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache1)
	t.Setenv("HOME", home1)
	t.Setenv("USERPROFILE", home1)
	if got, want := LivePath("openai"), filepath.Join(cache1, "magpie", "models", "openai.json"); got != want {
		t.Fatalf("LivePath with XDG_CACHE_HOME = %q, want %q", got, want)
	}
	t.Setenv("XDG_CACHE_HOME", cache2)
	if got, want := LivePath("openai"), filepath.Join(cache2, "magpie", "models", "openai.json"); got != want {
		t.Fatalf("LivePath after XDG_CACHE_HOME changes = %q, want %q", got, want)
	}
	t.Setenv("XDG_CACHE_HOME", "")
	if runtime.GOOS == "windows" {
		t.Setenv("HOME", home2)
		if got, want := LivePath("openai"), filepath.Join(home1, ".cache", "magpie", "models", "openai.json"); got != want {
			t.Fatalf("LivePath after HOME changes on Windows = %q, want %q", got, want)
		}
		t.Setenv("USERPROFILE", home2)
	} else {
		t.Setenv("HOME", home2)
	}
	if got, want := LivePath("openai"), filepath.Join(home2, ".cache", "magpie", "models", "openai.json"); got != want {
		t.Fatalf("LivePath after home changes = %q, want %q", got, want)
	}
	t.Setenv("XDG_CACHE_HOME", "relative-cache")
	if got, want := LivePath("openai"), filepath.Join(home2, ".cache", "magpie", "models", "openai.json"); got != want {
		t.Fatalf("LivePath with a relative XDG_CACHE_HOME = %q, want %q", got, want)
	}
	t.Setenv("XDG_CACHE_HOME", cache1)
	if got, want := LivePath("openai"), filepath.Join(cache1, "magpie", "models", "openai.json"); got != want {
		t.Fatalf("LivePath after switching back to XDG_CACHE_HOME = %q, want %q", got, want)
	}
}

func TestLivePathUsesProviderName(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	openai := filepath.Join(cache, "magpie", "models", "openai.json")
	if got := LivePath("openai"); got != openai {
		t.Fatalf("LivePath(openai) = %q, want %q", got, openai)
	}
	if got, want := LivePath("anthropic"), filepath.Join(cache, "magpie", "models", "anthropic.json"); got != want {
		t.Fatalf("LivePath(anthropic) = %q, want %q", got, want)
	}
}

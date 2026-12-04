package plugin

import (
	"context"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func init() {
	if os.Getenv("MAGPIE_FAKE_BUN_NOOP") == "1" {
		os.Exit(0)
	}
}

type scopeRecord struct {
	scope listScope
	args  map[string]any
}

type scopeSpy struct {
	mu       sync.Mutex
	listings []scopeRecord
	prov     []Provider
}

func (s *scopeSpy) snapshot() []scopeRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.listings)
}

func (s *scopeSpy) unscopedCount() int {
	n := 0
	for _, r := range s.snapshot() {
		if !r.scope.some {
			n++
		}
	}
	return n
}

func (s *scopeSpy) reset() {
	s.mu.Lock()
	s.listings = nil
	s.mu.Unlock()
}

func scopeSandbox(t *testing.T, entries []Entry, prov []Provider) *scopeSpy {
	t.Helper()
	storeSandbox(t)
	t.Setenv("MAGPIE_BUN", "bun-not-really")
	if err := os.MkdirAll(Dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	writeBunFiles(t, `{"name":"magpie-plugins","private":true,"dependencies":{}}`, "initial-lock", time.Now().Add(-time.Hour))
	if err := save(List{Plugins: entries}); err != nil {
		t.Fatal(err)
	}

	spy := &scopeSpy{prov: prov}
	origRefresh, origTries, origBackoff := refreshProviders, refreshTries, refreshBackoff
	origOff, origAsked := ListingOff, ListingAskedOnly
	prevStale := hostStale.Swap(false)

	ListingOff, ListingAskedOnly = nil, nil
	refreshTries, refreshBackoff = 1, time.Millisecond
	refreshProviders = func(ctx context.Context, epoch uint64) error {
		provMu.Lock()
		sc := provScope.clone()
		if provCache == nil {
			sc.widen(nil, nil, nil)
		}
		provMu.Unlock()
		spy.mu.Lock()
		spy.listings = append(spy.listings, scopeRecord{scope: sc, args: listingArgs(sc)})
		ps := slices.Clone(spy.prov)
		spy.mu.Unlock()
		keepProviders(ps, &epoch)
		return nil
	}
	t.Cleanup(func() {
		Settle()
		Told()
		refreshProviders, refreshTries, refreshBackoff = origRefresh, origTries, origBackoff
		ListingOff, ListingAskedOnly = origOff, origAsked
		hostStale.Store(prevStale)
	})

	UseCached(nil)
	checkList()
	hostStale.Store(false)
	keepProviders(slices.Clone(prov), nil)
	provMu.Lock()
	provGood, provTried = true, true
	provScope.listed()
	provMu.Unlock()
	return spy
}

func writeBunFiles(t *testing.T, pkgJSON, lock string, at time.Time) {
	t.Helper()
	if err := os.MkdirAll(Dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []struct{ name, body string }{
		{"package.json", pkgJSON},
		{"bun.lock", lock},
	} {
		p := filepath.Join(Dir(), f.name)
		if err := os.WriteFile(p, []byte(f.body), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
}

// TestCheckUpdatesOwnWriteKeepsListingScoped (#8783): CheckUpdates installs
// each auto-update before calling RestartFor(updated...) at the end of the
// loop. A Cached() call during that window (from /v1/models or GUI polls) must
// not treat magpie's own package.json/bun.lock write as another magpie's
// change, which would widen provScope to every plugin and set hostStale for an
// extra restart.
func TestCheckUpdatesOwnWriteKeepsListingScoped(t *testing.T) {
	const (
		updated1 = "@magpie-community/opencode-zed-auth"
		updated2 = "@magpie-community/opencode-grok-auth"
		quiet    = "@magpie-community/opencode-kiro-auth"
	)
	entries := []Entry{
		{Spec: updated1 + "@latest"},
		{Spec: updated2 + "@latest"},
		{Spec: quiet + "@latest"},
	}
	prov := []Provider{
		{ID: "zed", Spec: updated1 + "@latest", Name: "Zed"},
		{ID: "grok", Spec: updated2 + "@latest", Name: "Grok"},
		{ID: "kiro", Spec: quiet + "@latest", Name: "Kiro"},
	}
	spy := scopeSandbox(t, entries, prov)
	for _, p := range []string{updated1, updated2} {
		installedAt(t, p, "0.1.2")
	}
	installedAt(t, quiet, "0.2.0")
	checkList()
	hostStale.Store(false)

	wasLatest, wasInstall := latestOf, installNewest
	t.Cleanup(func() { latestOf, installNewest = wasLatest, wasInstall })
	latest := map[string]string{updated1: "0.1.4", updated2: "0.1.5", quiet: "0.2.0"}
	latestOf = func(context.Context, []string) map[string]NPM { return versionsOnly(latest) }

	stepTime := time.Now().Add(-30 * time.Minute)
	var staleDuring, listedBeforeRestart int
	installNewest = func(_ context.Context, pkg, ver string) error {
		// Also check the window between a prior plugin's installNewest
		// returning and the next plugin writing package.json.
		Cached()
		Refreshed()
		if hostStale.Load() {
			staleDuring++
		}
		listedBeforeRestart += len(spy.snapshot())

		stepTime = stepTime.Add(time.Minute)
		writeBunFiles(t, `{"dependencies":{"`+pkg+`":"`+ver+`"}}`, pkg+"@"+ver, stepTime)
		installedAt(t, pkg, ver)
		// Simulate /v1/models or GUI polling Cached() right after Bun rewrites
		// package.json and bun.lock, before RestartFor runs.
		Cached()
		Refreshed()
		if hostStale.Load() {
			staleDuring++
		}
		listedBeforeRestart += len(spy.snapshot())
		return nil
	}

	u, err := CheckUpdates(context.Background())
	if err != nil {
		t.Fatalf("CheckUpdates: %v", err)
	}
	if len(u.Updated) != 2 {
		t.Fatalf("Updated = %+v, want 2 plugins", u.Updated)
	}
	if staleDuring > 0 {
		t.Fatalf("hostStale was set %d times during CheckUpdates before RestartFor", staleDuring)
	}
	if listedBeforeRestart > 0 {
		t.Fatalf("Cached() started %d listings before RestartFor", listedBeforeRestart)
	}
	if hostStale.Load() {
		t.Fatal("hostStale remained set after CheckUpdates RestartFor")
	}

	Cached()
	Refreshed()

	if n := spy.unscopedCount(); n != 0 {
		t.Fatalf("asked %d unscoped listings, want 0 (listings = %+v)", n, spy.snapshot())
	}
	got := spy.snapshot()
	if len(got) != 1 {
		t.Fatalf("got %d listings after CheckUpdates, want 1", len(got))
	}
	wantSpecs := []string{updated2 + "@latest", updated1 + "@latest"}
	slices.Sort(wantSpecs)
	gotSpecs := slices.Sorted(maps.Keys(got[0].scope.specs))
	if !slices.Equal(gotSpecs, wantSpecs) {
		t.Fatalf("listing scope specs = %v, want %v", gotSpecs, wantSpecs)
	}
	if checkList() || hostStale.Load() {
		t.Fatal("subsequent checkList treated CheckUpdates' own write as external")
	}
}

// TestCheckUpdatesGitOwnWriteKeepsListingScoped covers the git auto-update
// loop inside CheckUpdates (reinstallGit), which also writes bun.lock before
// RestartFor.
func TestCheckUpdatesGitOwnWriteKeepsListingScoped(t *testing.T) {
	const (
		gitSpec = "github:owner/repo"
		quiet   = "@magpie-community/opencode-kiro-auth"
	)
	entries := []Entry{
		{Spec: gitSpec, AutoUpdate: AutoUpdateOn},
		{Spec: quiet + "@latest"},
	}
	prov := []Provider{
		{ID: "gitprov", Spec: gitSpec, Name: "Git"},
		{ID: "kiro", Spec: quiet + "@latest", Name: "Kiro"},
	}
	spy := scopeSandbox(t, entries, prov)
	installedAt(t, quiet, "0.2.0")
	// Record gitSpec in plugins/package.json and bun.lock so GitCommit finds an older commit.
	baseTime := time.Now().Add(-30 * time.Minute)
	writeBunFiles(t,
		`{"dependencies":{"repo-pkg":"github:owner/repo"}}`,
		`"repo-pkg": ["repo-pkg@github:owner/repo#aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", {}]`,
		baseTime,
	)
	seeList(true)
	hostStale.Store(false)

	wasLatest, wasHead, wasReinstall := latestOf, gitHeadOf, reinstallGit
	t.Cleanup(func() { latestOf, gitHeadOf, reinstallGit = wasLatest, wasHead, wasReinstall })
	latestOf = func(context.Context, []string) map[string]NPM { return versionsOnly(map[string]string{quiet: "0.2.0"}) }
	gitHeadOf = func(context.Context, string) (string, error) {
		return "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", nil
	}
	var staleDuring int
	reinstallGit = func(_ context.Context, spec string) error {
		writeBunFiles(t,
			`{"dependencies":{"repo-pkg":"github:owner/repo"}}`,
			`"repo-pkg": ["repo-pkg@github:owner/repo#bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", {}]`,
			baseTime.Add(2*time.Minute),
		)
		Cached()
		Refreshed()
		if hostStale.Load() {
			staleDuring++
		}
		return nil
	}

	u, err := CheckUpdates(context.Background())
	if err != nil {
		t.Fatalf("CheckUpdates: %v", err)
	}
	if len(u.Updated) != 1 {
		t.Fatalf("Updated = %+v, want 1 git plugin", u.Updated)
	}
	if staleDuring > 0 || hostStale.Load() {
		t.Fatalf("hostStale set during (%d) or after (%v) git auto-update", staleDuring, hostStale.Load())
	}

	Cached()
	Refreshed()

	if n := spy.unscopedCount(); n != 0 {
		t.Fatalf("git auto-update asked %d unscoped listings, want 0", n)
	}
	got := spy.snapshot()
	if len(got) != 1 || !slices.Equal(slices.Sorted(maps.Keys(got[0].scope.specs)), []string{gitSpec}) {
		t.Fatalf("git auto-update listings = %+v, want single scoped listing for %s", got, gitSpec)
	}
}

// TestCheckUpdatesHoldStillNoticesExternalChanges ensures holding bun's stamp
// during magpie's own install does not hide concurrent plugins.json changes,
// path-plugin edits, or an earlier external install.
func TestCheckUpdatesHoldStillNoticesExternalChanges(t *testing.T) {
	const (
		updated = "@magpie-community/opencode-zed-auth"
		quiet   = "@magpie-community/opencode-kiro-auth"
	)

	t.Run("external plugins.json edit during install", func(t *testing.T) {
		entries := []Entry{{Spec: updated + "@latest"}, {Spec: quiet + "@latest"}}
		prov := []Provider{
			{ID: "zed", Spec: updated + "@latest", Name: "Zed"},
			{ID: "kiro", Spec: quiet + "@latest", Name: "Kiro"},
		}
		spy := scopeSandbox(t, entries, prov)
		installedAt(t, updated, "0.1.2")
		installedAt(t, quiet, "0.2.0")
		checkList()
		hostStale.Store(false)

		wasLatest, wasInstall := latestOf, installNewest
		t.Cleanup(func() { latestOf, installNewest = wasLatest, wasInstall })
		latestOf = func(context.Context, []string) map[string]NPM {
			return versionsOnly(map[string]string{updated: "0.1.4", quiet: "0.2.0"})
		}
		installNewest = func(_ context.Context, pkg, ver string) error {
			writeBunFiles(t, `{"dependencies":{"`+pkg+`":"`+ver+`"}}`, pkg+"@"+ver, time.Now().Add(time.Minute))
			installedAt(t, pkg, ver)
			// Another magpie edits plugins.json while CheckUpdates installs,
			// with no Cached() call before RestartFor.
			writeList(t, `{"plugins":[{"spec":"`+updated+`@latest"},{"spec":"`+quiet+`@latest","off":true}]}`)
			at := time.Now().Add(2 * time.Minute)
			if err := os.Chtimes(listPath(), at, at); err != nil {
				t.Fatal(err)
			}
			return nil
		}

		if _, err := CheckUpdates(context.Background()); err != nil {
			t.Fatalf("CheckUpdates: %v", err)
		}
		Cached()
		Refreshed()
		if spy.unscopedCount() == 0 {
			t.Fatal("external plugins.json edit during CheckUpdates was swallowed by scoped RestartFor")
		}
	})

	t.Run("path plugin edit during install", func(t *testing.T) {
		pathFile := filepath.Join(t.TempDir(), "local.js")
		if err := os.WriteFile(pathFile, []byte("export default () => ({})\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		entries := []Entry{{Spec: updated + "@latest"}, {Spec: pathFile}}
		prov := []Provider{
			{ID: "zed", Spec: updated + "@latest", Name: "Zed"},
			{ID: "local", Spec: pathFile, Name: "Local"},
		}
		spy := scopeSandbox(t, entries, prov)
		installedAt(t, updated, "0.1.2")
		checkList()
		hostStale.Store(false)

		wasEvery := pathsEvery
		pathsEvery = 0
		t.Cleanup(func() { pathsEvery = wasEvery })

		wasLatest, wasInstall := latestOf, installNewest
		t.Cleanup(func() { latestOf, installNewest = wasLatest, wasInstall })
		latestOf = func(context.Context, []string) map[string]NPM {
			return versionsOnly(map[string]string{updated: "0.1.4"})
		}
		var noticedDuring bool
		installNewest = func(_ context.Context, pkg, ver string) error {
			writeBunFiles(t, `{"dependencies":{"`+pkg+`":"`+ver+`"}}`, pkg+"@"+ver, time.Now().Add(time.Minute))
			installedAt(t, pkg, ver)
			if err := os.WriteFile(pathFile, []byte("export default () => ({ edited: true })\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			at := time.Now().Add(2 * time.Minute)
			if err := os.Chtimes(pathFile, at, at); err != nil {
				t.Fatal(err)
			}
			noticedDuring = checkList()
			return nil
		}

		if _, err := CheckUpdates(context.Background()); err != nil {
			t.Fatalf("CheckUpdates: %v", err)
		}
		if !noticedDuring {
			t.Fatal("path-plugin edit during CheckUpdates was ignored by checkList")
		}
		Cached()
		Refreshed()
		if spy.unscopedCount() == 0 {
			t.Fatal("path-plugin edit during CheckUpdates did not widen the listing")
		}
	})

	t.Run("prior unseen external install before CheckUpdates", func(t *testing.T) {
		entries := []Entry{{Spec: updated + "@latest"}, {Spec: quiet + "@latest"}}
		prov := []Provider{
			{ID: "zed", Spec: updated + "@latest", Name: "Zed"},
			{ID: "kiro", Spec: quiet + "@latest", Name: "Kiro"},
		}
		spy := scopeSandbox(t, entries, prov)
		installedAt(t, updated, "0.1.2")
		installedAt(t, quiet, "0.2.0")
		checkList()
		hostStale.Store(false)

		// Another magpie updated quiet in a terminal before CheckUpdates ran.
		writeBunFiles(t, `{"dependencies":{"`+quiet+`":"0.2.1"}}`, quiet+"@0.2.1", time.Now().Add(time.Minute))

		wasLatest, wasInstall := latestOf, installNewest
		t.Cleanup(func() { latestOf, installNewest = wasLatest, wasInstall })
		latestOf = func(context.Context, []string) map[string]NPM {
			return versionsOnly(map[string]string{updated: "0.1.4", quiet: "0.2.0"})
		}
		installNewest = func(_ context.Context, pkg, ver string) error {
			writeBunFiles(t, `{"dependencies":{"`+pkg+`":"`+ver+`"}}`, pkg+"@"+ver, time.Now().Add(2*time.Minute))
			installedAt(t, pkg, ver)
			return nil
		}

		if _, err := CheckUpdates(context.Background()); err != nil {
			t.Fatalf("CheckUpdates: %v", err)
		}
		Cached()
		Refreshed()
		if spy.unscopedCount() == 0 {
			t.Fatal("prior external install before CheckUpdates was swallowed")
		}
	})

	t.Run("middleware-only options edit during install stays quiet", func(t *testing.T) {
		mw := filepath.Join(t.TempDir(), "lease.middleware.js")
		if err := os.WriteFile(mw, []byte("export function onRequest(body, ctx) { return body }\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		entries := []Entry{
			{Spec: updated + "@latest"},
			{Spec: quiet + "@latest"},
			{Spec: mw, Options: map[string]any{"seatUntil": 1}},
		}
		prov := []Provider{
			{ID: "zed", Spec: updated + "@latest", Name: "Zed"},
			{ID: "kiro", Spec: quiet + "@latest", Name: "Kiro"},
		}
		spy := scopeSandbox(t, entries, prov)
		installedAt(t, updated, "0.1.2")
		installedAt(t, quiet, "0.2.0")
		seeList(true)
		hostStale.Store(false)

		wasLatest, wasInstall := latestOf, installNewest
		t.Cleanup(func() { latestOf, installNewest = wasLatest, wasInstall })
		latestOf = func(context.Context, []string) map[string]NPM {
			return versionsOnly(map[string]string{updated: "0.1.4", quiet: "0.2.0"})
		}
		var noticedDuring bool
		installNewest = func(_ context.Context, pkg, ver string) error {
			writeBunFiles(t, `{"dependencies":{"`+pkg+`":"`+ver+`"}}`, pkg+"@"+ver, time.Now().Add(time.Minute))
			installedAt(t, pkg, ver)
			if err := saveUnseen(List{Plugins: []Entry{
				{Spec: updated + "@latest"},
				{Spec: quiet + "@latest"},
				{Spec: mw, Options: map[string]any{"seatUntil": 2}},
			}}); err != nil {
				t.Fatal(err)
			}
			at := time.Now().Add(2 * time.Minute)
			if err := os.Chtimes(listPath(), at, at); err != nil {
				t.Fatal(err)
			}
			noticedDuring = checkList()
			return nil
		}

		if _, err := CheckUpdates(context.Background()); err != nil {
			t.Fatalf("CheckUpdates: %v", err)
		}
		if noticedDuring || hostStale.Load() {
			t.Fatalf("middleware-only options edit during install triggered checkList=%v hostStale=%v", noticedDuring, hostStale.Load())
		}
		Cached()
		Refreshed()
		if spy.unscopedCount() != 0 {
			t.Fatalf("middleware-only edit during install widened listing: %+v", spy.snapshot())
		}
	})
}

// TestCheckUpdatesFailedInstallDoesNotWidenOrRestart verifies that a failed
// auto-update (which rewrites/restores package.json or bun.lock without calling
// RestartFor) does not leave checkList thinking another magpie changed plugins.
func TestCheckUpdatesFailedInstallDoesNotWidenOrRestart(t *testing.T) {
	const (
		updated = "@magpie-community/opencode-zed-auth"
		quiet   = "@magpie-community/opencode-kiro-auth"
	)
	entries := []Entry{{Spec: updated + "@latest"}, {Spec: quiet + "@latest"}}
	prov := []Provider{
		{ID: "zed", Spec: updated + "@latest", Name: "Zed"},
		{ID: "kiro", Spec: quiet + "@latest", Name: "Kiro"},
	}
	spy := scopeSandbox(t, entries, prov)
	installedAt(t, updated, "0.1.2")
	installedAt(t, quiet, "0.2.0")
	checkList()
	hostStale.Store(false)

	wasLatest, wasInstall := latestOf, installNewest
	t.Cleanup(func() { latestOf, installNewest = wasLatest, wasInstall })
	latestOf = func(context.Context, []string) map[string]NPM {
		return versionsOnly(map[string]string{updated: "0.1.4", quiet: "0.2.0"})
	}
	installNewest = func(_ context.Context, pkg, ver string) error {
		writeBunFiles(t, `{"dependencies":{"`+pkg+`":"0.1.2"}}`, "restored-lock", time.Now().Add(time.Minute))
		Cached()
		return errors.New("simulated install failure")
	}

	if _, err := CheckUpdates(context.Background()); err == nil {
		t.Fatal("CheckUpdates succeeded, want simulated failure")
	}
	Cached()
	Refreshed()
	if hostStale.Load() {
		t.Fatal("failed auto-update set hostStale")
	}
	if len(spy.snapshot()) != 0 {
		t.Fatalf("failed auto-update triggered listings: %+v", spy.snapshot())
	}
}

// TestOwnInstallSiblingsKeepListingScoped checks InstallMissing, Add, Remove,
// Upgrade (git), and RemoveLeftover when Cached() runs after Bun writes
// package.json/bun.lock and before RestartFor runs (or with no restart needed).
func TestOwnInstallSiblingsKeepListingScoped(t *testing.T) {
	const (
		target = "@magpie-community/opencode-zed-auth"
		quiet  = "@magpie-community/opencode-kiro-auth"
	)
	setupFakeBun := func(t *testing.T, onRun func(args []string)) {
		t.Helper()
		origBun := bunCommand
		self, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv("MAGPIE_BUN", self)
		logf := filepath.Join(t.TempDir(), "bun.log")
		bunCommand = func(ctx context.Context, bun, dir string, args ...string) *exec.Cmd {
			onRun(args)
			cmd := exec.CommandContext(ctx, self, args...)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "MAGPIE_FAKE_BUN=1", "MAGPIE_FAKE_BUN_LOG="+logf, "BUN_INSTALL_CACHE_DIR="+installCacheDir())
			return cmd
		}
		t.Cleanup(func() { bunCommand = origBun })
	}

	t.Run("InstallMissing", func(t *testing.T) {
		entries := []Entry{{Spec: target + "@1.2.3"}, {Spec: quiet + "@0.2.0"}}
		prov := []Provider{
			{ID: "zed", Spec: target + "@1.2.3", Name: "Zed"},
			{ID: "kiro", Spec: quiet + "@0.2.0", Name: "Kiro"},
		}
		spy := scopeSandbox(t, entries, prov)
		installedAt(t, quiet, "0.2.0")
		checkList()
		hostStale.Store(false)

		var staleDuring int
		setupFakeBun(t, func(args []string) {
			writeBunFiles(t, `{"dependencies":{"`+target+`":"1.2.3"}}`, "missing-install", time.Now().Add(time.Minute))
			Cached()
			Refreshed()
			if hostStale.Load() {
				staleDuring++
			}
		})

		n, err := InstallMissing(context.Background())
		if err != nil || n != 1 {
			t.Fatalf("InstallMissing = %d, %v; want 1, nil", n, err)
		}
		Cached()
		Refreshed()
		if staleDuring > 0 || hostStale.Load() {
			t.Fatalf("InstallMissing set hostStale (during=%d, after=%v)", staleDuring, hostStale.Load())
		}
		if spy.unscopedCount() != 0 {
			t.Fatalf("InstallMissing triggered unscoped listing: %+v", spy.snapshot())
		}
		got := spy.snapshot()
		if len(got) != 1 || !slices.Equal(slices.Sorted(maps.Keys(got[0].scope.specs)), []string{target + "@1.2.3"}) {
			t.Fatalf("InstallMissing listings = %+v, want scoped to %s", got, target+"@1.2.3")
		}
	})

	t.Run("Add", func(t *testing.T) {
		entries := []Entry{{Spec: quiet + "@0.2.0"}}
		prov := []Provider{{ID: "kiro", Spec: quiet + "@0.2.0", Name: "Kiro"}}
		spy := scopeSandbox(t, entries, prov)
		installedAt(t, quiet, "0.2.0")
		checkList()
		hostStale.Store(false)

		var staleDuring int
		setupFakeBun(t, func(args []string) {
			writeBunFiles(t, `{"dependencies":{"`+target+`":"1.2.3"}}`, "add-install", time.Now().Add(time.Minute))
			Cached()
			Refreshed()
			if hostStale.Load() {
				staleDuring++
			}
		})

		if _, err := Add(context.Background(), target+"@1.2.3"); err != nil {
			t.Fatalf("Add: %v", err)
		}
		Cached()
		Refreshed()
		if staleDuring > 0 || hostStale.Load() {
			t.Fatalf("Add set hostStale (during=%d, after=%v)", staleDuring, hostStale.Load())
		}
		if spy.unscopedCount() != 0 {
			t.Fatalf("Add triggered unscoped listing: %+v", spy.snapshot())
		}
		got := spy.snapshot()
		if len(got) != 1 || !slices.Equal(slices.Sorted(maps.Keys(got[0].scope.specs)), []string{target + "@1.2.3"}) {
			t.Fatalf("Add listings = %+v, want scoped to %s", got, target+"@1.2.3")
		}
	})

	t.Run("Remove", func(t *testing.T) {
		entries := []Entry{{Spec: target + "@1.2.3"}, {Spec: quiet + "@0.2.0"}}
		prov := []Provider{
			{ID: "zed", Spec: target + "@1.2.3", Name: "Zed"},
			{ID: "kiro", Spec: quiet + "@0.2.0", Name: "Kiro"},
		}
		spy := scopeSandbox(t, entries, prov)
		installedAt(t, target, "1.2.3")
		installedAt(t, quiet, "0.2.0")
		checkList()
		hostStale.Store(false)

		var staleDuring int
		setupFakeBun(t, func(args []string) {
			writeBunFiles(t, `{"dependencies":{"`+quiet+`":"0.2.0"}}`, "after-remove", time.Now().Add(time.Minute))
			Cached()
			Refreshed()
			if hostStale.Load() {
				staleDuring++
			}
		})

		if err := Remove(context.Background(), target); err != nil {
			t.Fatalf("Remove: %v", err)
		}
		Cached()
		Refreshed()
		if staleDuring > 0 || hostStale.Load() {
			t.Fatalf("Remove set hostStale (during=%d, after=%v)", staleDuring, hostStale.Load())
		}
		if spy.unscopedCount() != 0 {
			t.Fatalf("Remove triggered unscoped listing: %+v", spy.snapshot())
		}
		got := spy.snapshot()
		if len(got) != 1 || !slices.Equal(slices.Sorted(maps.Keys(got[0].scope.specs)), []string{target + "@1.2.3"}) {
			t.Fatalf("Remove listings = %+v, want scoped to %s", got, target+"@1.2.3")
		}
	})

	t.Run("Upgrade git", func(t *testing.T) {
		const gitSpec = "github:owner/repo"
		entries := []Entry{{Spec: gitSpec}, {Spec: quiet + "@0.2.0"}}
		prov := []Provider{
			{ID: "gitprov", Spec: gitSpec, Name: "Git"},
			{ID: "kiro", Spec: quiet + "@0.2.0", Name: "Kiro"},
		}
		spy := scopeSandbox(t, entries, prov)
		installedAt(t, quiet, "0.2.0")
		baseTime := time.Now().Add(-30 * time.Minute)
		writeBunFiles(t,
			`{"dependencies":{"repo-pkg":"github:owner/repo"}}`,
			`"repo-pkg": ["repo-pkg@github:owner/repo#aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", {}]`,
			baseTime,
		)
		seeList(true)
		hostStale.Store(false)

		var staleDuring int
		origBun := bunCommand
		self, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv("MAGPIE_BUN", self)
		bunCommand = func(ctx context.Context, bun, dir string, args ...string) *exec.Cmd {
			writeBunFiles(t,
				`{"dependencies":{"repo-pkg":"github:owner/repo"}}`,
				`"repo-pkg": ["repo-pkg@github:owner/repo#bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", {}]`,
				baseTime.Add(2*time.Minute),
			)
			Cached()
			Refreshed()
			if hostStale.Load() {
				staleDuring++
			}
			cmd := exec.CommandContext(ctx, self, args...)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "MAGPIE_FAKE_BUN_NOOP=1")
			return cmd
		}
		t.Cleanup(func() { bunCommand = origBun })

		if err := Upgrade(context.Background(), gitSpec); err != nil {
			t.Fatalf("Upgrade(git): %v", err)
		}
		Cached()
		Refreshed()
		if staleDuring > 0 || hostStale.Load() {
			t.Fatalf("Upgrade(git) set hostStale (during=%d, after=%v)", staleDuring, hostStale.Load())
		}
		if spy.unscopedCount() != 0 {
			t.Fatalf("Upgrade(git) triggered unscoped listing: %+v", spy.snapshot())
		}
		got := spy.snapshot()
		if len(got) != 1 || !slices.Equal(slices.Sorted(maps.Keys(got[0].scope.specs)), []string{gitSpec}) {
			t.Fatalf("Upgrade(git) listings = %+v, want scoped to %s", got, gitSpec)
		}
	})

	t.Run("RemoveLeftover", func(t *testing.T) {
		const staleDep = "leftover-unused-pkg"
		entries := []Entry{{Spec: quiet + "@0.2.0"}}
		prov := []Provider{{ID: "kiro", Spec: quiet + "@0.2.0", Name: "Kiro"}}
		spy := scopeSandbox(t, entries, prov)
		installedAt(t, quiet, "0.2.0")
		writeBunFiles(t, `{"dependencies":{"`+quiet+`":"0.2.0","`+staleDep+`":"0.0.1"}}`, "with-leftover", time.Now().Add(-30*time.Minute))
		seeList(true)
		hostStale.Store(false)

		var staleDuring int
		setupFakeBun(t, func(args []string) {
			writeBunFiles(t, `{"dependencies":{"`+quiet+`":"0.2.0"}}`, "leftover-removed", time.Now().Add(time.Minute))
			Cached()
			Refreshed()
			if hostStale.Load() {
				staleDuring++
			}
		})

		if err := RemoveLeftover(context.Background(), staleDep); err != nil {
			t.Fatalf("RemoveLeftover: %v", err)
		}
		Cached()
		Refreshed()
		if staleDuring > 0 || hostStale.Load() {
			t.Fatalf("RemoveLeftover set hostStale (during=%d, after=%v)", staleDuring, hostStale.Load())
		}
		if len(spy.snapshot()) != 0 {
			t.Fatalf("RemoveLeftover triggered listings: %+v", spy.snapshot())
		}
	})
}

// TestCheckUpdatesConcurrentCachedRace exercises concurrent Cached()/checkList()
// polls while CheckUpdates writes package.json/bun.lock and finishes with
// RestartFor, verifying no races, no unscoped listings, and no leaked hostStale.
func TestCheckUpdatesConcurrentCachedRace(t *testing.T) {
	const (
		updated = "@magpie-community/opencode-zed-auth"
		quiet   = "@magpie-community/opencode-kiro-auth"
	)
	entries := []Entry{{Spec: updated + "@latest"}, {Spec: quiet + "@latest"}}
	prov := []Provider{
		{ID: "zed", Spec: updated + "@latest", Name: "Zed"},
		{ID: "kiro", Spec: quiet + "@latest", Name: "Kiro"},
	}
	spy := scopeSandbox(t, entries, prov)
	installedAt(t, quiet, "0.2.0")

	wasLatest, wasInstall := latestOf, installNewest
	t.Cleanup(func() { latestOf, installNewest = wasLatest, wasInstall })

	var stop atomic.Bool
	var pollers sync.WaitGroup
	for range 4 {
		pollers.Add(1)
		go func() {
			defer pollers.Done()
			for !stop.Load() {
				Cached()
			}
		}()
	}

	base := time.Now().Add(-time.Hour)
	for round := range 5 {
		installedAt(t, updated, "0.1.0")
		nextVer := "0.2." + string(rune('0'+round))
		latestOf = func(context.Context, []string) map[string]NPM {
			return versionsOnly(map[string]string{updated: nextVer, quiet: "0.2.0"})
		}
		installNewest = func(_ context.Context, pkg, ver string) error {
			base = base.Add(time.Minute)
			writeBunFiles(t, `{"dependencies":{"`+pkg+`":"`+ver+`"}}`, pkg+"@"+ver, base)
			installedAt(t, pkg, ver)
			return nil
		}
		if _, err := CheckUpdates(context.Background()); err != nil {
			stop.Store(true)
			pollers.Wait()
			t.Fatalf("round %d CheckUpdates: %v", round, err)
		}
		Cached()
		Refreshed()
	}
	stop.Store(true)
	pollers.Wait()
	Refreshed()

	if n := spy.unscopedCount(); n != 0 {
		t.Fatalf("concurrent CheckUpdates asked %d unscoped listings, want 0", n)
	}
	if hostStale.Load() {
		t.Fatal("hostStale left set after concurrent CheckUpdates")
	}
}

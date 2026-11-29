package agent

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/access"
	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/usage"
)

func TestPiBotLink(t *testing.T) {
	// Local loopback without LAN sharing omits key so Pi Bot uses its
	// keyless deterministic importedMagpieRoute (provider-link-magpie-<sha256>)
	// and sends Authorization: Bearer magpie-pibot automatically.
	got := PiBotLinkFor("http://127.0.0.1:3425", []string{"deepseek/deepseek-v4-pro", "anthropic/claude-opus-4-6"})
	want := "pibot://provider/import?chat=http%3A%2F%2F127.0.0.1%3A3425%2Fv1&model=deepseek%2Fdeepseek-v4-pro&models=deepseek%2Fdeepseek-v4-pro%2Canthropic%2Fclaude-opus-4-6&name=Magpie"
	if got != want {
		t.Fatalf("link\n got %s\nwant %s", got, want)
	}
	if PiBotLinkFor("http://127.0.0.1:3425/", []string{"deepseek/deepseek-v4-pro", "anthropic/claude-opus-4-6"}) != got {
		t.Fatal("trailing slash changed the link")
	}

	// Non-loopback private/HTTPS endpoints and localhost include the key
	// (Pi Bot's importedMagpieRoute applies only to 127.x and [::1]).
	for _, gw := range []string{"http://localhost:3425", "http://192.168.1.9:3425", "https://magpie.example.com"} {
		link := PiBotLinkFor(gw, []string{"a/m1"})
		if !strings.HasPrefix(link, PiBotScheme) {
			t.Fatalf("%s: got %q", gw, link)
		}
		v, err := url.ParseQuery(strings.TrimPrefix(link, PiBotScheme))
		if err != nil {
			t.Fatal(err)
		}
		if v.Get("key") != agentKeyAt("pibot", gw) {
			t.Errorf("%s: key %q, want %q", gw, v.Get("key"), agentKeyAt("pibot", gw))
		}
		if v.Get("chat") != gw+"/v1" {
			t.Errorf("%s: chat %q, want %q", gw, v.Get("chat"), gw+"/v1")
		}
	}

	// Unsupported gateway addresses or empty/invalid model lists produce no link.
	for _, bad := range []string{
		"", "http://example.com:3425", "http://127.0.0.1.evil.test:3425",
		"http://user:secret@127.0.0.1:3425", "http://127.0.0.1:3425/v1",
		"http://127.0.0.1:3425?a=1", "http://127.0.0.1:3425#frag",
		"http://127.0.0.1:0", "http://127.0.0.1:65536", "http://127.0.0.1:",
		"http://::1:3425", "ftp://127.0.0.1:3425",
	} {
		if link := PiBotLinkFor(bad, []string{"a/m1"}); link != "" {
			t.Errorf("unsupported gateway %q produced %s", bad, link)
		}
	}
	if link := PiBotLinkFor("http://127.0.0.1:3425", nil); link != "" {
		t.Fatalf("empty model list produced %s", link)
	}
	if link := PiBotLinkFor("http://127.0.0.1:3425", []string{"", "bad model", "-starts-with-dash", strings.Repeat("a", 201)}); link != "" {
		t.Fatalf("only invalid model ids produced %s", link)
	}
	const httpsPrefix = "https://"
	endpointAtLimit := httpsPrefix + strings.Repeat("a", piBotEndpointLimit-len(httpsPrefix)-len("/v1"))
	linkAtLimit := PiBotLinkFor(endpointAtLimit, []string{"a/m1"})
	if linkAtLimit == "" {
		t.Fatal("2048-byte chat endpoint was rejected")
	}
	values, err := url.ParseQuery(strings.TrimPrefix(linkAtLimit, PiBotScheme))
	if err != nil || len(values.Get("chat")) != piBotEndpointLimit {
		t.Fatalf("chat endpoint at limit: len=%d err=%v", len(values.Get("chat")), err)
	}
	endpointOverLimit := endpointAtLimit + "a"
	if link := PiBotLinkFor(endpointOverLimit, []string{"a/m1"}); link != "" {
		t.Fatalf("2049-byte chat endpoint produced a link of length %d", len(link))
	}

	// Deduplication, filtering invalid ids, and capping at 100 models.
	many := make([]string, 0, 125)
	many = append(many, "bad model", "a/m0", "a/m0")
	for i := 1; i <= 120; i++ {
		many = append(many, fmt.Sprintf("a/m%d", i))
	}
	capped := PiBotLinkFor("http://127.0.0.1:3425", many)
	v, err := url.ParseQuery(strings.TrimPrefix(capped, PiBotScheme))
	if err != nil {
		t.Fatal(err)
	}
	ms := strings.Split(v.Get("models"), ",")
	if len(ms) != piBotMaxModels || v.Get("model") != "a/m0" || ms[0] != "a/m0" || ms[len(ms)-1] != "a/m99" {
		t.Fatalf("capped models: len=%d model=%q first=%q last=%q", len(ms), v.Get("model"), ms[0], ms[len(ms)-1])
	}

	// URL length cap (16,384 bytes): stops adding models before exceeding it.
	longModels := make([]string, 100)
	for i := range longModels {
		longModels[i] = fmt.Sprintf("p/%03d-%s", i, strings.Repeat("x", 180))
	}
	bounded := PiBotLinkFor("http://127.0.0.1:3425", longModels)
	if bounded == "" || len(bounded) > piBotLinkLimit {
		t.Fatalf("bounded link length %d (limit %d)", len(bounded), piBotLinkLimit)
	}
}

func TestPiBotLinkRejectsInvalidPinnedKey(t *testing.T) {
	const lan = "http://192.168.1.9:3425"
	const loopback = "http://127.0.0.1:3425"
	previous := genActive.Load()
	t.Cleanup(func() { genActive.Store(previous) })
	for _, key := range []string{
		strings.Repeat("k", piBotMaxKeyLen+1),
		"key with edge space ",
		"key\nwith-control",
	} {
		for _, gw := range []string{lan, loopback} {
			genActive.Store(&genRun{base: gw, key: key})
			if link := PiBotLinkFor(gw, []string{"a/m1"}); link != "" {
				t.Errorf("invalid pinned key of length %d produced a link for %s", len(key), gw)
			}
		}
	}
	genActive.Store(nil)

	// The public loopback attribution key still uses Pi Bot's keyless route.
	if link := PiBotLinkFor(loopback, []string{"a/m1"}); link == "" || strings.Contains(link, "key=") {
		t.Fatalf("public loopback key was not omitted: %q", link)
	}
}

// Pi Bot 0.1.1's own URL parser and route classifier (testdata/pibot, copied
// from w01fb0ss/PiBot v0.1.1) must accept every link magpie produces:
// loopback keyless (provider-link-magpie-<sha256>), LAN with key, HTTPS,
// and 100-model / 16KB-capped links.
func TestPiBotLinkParsedAs0_1_1(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node to run Pi Bot's parser")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("MAGPIE_ADDR", "")

	runParser := func(link string) (out struct {
		Intent struct {
			Status  string `json:"status"`
			Request *struct {
				Name    string   `json:"name"`
				BaseURL string   `json:"baseUrl"`
				API     string   `json:"api"`
				Model   string   `json:"model"`
				Models  []string `json:"models"`
				Scope   string   `json:"scope"`
				Key     string   `json:"key"`
			} `json:"request"`
		} `json:"intent"`
		ImportedMagpie bool   `json:"importedMagpie"`
		ProviderID     string `json:"providerId"`
	}) {
		t.Helper()
		b, err := exec.Command(node, filepath.Join("testdata", "pibot", "provider-import-0.1.1.js"), link).Output()
		if err != nil {
			t.Fatalf("node failed on %s: %v", link, err)
		}
		if err := json.Unmarshal(b, &out); err != nil {
			t.Fatalf("%v: %s", err, b)
		}
		return out
	}

	// 1. Local loopback (127.0.0.1 and [::1]): keyless importedMagpieRoute.
	for _, gw := range []string{"http://127.0.0.1:3425", "http://[::1]:3425"} {
		link := PiBotLinkFor(gw, []string{"deepseek/deepseek-v4-pro", "anthropic/claude-opus-4-6"})
		r := runParser(link)
		if r.Intent.Status != "review" || r.Intent.Request == nil {
			t.Fatalf("%s: Pi Bot refused %s: %+v", gw, link, r)
		}
		req := r.Intent.Request
		if !r.ImportedMagpie || !strings.HasPrefix(r.ProviderID, "provider-link-magpie-") {
			t.Errorf("%s: importedMagpie=%v providerId=%q", gw, r.ImportedMagpie, r.ProviderID)
		}
		if req.Name != "Magpie" || req.API != "openai-completions" || req.BaseURL != gw+"/v1" || req.Key != "" || req.Model != "deepseek/deepseek-v4-pro" || len(req.Models) != 2 || req.Scope != "default" {
			t.Errorf("%s: parsed %+v", gw, req)
		}
	}

	// Pi Bot's parser accepts a valid 2048-character endpoint and refuses 2049.
	// A long path keeps the URL valid while exercising the schema's actual limit.
	endpointPrefix := "https://x.test/v1/"
	endpointAtLimit := endpointPrefix + strings.Repeat("p", piBotEndpointLimit-len(endpointPrefix))
	endpointLink := func(endpoint string) string {
		v := url.Values{}
		v.Set("name", "Magpie")
		v.Set("chat", endpoint)
		v.Set("model", "a/m1")
		v.Set("models", "a/m1")
		return PiBotScheme + v.Encode()
	}
	atLimit := runParser(endpointLink(endpointAtLimit))
	if atLimit.Intent.Status != "review" || atLimit.Intent.Request == nil || len(atLimit.Intent.Request.BaseURL) != piBotEndpointLimit {
		t.Fatalf("Pi Bot refused 2048-byte endpoint: status=%q request=%+v", atLimit.Intent.Status, atLimit.Intent.Request)
	}
	overLimit := runParser(endpointLink(endpointAtLimit + "p"))
	if overLimit.Intent.Status != "refused" {
		t.Fatalf("Pi Bot accepted 2049-byte endpoint: %+v", overLimit.Intent)
	}

	// The generated link counts the appended /v1 inside its endpoint limit too.
	generatedGW := "https://" + strings.Repeat("a", piBotEndpointLimit-len("https://")-len("/v1"))
	generated := runParser(PiBotLinkFor(generatedGW, []string{"a/m1"}))
	if generated.Intent.Status != "review" || generated.Intent.Request == nil || len(generated.Intent.Request.BaseURL) != piBotEndpointLimit {
		t.Fatalf("Pi Bot refused generated 2048-byte endpoint: status=%q request=%+v", generated.Intent.Status, generated.Intent.Request)
	}

	// 2. LAN with sharing on: carries the LAN key cleanly.
	t.Setenv("MAGPIE_ADDR", "192.168.1.9:3425")
	if err := access.ConfigureLAN(true, false); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { access.ConfigureLAN(false, false) })
	lan := access.LANSecret()
	lanLink := PiBotLinkFor("http://192.168.1.9:3425", []string{"a/m1"})
	r := runParser(lanLink)
	if r.Intent.Status != "review" || r.Intent.Request == nil || r.Intent.Request.Key != lan {
		t.Fatalf("LAN link: %+v (want key %q)", r, lan)
	}
	if r.ImportedMagpie || !strings.HasPrefix(r.ProviderID, "provider-link-") {
		t.Errorf("LAN providerId=%q importedMagpie=%v", r.ProviderID, r.ImportedMagpie)
	}

	// 3. Large model list hitting the 16KB URL limit still parses as review.
	longModels := make([]string, 100)
	for i := range longModels {
		longModels[i] = fmt.Sprintf("p/%03d-%s", i, strings.Repeat("x", 180))
	}
	bigLink := PiBotLinkFor("http://127.0.0.1:3425", longModels)
	rBig := runParser(bigLink)
	if rBig.Intent.Status != "review" || rBig.Intent.Request == nil || len(rBig.Intent.Request.Models) == 0 || len(rBig.Intent.Request.Models) >= 100 {
		t.Fatalf("big link: status=%q models=%d len=%d", rBig.Intent.Status, len(rBig.Intent.Request.Models), len(bigLink))
	}
}

// piBotSchema is Pi Bot's providers table (packages/storage/migrations/0001_init.sql).
const piBotSchema = `CREATE TABLE providers (
  id TEXT PRIMARY KEY, kind TEXT NOT NULL CHECK (kind IN ('builtin','custom')),
  config TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL
);`

func piBotFixture(t *testing.T, path string) *sql.DB {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA journal_mode=WAL; PRAGMA wal_autocheckpoint=0;" + piBotSchema); err != nil {
		t.Fatal(err)
	}
	return db
}

func piBotRow(t *testing.T, db *sql.DB, id, kind, baseURL string) {
	t.Helper()
	cfg, _ := json.Marshal(map[string]any{
		"id":      id,
		"name":    "Magpie",
		"baseUrl": baseURL,
		"api":     "openai-completions",
		"models":  []map[string]string{{"id": "deepseek/deepseek-v4-pro"}},
	})
	if _, err := db.Exec(`INSERT OR REPLACE INTO providers (id, kind, config, created_at, updated_at) VALUES (?, ?, ?, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`, id, kind, string(cfg)); err != nil {
		t.Fatal(err)
	}
}

func TestPiBotHas(t *testing.T) {
	gw := "http://127.0.0.1:3425"
	path := filepath.Join(t.TempDir(), "Pi Bot", "pibot.db")
	if has, known := piBotHas(path, gw); has || !known {
		t.Fatal("no database, yet has magpie or unknown")
	}
	db := piBotFixture(t, path)
	if has, known := piBotHas(path, gw); has || !known {
		t.Fatal("no providers, yet has magpie or unknown")
	}
	piBotRow(t, db, "openai", "builtin", "https://api.openai.com/v1")
	piBotRow(t, db, "other-port-prefix", "custom", "http://127.0.0.1:34250/v1")
	piBotRow(t, db, "other-port", "custom", "http://127.0.0.1:3426/v1")
	if has, known := piBotHas(path, gw); has || !known {
		t.Fatal("another provider or port counted as magpie")
	}

	// Running Pi Bot: row in WAL only, read from a copy without touching Pi Bot's folder.
	before := dirNames(t, filepath.Dir(path))
	piBotRow(t, db, "provider-link-magpie-abc123", "custom", gw+"/v1")
	if has, known := piBotHas(path, gw); !has || !known {
		t.Fatal("imported magpie provider in WAL of running Pi Bot not found")
	}
	if after := dirNames(t, filepath.Dir(path)); after != before {
		t.Fatalf("Pi Bot's folder changed: %s -> %s", before, after)
	}

	// Closed Pi Bot: WAL checkpointed and removed.
	if _, err := db.Exec("PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	os.Remove(path + "-wal")
	os.Remove(path + "-shm")
	before = dirNames(t, filepath.Dir(path))
	if has, known := piBotHas(path, gw); !has || !known {
		t.Fatal("magpie provider in closed Pi Bot database not found")
	}
	if after := dirNames(t, filepath.Dir(path)); after != before {
		t.Fatalf("Pi Bot's folder changed: %s -> %s", before, after)
	}

	// Built-in Magpie preset (id="magpie", kind="custom") and bare gateway without /v1.
	p2 := filepath.Join(t.TempDir(), "pibot.db")
	piBotRow(t, piBotFixture(t, p2), "magpie", "custom", gw)
	if has, known := piBotHas(p2, gw); !has || !known {
		t.Fatal("built-in magpie preset without /v1 not found")
	}
}

func TestPiBotUnreadableIsUnknown(t *testing.T) {
	dir := t.TempDir()
	junk := filepath.Join(dir, "pibot.db")
	if err := os.WriteFile(junk, []byte("not a database, mid-write"), 0o600); err != nil {
		t.Fatal(err)
	}
	if has, known := piBotHas(junk, "http://127.0.0.1:3425"); has || known {
		t.Fatalf("unreadable database: has=%v known=%v, want unknown", has, known)
	}

	other := filepath.Join(dir, "other.db")
	db, err := sql.Open("sqlite", other)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("CREATE TABLE x (a)"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if has, known := piBotHas(other, "http://127.0.0.1:3425"); has || known {
		t.Fatalf("missing providers table: has=%v known=%v, want unknown", has, known)
	}

	corrupt := filepath.Join(dir, "corrupt-json.db")
	cdb := piBotFixture(t, corrupt)
	if _, err := cdb.Exec(`INSERT INTO providers (id, kind, config, created_at, updated_at) VALUES ('bad', 'custom', '{half', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if has, known := piBotHas(corrupt, "http://127.0.0.1:3425"); has || known {
		t.Fatalf("corrupt config JSON: has=%v known=%v, want unknown", has, known)
	}
}

func TestPiBotDirNativeOSAndEnv(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	t.Setenv("PIBOT_DATA_DIR", "")

	cfg, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	switch runtime.GOOS {
	case "darwin", "windows":
		if got, want := piBotDir(runtime.GOOS, home), filepath.Join(cfg, "Pi Bot"); got != want {
			t.Errorf("%s: got %q, want %q", runtime.GOOS, got, want)
		}
	default:
		if got, want := piBotDir(runtime.GOOS, home), filepath.Join(home, ".local", "share", "pi-bot"); got != want {
			t.Errorf("native default: got %q, want %q", got, want)
		}
	}
	xdg := filepath.Join(home, "custom-share")
	t.Setenv("XDG_DATA_HOME", xdg)
	if runtime.GOOS != "darwin" && runtime.GOOS != "windows" {
		if got, want := piBotDir(runtime.GOOS, home), filepath.Join(xdg, "pi-bot"); got != want {
			t.Errorf("native XDG_DATA_HOME: got %q, want %q", got, want)
		}
	}
	override := filepath.Join(home, "my-pibot")
	t.Setenv("PIBOT_DATA_DIR", override)
	for _, goos := range []string{"darwin", "windows", "linux"} {
		if got := piBotDir(goos, home); got != override {
			t.Errorf("%s PIBOT_DATA_DIR: got %q, want %q", goos, got, override)
		}
	}
}

func TestPiBotDetectAndCatalogLink(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	t.Setenv("PIBOT_DATA_DIR", "")
	t.Setenv("MAGPIE_ADDR", "127.0.0.1:3425")
	plantApp(t, filepath.Join(home, "Applications"), "Pi Bot.app", "app.pibot.desktop")

	ud := piBotDir(piBotOS, home)
	a := pibot(home)
	if a.detect() {
		t.Fatal("detected with no Pi Bot data")
	}
	if a.Dir != ud {
		t.Fatalf("Pi Bot's folder %s, want %s", a.Dir, ud)
	}
	if has, known := a.Added(); has || !known {
		t.Fatalf("never run: has=%v known=%v, want known no", has, known)
	}
	// Empty directory alone doesn't detect Pi Bot; gui-instance or pibot.db does.
	if err := os.MkdirAll(ud, 0o700); err != nil {
		t.Fatal(err)
	}
	if a.detect() {
		t.Fatal("empty directory detected as Pi Bot")
	}
	db := piBotFixture(t, piBotDB(ud))
	if !a.detect() {
		t.Fatal("Pi Bot with pibot.db not detected")
	}
	if has, known := a.Added(); has || !known {
		t.Fatalf("no magpie provider: has=%v known=%v, want known no", has, known)
	}
	piBotRow(t, db, "magpie", "custom", "http://127.0.0.1:3425/v1")
	if has, known := pibot(home).Added(); !has || !known {
		t.Fatalf("magpie added: has=%v known=%v", has, known)
	}

	// Without providers configured, Import returns "" (Pi Bot requires >= 1 model).
	if link := a.Import(); link != "" {
		t.Fatalf("no providers configured, yet Import returned %s", link)
	}
	// With a chat provider configured, Import builds a valid link carrying its chat model.
	if err := provider.Save(provider.Provider{
		ID: "p", Name: "P", Key: "kp", Models: []string{"m1"}, Chat: "http://127.0.0.1:1/v1",
	}); err != nil {
		t.Fatal(err)
	}
	link := a.Import()
	if !strings.HasPrefix(link, PiBotScheme) || !strings.Contains(link, "model=p%2Fm1") {
		t.Fatalf("Import with provider: %q", link)
	}
	// Usage attribution: magpie-pibot maps back to pibot.
	if gateway.TokenFor("pibot") != "magpie-pibot" || usage.AgentOf("pibot") != "pibot" {
		t.Fatalf("attribution: token=%q agent=%q", gateway.TokenFor("pibot"), usage.AgentOf("pibot"))
	}
}

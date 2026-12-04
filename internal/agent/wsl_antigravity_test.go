package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/edit"
	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/provider"
)

func TestWSLAntigravityCatalogKeepsEachStartModel(t *testing.T) {
	home := antigravityHome(t)
	fakeWSLNet(t, "172.20.0.1/20")
	chat := "http://127.0.0.1:1/v1"
	var ids []string
	var entries []catalog.Model
	for i := range 40 {
		id := fmt.Sprintf("model-%02d", i)
		ids = append(ids, id)
		entries = append(entries, catalog.Model{ID: id, Efforts: []string{"low", "medium", "high"}})
	}
	if err := provider.Save(provider.Provider{ID: "wsl-models", Name: "WSL models", Key: "k", Chat: chat, Models: ids}); err != nil {
		t.Fatal(err)
	}
	if err := catalog.SaveLive("wsl-models", chat, entries); err != nil {
		t.Fatal(err)
	}
	const probe = "home:/home/me\nfile:.antigravity-server/bin/*/language_server\nnet:nat\nroute:default via 172.20.0.1 dev eth0\n"
	t.Cleanup(FakeWSL(map[string]string{"Ubuntu": probe, "Debian": probe},
		map[string]string{"Ubuntu": t.TempDir(), "Debian": t.TempDir()}))
	apps := map[string]*Agent{"Native": antigravity(home)}
	for _, d := range wslDistros() {
		apps[d.Name] = wslAgent(wslKindOf("antigravity"), d)
	}
	starts := map[string]string{"Native": "model-36", "Ubuntu": "model-38", "Debian": "model-39"}
	for name, id := range starts {
		a := apps[name]
		if a == nil {
			t.Fatalf("%s Antigravity was not found", name)
		}
		if err := a.Field("model").Set("magpie/wsl-models/" + id); err != nil {
			t.Fatal(err)
		}
	}
	ubuntuKey, _ := edit.GetJSON(apps["Ubuntu"].Path, "gateway.apiKey")
	debianKey, _ := edit.GetJSON(apps["Debian"].Path, "gateway.apiKey")
	if ubuntuKey == "" || ubuntuKey != debianKey || ubuntuKey == agentKey("antigravity") {
		t.Fatal("the NAT distros should use the same WSL key, distinct from the native key")
	}
	handler := gateway.New().Front()
	for name, id := range starts {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(home, ".gemini", "config", "config.json")
			if name != "Native" {
				path = apps[name].Path
			}
			source, _ := edit.GetJSON(path, antigravitySource)
			key, _ := edit.GetJSON(path, "gateway.apiKey")
			req := httptest.NewRequest(http.MethodGet, source, nil)
			req.RemoteAddr = "127.0.0.1:7000"
			if name != "Native" {
				req.RemoteAddr = "172.20.0.10:7000"
				req = req.WithContext(context.WithValue(req.Context(), http.LocalAddrContextKey,
					&net.TCPAddr{IP: net.ParseIP("172.20.0.1"), Port: 3425}))
			}
			req.Header.Set("Authorization", "Bearer "+key)
			resp := httptest.NewRecorder()
			handler.ServeHTTP(resp, req)
			var got struct {
				List []struct{ ModelID string } `json:"list"`
			}
			if err := json.Unmarshal(resp.Body.Bytes(), &got); resp.Code != http.StatusOK || err != nil {
				t.Fatalf("catalog response: %d %s", resp.Code, resp.Body.String())
			}
			if len(got.List) != gateway.AntigravityMenuMax {
				t.Fatalf("catalog has %d entries, want %d", len(got.List), gateway.AntigravityMenuMax)
			}
			var models []string
			for _, m := range got.List {
				models = append(models, m.ModelID)
			}
			for _, level := range []string{"low", "medium", "high"} {
				want := "wsl-models/" + id + ":" + level
				if !slices.Contains(models, want) {
					t.Errorf("%s start model %q missing from %v", name, want, models)
				}
			}
		})
	}
}

// A distro with no agent magpie sets up, only the data of the Antigravity
// app connected to it from Windows (its language server runs there and
// keeps ~/.gemini/antigravity in the distro; @guyng35955 on X), is kept,
// so internal/sessions reads its conversations; one with neither isn't.
func TestWSLAntigravityHome(t *testing.T) {
	syncHome(t)
	for _, dir := range []string{".gemini/antigravity", ".gemini/antigravity-insiders"} {
		if want := `[ -d "$HOME/` + dir + `" ] && echo dir:` + dir + `; `; !strings.Contains(wslProbeScript(), want) {
			t.Fatalf("the probe doesn't look for %s:\n%s", dir, wslProbeScript())
		}
	}
	root := t.TempDir()
	t.Cleanup(FakeWSL(
		map[string]string{"Ubuntu": "home:/home/me\ndir:.gemini/antigravity\n", "Debian": "home:/home/me\n"},
		map[string]string{"Ubuntu": root, "Debian": t.TempDir()}))

	hs := wslHomes()
	if len(hs) != 1 || hs[0].Distro != "Ubuntu" || hs[0].Home != filepath.Join(root, "home", "me") || !hs[0].Running {
		t.Fatalf("homes %+v, want Ubuntu's alone", hs)
	}
	if len(wslAgents()) != 0 {
		t.Fatalf("the Antigravity app's data made an agent row: %v", wslAgents())
	}
}

// The Antigravity app's WSL mode (leezi52033 on X): the app stays on
// Windows and runs its language server in the distro, installed at
// $HOME/.antigravity-server/bin/<version>/language_server (its
// dist/wsl.js, 2.35.1). The probe finds the app by that server, run here
// in a real sh over a home with it, with Antigravity IDE's remote server
// beside it, and with a server that can't be run; and ~/.gemini, or the
// app's data alone, makes no row.
func TestWSLAntigravityFound(t *testing.T) {
	k := wslKindOf("antigravity")
	if k.in == nil || k.file != ".antigravity-server/bin/*/language_server" {
		t.Fatalf("no Antigravity kind: %+v", k)
	}
	if d := parseProbe("U", "home:/home/me\nfile:.antigravity-server/bin/*/language_server\n"); d == nil || !k.found(*d) {
		t.Fatal("not found by its language server")
	}
	for _, p := range []string{"dir:.gemini\n", "dir:.gemini/antigravity\n", "dir:.gemini/antigravity-cli\n", "bin:agy /home/me/.local/bin/agy\n"} {
		if d := parseProbe("U", "home:/home/me\n"+p); d != nil && k.found(*d) {
			t.Errorf("found by %q", p)
		}
	}
	if runtime.GOOS == "windows" {
		return // the probe's sh is the distro's
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	probe := func(home string) bool {
		t.Helper()
		cmd := exec.Command(sh, "-c", wslProbeScript())
		cmd.Env = []string{"HOME=" + home, "PATH=/usr/bin:/bin"}
		out, _ := cmd.CombinedOutput()
		d := parseProbe("U", string(out))
		return d != nil && k.found(*d)
	}
	ide, bad, app := t.TempDir(), t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(ide, ".antigravity-server", "bin", "1a2b3c", "node"), "")
	os.Chmod(filepath.Join(ide, ".antigravity-server", "bin", "1a2b3c", "node"), 0o755)
	writeFile(t, filepath.Join(ide, ".gemini", "antigravity", "x.pb"), "")
	writeFile(t, filepath.Join(bad, ".antigravity-server", "bin", "2.35.1", "language_server"), "")
	writeFile(t, filepath.Join(app, ".antigravity-server", "bin", "2.35.1", "language_server"), "")
	os.Chmod(filepath.Join(app, ".antigravity-server", "bin", "2.35.1", "language_server"), 0o755)
	if probe(ide) || probe(bad) || !probe(app) {
		t.Fatalf("IDE's %v, unrunnable %v, the app's %v", probe(ide), probe(bad), probe(app))
	}
}

// The path the app's language server reads its gateway from, with both
// values: on this machine, ~/.gemini/config/config.json (and 2.29's
// ~/.antigravity/settings.json) at the gateway's own address with
// Antigravity's key; in WSL mode, the distro's ~/.gemini/config/config.json
// at the gateway as the distro reaches it under NAT, with the WSL key —
// what was never written, so the app asked for a Google sign-in. An
// organisation's admin file and AGY_LLM_GATEWAY_URL are each system's own.
func TestWSLAntigravityPick(t *testing.T) {
	home := antigravityHome(t)
	fakeWSLNet(t, "172.20.0.1/20")
	native := antigravity(home)
	if err := native.Field("model").Set("magpie/anth/claude-sonnet-5"); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{filepath.Join(home, ".gemini", "config", "config.json"), filepath.Join(home, ".antigravity", "settings.json")} {
		if u, _ := edit.GetJSON(p, "gateway.url"); u != gateway.URL() {
			t.Fatalf("%s: url %q", p, u)
		}
		if k, _ := edit.GetJSON(p, "gateway.apiKey"); k != agentKey("antigravity") {
			t.Fatalf("%s: key %q", p, k)
		}
	}
	mine := readFile(filepath.Join(home, ".gemini", "config", "config.json"))

	d, dhome := agyDistro(t, "")
	d.Has = map[string]bool{"file:.antigravity-server/bin/*/language_server": true}
	a := wslAgent(wslKindOf("antigravity"), d)
	if a.ID != "antigravity@wsl:Ubuntu" || a.ListsFor() != "antigravity" || a.Path != filepath.Join(dhome, ".gemini", "config", "config.json") {
		t.Fatalf("%s %s %s", a.ID, a.ListsFor(), a.Path)
	}
	if err := a.Field("model").Set("magpie/anth/claude-sonnet-5"); err != nil {
		t.Fatal(err)
	}
	gw := "http://172.20.0.1:" + gateway.Port()
	key := agentKeyAt("antigravity", gw)
	if !strings.HasPrefix(key, "wsl-") || !strings.HasSuffix(key, "-antigravity") || key == agentKey("antigravity") {
		t.Fatalf("key %q", key)
	}
	cfg := filepath.Join(dhome, ".gemini", "config", "config.json")
	for k, want := range map[string]string{"gateway.enabled": "true", "gateway.url": gw, "gateway.apiKey": key, "gateway.wireProtocol": "openai",
		"models.listSource": gw + "/v1/models?format=" + gateway.AntigravityFormat + "&wsl=Ubuntu"} {
		if v, _ := edit.GetJSON(cfg, k); v != want {
			t.Fatalf("%s = %q, want %q:\n%s", k, v, want, readFile(cfg))
		}
	}
	if m, _ := edit.GetJSON(cfg, "models.defaultModelId"); !strings.Contains(m, "claude-sonnet-5") {
		t.Fatalf("model %q", m)
	}
	if _, err := os.Stat(filepath.Join(dhome, ".antigravity")); !os.IsNotExist(err) {
		t.Fatal("a ~/.antigravity in the distro, which no WSL-mode app reads")
	}
	if got := a.Field("model").Get(); got != "magpie/anth/claude-sonnet-5" {
		t.Fatalf("model %q", got)
	}
	if readFile(filepath.Join(home, ".gemini", "config", "config.json")) != mine {
		t.Fatal("this machine's config.json was written for the distro")
	}
	if c := a.Check(); c != "" {
		t.Fatal(c)
	}
	if c := native.Check(); c != "" {
		t.Fatal(c)
	}

	// each system's admin file and variable are its own
	admin := filepath.Join(t.TempDir(), "admin_settings.json")
	was := antigravityAdminPath
	antigravityAdminPath = func() string { return admin }
	t.Cleanup(func() { antigravityAdminPath = was })
	writeFile(t, admin, `{"gateway":{"url":"https://gateway.cymbal.com"}}`)
	t.Setenv("AGY_LLM_GATEWAY_URL", "https://env.cymbal.com")
	if c := native.Check(); !strings.Contains(c, "admin_settings.json") {
		t.Fatalf("native with an admin gateway: %q", c)
	}
	if c := a.Check(); c != "" {
		t.Fatalf("Windows' admin file or variable read for the distro: %q", c)
	}
	if agyThroughApp(d.place("agy@wsl:Ubuntu"))() != "Antigravity" {
		t.Fatal("the distro's agy isn't through its app")
	}
	writeFile(t, filepath.Join(d.Root, "etc", "antigravity", "admin_settings.json"), `{"gateway":{"url":"https://gateway.cymbal.com"}}`)
	if c := a.Check(); !strings.Contains(c, "/etc/antigravity/admin_settings.json") {
		t.Fatalf("the distro's admin file: %q", c)
	}
	if agyThroughApp(d.place("agy@wsl:Ubuntu"))() != "" {
		t.Fatal("the distro's agy through an app its admin file takes elsewhere")
	}
	os.Remove(filepath.Join(d.Root, "etc", "antigravity", "admin_settings.json"))

	// WSL restarted on another address: Check says so, and a sync follows
	d.Gateway = "172.20.5.1"
	a = wslAgent(wslKindOf("antigravity"), d)
	if a.Check() == "" {
		t.Fatal("the old address passes")
	}
	if err := a.Sync(); err != nil {
		t.Fatal(err)
	}
	moved := "http://172.20.5.1:" + gateway.Port()
	if u, _ := edit.GetJSON(cfg, "gateway.url"); u != moved {
		t.Fatalf("url after the move %q", u)
	}
	if s, _ := edit.GetJSON(cfg, "models.listSource"); !strings.HasPrefix(s, moved+"/") {
		t.Fatalf("catalog after the move %q", s)
	}
	if c := a.Check(); c != "" {
		t.Fatal(c)
	}

	// off magpie: the distro's gateway off, this machine's still on
	if err := a.Field("model").Set(""); err != nil {
		t.Fatal(err)
	}
	if on, _ := edit.GetJSON(cfg, "gateway.enabled"); on == "true" {
		t.Fatalf("still on:\n%s", readFile(cfg))
	}
	if !newAgyFile(filepath.Join(home, ".gemini", "config", "config.json")).wired() {
		t.Fatal("this machine's went off with the distro's")
	}
}

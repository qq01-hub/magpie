package agent

// Pi Bot (w01fb0ss/PiBot, an Electron desktop app whose Bots run on pi)
// keeps its model providers in its own SQLite database (pibot.db), their
// keys encrypted, so there is nothing for magpie to write. It takes a new
// one through its provider import link, which opens a confirmation dialog
// for the user to review and pick which Bots switch to it:
//
//	pibot://provider/import?name=Magpie&chat=<gw>/v1&model=<id>&models=<ids>[&key=<k>]
//
// (parseProviderImportUrl in apps/desktop/src/main/window/provider-import-url.ts
// and registerProviderImport in packages/models/src/brain/settings/provider-import.ts,
// Pi Bot 0.1.1). On a loopback 127.x or [::1] gateway without a custom key,
// leaving key out activates Pi Bot's keyless importedMagpieRoute, which gives
// the provider a deterministic id (provider-link-magpie-<sha256>, so another
// click adds models instead of duplicating the provider) and sends
// Authorization: Bearer magpie-pibot on every request. So magpie's row is
// that link, carrying only chat models, and whether Pi Bot already has the
// gateway (from this link, its built-in Magpie preset, or a custom provider),
// read from pibot.db and never written.

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"unicode"

	"github.com/yetone/magpie/internal/appdir"
	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/lazyre"
	"github.com/yetone/magpie/internal/sessions"
	_ "github.com/yetone/magpie/internal/sqlitedb"
)

// PiBotScheme begins every Pi Bot provider import link.
const PiBotScheme = "pibot://provider/import?"

const (
	// Pi Bot's PROVIDER_IMPORT_LINK_LIMIT and ProviderImportRequestSchema limits
	// (packages/protocol-base/src/providers/import-link.ts).
	piBotLinkLimit     = 16384
	piBotEndpointLimit = 2048
	piBotMaxModels     = 100
	piBotMaxKeyLen     = 4096
)

var (
	// piBotModelIDRe matches Pi Bot's modelId schema.
	piBotModelIDRe = lazyre.New(`^[A-Za-z0-9][A-Za-z0-9._:/@+~-]{0,199}$`)
	// piBotOS is the OS piBotDir resolves paths for; tests override it.
	piBotOS = runtime.GOOS
)

// PiBotHasModels reports whether magpie currently offers at least one chat
// model valid for Pi Bot's import link.
func PiBotHasModels() bool { return len(piBotCatalogModels()) > 0 }

// piBotCatalogModels are the chat model ids magpie serves to Pi Bot that
// satisfy Pi Bot's modelId schema, in catalog order without duplicates.
func piBotCatalogModels() []string {
	ms := sharedModels("pibot")
	if len(ms) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(ms))
	out := make([]string, 0, min(len(ms), piBotMaxModels))
	for _, m := range ms {
		if !piBotModelIDRe.MatchString(m.ID) || seen[m.ID] {
			continue
		}
		seen[m.ID] = true
		out = append(out, m.ID)
		if len(out) >= piBotMaxModels {
			break
		}
	}
	return out
}

// PiBotLink is the link that opens Pi Bot's provider import confirmation
// dialog with the gateway at gw and magpie's chat models. It returns ""
// when gw is not an endpoint Pi Bot accepts or when magpie has no valid
// chat models to offer (Pi Bot's import link requires at least one model).
func PiBotLink(gw string) string { return PiBotLinkFor(gw, piBotCatalogModels()) }

// PiBotLinkFor builds Pi Bot's provider import link for gw and models,
// capping models at Pi Bot's 100-model and 16,384-byte URL limits.
func PiBotLinkFor(gw string, models []string) string {
	origin, magpieLoopback, ok := piBotGatewayOrigin(gw)
	if !ok || len(origin)+len("/v1") > piBotEndpointLimit {
		return ""
	}
	valid := make([]string, 0, min(len(models), piBotMaxModels))
	seen := make(map[string]bool, len(models))
	for _, id := range models {
		if !piBotModelIDRe.MatchString(id) || seen[id] {
			continue
		}
		seen[id] = true
		valid = append(valid, id)
		if len(valid) >= piBotMaxModels {
			break
		}
	}
	if len(valid) == 0 {
		return ""
	}
	v := url.Values{}
	v.Set("name", "Magpie")
	v.Set("chat", origin+"/v1")
	v.Set("model", valid[0])
	// On a local 127.x / [::1] gateway with magpie's public attribution token,
	// leave key out so Pi Bot activates its keyless importedMagpieRoute
	// (deterministic provider-link-magpie-<sha256> id and Bearer magpie-pibot).
	// On LAN/HTTPS, localhost, or whenever a real gateway key is needed, pass it.
	k := agentKeyAt("pibot", gw)
	if k != "" && !piBotValidKey(k) {
		return ""
	}
	if k != "" && !(magpieLoopback && k == gateway.TokenFor("pibot")) {
		v.Set("key", k)
	}
	picked := make([]string, 0, len(valid))
	var link string
	for _, id := range valid {
		picked = append(picked, id)
		v.Set("models", strings.Join(picked, ","))
		cand := PiBotScheme + v.Encode()
		if len(cand) > piBotLinkLimit {
			break
		}
		link = cand
	}
	return link
}

// piBotGatewayOrigin checks that gw matches Pi Bot's parseProviderImportEndpoint
// rules (https anywhere, or http on loopback, private IPv4 or IPv6 ULA; no
// userinfo, query, fragment, port 0, or sub-path) and returns its canonical
// origin plus whether it qualifies for Pi Bot's keyless importedMagpieRoute
// (http on 127.x.y.z or [::1], excluding localhost).
func piBotGatewayOrigin(gw string) (origin string, magpieLoopback, ok bool) {
	if gw == "" || strings.ContainsAny(gw, " \t\r\n\\?#") {
		return "", false, false
	}
	u, err := url.Parse(gw)
	if err != nil || u.User != nil || u.ForceQuery || u.RawQuery != "" || u.Fragment != "" {
		return "", false, false
	}
	if u.Path != "" && u.Path != "/" {
		return "", false, false
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", false, false
	}
	host := strings.ToLower(u.Hostname())
	if host == "" || strings.HasSuffix(u.Host, ":") {
		return "", false, false
	}
	if strings.Contains(host, ":") && !strings.HasPrefix(u.Host, "[") {
		return "", false, false
	}
	var portStr string
	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return "", false, false
		}
		if !((scheme == "http" && n == 80) || (scheme == "https" && n == 443)) {
			portStr = ":" + strconv.Itoa(n)
		}
	}
	if scheme == "http" {
		if host == "localhost" {
			// valid import endpoint, but Pi Bot's importedMagpieRoute excludes localhost
		} else if ip, err := netip.ParseAddr(host); err == nil {
			switch {
			case ip.Is4() && ip.As4()[0] == 127:
				magpieLoopback = true
			case ip.Is6() && ip.IsLoopback():
				magpieLoopback = true
			case ip.IsPrivate():
			default:
				return "", false, false
			}
		} else {
			return "", false, false
		}
	}
	formattedHost := host
	if strings.Contains(host, ":") {
		formattedHost = "[" + host + "]"
	}
	return scheme + "://" + formattedHost + portStr, magpieLoopback, true
}

func piBotValidKey(k string) bool {
	if len(k) == 0 || len(k) > piBotMaxKeyLen || strings.TrimSpace(k) != k {
		return false
	}
	for _, r := range k {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// piBotDir is Pi Bot's data folder (resolveDataDir in
// packages/storage/src/database/data-dir.ts): PIBOT_DATA_DIR when set, else
// ~/Library/Application Support/Pi Bot on macOS, %APPDATA%\Pi Bot on Windows,
// and $XDG_DATA_HOME/pi-bot (~/.local/share/pi-bot) on Linux.
func piBotDir(goos, home string) string {
	if d := appdir.Getenv("PIBOT_DATA_DIR"); d != "" {
		return d
	}
	switch goos {
	case "darwin", "windows":
		d, err := os.UserConfigDir()
		if err != nil {
			return ""
		}
		return filepath.Join(d, "Pi Bot")
	default:
		base := appdir.Getenv("XDG_DATA_HOME")
		if base == "" {
			if home == "" {
				return ""
			}
			base = filepath.Join(home, ".local", "share")
		}
		return filepath.Join(base, "pi-bot")
	}
}

func piBotDB(dir string) string { return filepath.Join(dir, "pibot.db") }

// piBotRan reports whether Pi Bot has initialized data in dir: either its
// database (pibot.db) or its GUI instance folder (gui-instance).
func piBotRan(dir string) bool {
	return dir != "" && (isFile(piBotDB(dir)) || isDir(filepath.Join(dir, "gui-instance")))
}

// piBotHas reports whether Pi Bot's database at path has a custom provider
// whose baseUrl points at the gateway gw (covering Pi Bot's built-in Magpie
// preset, an imported pibot://provider/import route, or a custom provider).
// Read untouched (WAL mode, sessions.OpenUntouched); no database is no, and
// one that can't be read or parsed is unknown (known false), never "not added".
func piBotHas(path, gw string) (has, known bool) {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return false, true
	} else if err != nil {
		return false, false
	}
	db, done, err := sessions.OpenUntouched(path)
	if err != nil {
		return false, false
	}
	defer done()
	rows, err := db.Query(`SELECT config FROM providers WHERE kind = 'custom'`)
	if err != nil {
		return false, false
	}
	defer rows.Close()
	known = true
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return false, false
		}
		var cfg struct {
			BaseURL string `json:"baseUrl"`
		}
		if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
			known = false
			continue
		}
		if piBotSameGateway(cfg.BaseURL, gw) {
			return true, true
		}
	}
	if err := rows.Err(); err != nil {
		return false, false
	}
	return false, known
}

// piBotSameGateway reports whether baseURL points at gateway gw (either gw
// itself or gw/v1, with or without a trailing slash), comparing scheme, host
// and port so another port with the same prefix (34250 vs 3425) never matches.
func piBotSameGateway(baseURL, gw string) bool {
	bu, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return false
	}
	gu, err := url.Parse(strings.TrimSpace(gw))
	if err != nil {
		return false
	}
	if !strings.EqualFold(bu.Scheme, gu.Scheme) || !strings.EqualFold(bu.Hostname(), gu.Hostname()) {
		return false
	}
	if effectivePort(bu) != effectivePort(gu) {
		return false
	}
	p := strings.TrimRight(bu.Path, "/")
	return p == "" || p == "/v1"
}

func effectivePort(u *url.URL) string {
	if p := u.Port(); p != "" {
		return p
	}
	switch strings.ToLower(u.Scheme) {
	case "http":
		return "80"
	case "https":
		return "443"
	}
	return ""
}

func pibot(home string) *Agent {
	dir := piBotDir(piBotOS, home)
	db := piBotDB(dir)
	st := &dbStatus{has: piBotHas}
	return &Agent{
		ID: "pibot", Name: "Pi Bot", Icon: "pibot-color",
		Aliases: []string{"pi-bot"},
		Dir:     dir, Path: dir,
		detect: func() bool { return piBotRan(dir) && !macAppRemoved("pibot") },
		Import: func() string { return PiBotLink(gateway.URL()) },
		Added:  func() (bool, bool) { return st.read(db, gateway.URL()) },
	}
}

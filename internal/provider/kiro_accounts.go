package provider

// PLUGIN-SERVED (see AGENTS.md): Kiro ("kiro") is a deprecated built-in
// subscription served by its plugin, @magpie-community/opencode-kiro-auth,
// once moved onto it (provider.Moved; the default for a new sign-in). A
// moved one's sign-ins, models, requests and usage are all the plugin's,
// never this code's (only the move, in migrate*.go, still reads its
// accounts). A fix here alone doesn't reach those users; fix the plugin
// (github.com/magpie-community/plugins, packages/kiro) and raise the mover's
// min in internal/provider/migrate_kiro.go.

// Several Kiro subscriptions. kiro-cli and the Kiro IDE keep one account,
// which magpie only ever reads. Each account magpie signs in gets a home of
// its own holding its kiro-auth-token.json, refreshed there, so each refresh
// token has one holder. logins.json names those homes; Kiro's own account is
// remembered there too, with no home, so it can stand behind another or be
// turned off.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// kiroTokenFile is what an account's home holds, in the IDE's shape.
const kiroTokenFile = "kiro-auth-token.json"

// kiroAccountsDir holds the homes of the Kiro accounts magpie signed in.
func kiroAccountsDir() string { return filepath.Join(filepath.Dir(Path()), "kiro") }

// kiroLegacyPath is where magpie kept the one Kiro account it signed in
// before it kept several (v0.1.374).
func kiroLegacyPath() string { return filepath.Join(filepath.Dir(Path()), kiroTokenFile) }

// kiroLogin is a Kiro account and the home it is signed in in, "" for
// kiro-cli's or the IDE's.
type kiroLogin struct {
	Login
	Home string
}

// kiroOwnUser is who kiro-cli's or the IDE's sign-in is, "" for none; until
// Kiro has said, it is named for what it is.
func kiroOwnUser() string {
	if _, ok := readKiroAt("", ""); !ok {
		return ""
	}
	user, _ := kiroIdentity("", "")
	return firstNonEmpty(user, "Kiro account")
}

// kiroLogins lists the Kiro accounts that are signed in, the first in use
// first, then the rest as they were added.
func kiroLogins() []kiroLogin {
	kiroAdoptLegacy()
	var out []kiroLogin
	for _, l := range sideLogins("kiro", kiroOwnUser(), func(l savedLogin) bool {
		_, ok := readKiroAt("", l.Home)
		return l.Home != "" && ok
	}) {
		out = append(out, kiroLogin{l.Login, l.saved.Home})
	}
	return out
}

// kiroAdoptLegacy moves the account magpie kept alone into a home of its
// own, among the rest, once Kiro says whose it is; until it can, the file
// stays where it was and is tried again a few minutes on.
func kiroAdoptLegacy() {
	kiroAdopt.Lock()
	defer kiroAdopt.Unlock()
	old := kiroLegacyPath()
	if time.Since(kiroAdopt.tried) < 5*time.Minute {
		return
	}
	if _, err := os.Stat(old); err != nil {
		return
	}
	kiroAdopt.tried = time.Now()
	home, err := newKiroHome()
	if err != nil {
		return
	}
	file := filepath.Join(home, kiroTokenFile)
	if err := moveKiroToken(old, file); err != nil {
		removeKiroHome(home)
		return
	}
	if _, err := addKiroLogin(home); err != nil {
		_ = moveKiroToken(file, old)
		removeKiroHome(home)
	}
}

// moveKiroToken moves a token file; across volumes os.Rename fails, so
// the bytes are copied and the old file removed only once the copy is
// written. A failure leaves the old file as it was.
func moveKiroToken(from, to string) error {
	if err := os.Rename(from, to); err == nil {
		return nil
	} else if !errors.Is(err, syscall.EXDEV) {
		return err
	}
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := writePrivate(to, b); err != nil {
		return err
	}
	return os.Remove(from)
}

var kiroAdopt struct {
	sync.Mutex
	tried time.Time
}

// newKiroHome makes the home a further Kiro account is signed in in.
func newKiroHome() (string, error) {
	home := filepath.Join(kiroAccountsDir(), strings.ToLower(strings.NewReplacer("-", "", "_", "").Replace(randomToken(9))))
	return home, os.MkdirAll(home, 0o700)
}

// validKiroHomeName is the name newKiroHome gives a home: lower-case
// letters and digits, from randomToken(9) with "-" and "_" taken out.
func validKiroHomeName(name string) bool {
	if len(name) != 12 {
		return false
	}
	for _, r := range name {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

// removeKiroHome deletes a home magpie made, and nothing else: only a
// single directory of the name newKiroHome gives, directly in the
// accounts folder and not a link out of it.
func removeKiroHome(home string) {
	if home == "" {
		return
	}
	dir := kiroAccountsDir()
	rel, err := filepath.Rel(dir, home)
	if err != nil || rel == "." || rel != filepath.Base(rel) || strings.ContainsRune(rel, filepath.Separator) || !validKiroHomeName(rel) {
		return
	}
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return
	}
	if realHome, err := filepath.EvalSymlinks(home); err == nil && filepath.Dir(realHome) != realDir {
		return
	}
	_ = os.RemoveAll(home)
}

// addKiroLogin keeps the account just signed in in home, in use beside the
// others, once Kiro says whose it is. Signed in again, an account keeps
// the newer home.
func addKiroLogin(home string) (string, error) {
	user, plan := askKiroIdentity("", home)
	if user == "" {
		return "", errors.New("signed in, but Kiro didn't say whose account it is; try again")
	}
	kiroSaidNow("", home, user, plan)
	return user, addSideLogin(savedLogin{Agent: "kiro", User: user, Plan: plan, Home: home}, kiroOwnUser(),
		func(l savedLogin) { removeKiroHome(l.Home) })
}

// kiroSaved is a Kiro sign-in of magpie's as it is kept: the IDE's shape, with
// an AWS sign-in's client beside it.
type kiroSaved struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresAt    string `json:"expiresAt"`
	AuthMethod   string `json:"authMethod"` // social | IdC
	Provider     string `json:"provider"`   // Google, Github, BuilderId, Enterprise
	Region       string `json:"region,omitempty"`
	ProfileArn   string `json:"profileArn,omitempty"`
	ClientID     string `json:"clientId,omitempty"`
	ClientSecret string `json:"clientSecret,omitempty"`
}

// readKiroFile reads a sign-in made in magpie.
func readKiroFile(path string) (kiroCred, bool) {
	b, err := readAccountFile(path)
	if err != nil {
		return kiroCred{}, false
	}
	var t kiroSaved
	if json.Unmarshal(b, &t) != nil || t.AccessToken == "" {
		return kiroCred{}, false
	}
	c := kiroCred{access: t.AccessToken, refresh: t.RefreshToken, region: t.Region, profile: t.ProfileArn,
		clientID: t.ClientID, clientSecret: t.ClientSecret, idePath: path, builderID: strings.EqualFold(t.Provider, "BuilderId")}
	// a file that says when it runs out, in a form not read, is unknown:
	// not fresh, so the token is refreshed rather than used until refused
	if t.ExpiresAt != "" && strings.TrimSpace(t.ExpiresAt) != "" {
		c.expires, _ = time.Parse(time.RFC3339Nano, t.ExpiresAt)
		c.expiresRead = true
	}
	if c.region == "" {
		c.region = "us-east-1"
	}
	switch {
	case strings.EqualFold(t.AuthMethod, "IdC") && c.clientID != "":
		c.method = "idc"
	case strings.EqualFold(t.AuthMethod, "IdC"):
		// an IdC sign-in without its client can't be refreshed as one:
		// not taken as a social sign-in, which would refresh it wrongly
		return kiroCred{}, false
	default:
		c.method, c.social = "social", true
	}
	return c, true
}

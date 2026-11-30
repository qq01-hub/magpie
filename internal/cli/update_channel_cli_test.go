package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yetone/magpie/internal/settings"
	"github.com/yetone/magpie/internal/update"
)

// magpie update channel stable|daily|every saves Settings' Update channel
// (ssharpcc on X); with nothing after it, it only says which; anything
// else is refused and nothing is saved.
func TestUpdateChannelCmd(t *testing.T) {
	groupsHome(t)
	for _, c := range []struct {
		args []string
		want string
		bad  bool
	}{
		{[]string{"update", "channel"}, "", false},
		{[]string{"update", "channel", "stable"}, "stable", false},
		{[]string{"update", "channel"}, "stable", false},
		{[]string{"update", "channel", "beta"}, "stable", true},
		{[]string{"update", "channel", "stable", "every"}, "stable", true},
		{[]string{"update", "channel", "every"}, "", false},
		{[]string{"update", "channel", "Stable"}, "stable", false},
		{[]string{"update", "channel", "all"}, "", false},
		{[]string{"update", "channel", "daily"}, "daily", false},
		{[]string{"update", "channel", "Daily"}, "daily", false},
		{[]string{"update", "channel", "weekly"}, "daily", true},
	} {
		err := updateCmd(c.args)
		if (err != nil) != c.bad {
			t.Fatalf("%v: %v", c.args, err)
		}
		if got := settings.Load().UpdateChannel; got != c.want {
			t.Fatalf("%v: saved %q, want %q", c.args, got, c.want)
		}
	}
}

// A settings.json that can't be read is never written over by it.
func TestUpdateChannelKeepsCorruptSettings(t *testing.T) {
	groupsHome(t)
	if err := os.MkdirAll(settings.Dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	original := []byte(`{"theme":"dark","githubToken":"SYNTHETIC_PRIVATE_TOKEN"`)
	if err := os.WriteFile(settings.Path(), original, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := updateCmd([]string{"update", "channel", "stable"}); err == nil {
		t.Error("the command reported success with corrupt settings")
	}
	if after, err := os.ReadFile(settings.Path()); err != nil || !bytes.Equal(after, original) {
		t.Errorf("the command overwrote the corrupt settings: %v", err)
	}
}

// magpie update check --channel asks for the named channel without saving it
// and still stops before it would download or replace magpie.
func TestUpdateCheckTakesChannelWithoutSavingIt(t *testing.T) {
	for _, c := range []struct {
		name       string
		saved      string
		args       []string
		wantQuery  string
		release    string
		wantOutput string
	}{
		{
			name:       "every over stable",
			saved:      settings.UpdateStable,
			args:       []string{"update", "check", "--channel", "every", "--proxy", "direct", "--mirror=https://mirror.example/", "--addr", "127.0.0.1:1", "--force"},
			release:    "0.1.5101",
			wantOutput: "update channel every offers 0.1.5101 (you have 0.1.4656)",
		},
		{
			name:       "stable over every",
			args:       []string{"update", "--proxy=direct", "--channel=stable", "check", "--mirror", "https://mirror.example/", "--addr=127.0.0.1:1"},
			wantQuery:  "channel=stable",
			release:    "0.1.4572",
			wantOutput: "update channel stable offers 0.1.4572 (you have 0.1.4656)",
		},
		{
			name:       "daily over stable",
			saved:      settings.UpdateStable,
			args:       []string{"update", "--addr", "127.0.0.1:1", "check", "--proxy", "direct", "--mirror", "https://mirror.example/", "--channel=daily"},
			wantQuery:  "channel=daily",
			release:    "0.1.4800",
			wantOutput: "update channel daily offers 0.1.4800 (you have 0.1.4656)",
		},
		{
			name:       "every older than installed",
			saved:      settings.UpdateStable,
			args:       []string{"update", "check", "--channel", "every"},
			release:    "0.1.4572",
			wantOutput: "update channel every offers 0.1.4572 (you have 0.1.4656)",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			groupsHome(t)
			if err := settings.Save(settings.Settings{UpdateChannel: c.saved}); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(settings.Path())
			if err != nil {
				t.Fatal(err)
			}

			var gotQuery atomic.Value
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotQuery.Store(r.URL.RawQuery)
				json.NewEncoder(w).Encode(update.Release{
					Version: c.release,
					URL:     "https://github.com/yetone/magpie-releases/releases/tag/v" + c.release,
				})
			}))
			defer srv.Close()
			t.Setenv("MAGPIE_UPDATE_FEED", srv.URL)

			wasVersion, wasExecutable, wasReplace := version, updateExecutable, updateReplaceBinary
			t.Cleanup(func() {
				version, updateExecutable, updateReplaceBinary = wasVersion, wasExecutable, wasReplace
			})
			version = "0.1.4656"
			installed := false
			updateExecutable = func() (string, error) {
				installed = true
				return "", errors.New("the check looked for an executable")
			}
			updateReplaceBinary = func(context.Context, *update.Release) error {
				installed = true
				return errors.New("the check replaced magpie")
			}

			out, err := stdoutOf(t, func() error { return updateCmd(c.args) })
			if err != nil {
				t.Fatal(err)
			}
			if got, _ := gotQuery.Load().(string); got != c.wantQuery {
				t.Errorf("feed asked %q, want %q", got, c.wantQuery)
			}
			if !strings.Contains(out, c.wantOutput) {
				t.Errorf("output %q doesn't contain %q", out, c.wantOutput)
			}
			if strings.Contains(out, "updates once") || strings.Contains(out, "magpie update channel") {
				t.Errorf("the one-off check suggests changing the saved setting: %q", out)
			}
			if installed {
				t.Error("the one-off check continued into an update")
			}
			if after, err := os.ReadFile(settings.Path()); err != nil || !bytes.Equal(after, before) {
				t.Errorf("the one-off check changed settings: %v", err)
			}
			if got := settings.Load().UpdateChannel; got != c.saved {
				t.Errorf("saved channel became %q, want %q", got, c.saved)
			}
		})
	}
}

// An unknown channel, or --channel without check, stops before the feed asks
// for a release, settings are saved, or an update starts.
func TestUpdateCheckChannelRefusesBeforeSideEffects(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
	}{
		{"unknown channel", []string{"update", "check", "--channel", "beta"}},
		{"missing channel", []string{"update", "check", "--channel"}},
		{"channel takes the next flag", []string{"update", "check", "--channel", "--proxy", "direct"}},
		{"proxy takes the channel flag", []string{"update", "check", "--proxy", "--channel", "every"}},
		{"without check", []string{"update", "--channel", "every"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			groupsHome(t)
			if err := settings.Save(settings.Settings{UpdateChannel: settings.UpdateStable}); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(settings.Path())
			if err != nil {
				t.Fatal(err)
			}

			var asked atomic.Bool
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				asked.Store(true)
				json.NewEncoder(w).Encode(update.Release{Version: "0.1.5101"})
			}))
			defer srv.Close()
			t.Setenv("MAGPIE_UPDATE_FEED", srv.URL)

			wasReplace := updateReplaceBinary
			t.Cleanup(func() { updateReplaceBinary = wasReplace })
			installed := false
			updateReplaceBinary = func(context.Context, *update.Release) error {
				installed = true
				return errors.New("the refused check replaced magpie")
			}

			if err := updateCmd(c.args); err == nil {
				t.Fatal("the command reported success")
			}
			if asked.Load() {
				t.Error("the feed was asked")
			}
			if installed {
				t.Error("the command continued into an update")
			}
			if after, err := os.ReadFile(settings.Path()); err != nil || !bytes.Equal(after, before) {
				t.Errorf("the refused check changed settings: %v", err)
			}
		})
	}
}

// magpie update --help names the one-off channel check.
func TestUpdateHelpNamesOneOffChannel(t *testing.T) {
	help := helpFor([]string{"update", "--help"})
	for _, want := range []string{
		"magpie update [check [--channel stable|daily|every]]",
		"--channel with check reports that channel's release once without saving it, downloading or installing",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("update help doesn't contain %q:\n%s", want, help)
		}
	}
}

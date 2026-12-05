package agent

// Codex reads a model_context_window or model_auto_compact_token_limit in
// its config.toml before the window and threshold magpie's catalog gives
// each model (codexcat: context_window, auto_compact_token_limit, from
// Long conversations): the first becomes every model's window, and Codex
// compacts at 90% of it; the second is where it compacts, whatever the
// catalog says (codex-rs models-manager with_config_overrides). A guide
// for a third-party model that puts model_context_window = 128000 there
// kept every Codex conversation compacting near 128K while Long
// conversations said 544K (zgjfjfl on Discord, 10-31). The value is the
// user's, so magpie never takes it out on its own: Long conversations
// names it, and takes it out when the user asks (DropCodexCompactHolds).

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/yetone/magpie/internal/edit"
)

// codexCompactKeys are the config keys Codex reads before the catalog's
// window and threshold.
var codexCompactKeys = []string{"model_context_window", "model_auto_compact_token_limit"}

// CodexCompactHold is one such key in a Codex config: at the top level, or
// in the profile the config picks ([profiles.<Profile>]).
type CodexCompactHold struct {
	Path    string `json:"path"`
	Key     string `json:"key"`
	Profile string `json:"profile,omitempty"`
	Value   string `json:"value"`
}

// CodexCompactHeld is the keys this machine's Codex config (home "" is the
// user's) has that come before Long conversations.
func CodexCompactHeld(home string) []CodexCompactHold {
	path := filepath.Join(here(tuneHome(home)).codexHome(), "config.toml")
	var out []CodexCompactHold
	for _, k := range codexCompactKeys {
		if v, ok := edit.GetTOMLTop(path, k); ok {
			out = append(out, CodexCompactHold{Path: path, Key: k, Value: compactValue(v)})
		}
	}
	if p, _ := edit.GetTOMLTop(path, "profile"); p != "" {
		t, _ := edit.GetTOMLTable(path, "profiles."+tomlQuoted(p))
		for _, k := range codexCompactKeys {
			if v, ok := t[k]; ok {
				out = append(out, CodexCompactHold{Path: path, Key: k, Profile: p, Value: compactValue(v)})
			}
		}
	}
	return out
}

// codexCompactCheck retires a previous tune write before a new explicit pick
// replaces it. An apply timestamp does not prove ownership of a config key
func codexCompactCheck(home string) (func() error, error) {
	p := hostCodexPlace(home)
	if _, err := codexTopOf(p.path); err != nil {
		return nil, err
	}
	var undo func() error
	key := tuneKey("codex", TuneCompact, "")
	if st, ok := tuneStashed("codex", TuneCompact, ""); ok {
		if v, has := p.get(); has && strings.Trim(v, `"'`) == st.Set {
			raw := stashShared()[key]
			undo = func() error {
				if err := edit.SetTOMLTop(p.path, edit.KV{Path: p.key, Value: tomlRaw(compactValue(v))}); err != nil {
					return err
				}
				return stash(map[string]string{key: raw})
			}
			var err error
			if st.Had {
				err = edit.SetTOMLTop(p.path, edit.KV{Path: p.key, Value: tomlRaw(compactValue(st.Raw))})
			} else {
				err = edit.DelTOMLTop(p.path, p.key)
			}
			if err != nil {
				return nil, err
			}
			if err := forget(key); err != nil {
				return nil, errors.Join(err, undo())
			}
		} else if err := forget(key); err != nil {
			return nil, err
		}
	}
	if err := codexCompactHeldError(home); err != nil {
		return nil, err
	}
	return undo, nil
}

func codexCompactHeldError(home string) error {
	holds := CodexCompactHeld(home)
	if len(holds) == 0 {
		return nil
	}
	parts := make([]string, 0, len(holds))
	for _, h := range holds {
		key := h.Key + " = " + h.Value
		if h.Profile != "" {
			key = "[profiles." + h.Profile + "] " + key
		}
		parts = append(parts, key)
	}
	return fmt.Errorf("%s overrides Long conversations with %s, take it out before changing Codex's compaction settings", holds[0].Path, strings.Join(parts, ", "))
}

// DropCodexCompactHolds takes those keys out of the config, so Codex
// compacts where Long conversations says.
func DropCodexCompactHolds(home string) error {
	for _, h := range CodexCompactHeld(home) {
		var err error
		if h.Profile == "" {
			err = edit.DelTOMLTop(h.Path, h.Key)
		} else {
			err = edit.DelTOMLKey(h.Path, "profiles."+tomlQuoted(h.Profile), h.Key)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// CodexModel is the magpie model this machine's Codex config runs (home ""
// is the user's): the profile's the config picks, else the top-level one,
// as Codex reads them; "" when Codex runs a model of its own provider.
// Long conversations can't compact past that model's own window: Codex
// compacts at 90% of it (zgjfjfl on Discord, 10-31: a relay's gpt-6-A).
func CodexModel(home string) string {
	path := filepath.Join(here(tuneHome(home)).codexHome(), "config.toml")
	m, _ := edit.GetTOMLTop(path, "model")
	p, _ := edit.GetTOMLTop(path, "model_provider")
	if name, _ := edit.GetTOMLTop(path, "profile"); name != "" {
		t, _ := edit.GetTOMLTable(path, "profiles."+tomlQuoted(name))
		m, p = cmp.Or(t["model"], m), cmp.Or(t["model_provider"], p)
	}
	if p != magpieID {
		return ""
	}
	return m
}

// compactValue is a size as written (128_000 too), or the text as it is.
func compactValue(v string) string {
	v = strings.TrimSpace(v)
	if n, err := strconv.Atoi(strings.ReplaceAll(v, "_", "")); err == nil {
		return strconv.Itoa(n)
	}
	return v
}

// tomlQuoted is a table name part, quoted when it isn't a bare key.
func tomlQuoted(s string) string {
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
			return strconv.Quote(s)
		}
	}
	return s
}

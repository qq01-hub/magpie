package gui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/provider"
)

// baranwang on X: a routing group showed each member's subscription
// quota, but none for a member another computer's magpie serves (a
// Remote magpie provider). Each such member now names the cards it is
// served by there (memberJSON.Cards): the remote's id, a slash and the
// provider path of the model as the remote lists it, which is the id the
// remote's cards have here (/api/usage/quotas, through RemoteCards). The
// Routing page draws a bar from them as it does from a provider's own
// (routing-group-remote-plans.test.cjs). Both magpies are fakes: this
// one's in a sandbox home, the remote an httptest server.
func TestGroupMemberOnARemoteNamesItsCards(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	var asked atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sk-magpie-office" && r.Header.Get("X-Api-Key") != "sk-magpie-office" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodGet || r.URL.Path != provider.RemoteCardsPath {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		asked.Add(1)
		json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": []provider.SubscriptionQuota{
			{Provider: "codex", Name: "ChatGPT", Kind: "subscription", User: "a@remote.example", Windows: []provider.QuotaWindow{{Name: "7 days", Used: 38}}},
			{Provider: "claude", Name: "Claude", Kind: "subscription", User: "b@remote.example", Windows: []provider.QuotaWindow{{Name: "7 days", Used: 10}}},
			{Provider: "claude", Name: "Claude", Kind: "subscription", User: "c@remote.example", Windows: []provider.QuotaWindow{{Name: "7 days", Used: 30}}},
			// a relay's key, its plan told at the relay's own id there
			{Provider: "relay", Name: "Relay", Kind: "plan", Windows: []provider.QuotaWindow{{Name: "Month", Used: 50}}},
		}})
	}))
	t.Cleanup(remote.Close)
	t.Cleanup(provider.ForgetRemoteCardsForTest)
	provider.ForgetRemoteCardsForTest()
	if err := provider.Save(provider.Provider{ID: "office", Name: "Office", Preset: provider.RemoteMagpiePreset, Key: "sk-magpie-office", Chat: remote.URL}); err != nil {
		t.Fatal(err)
	}
	if err := provider.Save(provider.Provider{ID: "a", Name: "A", Key: "ka", Chat: "http://127.0.0.1:1/v1", Models: []string{"gpt-6"}}); err != nil {
		t.Fatal(err)
	}
	p, err := provider.Find("office")
	if err != nil {
		t.Fatal(err)
	}
	// the remote's list, as it names its models: provider/model
	if err := catalog.SaveLive(p.ID, p.Chat, []catalog.Model{{ID: "codex/gpt-6"}, {ID: "claude/opus-5"}, {ID: "relay/strata/m"}, {ID: "solo"}}); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	groupRoutes(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("POST", "/api/groups/save", strings.NewReader(
		`{"id":"mix","name":"Mix","routing":"order","members":["office/codex/gpt-6","office/claude/opus-5","office/relay/strata/m","office/solo","a/gpt-6"]}`)))
	if w.Code != 200 {
		t.Fatalf("save: %d %s", w.Code, w.Body)
	}
	var g *groupJSON
	st := groupsState()
	for i := range st.Groups {
		if st.Groups[i].ID == "mix" {
			g = &st.Groups[i]
		}
	}
	if g == nil {
		t.Fatalf("no group mix: %+v", st.Groups)
	}
	want := map[string][]string{
		"office/codex/gpt-6":    {"office/codex"},
		"office/claude/opus-5":  {"office/claude"},
		"office/relay/strata/m": {"office/relay/strata"},
		"office/solo":           nil, // no provider before its name there
		"a/gpt-6":               nil, // this computer's own provider
	}
	got := map[string][]string{}
	for _, m := range g.Info {
		got[m.ID] = m.Cards
		if m.ID != "a/gpt-6" && (m.Provider != "office" || !m.Ready) {
			t.Errorf("%s: served by %q, ready %v", m.ID, m.Provider, m.Ready)
		}
	}
	for id, c := range want {
		if !slices.Equal(got[id], c) {
			t.Errorf("%s: cards %q, want %q", id, got[id], c)
		}
	}
	// the ids are the cards' as this computer has them from the remote
	cards := map[string]int{}
	for _, q := range provider.RemoteCards(context.Background()) {
		if q.From == "Office" && len(q.Windows) > 0 {
			cards[q.Provider]++
		}
	}
	if cards["office/codex"] != 1 || cards["office/claude"] != 2 || cards["office/relay"] != 1 {
		t.Fatalf("the remote's cards here: %v", cards)
	}
	// a member's cards, or the nearest parent's (the relay's plan), are there
	for id, cs := range want {
		for _, c := range cs {
			found := false
			for k := c; strings.Contains(k, "/"); k = k[:strings.LastIndex(k, "/")] {
				if cards[k] > 0 {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%s: no card at %s or a parent of it", id, c)
			}
		}
	}
	if asked.Load() != 1 {
		t.Errorf("the remote asked %d times, want 1", asked.Load())
	}
	// a routing group of the remote's has members on several of its
	// providers, and another provider has no remote cards
	if c := provider.RemoteCardOf(*p, "group/auto-x"); c != "" {
		t.Errorf("a remote's group: %q", c)
	}
	if c := provider.RemoteCardOf(*p, "auto/gpt-6"); c != "" {
		t.Errorf("a remote's auto group: %q", c)
	}
	if a, _ := provider.Find("a"); provider.RemoteCardOf(*a, "x/y") != "" {
		t.Error("a provider that is no Remote magpie named cards")
	}
}

// Issue #8903: a routing group member that is a Remote magpie's own routing
// group (office/group/astra, office/auto/pool, or a chained remote's group
// office/home/group/fast) names the cards of every provider the remote's list
// told in magpie_cards, while a remote too old to tell magpie_cards (or one
// that told an empty list) names none: unknown stays unknown.
func TestGroupMemberRemoteGroupNamesItsCards(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == provider.RemoteCardsPath {
			json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": []provider.SubscriptionQuota{
				{Provider: "codex", Name: "ChatGPT", Kind: "subscription", User: "a@remote.example", Windows: []provider.QuotaWindow{{Name: "7 days", Used: 38}}},
				{Provider: "home/claude", Name: "Claude · Home", Kind: "subscription", From: "Home", User: "b@remote.example", Via: []string{"home-self", "office-self"}, Windows: []provider.QuotaWindow{{Name: "7 days", Used: 20}}},
				{Provider: "relay", Name: "Relay", Kind: "plan", Windows: []provider.QuotaWindow{{Name: "Month", Used: 50}}},
				{Provider: "kiro", Name: "Kiro", Kind: "subscription", User: "k@remote.example", Windows: []provider.QuotaWindow{{Name: "7 days", Used: 10}}},
			}})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": []map[string]any{
			{"id": "group/astra", "object": "model", "owned_by": "office", "magpie_by": "routing group", "magpie_cards": []string{"codex", "home/claude", "relay/strata"}},
			{"id": "auto/pool", "object": "model", "owned_by": "office", "magpie_by": "routing group", "magpie_cards": []string{"codex"}},
			{"id": "home/group/fast", "object": "model", "owned_by": "office", "magpie_by": "routing group", "magpie_cards": []string{"home/claude"}},
			{"id": "group/empty", "object": "model", "owned_by": "office", "magpie_by": "routing group", "magpie_cards": []string{}},
			{"id": "group/old", "object": "model", "owned_by": "office", "magpie_by": "routing group"},
			{"id": "auto/old", "object": "model", "owned_by": "office"},
			{"id": "home/group/old", "object": "model", "owned_by": "office", "magpie_by": "routing group"},
			{"id": "codex/gpt-6", "object": "model", "owned_by": "codex", "magpie_by": "ChatGPT"},
		}})
	}))
	t.Cleanup(remote.Close)
	t.Cleanup(provider.ForgetRemoteCardsForTest)
	provider.ForgetRemoteCardsForTest()
	if err := provider.Save(provider.Provider{
		ID: "office", Name: "Office", Preset: provider.RemoteMagpiePreset, Key: "sk-magpie-office", Chat: remote.URL,
		Unlisted: true,
		Models:   []string{"group/astra", "auto/pool", "home/group/fast", "group/empty", "group/old", "auto/old", "home/group/old", "codex/gpt-6"},
	}); err != nil {
		t.Fatal(err)
	}
	p, err := provider.Find("office")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Fetch(context.Background()); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	groupRoutes(mux)
	save := httptest.NewRecorder()
	mux.ServeHTTP(save, httptest.NewRequest("POST", "/api/groups/save", strings.NewReader(
		`{"id":"mix","name":"Mix","routing":"order","members":["office/group/astra","office/auto/pool","office/home/group/fast","office/group/empty","office/group/old","office/auto/old","office/home/group/old","office/codex/gpt-6"]}`)))
	if save.Code != 200 {
		t.Fatalf("save: %d %s", save.Code, save.Body)
	}
	get := httptest.NewRecorder()
	mux.ServeHTTP(get, httptest.NewRequest("GET", "/api/groups", nil))
	if get.Code != 200 {
		t.Fatalf("get: %d %s", get.Code, get.Body)
	}
	var resp struct {
		Groups []struct {
			ID   string `json:"id"`
			Info []struct {
				ID       string          `json:"id"`
				Provider string          `json:"provider"`
				Ready    bool            `json:"ready"`
				Cards    json.RawMessage `json:"cards"`
			} `json:"memberInfo"`
		} `json:"groups"`
	}
	if err := json.Unmarshal(get.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"office/group/astra":     {"office/codex", "office/home/claude", "office/relay/strata"},
		"office/auto/pool":       {"office/codex"},
		"office/home/group/fast": {"office/home/claude"},
		"office/group/empty":     nil,
		"office/group/old":       nil,
		"office/auto/old":        nil,
		"office/home/group/old":  nil,
		"office/codex/gpt-6":     {"office/codex"},
	}
	found := false
	for _, g := range resp.Groups {
		if g.ID != "mix" {
			continue
		}
		found = true
		for _, m := range g.Info {
			if m.Provider != "office" || !m.Ready {
				t.Errorf("%s: provider=%q ready=%v", m.ID, m.Provider, m.Ready)
			}
			w, ok := want[m.ID]
			if !ok {
				t.Errorf("unexpected member %s", m.ID)
				continue
			}
			if len(w) == 0 {
				if len(m.Cards) != 0 {
					t.Errorf("%s: cards = %s, want omitted", m.ID, m.Cards)
				}
				continue
			}
			var got []string
			if err := json.Unmarshal(m.Cards, &got); err != nil {
				t.Errorf("%s: cards = %s, want string array %q (%v)", m.ID, m.Cards, w, err)
				continue
			}
			if !slices.Equal(got, w) {
				t.Errorf("%s: cards = %q, want %q", m.ID, got, w)
			}
		}
	}
	if !found {
		t.Fatalf("no group mix in response")
	}
	// every told card id resolves to a card (or its parent) returned by RemoteCards
	cards := map[string]int{}
	for _, q := range provider.RemoteCards(context.Background()) {
		if q.From == "Office" && len(q.Windows) > 0 {
			cards[q.Provider]++
		}
	}
	if cards["office/codex"] != 1 || cards["office/home/claude"] != 1 || cards["office/relay"] != 1 || cards["office/kiro"] != 0 {
		t.Fatalf("remote cards here: %v", cards)
	}
	for _, c := range want["office/group/astra"] {
		matched := false
		for k := c; strings.Contains(k, "/"); k = k[:strings.LastIndex(k, "/")] {
			if cards[k] > 0 {
				matched = true
				break
			}
		}
		if !matched {
			t.Errorf("told card %s has no card or parent in RemoteCards: %v", c, cards)
		}
	}
}

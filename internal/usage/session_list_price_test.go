package usage

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/provider"
	"github.com/yetone/magpie/internal/sessions"
	"github.com/yetone/magpie/internal/settings"
)

// The same omp file feeds Sessions and Usage, including a model reached
// through two providers in one session and catalog pairs with no price
func TestSessionProviderPricesMatchSessionsAndUsage(t *testing.T) {
	home := sessionHomeOf(t)
	if err := os.WriteFile(catalog.CachePath(), []byte(`{
		"openai":{"id":"openai","models":{"gpt-6-astra":{"id":"gpt-6-astra","cost":{"input":2,"output":0}}}},
		"openrouter":{"id":"openrouter","models":{"typesafe/jev-1.14":{"id":"typesafe/jev-1.14","cost":{"input":0.042,"output":0}},"gpt-6-astra":{"id":"gpt-6-astra","cost":{"input":4,"output":0}},"openai/gpt-6-astra":{"id":"openai/gpt-6-astra","cost":{"input":4,"output":0}}}},
		"nano-gpt":{"id":"nano-gpt","models":{"typesafe/jev-1.14":{"id":"typesafe/jev-1.14","cost":{"input":0.2,"output":0}},"gpt-6-astra":{"id":"gpt-6-astra","cost":{"input":8,"output":0}},"openai/gpt-6-astra":{"id":"openai/gpt-6-astra","cost":{"input":8,"output":0}}}},
		"vivgrid":{"id":"vivgrid","models":{"typesafe/jev-1.15":{"id":"typesafe/jev-1.15"}}}}
	`), 0o600); err != nil {
		t.Fatal(err)
	}
	catalog.Reset()
	now := holdClock(t, time.Date(2026, 9, 30, 12, 0, 0, 0, time.Local))
	write := func(id, model string, providers ...string) {
		t.Helper()
		var b strings.Builder
		fmt.Fprintf(&b, `{"type":"session","id":%q,"cwd":"/work/omp","timestamp":%q}`+"\n", id, now.Add(-time.Hour).Format(time.RFC3339))
		for i, p := range providers {
			fmt.Fprintf(&b, `{"type":"model_usage","id":%q,"timestamp":%q,"provider":%q,"model":%q,"usage":{"input":100000,"output":20000,"cacheRead":0,"cacheWrite":0}}`+"\n", fmt.Sprintf("%s-call-%d", id, i), now.Add(-30*time.Minute).Format(time.RFC3339), p, model)
		}
		dir := filepath.Join(home, ".omp", "agent", "sessions", "--work-omp--")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "2026-09-30_"+id+".jsonl"), []byte(b.String()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("mixed", "typesafe/jev-1.14", "openrouter", "nano-gpt", "home-relay")
	write("unknown", "typesafe/jev-1.14", "home-relay")
	write("unlisted", "typesafe/jev-1.14", "vivgrid")
	write("no-price", "typesafe/jev-1.15", "vivgrid")
	// Usage's maker fallback stands before the file's provider catalog
	// Both bare and namespaced models must follow that same ordering
	write("maker", "gpt-6-astra", "openrouter", "nano-gpt")
	write("maker-namespace", "openai/gpt-6-astra", "openrouter", "nano-gpt")
	old := LogCalls
	LogCalls = sessions.Calls
	t.Cleanup(func() { LogCalls = old })

	check := func(want float64, wantUnpriced int) {
		t.Helper()
		rows, _, _ := Ledger(Month, Filter{})
		if len(rows) != 10 {
			t.Fatalf("real omp ledger has %d calls, want 10", len(rows))
		}
		var ledgerCost float64
		bySession := map[string]float64{}
		tokens := map[string]sessions.Tokens{}
		for _, r := range rows {
			ledgerCost += r.Cost
			bySession[r.Session] += r.Cost
			got := tokens[r.Session]
			got.Input += r.Input
			got.Output += r.Output
			tokens[r.Session] = got
		}
		if math.Abs(ledgerCost-want) > 1e-12 {
			t.Fatalf("usage cost %v, want %v", ledgerCost, want)
		}
		ss := sessions.List(0)
		if len(ss) != 6 {
			t.Fatalf("real omp listing has %d sessions, want 6", len(ss))
		}
		var listCost float64
		var unpriced int
		for _, s := range ss {
			listCost += s.Cost
			unpriced += s.Unpriced
			if math.Abs(s.Cost-bySession[s.ID]) > 1e-12 || s.Tokens != tokens[s.ID] {
				t.Errorf("session %s cost/tokens %v/%+v, ledger %v/%+v", s.ID, s.Cost, s.Tokens, bySession[s.ID], tokens[s.ID])
			}
		}
		if math.Abs(listCost-want) > 1e-12 || unpriced != wantUnpriced {
			t.Errorf("sessions cost %v, unpriced %d, want %v and %d", listCost, unpriced, want, wantUnpriced)
		}
		stats := sessions.StatsAt(0, now)
		var statsCost float64
		for _, s := range stats.Sessions {
			statsCost += s.Cost
		}
		if math.Abs(statsCost-want) > 1e-12 {
			t.Errorf("session stats cost %v, want %v", statsCost, want)
		}
		var dayCost float64
		for _, d := range stats.Days {
			for _, u := range d.Usage {
				dayCost += u.Cost
			}
		}
		if math.Abs(dayCost-want) > 1e-12 {
			t.Errorf("session day stats cost %v, want %v", dayCost, want)
		}
	}
	check(0.8242, 4)
	check(0.8242, 4)
	// A stated any-provider price still stands over the file's catalog pair
	// The same files are listed again to check kept-price invalidation too
	if err := settings.Save(settings.Settings{ModelPrices: map[string]settings.ModelPrice{
		"*/typesafe/jev-1.14": settings.StatedPrice(catalog.Price{Input: 0.5}),
	}}); err != nil {
		t.Fatal(err)
	}
	check(1.05, 1)
	if err := settings.Save(settings.Settings{ModelPrices: map[string]settings.ModelPrice{
		"*/typesafe/jev-1.14": settings.StatedPrice(catalog.Price{}),
	}}); err != nil {
		t.Fatal(err)
	}
	check(0.8, 1)
}

// A provider named beside Kimi Code's own model does not bypass its
// membership price, or the user's explicit price for the full session name
func TestSessionProviderKeepsKimiMembershipPrice(t *testing.T) {
	home := sessionHomeOf(t)
	b, err := os.ReadFile(filepath.Join("..", "provider", "testdata", "kimi_code_catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(catalog.CachePath(), b, 0o600); err != nil {
		t.Fatal(err)
	}
	catalog.Reset()
	p, err := provider.FromPreset("kimi-code-cn")
	if err != nil {
		t.Fatal(err)
	}
	p.Key = "sk-test"
	if err := provider.Save(p); err != nil {
		t.Fatal(err)
	}
	prices := map[string]settings.ModelPrice{"kimi-code-cn/k3-256k": settings.StatedPrice(catalog.Price{Input: 1, Output: 4, CacheRead: 0.1})}
	if err := settings.Save(settings.Settings{ModelPrices: prices}); err != nil {
		t.Fatal(err)
	}
	now := holdClock(t, time.Date(2026, 9, 30, 12, 0, 0, 0, time.Local))
	dir := filepath.Join(home, ".omp", "agent", "sessions", "--kimi--")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"type":"session","id":"kimi-provider","cwd":"/work/kimi","timestamp":%q}`+"\n"+
		`{"type":"message","id":"kimi-call","timestamp":%q,"message":{"role":"assistant","provider":"kimi-code","model":"kimi-code/k3-256k","usage":{"input":20257,"output":230,"cacheRead":1000000}}}`+"\n",
		now.Add(-time.Hour).Format(time.RFC3339), now.Add(-time.Minute).Format(time.RFC3339))
	if err := os.WriteFile(filepath.Join(dir, "2026-09-30_kimi-provider.jsonl"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	old := LogCalls
	LogCalls = sessions.Calls
	t.Cleanup(func() { LogCalls = old })
	check := func(want float64) {
		t.Helper()
		rows, _, _ := Ledger(Month, Filter{})
		if len(rows) != 1 || !rows[0].Priced || math.Abs(rows[0].Cost-want) > 1e-12 {
			t.Fatalf("Kimi membership ledger %+v, want cost %v", rows, want)
		}
		ss := sessions.List(0)
		if len(ss) != 1 || ss[0].Unpriced != 0 || math.Abs(ss[0].Cost-want) > 1e-12 {
			t.Errorf("Kimi membership sessions %+v, want cost %v", ss, want)
		}
		stats := sessions.StatsAt(0, now)
		if len(stats.Sessions) != 1 || !stats.Sessions[0].Priced || math.Abs(stats.Sessions[0].Cost-want) > 1e-12 {
			t.Errorf("Kimi membership summary %+v, want cost %v", stats.Sessions, want)
		}
		var cost float64
		for _, day := range stats.Days {
			for _, u := range day.Usage {
				cost += u.Cost
			}
		}
		if math.Abs(cost-want) > 1e-12 {
			t.Errorf("Kimi membership daily cost %v, want %v", cost, want)
		}
	}
	check((20257*1 + 230*4 + 1000000*0.1) / 1e6)
	prices[UnknownProvider+"/kimi-code/k3-256k"] = settings.StatedPrice(catalog.Price{Input: 5, Output: 5, CacheRead: 5})
	if err := settings.Save(settings.Settings{ModelPrices: prices}); err != nil {
		t.Fatal(err)
	}
	check((20257*5 + 230*5 + 1000000*5) / 1e6)
}

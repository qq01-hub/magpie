package provider

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/fx"
	"github.com/yetone/magpie/internal/settings"
)

// keyRateFX holds the exchange rate in the sandbox's cache, without asking
// a real exchange-rate service or leaving its memory for the next test.
func keyRateFX(t *testing.T, rate float64) {
	t.Helper()
	fx.Settle()
	fx.Reset()
	b, err := json.Marshal(fx.Rate{CNYPerUSD: rate, At: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(fx.CachePath()), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fx.CachePath(), b, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		fx.Settle()
		fx.Reset()
	})
}

// #9188: $10 at a 0.5 group rate uses $5 of relay credit. At ¥7 per
// $100 credit, that costs ¥0.35, or $0.05 at 7 CNY per USD.
func TestTopUpYuanIsPricedInUSD(t *testing.T) {
	keyRateHome(t)
	keyRateFX(t, 7)
	f := &relayKeys{reply: map[string]func(w http.ResponseWriter){"sk-yuan": billing("0.5")}}
	srv := f.serve(t)
	if err := Save(Provider{ID: "openai", Name: "Yuan relay", Chat: srv.URL + "/v1", Key: "sk-yuan", Models: []string{"sol"}, TopUpRate: 0.07}); err != nil {
		t.Fatal(err)
	}
	readKeyRatesDue(t.Context())
	p, err := Find("openai")
	if err != nil {
		t.Fatal(err)
	}
	if rate, own := p.KeyPriceRate(keyID("sk-yuan")); own || !near(rate, 0.005) {
		t.Errorf("yuan top-up's USD multiplier = %v, own %v, want 0.005", rate, own)
	}
	pr, ok, _ := BaseKeyPriceIn(settings.Load(), p.ID, keyID("sk-yuan"), "sol")
	if !ok || !near(pr.Output, 0.05) || !near(pr.Output*7, 0.35) {
		t.Errorf("$10 official output costs $%v / ¥%v, priced %v, want $0.05 / ¥0.35", pr.Output, pr.Output*7, ok)
	}
	if pr, ok := p.PriceAt(settings.Load(), "sol", time.Time{}); !ok || !near(pr.Output, 0.05) {
		t.Errorf("routing price = %+v, priced %v, want $0.05 output", pr, ok)
	}
}

func TestKeyRateCostCacheFollowsExchangeRate(t *testing.T) {
	keyRateHome(t)
	keyRateFX(t, 7)
	f := &relayKeys{reply: map[string]func(w http.ResponseWriter){"sk-yuan": billing("0.5")}}
	srv := f.serve(t)
	if err := Save(Provider{ID: "openai", Name: "Yuan relay", Chat: srv.URL + "/v1", Key: "sk-yuan", Models: []string{"sol"}, TopUpRate: 0.07}); err != nil {
		t.Fatal(err)
	}
	readKeyRatesDue(t.Context())
	first := KeyRatesKey()
	if first == "" || KeyRatesKey() != first {
		t.Fatal("unchanged rates must keep a nonempty cost cache key")
	}
	keyRateFX(t, 14)
	if KeyRatesKey() == first {
		t.Fatal("a changed exchange rate kept the old USD cost cache")
	}
	keyRateFX(t, 7)
	if KeyRatesKey() != first {
		t.Fatal("the same group and exchange rates must give the same cost cache key")
	}
}

func TestTopUpYuanUsesOfflineExchangeRate(t *testing.T) {
	keyRateHome(t)
	f := &relayKeys{reply: map[string]func(w http.ResponseWriter){"sk-yuan": billing("0.5")}}
	srv := f.serve(t)
	if err := Save(Provider{ID: "openai", Name: "Yuan relay", Chat: srv.URL + "/v1", Key: "sk-yuan", Models: []string{"sol"}, TopUpRate: 0.07}); err != nil {
		t.Fatal(err)
	}
	readKeyRatesDue(t.Context())
	// A missing rate still uses fx's offline fallback, with its background
	// refresh confined to this fixture and finished before cleanup.
	exchange := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(exchange.Close)
	restore := fx.SetRateURL(exchange.URL)
	t.Cleanup(func() {
		fx.Settle()
		restore()
	})
	if err := os.Remove(fx.CachePath()); err != nil {
		t.Fatal(err)
	}
	fx.Reset()
	p, err := Find("openai")
	if err != nil {
		t.Fatal(err)
	}
	if rate, own := p.KeyPriceRate(keyID("sk-yuan")); own || !near(rate, 0.035/fx.Fallback) {
		t.Fatalf("offline USD multiplier = %v, own %v, want %v", rate, own, 0.035/fx.Fallback)
	}
	fx.Settle()
}

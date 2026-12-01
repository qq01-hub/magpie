package gateway

import (
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestModelListSubscriptionCredits(t *testing.T) {
	for _, tc := range []struct {
		name    string
		rate    float64
		was     float64
		free    bool
		present bool
	}{
		{"discount", 0.03, 0.29, false, true},
		{"regular", 1, 0, false, true},
		{"free", 0, 0, true, true},
		{"unknown", 0, 0, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := provider.Entry{ID: "vendor/model", Provider: &provider.Provider{ID: "vendor"}, Rate: tc.rate, RateWas: tc.was, Free: tc.free}
			row := (modelRows{}).row(e, "Model")
			for key, want := range map[string]any{"rate": tc.rate, "rateWas": tc.was, "free": tc.free} {
				if got, ok := row[key]; ok != tc.present || ok && got != want {
					t.Errorf("%s = %v, present %v; want %v, present %v", key, got, ok, want, tc.present)
				}
			}
		})
	}
}

package provider

import (
	"testing"

	"github.com/yetone/magpie/internal/settings"
)

func TestQuotaHideKeyUsesStableKeyID(t *testing.T) {
	one := SubscriptionQuota{Provider: "relay", Key: "primary-id", User: "Main", Balance: "$2.00"}
	two := SubscriptionQuota{Provider: "relay", Key: "backup-id", User: "Backup", Balance: "$0.50"}
	s := settings.Settings{UsageCardsHidden: []string{"relay|backup-id|balance"}}
	for _, name := range []string{"Backup", "Build", "Main"} {
		two.User = name
		if got := ShownQuotas([]SubscriptionQuota{one, two}, s); len(got) != 1 || got[0].Key != "primary-id" {
			t.Errorf("hidden key named %s: shown quotas = %+v, want only primary-id", name, got)
		}
	}
	two.User = "Backup"
	legacy := settings.Settings{UsageCardsHidden: []string{"relay|Backup|balance"}}
	if !QuotaCardHidden(two, legacy) {
		t.Error("legacy display-name entry no longer hides its card")
	}
	for _, q := range []SubscriptionQuota{
		{Provider: "relay", Key: "backup-id", User: "Backup", Plan: "Plan"},
		{Provider: "relay", Key: "backup-id", User: "Backup", Windows: []QuotaWindow{{Name: "Day"}}},
	} {
		if !QuotaCardHidden(q, settings.Settings{UsageCardsHidden: []string{"relay|backup-id|plan"}}) {
			t.Errorf("plan card is not hidden by its stable key: %+v", q)
		}
	}
}

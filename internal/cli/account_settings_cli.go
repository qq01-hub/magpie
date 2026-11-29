package cli

import (
	"fmt"
	"strings"

	"github.com/yetone/magpie/internal/provider"
)

// pluginAccountSettingRef lets local settings commands take a plugin
// account's listed ID while keeping settings under their existing ref
func pluginAccountSettingRef(p provider.Provider, ref string) (string, error) {
	if !p.IsPlugin() {
		return ref, nil
	}
	query, found := strings.TrimSpace(ref), ""
	for _, a := range p.AccountIDs() {
		name := p.AccountName(a.User)
		if !strings.EqualFold(a.ID, query) && !strings.EqualFold(a.User, query) && (name == "" || !strings.EqualFold(name, query)) {
			continue
		}
		if found != "" && !strings.EqualFold(found, a.User) {
			return "", fmt.Errorf("%s account selector is ambiguous: use an unambiguous account id or name", p.Name)
		}
		found = a.User
	}
	if found != "" {
		return found, nil
	}
	if r, ok := p.AccountRefOf(ref); ok {
		return r, nil
	}
	return "", fmt.Errorf("%s has no matching account: use a listed account id or name", p.Name)
}

// pluginAccountSettingLabels keeps the old names beside non-secret IDs
// already used for these accounts, without reading their credentials
func pluginAccountSettingLabels(p provider.Provider) map[string]string {
	labels := map[string]string{}
	if p.IsPlugin() {
		for _, a := range p.AccountIDs() {
			labels[a.User] = a.User + " " + muted.Render(a.ID)
		}
	}
	return labels
}

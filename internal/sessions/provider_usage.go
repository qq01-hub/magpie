package sessions

import (
	"cmp"
	"slices"
)

// priceKey distinguishes the same model sent through different providers
// The provider is the session file's own name, not a magpie billing account
type priceKey struct{ model, provider string }

func priceKeyOf(model string, provider []string) priceKey {
	k := priceKey{model: model}
	if len(provider) > 0 {
		k.provider = provider[0]
	}
	return k
}

// providerUse keeps only the shares whose files name their provider
// Models and Days stay the token totals, including files that name none
type providerUse struct {
	Date     string `json:"date"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Tokens
}

func (s *state) useProvider(date, model, provider string, t Tokens) {
	s.use(date, model, t)
	if provider == "" || piGateway(s.Agent, provider) || t.zero() {
		return
	}
	m := s.own()
	u := providerUse{Date: date, Provider: provider, Model: model, Tokens: t}
	i, ok := slices.BinarySearchFunc(m.ProviderUses, u, func(a, b providerUse) int {
		return cmp.Or(cmp.Compare(a.Model, b.Model), cmp.Compare(a.Provider, b.Provider), cmp.Compare(a.Date, b.Date))
	})
	if ok {
		m.ProviderUses[i].add(t)
	} else {
		m.ProviderUses = slices.Insert(m.ProviderUses, i, u)
	}
}

// eachModelUse splits the existing totals by the providers the file named
// An empty date asks for all days; tokens with no provider stay unnamed
func (s *state) eachModelUse(date string, yield func(priceKey, Tokens)) {
	models := s.Models
	if date != "" {
		d := s.Days.of(date)
		if d == nil {
			return
		}
		models = d.Models
	}
	for model, total := range models.all() {
		shared := false
		for _, u := range s.more().ProviderUses {
			if u.Model == model && (date == "" || u.Date == date) {
				shared = true
				yield(priceKey{model: model, provider: u.Provider}, u.Tokens)
				total.sub(u.Tokens)
			}
		}
		if !shared || !total.zero() {
			yield(priceKey{model: model}, total)
		}
	}
}

package sessions

import (
	"strconv"
	"strings"
	"time"

	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/provider"
)

// A vendor that bills by the hour (DeepSeek's API: 01:00 to 04:00 and
// 06:00 to 10:00 UTC on a weekday, catalog.Peak) bills a call made in its
// peak hours at PeakFactor times its list price. The Sessions page sums a
// session's tokens by model and day, so a call's own time is gone by the
// time it is priced, and a peak-hour DeepSeek session showed the
// off-peak price (#8256). A day keeps, beside its tokens by model, the
// share of them spent in each Peak's hours (day.Peaks), counted when the
// call is: the hours are told by catalog.Peak.At, the rule Usage prices
// each call by (Price.In), and the share is priced at Price.AtPeak, what
// In gives in those hours.
//
// Only a model some vendor may bill by the hour (provider.HourBilled, a
// DeepSeek model) has a share kept, as which Peak its price carries is
// known only when it is priced; every other session keeps what it did.
// A call whose time the file doesn't give (a Droid session's settings
// total, Antigravity's steps, the rest a Live Agent total holds beyond
// its replies) is counted with use, by date alone, and is off-peak: the
// same as Usage, where a call of no known time is not in peak hours
// (Peak.At of a zero time).

// peakKey is the name day.Peaks keeps model's share in k's hours under.
func peakKey(k catalog.Peak, model string) string { return string(k) + ":" + model }

// useAt is use of tokens spent at at, with the share in each Peak's hours
// kept for a model billed by the hour.
func (s *state) useAt(at time.Time, model string, t Tokens) {
	if t.zero() {
		return
	}
	date := dateOf(at)
	s.use(date, model, t)
	if !provider.HourBilled(model) {
		return
	}
	for _, k := range catalog.Peaks {
		if k.At(at) {
			d := s.day(date)
			d.Peaks.at(peakKey(k, model)).add(t)
		}
	}
}

// useAtRate is useAt for a call whose service tier and prompt are known. The
// day keeps the tokens under the tier rate and context price the call
// reached, so calls with different prices stay apart.
func (s *state) useAtRate(at time.Time, model, tier string, above, tierEra int, t Tokens) {
	if t.zero() {
		return
	}
	date := dateOf(at)
	s.use(date, model, t)
	rate := rateKey(model, tier, above, tierEra)
	if rate != model {
		s.day(date).Rates.at(rate).add(t)
	}
	if !provider.HourBilled(model) {
		return
	}
	for _, k := range catalog.Peaks {
		if k.At(at) {
			s.day(date).Peaks.at(peakKey(k, rate)).add(t)
		}
	}
}

// unuseAt takes back what useAt counted.
func (s *state) unuseAt(at time.Time, model string, t Tokens) {
	date := dateOf(at)
	s.unuse(date, model, t)
	if !provider.HourBilled(model) {
		return
	}
	d := s.Days.of(date)
	if d == nil {
		return
	}
	for _, k := range catalog.Peaks {
		if !k.At(at) {
			continue
		}
		key := peakKey(k, model)
		if i, ok := d.Peaks.find(key); ok {
			d.Peaks[i].v.sub(t)
			if d.Peaks[i].v.zero() {
				d.Peaks.del(key)
			}
		}
	}
}

// unuseAtRate takes back what useAtRate counted.
func (s *state) unuseAtRate(at time.Time, model, tier string, above, tierEra int, t Tokens) {
	if t.zero() {
		return
	}
	date := dateOf(at)
	s.unuse(date, model, t)
	d := s.Days.of(date)
	if d == nil {
		return
	}
	rate := rateKey(model, tier, above, tierEra)
	if rate != model {
		if i, ok := d.Rates.find(rate); ok {
			d.Rates[i].v.sub(t)
			if d.Rates[i].v.zero() {
				d.Rates.del(rate)
			}
		}
	}
	if !provider.HourBilled(model) {
		return
	}
	for _, k := range catalog.Peaks {
		if !k.At(at) {
			continue
		}
		key := peakKey(k, rate)
		if i, ok := d.Peaks.find(key); ok {
			d.Peaks[i].v.sub(t)
			if d.Peaks[i].v.zero() {
				d.Peaks.del(key)
			}
		}
	}
}

// peaksOf adds the shares in peak hours d keeps to into, by peakKey.
func peaksOf(into map[string]Tokens, d *day) map[string]Tokens {
	for k, t := range d.Peaks.all() {
		if into == nil {
			into = map[string]Tokens{}
		}
		u := into[k]
		u.add(t)
		into[k] = u
	}
	return into
}

func ratesOf(into map[string]Tokens, d *day) map[string]Tokens {
	for k, t := range d.Rates.all() {
		if into == nil {
			into = map[string]Tokens{}
		}
		u := into[k]
		u.add(t)
		into[k] = u
	}
	return into
}

// rateKey names the price a call was billed at: its model, service tier,
// long-context threshold and, when the tier's multiple changes by date, era.
func rateKey(model, tier string, above, tierEra int) string {
	tier = strings.ToLower(strings.TrimSpace(tier))
	switch tier {
	case "", "auto", "default", "standard":
		tier = ""
	}
	if tier == "" && above == 0 {
		return model
	}
	key := model + "\x00" + tier + "\x00" + strconv.Itoa(above)
	if tierEra >= 0 {
		key += "\x00" + strconv.Itoa(tierEra)
	}
	return key
}

// splitRateKey is rateKey's fields, with -1 for no dated tier era.
func splitRateKey(key string) (model, tier string, above, tierEra int) {
	tierEra = -1
	parts := strings.SplitN(key, "\x00", 4)
	if len(parts) < 3 {
		return key, "", 0, tierEra
	}
	above, err := strconv.Atoi(parts[2])
	if err != nil || above < 0 {
		return key, "", 0, -1
	}
	if len(parts) == 4 {
		tierEra, err = strconv.Atoi(parts[3])
		if err != nil || tierEra < 0 {
			return key, "", 0, -1
		}
	}
	return parts[0], parts[1], above, tierEra
}

// costIn is what t, a sum of model's calls, costs at p's base price, with
// the share of them made in p's peak hours (peaks, by peakKey) at the
// price those hours bill: what Usage's per-call prices of the same calls
// come to.
func costIn(p catalog.Price, model string, t Tokens, peaks map[string]Tokens) float64 {
	return costBucket(p, model, t, peaks)
}

// costRates is costIn for calls kept under their service tier and
// long-context price. Rates empty falls back to costIn for parses made before
// this bucket existed.
func costRates(p catalog.Price, model string, t Tokens, rates, peaks map[string]Tokens) float64 {
	if len(rates) == 0 {
		return costIn(p, model, t, peaks)
	}
	left := t
	var cost float64
	for key, part := range rates {
		rateModel, tier, above, tierEra := splitRateKey(key)
		if rateModel != model || part.zero() {
			continue
		}
		left.sub(part)
		price := p
		if tier != "" {
			if tierEra >= 0 {
				if priced, ok := catalog.TierPriceEra(price, model, tier, tierEra); ok {
					price = priced
				}
			} else if priced, ok := catalog.TierPrice(price, model, tier, time.Time{}); ok {
				price = priced
			}
		}
		prompt := 0
		if above > 0 {
			prompt = above + 1
		}
		cost += costBucket(price.At(prompt), key, part, peaks)
	}
	if !left.zero() {
		// A parse can hold both calls with a known rate and older calls
		// without one. Price the remainder as costIn did, under its model
		// and peak keys.
		cost += costBucket(p, model, left, peaks)
	}
	return cost
}

func costBucket(p catalog.Price, key string, t Tokens, peaks map[string]Tokens) float64 {
	base := p.At(0)
	hot := Tokens{}
	if base.Peak != "" {
		hot = peaks[peakKey(base.Peak, key)]
	}
	if hot.zero() {
		return base.CostSplit(t.Input, t.Output, t.CacheRead, t.CacheWrite, t.CacheWrite1h)
	}
	// never more than the sum: a share is counted with its tokens
	hot = Tokens{Input: min(hot.Input, t.Input), Output: min(hot.Output, t.Output), CacheRead: min(hot.CacheRead, t.CacheRead),
		CacheWrite: min(hot.CacheWrite, t.CacheWrite), CacheWrite1h: min(hot.CacheWrite1h, t.CacheWrite1h)}
	cold := t
	cold.sub(hot)
	peak := base.AtPeak()
	return base.CostSplit(cold.Input, cold.Output, cold.CacheRead, cold.CacheWrite, cold.CacheWrite1h) +
		peak.CostSplit(hot.Input, hot.Output, hot.CacheRead, hot.CacheWrite, hot.CacheWrite1h)
}

// hourBilledIn is whether st holds tokens of a model billed by the hour:
// a parse kept before shares in peak hours were (cacheBeforePeaks) kept
// none of them, so it is read again.
func hourBilledIn(st *state) bool {
	for m := range st.Models.all() {
		if provider.HourBilled(m) {
			return true
		}
	}
	for _, d := range st.Days.all() {
		if d == nil {
			continue
		}
		for m := range d.Models.all() {
			if provider.HourBilled(m) {
				return true
			}
		}
	}
	return false
}

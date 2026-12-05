package provider

import (
	"sync"
	"time"
)

var apiProbes = struct {
	sync.Mutex
	at map[string]time.Time
}{at: make(map[string]time.Time)}

func (p Provider) apiProbeKey(model string, proto Protocol) string {
	return p.ID + "\x00" + model + "\x00" + string(proto) + "\x00" + p.Base(proto)
}

// APIProbedAt is the last successful API detection for this model at this
// exact URL, so an editor's unsaved URL cannot reset another endpoint
func (p Provider) APIProbedAt(model string, proto Protocol) time.Time {
	apiProbes.Lock()
	defer apiProbes.Unlock()
	return apiProbes.at[p.apiProbeKey(model, proto)]
}

func (p Provider) noteAPIProbe(model string, proto Protocol) {
	apiProbes.Lock()
	defer apiProbes.Unlock()
	apiProbes.at[p.apiProbeKey(model, proto)] = time.Now()
}

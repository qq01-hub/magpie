package agent

import (
	"sync"

	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/provider"
)

// learnedImageCaps are the image caps vendor refusals taught the gateway
// during this magpie run, by provider id and the model id sent upstream.
// The gateway and the agent wiring run in one process, so a refusal can
// update the lists agents keep without waiting for another provider sync.
type learnedImageCaps struct {
	sync.RWMutex
	caps map[string]int
}

var imageCapsLearned learnedImageCaps

func init() {
	gateway.ImageCapChanged = rememberImageCap
}

// rememberImageCap records a lower cap and invalidates every model list
// built from the old value. magpieModels and sharedModels hold the read
// lock through the cache store, so a build already in progress finishes
// and is cleared after this write rather than writing the old cap back.
func rememberImageCap(providerID, model string, cap int) {
	if providerID == "" || model == "" || cap <= 0 {
		return
	}
	key := imageCapKey(providerID, model)
	imageCapsLearned.Lock()
	old := imageCapsLearned.caps[key]
	changed := old <= 0 || cap < old
	if changed {
		if imageCapsLearned.caps == nil {
			imageCapsLearned.caps = map[string]int{}
		}
		imageCapsLearned.caps[key] = cap
	}
	imageCapsLearned.Unlock()
	if !changed {
		return
	}
	builtModels.clear()
	SyncCatalogSoon()
}

func imageCapKey(providerID, model string) string {
	return providerID + "\x00" + model
}

// imageCountBudget is the lower of the user's configured MaxImages and a
// cap learned by this magpie process. The caller holds imageCapsLearned's
// read lock.
func imageCountBudget(p *provider.Provider, model string) int {
	own := p.ImageCapOf(model)
	learned := imageCapsLearned.caps[imageCapKey(p.ID, p.OwnModelID(model))]
	if own <= 0 || learned > 0 && learned < own {
		return learned
	}
	return own
}

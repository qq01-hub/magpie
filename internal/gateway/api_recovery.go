package gateway

import (
	"time"

	"github.com/yetone/magpie/internal/provider"
)

const apiRefusalKeep = 5 * time.Minute

// Endpoint refusals expire independently of optional-field adaptations
// A successful detection of the same model and URL overrides them sooner
func (s *Server) endpointFits(p provider.Provider, model string, proto provider.Protocol) bool {
	probed := p.APIProbedAt(model, proto)
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range []string{model, apiRefused} {
		key := p.ID + "\x00" + m + "\x00" + string(proto)
		if at, ok := s.apiRefusals[key]; ok && (time.Since(at) >= apiRefusalKeep || probed.After(at)) {
			delete(s.apiRefusals, key)
			delete(s.unfit, key)
		}
		if s.unfit[key] {
			return false
		}
	}
	return true
}

func (s *Server) markEndpoint(providerID, model string, proto provider.Protocol) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := providerID + "\x00" + model + "\x00" + string(proto)
	s.unfit[key] = true
	if s.apiRefusals == nil {
		s.apiRefusals = make(map[string]time.Time)
	}
	s.apiRefusals[key] = time.Now()
}

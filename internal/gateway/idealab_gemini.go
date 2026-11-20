package gateway

import (
	"encoding/json"

	"github.com/yetone/magpie/internal/provider"
)

func ideaLabToolSignatures(p provider.Provider, to provider.Protocol, body []byte) []byte {
	if !ideaLabGemini(p, to, body) {
		return body
	}
	return editMessages(body, []string{"tool_calls"}, func(message map[string]json.RawMessage) bool {
		var calls []map[string]json.RawMessage
		if json.Unmarshal(message["tool_calls"], &calls) != nil {
			return false
		}
		changed := false
		for _, call := range calls {
			signature := chatSignature(call["extra_content"], call["thought_signature"], call["thoughtSignature"])
			if signature == "" {
				continue
			}
			call["thoughtSignature"], _ = marshalPlain(signature)
			delete(call, "thought_signature")
			changed = true
		}
		if changed {
			message["tool_calls"], _ = marshalPlain(calls)
		}
		return changed
	})
}

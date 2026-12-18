package gateway

import (
	"bytes"
	"encoding/json"

	"github.com/yetone/magpie/internal/provider"
)

// clinePin is body with its model pinned to its maker's own API on the
// Cline API, when the provider asks it (provider.PinUpstream) and Cline
// still takes the pin (provider.ClinePin): glm-5.3-flash, which Cline
// sends through OpenRouter, gets OpenRouter's own provider.only
// (sdytman on Discord). providerOptions, the field that pinned a model
// Cline sends through Vercel's AI Gateway, is never written: Cline
// answers it with 403 since 2026-11-06 (#5442). A body naming provider
// or providerOptions itself is left as the client sent it. The field
// goes at the end, so the prefix a cache keys on doesn't change.
func clinePin(p provider.Provider, to provider.Protocol, body []byte) []byte {
	if to != provider.Chat {
		return body
	}
	up, openRouter := p.ClinePin(topGet(body, "model").String())
	if up == "" || !openRouter || topGet(body, "providerOptions").Exists() || topGet(body, "provider").Exists() {
		return body
	}
	val, _ := json.Marshal(map[string]any{"only": []string{up}})
	return withLastField(body, "provider", val)
}

// withLastField is the JSON object body with the field name, of the JSON
// value val, written after everything in it, so the prefix a prompt cache
// keys on doesn't change; body as it came when it is no object.
func withLastField(body []byte, name string, val []byte) []byte {
	if !jsonCheck(body) {
		return body
	}
	raw := trimJSON(body)
	if len(raw) < 2 || raw[0] != '{' {
		return body
	}
	start := skipJSONSpace(body, 0)
	end := start + len(raw) - 1 // raw's closing brace in body
	if end >= len(body) || body[end] != '}' {
		return body
	}
	key, _ := json.Marshal(name)
	out := make([]byte, 0, len(body)+len(key)+len(val)+2)
	out = append(out, body[:end]...)
	if len(bytes.TrimSpace(raw[1:len(raw)-1])) > 0 {
		out = append(out, ',')
	}
	out = append(out, key...)
	out = append(out, ':')
	out = append(out, val...)
	return append(out, body[end:]...)
}

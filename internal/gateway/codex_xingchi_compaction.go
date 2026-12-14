package gateway

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/yetone/magpie/internal/provider"
)

const xingchiAutoCompactionTurns = 80

// Compact only the upstream copy. Keep the current request, its tool results
// and recent turns verbatim, even when the client sends the full history again.
func (s *Server) compactXingchiHistory(r *http.Request, body []byte) []byte {
	if unaryCompact(r) || inCompaction(r.Context()) {
		return body
	}
	model := modelOf(body)
	p, _, ok := provider.Resolve(model)
	if !ok || !isXingchiProvider(p) {
		return body
	}
	if compactionTriggerIn(body) || s.nativeCompactionFor(model) {
		return body
	}
	items := compactInput(body)
	turns := xingchiTurns(items)
	if len(turns) < xingchiAutoCompactionTurns {
		return body
	}
	// A stable prefix across follow-ups keeps tool continuations together.
	const keep = 10
	const stride = xingchiAutoCompactionTurns - keep
	cut := turns[(len(turns)-keep)/stride*stride]
	var kept []json.RawMessage
	for _, raw := range items[:cut] {
		role := gjson.GetBytes(raw, "role").Str
		if role == "system" || role == "developer" || role == "user" && isInjectedContext(raw) {
			kept = append(kept, raw)
		}
	}
	history := withFields(body, map[string]any{"input": items[:cut]})
	summary := localSummary(history, "Xingchi turn limit")
	msg, _ := json.Marshal(userMessage(codexSummaryPrefix + "\n" + summary))
	kept = append(kept, msg)
	return withFields(body, map[string]any{"input": append(kept, items[cut:]...)})
}

func isXingchiProvider(p provider.Provider) bool {
	for _, base := range []string{p.Chat, p.Responses, p.Anthropic, p.Gemini} {
		host := provider.HostOf(base)
		if host == "api.xingchiapi.com" || host == "xingchiapi.com" {
			return true
		}
	}
	httpsID := "https-" + strings.ReplaceAll("xingchiapi.com", ".", "-")
	xingchiID := strings.TrimPrefix(strings.TrimSuffix(httpsID, "-com"), "https-")
	for _, value := range []string{p.ID, p.Preset} {
		value = strings.ToLower(strings.TrimSpace(value))
		if value == "xingchi" || value == xingchiID || strings.HasPrefix(value, xingchiID+"-") ||
			value == httpsID || strings.HasPrefix(value, httpsID+"-") {
			return true
		}
	}
	return false
}

func isInjectedContext(raw json.RawMessage) bool {
	var item map[string]any
	if json.Unmarshal(raw, &item) != nil {
		return false
	}
	_, text := itemText(item)
	return text != "" && itemUserWords(item, text) == ""
}

func xingchiTurns(items []json.RawMessage) []int {
	var turns []int
	for i, raw := range items {
		item := gjson.ParseBytes(raw)
		switch item.Get("type").Str {
		case "compaction", "compaction_summary":
			turns = nil
			continue
		case "message", "":
		default:
			continue
		}
		if item.Get("role").Str != "user" {
			continue
		}
		var msg map[string]any
		if json.Unmarshal(raw, &msg) != nil {
			continue
		}
		_, text := itemText(msg)
		text = strings.TrimSpace(itemUserWords(msg, text))
		if strings.HasPrefix(text, codexSummaryPrefix) {
			turns = nil
			continue
		}
		if (text != "" && text != codexCompactPrompt) || item.Get(`content.#(type=="input_image")`).Exists() {
			turns = append(turns, i)
		}
	}
	return turns
}

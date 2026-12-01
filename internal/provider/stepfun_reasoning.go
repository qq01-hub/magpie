package provider

import (
	"bytes"
	"encoding/json"

	"github.com/tidwall/gjson"
)

// TakesStepFunReasoningFormat is whether the provider's Chat endpoint is
// StepFun's official API, whose step-5 models can answer reasoning in the
// field conventional Chat Completions clients read (#8408).
func (p Provider) TakesStepFunReasoningFormat() bool {
	return stepFunChatSite(p) != ""
}

// WithStepFunReasoningFormat is body with reasoning_format
// "deepseek-style" added for StepFun's step-5 and step-5-preview Chat
// Completions requests. A value already in the body stays as it is, as do
// messages and every other field. The provider setting can turn it off.
func (p Provider) WithStepFunReasoningFormat(body []byte, to Protocol) []byte {
	if p.StepFunReasoningFormatOff || to != Chat || !p.TakesStepFunReasoningFormat() || !json.Valid(body) {
		return body
	}
	switch gjson.GetBytes(body, "model").String() {
	case "step-5", "step-5-preview":
	default:
		return body
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil || fields == nil {
		return body
	}
	if _, set := fields["reasoning_format"]; set {
		return body
	}
	open := bytes.IndexByte(body, '{')
	next := open + 1
	for next < len(body) && (body[next] == ' ' || body[next] == '\t' || body[next] == '\r' || body[next] == '\n') {
		next++
	}
	field := []byte(`"reasoning_format":"deepseek-style"`)
	if next < len(body) && body[next] != '}' {
		field = append(field, ',')
	}
	out := make([]byte, 0, len(body)+len(field))
	out = append(out, body[:open+1]...)
	out = append(out, field...)
	out = append(out, body[open+1:]...)
	return out
}

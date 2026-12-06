package gateway

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestRefusedSamplingIgnoresValueRejection(t *testing.T) {
	tempBody := []byte(`{"model":"m1","temperature":1.5,"top_p":2.0}`)
	valueErr := []byte(`{"error":{"message":"'1.5' is not supported for 'temperature' on this model. Supported range: 0 to 1."}}`)
	if got := refusedSampling(400, valueErr, tempBody); len(got) != 0 {
		t.Fatalf("refusedSampling matched value-specific temperature error: got %v, want empty", got)
	}

	topPValueErr := []byte(`{"error":{"message":"'2.0' is not supported for 'top_p' on this model."}}`)
	if got := refusedSampling(400, topPValueErr, tempBody); len(got) != 0 {
		t.Fatalf("refusedSampling matched value-specific top_p error: got %v, want empty", got)
	}

	// Genuine parameter-level rejection still triggers sampling strip.
	paramErr := []byte(`{"error":{"message":"Unsupported parameter: 'temperature'"}}`)
	if got := refusedSampling(400, paramErr, tempBody); !slices.Equal(got, []string{"temperature"}) {
		t.Fatalf("refusedSampling missed parameter-level rejection: got %v, want [temperature]", got)
	}

	// Optional fields like service_tier still match valueRejectedForField.
	tierBody := []byte(`{"model":"m1","service_tier":"priority"}`)
	tierErr := []byte(`{"error":{"message":"'priority' is not supported for 'service_tier' on this model"}}`)
	if got := refusedFields(400, tierErr, tierBody, []string{"service_tier"}); !slices.Equal(got, []string{"service_tier"}) {
		t.Fatalf("refusedFields regressed service_tier value rejection: got %v, want [service_tier]", got)
	}
}

func TestSamplingValueErrorKeepsLaterValidValues(t *testing.T) {
	for _, proto := range []provider.Protocol{provider.Chat, provider.Responses} {
		for _, field := range samplingFields {
			t.Run(string(proto)+"/"+field, func(t *testing.T) {
				f := &fake{t: t, reply: optionalFieldReply(proto)}
				f.refuse = func(body []byte) (int, string) {
					var sent map[string]json.RawMessage
					json.Unmarshal(body, &sent)
					if string(sent[field]) == "1.5" {
						return 400, `{"error":{"message":"'1.5' is not supported for '` + field + `' on this model. Supported range: 0 to 1."}}`
					}
					return 0, ""
				}
				setup(t, proto, f)
				s := New()
				path, body := optionalFieldAsk(proto)
				for _, value := range []float64{0.5, 1.5, 0.5} {
					before := f.calls
					code, reply := postTo(t, s, path, string(withFields([]byte(body), map[string]any{field: value})))
					want := 200
					if value == 1.5 {
						want = 400
					}
					if code != want || f.calls != before+1 {
						t.Fatalf("%s %v: status %d after %d calls, want %d after one: %s", field, value, code, f.calls-before, want, reply)
					}
					var raw map[string]json.RawMessage
					json.Unmarshal(f.got, &raw)
					var got float64
					if err := json.Unmarshal(raw[field], &got); err != nil || got != value {
						t.Fatalf("%s %v lost after the value error: %s", field, value, f.got)
					}
				}
			})
		}
	}
}

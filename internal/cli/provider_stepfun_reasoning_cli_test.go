package cli

import (
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestProviderStepFunReasoningPair(t *testing.T) {
	p := provider.Provider{ID: "stepfun", Name: "StepFun", Chat: "https://api.stepfun.com/v1", Key: "k"}
	if err := applyPairs(&p, []string{"stepfun-reasoning=off"}); err != nil || !p.StepFunReasoningFormatOff {
		t.Fatalf("off: %v %v", p.StepFunReasoningFormatOff, err)
	}
	if err := applyPairs(&p, []string{"stepfun-reasoning=on"}); err != nil || p.StepFunReasoningFormatOff {
		t.Fatalf("on: %v %v", p.StepFunReasoningFormatOff, err)
	}
	if err := applyPairs(&p, []string{"stepfun-reasoning=maybe"}); err == nil || !strings.Contains(err.Error(), "on|off") {
		t.Fatalf("a made-up value: %v", err)
	}
}

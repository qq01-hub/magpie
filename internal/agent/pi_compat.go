package agent

import (
	"fmt"
	"slices"

	"github.com/yetone/magpie/internal/edit"
)

// piCompatKnobs are Pi's provider compatibility fields that control prompt
// cache and session-affinity requests. They are fields rather than settings
// only inside models.json, so the Agents part of a sync carries them to
// another computer.

func piCompatFields(modelsPath string, off func() bool) []Field {
	return []Field{
		piCompatField("prompt_cache_key_mode", "prompt cache key mode", modelsPath,
			"promptCacheKeyMode", "auto",
			[]Option{
				{Value: "auto", Label: "auto", Note: "Pi's default, chosen from the endpoint and cache retention"},
				{Value: "enabled", Label: "enabled", Note: "send prompt_cache_key to compatible proxies"},
				{Value: "disabled", Label: "disabled", Note: "never send prompt_cache_key"},
			},
			[]string{"", "auto", "enabled", "disabled"}, off),
		piCompatField("session_affinity_format", "session affinity format", modelsPath,
			"sessionAffinityFormat", "",
			[]Option{
				{Value: "", Label: "auto", Note: "Pi's default, chosen from the endpoint"},
				{Value: "openai", Label: "openai", Note: "session_id, x-client-request-id and x-session-affinity"},
				{Value: "openai-nosession", Label: "openai without session_id", Note: "x-client-request-id and x-session-affinity"},
				{Value: "openrouter", Label: "OpenRouter", Note: "x-session-id"},
			},
			[]string{"", "openai", "openai-nosession", "openrouter"}, off),
	}
}

func piCompatField(key, label, modelsPath, jsonKey, defaultValue string, options []Option, values []string, off func() bool) Field {
	keyPath := "providers." + magpieID + ".compat." + jsonKey
	return Field{
		Key: key, Label: label, Quiet: true,
		Get: func() string {
			v, ok := edit.GetJSON(modelsPath, keyPath)
			if !ok && defaultValue != "" {
				if _, managed := edit.GetJSON(modelsPath, "providers."+magpieID); managed {
					return defaultValue
				}
			}
			return v
		},
		Set: func(v string) error {
			if !slices.Contains(values, v) {
				return fmt.Errorf("%s is one of %v, or empty for Pi's default, not %q", key, values[1:], v)
			}
			if off() {
				return fmt.Errorf("%s is not written because the pi-magpie extension serves Pi's provider", key)
			}
			if _, ok := edit.GetJSON(modelsPath, "providers."+magpieID); !ok {
				return fmt.Errorf("%s is available after Pi uses a model of magpie's", key)
			}
			if v == "" {
				return edit.DelJSON(modelsPath, keyPath)
			}
			return edit.SetJSON(modelsPath, edit.KV{Path: keyPath, Value: v})
		},
		Options: func(map[string]string) []Option {
			if off() {
				return nil
			}
			if _, ok := edit.GetJSON(modelsPath, "providers."+magpieID); !ok {
				return nil
			}
			return options
		},
	}
}

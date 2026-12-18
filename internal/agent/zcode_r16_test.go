package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/provider"
)

// Non-object entries in ZCode's model rule arrays (null, a string) must
// not panic zcodeRules: they are left as ZCode has them.
func TestZCodeRulesIgnoresNonObjectEntries(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	if err := provider.Save(provider.Provider{ID: "deepseek", Name: "DeepSeek", Chat: "https://api.deepseek.com/v1", Key: "k", Models: []string{"pro"}}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".zcode", "v2", "provider_config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	bad := `{"schemaVersion":1,"config":{"providerConfigRules":{"providerRules":[{"providerId":"magpie","config":{}}]},"modelConfigRules":{"providerModelRules":[null,"x",{"providerId":"magpie","config":{}}],"manualProviderModelRules":[null,42,{"providerId":"magpie","modelId":"deepseek/pro"}]}}}`
	if err := os.WriteFile(path, []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("zcodeRules panicked: %v", r)
			}
		}()
		if err := zcodeRules(path, true, true); err != nil {
			t.Fatal(err)
		}
	}()
	b, _ := os.ReadFile(path)
	var doc struct {
		Config struct {
			ModelConfigRules struct {
				ProviderModelRules       []any `json:"providerModelRules"`
				ManualProviderModelRules []any `json:"manualProviderModelRules"`
			} `json:"modelConfigRules"`
		} `json:"config"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	// the null/string entries stay, and the model-less magpie rule is gone
	if len(doc.Config.ModelConfigRules.ProviderModelRules) != 2 {
		t.Fatalf("providerModelRules after: %s", b)
	}
	// the manual rule stays (marked by hand), the bad entries stay
	if len(doc.Config.ModelConfigRules.ManualProviderModelRules) != 3 {
		t.Fatalf("manualProviderModelRules after: %s", b)
	}
	// magpie/deepseek/pro was manual: no generated rule for it
	for _, r := range doc.Config.ModelConfigRules.ProviderModelRules {
		if m, ok := r.(map[string]any); ok && m["providerId"] == "magpie" {
			t.Fatalf("a generated rule for a model set by hand: %v", m)
		}
	}
}

// A remote address for magpie's provider written in config.json last is
// kept over an older one in provider_config.json, as the newer word.
func TestZCodeKeptNewerFileWins(t *testing.T) {
	dir := t.TempDir()
	rules := filepath.Join(dir, "provider_config.json")
	cfg := filepath.Join(dir, "config.json")
	if err := os.WriteFile(rules, []byte(`{"config":{"providerConfigRules":{"providerRules":[{"providerId":"magpie","config":{"access":{"apiKey":"old-key"},"api":{"baseUrl":"http://10.0.0.1:3425"}}}]}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte(`{"provider":{"magpie":{"options":{"baseURL":"http://10.0.0.2:3425","apiKey":"new-key"}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	os.Chtimes(rules, old, old)
	if b, k := zcodeKept(dir); b != "http://10.0.0.2:3425" || k != "new-key" {
		t.Fatalf("newer config.json not kept: %q %q", b, k)
	}
	// the other way around: rules newer
	os.Chtimes(cfg, old, old)
	os.Chtimes(rules, time.Now(), time.Now())
	if b, k := zcodeKept(dir); b != "http://10.0.0.1:3425" || k != "old-key" {
		t.Fatalf("newer provider_config.json not kept: %q %q", b, k)
	}
}

package agent

import (
	"encoding/json"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/yetone/magpie/internal/filememo"
)

// integrationOnly recognizes config files that third-party hook installers
// can create with no agent installed (#5302). It is used by both detection
// gates: rejecting Path alone lets the same file back in through Dir.
// Unknown, empty and malformed configs stay evidence, as before.
func (a *Agent) integrationOnly(p string) bool {
	if a.Path == "" || filepath.Clean(p) != filepath.Clean(a.Path) || a.ID != "kimi" && a.ID != "openclaw" {
		return false
	}
	parse := kimiHooksOnly
	if a.ID == "openclaw" {
		parse = pingIslandOnly
	}
	only, err := filememo.Read("agent integration-only hooks "+a.ID, p, parse)
	return err == nil && only
}

func kimiHooksOnly(b []byte) (bool, error) {
	var cfg map[string][]map[string]any
	if err := toml.Unmarshal(b, &cfg); err != nil {
		return false, err
	}
	hooks := cfg["hooks"]
	if len(cfg) != 1 || len(hooks) == 0 {
		return false, nil
	}
	for _, hook := range hooks {
		command, _ := hook["command"].(string)
		event, _ := hook["event"].(string)
		if !kimiIntegrationCommand(command) {
			return false, nil
		}
		switch event {
		case "SessionStart", "SessionEnd", "UserPromptSubmit", "PreToolUse", "PostToolUse", "PostToolUseFailure", "PermissionRequest", "Stop", "StopFailure", "Interrupt", "SubagentStart", "SubagentStop", "Notification", "PreCompact":
		default:
			return false, nil
		}
		for key, value := range hook {
			switch key {
			case "command", "event":
			case "matcher":
				if _, ok := value.(string); !ok {
					return false, nil
				}
			case "timeout":
				if n, ok := value.(int64); !ok || n <= 0 || n > 600 {
					return false, nil
				}
			default:
				return false, nil
			}
		}
	}
	return true, nil
}

// These are invocations of the known integration, never just a mention of
// its path inside a user command. Keep unrecognized shell wrappers visible.
func kimiIntegrationCommand(command string) bool {
	command = strings.TrimSpace(command)
	if path, ok := strings.CutSuffix(command, " --source kimi"); ok && integrationScript(path, ".codeisland/codeisland-bridge") {
		return true
	}
	if integrationScript(command, ".orca/agent-hooks/kimi-hook.sh") || integrationScript(strings.TrimPrefix(command, "/bin/sh "), ".orca/agent-hooks/kimi-hook.sh") {
		return true
	}
	// Orca's POSIX wrapper at the time of the report: file guards, one
	// invocation and a stdin drain when its script is absent. Match the
	// complete template so an extra user command is not hidden with it.
	const prefix = "if [ -f '"
	if rest, ok := strings.CutPrefix(command, prefix); ok {
		if path, _, found := strings.Cut(rest, "'"); found && integrationScript("'"+path+"'", ".orca/agent-hooks/kimi-hook.sh") {
			quoted := "'" + path + "'"
			guards := "[ -f " + quoted + " ] && [ -r " + quoted + " ] && [ -x " + quoted + " ]"
			return command == "if "+guards+"; then /bin/sh "+quoted+"; else { command -p cat 2>/dev/null || cat; } >/dev/null 2>&1 || :; fi"
		}
	}
	return false
}

func integrationScript(token, suffix string) bool {
	quoted := len(token) >= 2 && (token[0] == '\'' && token[len(token)-1] == '\'' || token[0] == '"' && token[len(token)-1] == '"')
	if quoted {
		token = token[1 : len(token)-1]
	}
	return (strings.HasPrefix(token, "/") || strings.HasPrefix(token, "~/")) &&
		strings.HasSuffix(token, "/"+suffix) && !strings.ContainsAny(token, "'\"\r\n$`;&|<>") &&
		(quoted || !strings.ContainsAny(token, " \t"))
}

// Only the disabled Ping Island entry from the report is known to add no
// agent settings. Enabled integrations and any other key stay conservative.
func pingIslandOnly(b []byte) (bool, error) {
	var value any
	if err := json.Unmarshal(b, &value); err != nil {
		return false, err
	}
	for _, key := range []string{"hooks", "internal", "entries", "ping-island-openclaw", "enabled"} {
		object, ok := value.(map[string]any)
		if !ok || len(object) != 1 {
			return false, nil
		}
		value, ok = object[key]
		if !ok {
			return false, nil
		}
	}
	enabled, ok := value.(bool)
	return ok && !enabled, nil
}

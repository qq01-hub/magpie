# MCP startup timeouts

The Library's `Server.StartupTimeout` is seconds spent waiting for a server
to connect or initialize, independently of a tool's execution timeout
(#3536). Zero writes no startup field, leaving the agent's own default

`mcpFile.startupKey` selects only a verified independent startup field
All of these fields use seconds

| Agent | Field | Upstream consumer |
| --- | --- | --- |
| Codex | `startup_timeout_sec` | `RawMcpServerConfig` in `codex-rs/config/src/mcp_types.rs`; legacy `startup_timeout_ms` also belongs to the user |
| Grok Build and Grok App | `startup_timeout_sec` | [`McpServerConfig`](https://github.com/xai-org/grok-build/blob/2bdd1d6a6369de0e8c68132ea4539e9abd9e14a8/crates/codegen/xai-grok-config/src/mcp_server_config.rs) → [`resolve_overrides`](https://github.com/xai-org/grok-build/blob/2bdd1d6a6369de0e8c68132ea4539e9abd9e14a8/crates/codegen/xai-grok-shell/src/session/mcp_servers.rs) → `McpClient::load_timeouts`, `ensure_initialized` in `xai-grok-mcp/src/servers.rs`; `tool_timeout_sec` is separate |
| Kigi | `startup_timeout_sec` | [`McpServerConfig`](https://github.com/ELY-Open-Source/Kigi-CLI/blob/e425ae498edbcf3bd0355010069fd2f7611b0415/crates/codegen/kigi-config-types/src/mcp.rs), [`McpClient::load_timeouts`](https://github.com/ELY-Open-Source/Kigi-CLI/blob/e425ae498edbcf3bd0355010069fd2f7611b0415/crates/codegen/kigi-mcp/src/servers.rs); `tool_timeout_sec` is separate |
| Hermes Agent | `connect_timeout` | [`_discover_and_register_server`](https://github.com/NousResearch/hermes-agent/blob/050c423499d7b412a752717b2465b548f3440355/tools/mcp_tool_discovery.py) bounds `_connect_server` with `asyncio.wait_for`; [`_negotiate_session`](https://github.com/NousResearch/hermes-agent/blob/050c423499d7b412a752717b2465b548f3440355/tools/mcp_tool_transport.py) also bounds initialization; the server's `timeout` bounds tool calls |
| Crush | `timeout` | [`MCPConfig`](https://github.com/charmbracelet/crush/blob/d7cbe0f28696f0f4c08f8f9913e44f35d4a448a1/internal/config/config.go), [`mcpTimeout`, `createSession`, `pingSession`](https://github.com/charmbracelet/crush/blob/d7cbe0f28696f0f4c08f8f9913e44f35d4a448a1/internal/agent/tools/mcp/init.go); the same value also bounds a health ping, while [`RunTool`](https://github.com/charmbracelet/crush/blob/d7cbe0f28696f0f4c08f8f9913e44f35d4a448a1/internal/agent/tools/mcp/tools.go) calls the tool with its caller's context |

The startup field follows a change or removal in the Library through both
the shared `mcpFile` writer and its drift check, rather than only when a
command or URL changes. The existing `Applied.Startup` and `Project.Startup`
records retain their numeric seconds shape. A field already in an agent's
entry without a matching last-written value is the user's: it is kept even
when the Library changes or clears its timeout. Removing that field lets
the Library write its current value again. Codex retains its project-file
support; this change adds no project config paths for other agents

Other formats receive no `StartupTimeout` field. In particular, a shared
request/tool timeout is not used for this setting: Gemini CLI, Goose,
Cline and Zed keep the existing `CallTimeout` handling. OpenCode's v1
numeric `timeout` bounds several request kinds; its current v2
[`client`](https://github.com/anomalyco/opencode/blob/d1d46b906865e626e0371c26d9d9d0917a65c847/packages/core/src/mcp/client.ts)
has separate `timeout.startup`, `catalog` and `execution` values. The
Library still writes the cross-version numeric tool-timeout form and
does not turn a startup setting into it or replace it with a v2 object
LiveAgent's `timeoutMs` likewise covers startup and calls together

`AgentView.Startup` uses the same field selection as the writer, so the
editor names only the supported agents and describes each agent's own
default without promising Codex's 30 seconds for every agent

Safe regression checks are `TestAgentStartupTimeoutFollowsLibrary`,
`TestAgentStartupTimeoutKeepsUsers`, `TestCodexStartupTimeout`,
`TestCodexStartupTimeoutKeepsUsers`, `TestCodexProjectStartupTimeout` and
`internal/gui/tests/mcp-startup-timeout.test.cjs`. They exercise temporary
config files and a browser with intercepted requests, not installed agents

# Magpie R16

深度审查共记录 395 个问题，均为基于基线 `0428f48ff56a9c2bf288bf24a99cfd18f94d4291`（`origin/main`）源码的人工核查结果，未改动代码。

按类别：逻辑与协议正确性 244、数据丢失与持久化 32、资源与泄漏 31、并发与竞态 25、安全 22、性能 20、跨平台与兼容 15、接口与契约 5、界面与交互 1。按严重度：中 190、低 171、高 34。

基线：`0428f48ff56a9c2bf288bf24a99cfd18f94d4291`，修复分支 `fix/r16-issue-fixes`（fork `qq01-hub/magpie`）。

## 安全

### 1. plugins launchSpec.command 未转义拼入 PowerShell/POSIX 命令，环境变量值与 bin 可注入或损坏命令

- 位置：`internal/agent/plugged_launch.go:104`、`internal/agent/plugged_launch.go:109`、`internal/agent/plugged_launch.go:111`、`internal/agent/plugged_launch.go:114`、`internal/agent/plugged.go:712`
- 严重度：高 · 置信度：high
- 现象与证据：PowerShell 分支写 `b.WriteString("$env:" + k + "=\"" + v + "\"; ")`，v 由 agentplug.Fill 替换 `{url} {v1} {key}`，包含引号、`$(`、反引号时字符串提前闭合并可执行任意 PowerShell 表达式；POSIX 分支 `k=v` 也没有 shell-quote，值含空格/元字符会拆词或触发命令替换；`b.WriteString(l.bin)`（114 行）同样未 quote。虽然 args/model 用了 quote/psQuote，环境变量和 bin 没有。该命令在 plugged.go 的 Launch/Notice 中展示给用户并可能被终端/CLI 直接执行。
- 触发：插件 agent 的 Launch.Env 模板含带引号或空格的值（例如自定义 gateway 地址/密钥含 `"`，或插件定义带空格的 {url}）；Windows 下生成 `$env:X="a"b"; ...`，POSIX 下 `FOO=a b ...`。
- 影响：PowerShell/POSIX 语法错误导致 agent 启动失败，或值可控时执行任意命令（命令注入）。
- 修复方向：PowerShell 用 psQuote(v)（或 `[Environment]::SetEnvironmentVariable`）；POSIX 用 posixQuote 包整个 `k=v`；对 l.bin 也走对应 quote。

### 2. 带网关 key 的调用方伪造 magpie UA 即可绕过模型列表裁剪并拿到路由/所有者元数据

- 位置：`internal/gateway/models_told.go:62`、`internal/gateway/models_told.go:53`、`internal/gateway/routing_untold.go:47`
- 严重度：高 · 置信度：high
- 现象与证据：`magpieLists` 仅凭请求头判断调用方是否为另一只 magpie：`return r.Header.Get("User-Agent") == "magpie" \|\| magpieAsks(r)`，而 `magpieAsks` 是 `strings.HasPrefix(r.Header.Get("User-Agent"), "magpie/")`。`listTrimmed` 因此对 `UA: magpie/1` 返回 false，`toldModels` 直通返回整行字段（`magpie_via`、`magpie_by`、`magpie_price`、`magpie_label`、`service_tiers`、`max_context_window` 等），同时 `routingUntold` 也只剥 ownerNotes、不剥 `X-Magpie-Provider/Model/Resets-At`。`routing_untold.go` 注释承认 UA 可伪造，默认“没人会故意读”，但 models_told.go 的契约正是把“网关 key / 局域网 / 隧道”的调用方裁剪到 `listedFields`。
- 触发：一个被授予网关 key 的远程/共享调用方带 `User-Agent: magpie/9` 请求 `GET /v1/models` 或任意推理请求。
- 影响：持有 key 的调用方可读取本机全部私有路由元数据（每个模型背后的 provider、分组、价格、订阅层级、窗口上限）以及每次回复的 `X-Magpie-Provider`/`X-Magpie-Resets-At`，绕过了按 key 剥离路由秘密的设计目标。
- 修复方向：对带 gateway key 的调用（`access.Caller(r.Context()).KeyID != ""`）不信任 UA：仅当 `ownCaller(r)` 或 `!sharedWith(r) && 无 key` 且另有双向认证（如 server-to-server token）时才视为另一只 magpie；否则 `magpieLists` 返回 false。

### 3. scrubQuery 在 url.ParseQuery 出错时回退 redact.Scrub，丢失按字段名（key= 等）脱敏，密钥可能原样写入请求存档

- 位置：`internal/gateway/archive.go:351`、`internal/gateway/archive.go:352`、`internal/gateway/archive.go:287`
- 严重度：中 · 置信度：medium
- 现象与证据：scrubQuery is the only query redaction for the archive (called from upload() at line 287 to build Archived.Request.Path). When url.ParseQuery(q) returns an error (e.g. a raw semicolon in a value or an invalid percent escape "%zz"), it falls back to `return redact.Scrub(q)` (line 354). redact.Scrub applies regex SECRET rules plus name rules limited to password/token/api_key/secret and a quoted-or->=16-char `key` rule; it does not apply SecretName(k) to every query field the way the normal path does (lines 358-359 replace any SecretName(k) value with redacted.Scrubbed).
- 触发：Request archive enabled; a proxied request URL has a secret-named query parameter whose value does not match a secret pattern (e.g. `?key=abc123&x=%zz`, or `?key=shortsecret;alt=1` for a Gemini-style key) so ParseQuery errors and the fallback runs.
- 影响：The unredacted key value is stored in Request.Path of the archived object (S3 bucket or local disk) and visible in the archive viewer / bucket.
- 修复方向：On ParseQuery error, split the raw query on & and = manually and apply SecretName(k) -> redacted.Scrubbed / Scrub(v) per pair instead of plain Scrub(q).

### 4. sendAgent 的 Claude 分支硬编码 --permission-mode acceptEdits 与固定 allowedTools，无视用户在 Claude 设置/agent 上配置的工具与权限限制

- 位置：`internal/gateway/artifacts_send.go:456`、`internal/gateway/artifacts_send.go:458`、`internal/gateway/artifacts_send.go:488`、`internal/gateway/artifacts_send.go:490`、`internal/gateway/artifacts_send.go:492`
- 严重度：中 · 置信度：medium
- 现象与证据：sendAgent 的 claude 分支（488 行）固定 `-p --output-format json --permission-mode acceptEdits --allowedTools mcp__magpie-artifacts,mcp__magpie__publish_artifact,mcp__magpie__read_artifact,mcp__magpie__list_artifacts,mcp__magpie__artifact_guide,mcp__magpie__artifact_data,Read,Glob,Grep,Edit,Write`，不读取 ~/.claude 的 settings/permissions 也不考虑用户为该 agent 配置的权限策略（发送前只从 agent 原始 User-Agent 推断 publisherSession，不校验当前权限）。任何能对 artifact 发表评论的页面（页面自己不能直接发，但 viewer shell 以用户身份创建 thread）触发的 Send 都以 AcceptEdits + 全量读写工具运行 Claude Code；用户对 Claude 设置的 deny 规则（例如禁止 Write 某些路径）在此命令下被更高优先级的 --allowedTools/--permission-mode 覆盖或放大。
- 触发：用户已配置 Claude Code 的 permissions.deny（禁写某目录 / 禁用某些工具），在其发布的 artifact 上通过 viewer 发一条评论并 Send；magpie 启动 claude -p --permission-mode acceptEdits --allowedTools ...。
- 影响：评论触发的 Claude Code 运行持有固定宽权限（可 Edit/Write 工作目录任意文件），与用户的安全配置不一致，可能修改不应触碰的文件。
- 修复方向：读取并继承用户在该 agent 上的 permission 配置（或去掉 --permission-mode acceptEdits，仅在可见的 magpie-artifacts 工具范围内授权），并把 --allowedTools 限制到 artifact 工具而非 Read/Write/Edit 全量；至少在文档与 UI 中显式告知这会以 acceptEdits 运行。

### 5. sendAgy 不把用户 ~/.gemini/antigravity-cli/settings.json 的 permissions.deny 带入临时 --settings，导致评论触发的 agy 运行丢失用户 deny 规则

- 位置：`internal/gateway/artifacts_send.go:595`、`internal/gateway/artifacts_send.go:604`、`internal/gateway/artifacts_send.go:608`、`internal/gateway/artifacts_send.go:615`、`internal/gateway/artifacts_send.go:623`、`internal/gateway/artifacts_send.go:626`、`internal/gateway/artifacts_send.go:641`、`internal/gateway/artifacts_send.go:655`
- 严重度：中 · 置信度：medium
- 现象与证据：注释 595-598 声称临时 settings 里“its deny rules still hold”。sendAgy 读取 magpie 自己的 --settings 文件作为 settings（608-615），然后只从用户 ~/.gemini/antigravity-cli/settings.json 抽取 `Permissions.Allow`（623-628）合并进 allow（630-640），完全不读取或合并 Permissions.Deny。若用户在该文件设置了 deny 某工具/路径，临时 settings（传给 agy --settings）里没有这条 deny，agy 以该临时文件为准，用户 deny 被丢弃。
- 触发：用户在 ~/.gemini/antigravity-cli/settings.json 配置了 permissions.deny（如禁止 write_file 某路径/工具），随后通过评论 Send 让 agy 修改 artifact。
- 影响：评论触发的 agy 运行权限比用户默认配置更宽，可执行用户明确 deny 的操作；与代码注释承诺的“deny rules still hold”不符。
- 修复方向：626 行同时解析 ownSettings.Permissions.Deny，把用户的 deny 与 magpie settings 里既有的 deny 取并集写入 settings["permissions"]["deny"]，确保临时 --settings 保留二者。

### 6. `codex/` 路径的 copyHeaders 未剥离 X-Magpie-Session 等 magpie 内部头，ChatGPT 后端会收到内部会话标识

- 位置：`internal/gateway/codex_backend.go:2714`、`internal/gateway/gateway.go:14001`、`internal/gateway/gateway.go:14055`、`internal/gateway/codex_backend.go:1553`、`internal/gateway/codex_relay.go:95`
- 严重度：中 · 置信度：high
- 现象与证据：gateway.go:14052-14057 说明 X-Magpie-Session（SessionHeader）是 magpie 自己的 key，`never goes upstream`，conversationID 不会读取它。但 copyHeaders（2714-2722）仅排除 hopHeader、proxyIdentity、Host 与 AccountHeader，未排除 SessionHeader 和其它 X-Magpie-* 头；codexUpstreamOn 在 1553 用它复制请求头到 ChatGPT 后端，codex_relay.go:95 也用 copyHeaders 转发。
- 触发：请求 /backend-api/codex/... 时头部带 `X-Magpie-Session: <id>`（例如多 agent 共享环境、远程 magpie 或按文档设置了该头的客户端）被上游 ChatGPT 收到。
- 影响：magpie 内部会话标识泄漏给 OpenAI 或第三方 relay，违背「never goes upstream」契约并可能暴露会话关联信息。
- 修复方向：copyHeaders（或 codexUpstreamOn 复制后）删除 SessionHeader 及 X-Magpie-* 内部头（至少 X-Magpie-Session、X-Magpie-Browser-Session、X-Magpie-Claude-Session），并补单测断言上游头不含它们。

### 7. keyLimited 对实时 WebSocket 升级的 GET 不做读包，size 恒为 0 且 model 取自 query，按字节计费的 key 限流失效

- 位置：`internal/gateway/key_limit.go:51-88`
- 严重度：中 · 置信度：medium
- 现象与证据：第 52 行 `rt := realtimeUpgrade(r)` 后 68-70 行：`if rt { size, model = 0, strings.TrimSpace(r.URL.Query().Get("model")) }`。Realtime 是 GET，无 body；但被预留的额度仅按 0 size 估算，而 query 的 model 可任意为空，Gemini 路径 model 取 path（87行）在 rt 上不生效（URL 是 /v1/realtime）。若 key 限流同时有 Cost>/token 限制，实时会话按 0 字节占用 reservation 直到结束，其实际 token 消耗只在结束时结算，期间可能通过大量并发 realtime 会话绕过 Cost 限额（每个都按 0 预留）。
- 触发：受限 key（Cost 限额）发起 GET /v1/realtime?model=... 升级 WebSocket；reservation 以 size=0、model 为任意字符串计算，若预算器按 Cost 预扣则放行，随后会话产生大量 token 但未被限流拦截。
- 影响：持有受限 key 的调用方可通过多个 realtime 会话超额消耗供应商额度；配额保护在长连接场景失效。

### 8. lanGuard 对 ownCallback 请求完全绕过 allow-list 与 mTLS 的拒绝（除 TLS 层外），回调 token 猜中即可来自任何地址

- 位置：`internal/gateway/lan.go:711-722`、`internal/gateway/lan.go:851-875`
- 严重度：中 · 置信度：medium
- 现象与证据：lanGuard 首行 refuseWithoutClientCert（716），随后 719-722 `if ownCallback(r) { next.ServeHTTP(w, r); return }` 直接放行，跳过 takePagePort/takeWSLPathKey/takeLocalPathKey/refuseNotAllowed/rebound/keyedFrom/identifyCaller。ownCallback（851-875）判定条件仅是 POST、RawPath 空、Path 前缀 claudeMCPPath 且 token 在 callbacks.tokens（或 forwarding() 为真时**任何 token**都返回 true，由 successor 进程转发给前任）。forwarding() 条件在 handover 期间对任意 token 放行并 reverse-proxy 到前任 socket。
- 触发：handover / 双 magpie 并存时 forwarding() 为真，任何来自非允许网段的远程客户端对 /_magpie/claude-mcp/任意 发 POST 都会被放行到 successor 并转发给前任；平时若猜中/泄露 callback token（24 字节随机较难），也完全绕过 allow-list 和 mTLS 客户端证书校验（TLS 层面另说）。
- 影响：handover 窗口内网关在 allow-list/mTLS 外暴露回调入口给任意来源；回调请求可诱导前任启新 run 或读取错误信息，绕过网络层访问控制。
- 修复方向：ownCallback 不应整体跳过 allow-list/refuseNotAllowed 与 mTLS 校验（至少保留 refuseNotAllowed 和来源判断）；forwarding() 分支也应只转发给受信任的本机地址或要求携带原 socket 证明。

### 9. keepTurnAsks 仅凭可伪造的 User-Agent `magpie/` 与 X-Magpie-Keep-Turn 头即认定另一台 magpie，store=false 客户端可诱导保留回合/探测 previous_response_id

- 位置：`internal/gateway/remote_delta.go:420`、`internal/gateway/remote_delta.go:424`、`internal/gateway/remote_delta.go:438`、`internal/gateway/remote_delta.go:442`、`internal/gateway/remote_delta.go:446`、`internal/gateway/remote_magpie.go:208`、`internal/gateway/remote_magpie.go:214`
- 严重度：中 · 置信度：medium
- 现象与证据：keepTurnAsks（438-443）检查 KeepTurnHeader 以 "magpie/" 开头且 (User-Agent 前缀 "magpie/" 或 fromCodex)。注释坦言“A client that copies both is kept to its own scope and the caps, as store true would have it”。callerFrom（remote_magpie.go:208）对任意 magpieAsks(r)（仅 UA 前缀）请求设置 c.keepTurn=keepTurnAsks(r)。keptTurnLost（424-429）对 keepsTurnFor(r) 为真且 prevLost(r) 命中时直接返回 previous_response_not_found（不转发上游），且请求正文以 prevResponses 保存（即使请求 store=false）。持 gateway key 的客户端可伪造 UA 与 Keep-Turn 头让服务端为它保留本应不保存的回合，并通过 previous_response_id 是否存在得到不同应答（存在性 oracle）。
- 触发：持 gateway key 的客户端（shared LAN 或本机）POST /v1/responses 带 `User-Agent: magpie/x` 与 `X-Magpie-Keep-Turn: magpie/x`、`store:false`、previous_response_id 猜测值。
- 影响：store:false 的“不留存响应”语义被绕过，敏感对话被保存在远端 magpie 的 prevResponses；previous_response_id 的应答差异泄露某个 id 是否存在。
- 修复方向：用强身份认证（共享密钥签名/已配对的 Remote magpie 凭据）而非可伪造头/UA 判断“来自另一台 magpie”；至少普通 gateway key 的请求不因自报 keep-turn 头开启保留回合。

### 10. wslToken 对带 suffix 的 key 只切第一个 '-' 之后的全部为 agent id，任何以本地 key 为前缀的伪造 token（如 local-…-任意）被接受为合法

- 位置：`internal/gateway/wsl.go:239-255`、`internal/gateway/localkey.go:214-226`
- 严重度：中 · 置信度：medium
- 现象与证据：wslToken 若 `strings.CutPrefix(rest, "-")` 得到 id != "" 即返回 `Token + "-" + id`（251-253）。调用方 localKeyed（localkey.go:219-225）只要 `wslToken(v, k) != ""` 就认为该请求携带本地 key，然后 keyAsToken 把该值替换为 `magpie-<id>`。本地 key 是 48 位 hex（63 字符），但其后任意后缀都被接受，且 id 长度不校验；例如知道本地 key（本机用户可读）或猜测前缀配合任意 agent id 均合法。这不越权（需知道 key），但 wslToken 同样用于 WSL key（wsl.go:267-270）判定 fromWSL：任何带 `wsl-<real key>-任意` 的请求被当成 WSL 合法来源并 asFromLoopback；path 形式 takeWSLPathKey 也会把路径段的 wslToken 识别。
- 触发：本地/局域网客户端将 WSL/本地 key 后拼接任意 `-<id>`（或路径段带上），wslToken 返回非空 token，被 asFromLoopback 当作 loopback 请求放过 allow-list/remote-key 要求。
- 影响：只要拿到 WSL key（WSL 内可读）即可把请求伪装成 loopback 或任意 agent 身份；校验过于宽松，扩大了 key 泄露后的权限边界（并可进 usage 记成别的 agent）。
- 修复方向：对后缀做白名单/长度校验（agent id 仅允许已知字符集和合理长度，或与契约一致只允许 magpie 已知 agent 名），并对 localKeyed/fromWSL 使用精确匹配 key 或受控后缀。

### 11. balanceAsk 的错误脱敏只匹配 QueryEscape 后的 key，原始 key 与代理凭据以明文进入余额卡片错误

- 位置：`internal/provider/balance.go:2123-2130`、`internal/provider/balance.go:2098`
- 严重度：中 · 置信度：high
- 现象与证据：When Keyed(http.DefaultClient).Do(req) fails, the error text is masked only if it literally contains url.QueryEscape(p.Key): `if k := url.QueryEscape(p.Key); k != "" && strings.Contains(err.Error(), k) { return nil, errors.New(strings.ReplaceAll(err.Error(), k, Mask(p.Key))) }`. Go's *url.Error formats the URL unescaped, and proxy dial errors keep the proxy host; withBalanceKey puts the raw key into a URL template or a header (e.g. Authorization: Bearer {key}). With a header-based key, a key containing '+', '/' or '=' (which QueryEscape changes), or a proxy refusal, the raw key/proxy secret is returned verbatim.
- 触发：A custom Balance URL embedding {key} in a header, or a provider whose key is sent via AuthHeaders, and the balance host is unreachable / resets TLS / the proxy answers 407; or a key containing '+', '/' or '=' substituted into a {key} URL.
- 影响：The provider API key (and any proxy credentials in the proxy URL) lands in SubscriptionQuota.Error, displayed on the Usage page card, `magpie quota`, cached quota JSON and app logs.
- 修复方向：Redact p.Key in every encoding (raw, url.QueryEscape, url.PathEscape) and never return raw transport errors verbatim; wrap *url.Error to drop the URL and proxy host.

### 12. writePrivate/fileHolds 在 Windows 跳过文件权限校验，logins.json 中全部 refresh token 可能保留宽 ACL

- 位置：`internal/provider/logins.go:467-478`、`internal/provider/logins.go:432-454`
- 严重度：中 · 置信度：medium
- 现象与证据：`if runtime.GOOS != "windows" && fi.Mode().Perm() != perm { return false }`：Windows 上永远跳过权限比较。若 logins.json 已存在、字节一致但权限/ACL 宽（例如来自别的工具、备份恢复或父目录继承），writePrivate 因 fileHolds==true 直接返回 nil，不重写也不修 ACL；steady.WriteFile(0o600) 在 Windows 上也不会设置 DACL。logins.json 保存全部账号的 refresh/access token。
- 触发：Windows 上 logins.json 被复制/恢复到默认 ACL 位置，或其内容与当前内存一致但权限宽松；随后 writePrivate 早退不修正权限。
- 影响：本机其他用户或备份程序可读取 logins.json 中所有账号的 refresh token，导致账号被接管。
- 修复方向：在 Windows 上用 icacls/SetNamedSecurityInfo 明确设置仅当前用户可读的 DACL，并在 fileHolds 命中前校验 ACL；或在写入时强制替换文件而非依赖字节比较早退。

### 13. signin.go 回调的 /cancel 与 ?error= 分支不校验 state，本机任意网页/进程可取消或伪造错误终止进行中的登录

- 位置：`internal/provider/signin.go:722-746`
- 严重度：中 · 置信度：high
- 现象与证据：The callback handler serves /cancel before any check: `case "/cancel": s.finish(SignInState{State: "canceled"}); w.WriteHeader(http.StatusNoContent); return`. The `q.Get("error")` branch (738-746) runs before the state check at 747 (`if q.Get("state") != s.state \|\| q.Get("code") == ""`). The listener is on 127.0.0.1:1455 (Codex) or a loopback port (Gemini/SIWC); any local process or web page the user visits can trigger it cross-origin with a simple GET or <img>.
- 触发：While a user is mid-sign-in (Codex port 1455 or Gemini/SIWC loopback), a malicious local web page or program requests /cancel or /auth/callback?error=access_denied&error_description=fake.
- 影响：The sign-in is canceled/fails with attacker-chosen text shown on the sign-in card, and a completed vendor consent is discarded.
- 修复方向：Require the matching state parameter on the error branch and require a per-flow token or POST for /cancel; ignore error callbacks whose state is wrong.

### 14. looksLikeAddress/signInEndState 只认带 "://" 的地址，scheme-less 的回调地址（localhost:1455/auth/callback?code=…）会被当作 refresh token 发给厂商

- 位置：`internal/provider/signin_pasted.go:33-56`、`internal/provider/login_import.go:167-173`
- 严重度：中 · 置信度：medium
- 现象与证据：`func looksLikeAddress(line string) bool { return strings.Contains(line, "://") }`，而 `signInEndState` 用 `url.Parse(s)` 并要求 `u.Scheme != "http" && u.Scheme != "https"` 才返回 false。像 `localhost:1455/auth/callback?code=xxx&state=yyy` 这样没有 scheme 的回调地址：signInEndState 因 scheme="localhost" 返回 ok=false；parseLoginImport 第 169 行 `if strings.ContainsAny(line, " \t") \|\| looksLikeAddress(line)` 也为 false，于是被当作 refresh token 追加（173 行），随后 importLogin 的 codex/refresh 流程会把它作为 refresh_token POST 给 ChatGPT 的 token 端点。注释说“an address (a sign-in's callback among them) is never sent to the vendor as a token”。
- 触发：用户在 Docker/远程 magpie 的 Import 框里粘贴从浏览器地址栏复制、但缺省 `http://` 的 callback 地址（localhost:1455/auth/callback?code=...&state=...）。
- 影响：OAuth 授权码/回调地址被当作 refresh token 发送到 OpenAI 的 token 端点；既泄漏一次性授权码给厂商，也得到无意义的 invalid_grant 失败而不是完成 sign-in。
- 修复方向：让 looksLikeAddress 识别 scheme-less host:port/路径（如含 "/auth/callback"、"?code="、"localhost:"/"127.0.0.1:" 前缀），或让 signInEndState 在 url.Parse 前补 `http://` 再判断 host/port；parseLoginImport 中同时检查 strings.Contains(line, "?code=") 与 contains ":" + "/"。

### 15. admin 管理 API 去掉三个鉴权头后，其它凭据头（Cookie、Proxy-Authorization 等）仍透传给 GUI 处理函数

- 位置：`internal/gateway/admin.go:114`、`internal/gateway/admin.go:110`
- 严重度：低 · 置信度：low
- 现象与证据：for _, h := range []string{"Authorization", "X-Api-Key", "X-Goog-Api-Key"} { r2.Header.Del(h) }：注释称这些头不归 GUI 处理函数看，但 Cookie、Proxy-Authorization、x-auth-token 等其它凭据头原样透传给 /api 处理函数；若处理函数回显/记录请求头会泄露。
- 触发：脚本携带 Cookie 或 Proxy-Authorization 调用管理 API 的任意路由。
- 影响：管理 API 处理函数可能读到/记录调用者非为它准备的凭据头，扩大攻击面。
- 修复方向：按白名单只保留管理 API 需要的头（Content-Type、Accept 等），其余全部删除。

### 16. cliproxy_mgmt 的 auth_index 仅取 sha256 前 8 字节（64 bit）且在 api-call 中只按 index 匹配，碰撞或同 index 会串账户

- 位置：`internal/gateway/cliproxy_mgmt.go:105`、`internal/gateway/cliproxy_mgmt.go:110`、`internal/gateway/cliproxy_mgmt.go:111`、`internal/gateway/cliproxy_mgmt.go:198`、`internal/gateway/cliproxy_mgmt.go:200`、`internal/gateway/cliproxy_mgmt.go:214`
- 严重度：低 · 置信度：low
- 现象与证据：mgmtAccounts 的去重 key 为 `q.Provider + "\x00" + lower(trim(q.User)) + "\x00" + q.From`（105 行），index=hex(sha256(key)[:8])（110-111 行，16 个十六进制字符=64 bit）。mgmtAPICall 用 `if a.index == idx { acct = &a; break }`（200-203）按 index 找第一个匹配，不额外校验卡片属于请求的 URL/kind 之外的属性；碰撞时（64 bit 虽低概率）或同一用户同一 From 的重复条目，可能返回另一个账户的卡片。
- 触发：两个不同 provider/user 的 mgmtAccounts 卡片的 sha256 前 8 字节碰撞（或某个 T3 Code 客户端误用/猜测 index），POST /v0/management/api-call 携带另一账户 index。
- 影响：低概率下“按账户读取”的 api-call 拿到另一个账户的用量数据；64 bit 空间对被动枚举也偏短。
- 修复方向：auth_index 改用完整 sha256（64 hex）或至少 16 字节；若必须保持 CLIProxyAPI 兼容的短格式，碰撞时追加区分后缀并在查找时校验 card 的 Provider/From 信息。

### 17. hubSpecOf/hubCodeSpec/hubOnDemandSpecs 把未校验的 where 拼进工具描述前缀，where 含 ] 或换行时可注入伪造标签到模型看到的描述

- 位置：`internal/gateway/hub_ondemand.go:129`、`internal/gateway/hub_ondemand.go:131`、`internal/gateway/hub_ondemand.go:263`、`internal/gateway/hub_ondemand.go:266`、`internal/gateway/hub_ondemand.go:267`、`internal/gateway/hub_ondemand.go:209`、`internal/gateway/hub_ondemand.go:215`
- 严重度：低 · 置信度：medium
- 现象与证据：hubSpecOf（253-271）在 where!="" 时 `d, _ = strings.CutPrefix(d, "["+where+"]"); d = strings.TrimSpace("[" + where + "] " + strings.TrimSpace(d))` 并放回 spec["description"]；hubCodeSpec（129-146）用 `pre = "[" + where + "] "` 拼 description；hubOnDemandSpecs（201-218）同样拼接。where 来自 agent 路径/配置（hub 调用方传入），未做长度/换行/] 字符校验。若 where 含 `]`、换行或 ]...，构造的描述前缀可被伪造或跨行注入模型指令（间接 prompt injection 给同一/其他 agent）。
- 触发：对 /mcp/magpie/hub/<where> 路径段或 hub 生成 where 的配置写入含换行/']' 的值，tools/list 返回的描述包含注入前缀。
- 影响：工具描述中可插伪造的 [other] 标签/换行文本，干扰模型对工具归属/指令的解读；影响调用该 hub 的 agent。
- 修复方向：对 where 做 sanitize（单行、可打印、长度≤64、去掉 ]/[ 与换行，类似 label()），或在拼接前用 strconv.Quote 安全格式，不直接拼入工具描述。

### 18. page_reader 的 publicPage 只校验一次解析，插件二次解析可被 DNS rebinding 绕过；final 返回的跳转 URL 也不再校验公网

- 位置：`internal/gateway/page_reader.go:66`、`internal/gateway/page_reader.go:74`、`internal/gateway/page_reader.go:89`、`internal/gateway/page_reader.go:95`
- 严重度：低 · 置信度：low
- 现象与证据：readPage gates the plugin reader on publicPage(ctx, u) (line 89), which resolves host once via lookupIP and requires all addresses public. It then passes `u.String()` to the plugin's read hook (`s.askReader(rctx, a, v, u.String())`, 91), which runs in the plugin host and resolves the name again with its own resolver — a name that rebinds between the two lookups (public for magpie's check, private for the plugin's fetch) reaches internal addresses, unlike magpie's own fetch (image_fetch_guard pins the checked address). Also, when the reader returns `got.URL`, readPage accepts any http(s) URL as `final` (95-97) without re-checking publicPage, so the displayed final URL can be an internal/redirect address.
- 触发：With Settings › Web search › 'Read pages with' set to a plugin reader, a URL on a rebinding DNS name (or a reader redirecting to http://127.0.0.1/...) passes publicPage and the plugin fetches the private answer / the UI displays an internal final URL.
- 影响：Narrow SSRF via the chosen page-reader plugin and DNS rebinding; final URL displayed to the user can point at a private address without a public check.
- 修复方向：Pass the resolved, pinned IP(s) or a host allowlist to the plugin run (or re-validate the resolved address the plugin uses); re-check got.URL with publicPage before returning it as final (else keep u.Redacted()).

### 19. newUUID 忽略 crypto/rand.Read 错误，失败时生成可预测的固定 UUID

- 位置：`internal/gateway/uuid.go:11`
- 严重度：低 · 置信度：medium
- 现象与证据：_, _ = rand.Read(b[:])：错误被丢弃，失败时 b 全零（只有版本/variant 位被设置），所有 UUID 相同且可预测。
- 触发：crypto/rand 在极端受限环境或异常系统上失败。
- 影响：生成的 id 冲突或可预测，调用方无法察觉。
- 修复方向：检查 err 并回退（用时间/计数混入）或把错误传给调用方。

### 20. BalanceQuery / BalanceFound 原样返回含 key 的 BalanceURL，CLI 输出与错误信息会显示用户写入 URL 的明文密钥

- 位置：`internal/provider/balance.go:303-311`、`internal/provider/balance.go:297-307`、`internal/cli/providers_cli.go:1334-1361`
- 严重度：低 · 置信度：medium
- 现象与证据：BalanceQuery returns `p.BalanceURL, p.BalancePath` (and on the probe path the probed URL/field) with no masking, while withBalanceKey supports embedding a secret directly in a Balance URL (a template like ?key={key} expands p.Key; the code at 2125 also shows literal keys in balance URLs were seen in the wild). The CLI `magpie provider <id>` prints `kv("balance", u+" "+field)` and `from = u + " " + field` in both the summary and the `--ask` balance line (providers_cli.go:1334, 1348-1354). BalanceQuery is also exported and shown in `magpie provider`/TUI.
- 触发：A user saves a BalanceURL containing a literal secret (https://relay.example/balance?key=sk-...) or a {key} template and runs `magpie provider <id>` / `magpie provider <id> --ask`; the secret/template is echoed in terminal output.
- 影响：The secret embedded in the URL leaks into terminal scrollback/logs (the balance.go:2125 comment shows magpie already treats keys in balance URLs as a leak class).
- 修复方向：Mask key-like substrings in BalanceQuery/BalanceFound (replace p.Key and literal token segments in the query with Mask(...) or return the template with {key} unexpanded).

### 21. siwcCheckID 在 ID token 缺 exp 时跳过过期校验，且不拒绝非 float64 的 exp

- 位置：`internal/provider/chatgpt_api.go:355-379`
- 严重度：低 · 置信度：high
- 现象与证据：过期检查写成 `if exp, ok := id["exp"].(float64); ok && time.Unix(int64(exp), 0).Before(time.Now().Add(-time.Minute)) { return errors.New("the ID token has expired") }`。当 id["exp"] 不存在或不是 float64 时 ok=false，整个条件不成立，函数直接返回 nil——即完全没有过期校验；而同一个函数的 iss/aud/nonce 都是必填校验。
- 触发：OpenAI 返回的 ID token 缺 exp（或 exp 被序列化为字符串）时 siwcSignedIn→siwcCheckID 通过；无法保证 token 有时效。
- 影响：ID token 过期校验可被静默跳过，sign-in 校验弱化。
- 修复方向：改为必填：`exp, ok := id["exp"].(float64); if !ok { return errors.New("the ID token has no expiry") }; if time.Unix(int64(exp),0).Before(time.Now().Add(-time.Minute)) { return errors.New("the ID token has expired") }`。

### 22. claude_signin.go TookOpenedURL 把参数写入 MAGPIE_OPENED_URL 指向的任意路径，不校验路径范围，也接受非 URL 的 https 文本

- 位置：`internal/provider/claude_signin.go:68-75`、`internal/cli/main.go:330`
- 严重度：低 · 置信度：low
- 现象与证据：`func TookOpenedURL(args []string) bool { f := os.Getenv(openedURLEnv); if f == "" \|\| len(args) != 1 \|\| !strings.HasPrefix(args[0], "https://") { return false }; _ = os.WriteFile(f, []byte(args[0]), 0o600); return true }`. Any invocation of the magpie binary with MAGPIE_OPENED_URL set and one https:// argument writes that argument to that path (0600), without checking the path is inside the sign-in temp dir or that the file doesn't already exist; the env var is also not cleared after the child runs.
- 触发：A program/agent invoking `magpie https://...` (the binary is the CLI) with a leftover or attacker-chosen MAGPIE_OPENED_URL pointing at a user file; or a stale env var leaks from claude auth login's child into a later invocation.
- 影响：An unintended file (any path the user can write) is overwritten by a URL string.
- 修复方向：Verify f is inside claudeDirsRoot() (the temp sign-in dir), that the target doesn't already exist, and clear the env var after use.

## 并发与竞态

### 23. syncStep 超时后将步骤标 stuck，但旧 goroutine 仍在写文件且结束时会无条件清除 stuck，造成并发写与重复执行

- 位置：`internal/agent/sync.go:121`、`internal/agent/sync.go:137`、`internal/agent/sync.go:141`、`internal/agent/sync.go:161`
- 严重度：高 · 置信度：high
- 现象与证据：syncStep 起 goroutine 执行 step，defer 里 `syncing.Lock(); ended = true; if syncing.stuck[name] { delete(syncing.stuck, name) }`。超时分支在主线程标 `syncing.stuck[name] = true` 并让本轮继续/结束；旧 goroutine 结束时无条件清除 stuck（不检查是否属于当前轮），而后续轮次若已因 stuck 被删除而重新启动同一个 step，便会在旧 goroutine 仍写文件时并发执行同一 agent 的 Sync（edit.WriteAtomic 多写者）且旧的结束会清掉新挂起标记。
- 触发：某 agent 的 Sync（文件被锁/WSL 命令/网络挂起）超过 syncStall（1 分钟）仍未返回，下一次 SyncCatalog 轮次重新启动该步骤或旧 goroutine 最终结束时与新轮次重叠。
- 影响：同一配置文件被两个 goroutine 并发读改写（丢更新/写坏），stuck 状态被误清，挂起步骤可能无限重入。
- 修复方向：给每个 step 维护 generation/token 或按 goroutine 身份记录，只有当前轮次能清 stuck；新轮次在旧 goroutine 真正退出前不要并行启动同一步骤（用 channel/singleflight 串行化）。

### 24. noteRoute 释放 f.mu 后仍解引用 f.unrouted，卸载并发窗口存在运行期竞态

- 位置：`internal/gateway/active.go:120-134`、`internal/gateway/unrouted.go:794-795`、`internal/gateway/trace.go:972`
- 严重度：高 · 置信度：high
- 现象与证据：noteRoute 在 f.mu 保护下取 shown = f.unrouted.routed()（会置 u.shown=nil），随即 f.mu.Unlock()；解锁后第 130-132 行又直接读取 f.unrouted.s.trace.drop(shown)。同一时刻请求返回时 watchUnrouted 的收尾闭包（unrouted.go:789-801）在 f.mu 下把 f.unrouted 置 nil，因此存在无锁数据竞争；若收尾先发生，f.unrouted 为 nil 则第 132 行直接空指针 panic（net/http 恢复后该路由丢失/连接被断开）。即使竞态不触发 panic，f.unrouted 也可能已指向另一对象，对错误的 Server 调用 drop。
- 触发：一个进入 watchUnrouted 的请求（任一 /v1 聊天/响应路径都启用）在路由开始（beginFor→noteRoute）前极短时间内被客户端断开或 handler 返回：goroutine A 正在 noteRoute 解锁后读 f.unrouted，goroutine B 在 watcher 收尾里将 f.unrouted=nil；-race 下必报 DATA RACE，偶发 panic。
- 影响：高并发或客户端快速断连时网关偶发 panic/连接被重置；未触发 panic 时路由追踪偶发丢失或错挂。
- 修复方向：把 f.unrouted.s.trace.drop 放进 f.mu 临界区（或先复制 u := f.unrouted 再在锁内取 u），不要解锁后再次读取 f.unrouted。

### 25. artifacts_send 的 sendThread 在 artifact.SetRun 失败时不回滚 sends.busy/queue，导致该 artifact 的后续评论发送永久卡在 waiting

- 位置：`internal/gateway/artifacts_send.go:246`、`internal/gateway/artifacts_send.go:249`、`internal/gateway/artifacts_send.go:256`、`internal/gateway/artifacts_send.go:257`、`internal/gateway/artifacts_send.go:260`、`internal/gateway/artifacts_send.go:284`、`internal/gateway/artifacts_send.go:288`
- 严重度：高 · 置信度：high
- 现象与证据：sendThread 在锁内把 sendJob 追加进 sends.queue[a.ID]，若该 artifact 不忙则置 sends.busy[a.ID]=true 且 start=true（246-250），解锁后调 artifact.SetRun（256）。若 SetRun 返回 err（例如 thread 刚被删除返回 not_found、comments.json 读写失败），函数在 257 行直接 return err：刚入队的 job 未从 sends.queue 移除、sends.busy[a.ID] 未复位、sendQueue goroutine 未启动。stopThread（266-282）清队列时只删除条目不清忙标志。此后该 artifact 的所有 sendThread 都看到 busy=true，job 永远排在队里等待，无人消费。
- 触发：通过 op=create/send 或 reply/send 对已不存在的 thread（或 comments 文件暂时不可写/损坏的 artifact）触发 sendThread；changeThreads 返回 not_found 或写入错误。
- 影响：sends.busy[a.ID] 永久为 true，sends.queue 残留无人消费的 job；该 artifact 后续所有“Send to agent”评论永久停在 waiting/working，agent 再也不会被唤起，直到进程重启。
- 修复方向：SetRun 失败时（尤其是 start==true 的路径）在锁内把该 job 从 queue 移除并复位 sends.busy[a.ID]=false，再返回错误；或先 SetRun 成功后再入队/置 busy，避免写失败后状态泄露。

### 26. shelfTimer 过期回调无条件 discard，会把 unshelve 刚取走/正在 --resume 的会话文件删掉

- 位置：`internal/gateway/claude_subscription.go:3317`、`internal/gateway/claude_subscription.go:3319`、`internal/gateway/claude_subscription.go:3325`、`internal/gateway/claude_subscription.go:3414`、`internal/gateway/claude_subscription.go:3425`、`internal/gateway/claude_subscription.go:4226`
- 严重度：高 · 置信度：high
- 现象与证据：shelfTimer 的回调里先检查 b.shelf[key]==s 才 delete，但无论条目是否还在（是否已被 unshelve 取走）都无条件调用 s.discard()（3319-3325）。unshelve 在 b.mu 下 delete(b.shelf,key) 并把 s 放进 b.resuming（3414-3420），之后才在锁外 s.timer.Stop()（3425）；而 s.gone 直到 startRun 里 from.taken()（1663）才被置位。若定时器恰在到期时已经把回调跑起来（阻塞在 b.mu 上），unshelve 释放锁后回调会看到 b.shelf[key]!=s，但仍执行 s.discard()，而 discard 见 gone=false 就 removeSession(sessions, sid) 删除文件（4226-4236）。
- 触发：某个上架会话的 idleLongest(1h) 定时器到点与新请求的 unshelve 同时发生（例如会话等待约 1 小时后紧接着来下一回合）；定时器回调已启动并等待 b.mu。
- 影响：新起 Claude Code 带 --resume from.session 却指向被删掉的 .jsonl（或运行中被删），Claude Code 报 No conversation found / 直接退出，退回整段重写缓存；严重时会话文件丢失。
- 修复方向：回调里仅当自己删掉了 b.shelf[key]==s 时才 discard（或先 s.mu 下置 gone/把已交付的会话从回调判定中排除）；unshelve 取走时在 s.mu 下标记已取走/停止定时器后再释放 b.mu。

### 27. codex_autoreset 的 autoResets.use 持互斥锁执行最长 20s 的网络读/花费

- 位置：`internal/provider/codex_autoreset.go:315`、`internal/provider/codex_autoreset.go:334`、`internal/provider/codex_autoreset.go:343`
- 严重度：高 · 置信度：high
- 现象与证据：`use` 在入口 `a.Lock(); defer a.Unlock()` 后，仍在锁内调用 `look(now)`（codexUserWindows → /wham/usage 与 reset-credits 网络请求）和 `spend()`（POST consume，且 spendCodexResetFor 还会再读一次 credits）。codex_expiring.go:313 的花费回调同样获取 `autoReset.Lock()`。锁的持有时间覆盖完整的网络往返（网关 ctx 上限 20s），且释放前不响应 ctx 取消。
- 触发：一个账号触发 AutoUseCodexReset（网关 autoReset 或 resetBeforeCredits）而网络慢/挂起至超时，同时后台 SpendExpiringCodexResets（每 5 分钟）到期对同一或其他账号调用 `autoReset.Lock()`；或两个网关请求同时触发 autoReset。
- 影响：所有其他 Codex 自动重置操作与后台到期检查 goroutine 都被阻塞在网络调用上，可能延迟/drop 另一个即将过期 reset 的花费时机；ctx 超时后等待方不能及时中止。
- 修复方向：把 look/spend 移到锁外：锁内只检查 spent/next 并标记 in-flight（per-account），释放锁执行网络操作，再重新加锁写结果；或按账号分锁。

### 28. expiringResets.check 持有全局互斥锁执行网络 look/spend，阻塞 wake 与后续账号

- 位置：`internal/provider/codex_expiring.go:101`、`internal/provider/codex_expiring.go:113`、`internal/provider/codex_expiring.go:150`、`internal/provider/codex_expiring.go:202`
- 严重度：高 · 置信度：high
- 现象与证据：`check` 开头 `e.Lock(); defer e.Unlock()`，随后调用 `look()`（codexUserWindows：/wham/usage + reset-credits；失败重试等最长 30s/2min）和 `spend()`（stillExpiring 再读一次并 POST consume）。`wake(now)` 在同一 `e.Lock()` 上等待。
- 触发：KeepResetsFromRunningOut 调用 SpendExpiringCodexResets → 某账号 check 的 look/spend 很慢（网络慢、vendor 无响应直到 withResetDetailsWait 30s），下一轮 timer 醒来调 `expiring.wake(time.Now())`。
- 影响：wake 被网络调用阻塞，后台 reset 循环失去唤醒调度；多账号时前一账号的慢 look 延迟后续账号检查，可能错过 lead 起点导致本应花费的 reset 过期未花。
- 修复方向：仅在读写 e.next/e.until/e.pass 时持锁，把 look/spend 放到锁外；可引入 per-account in-flight 标记防止重复进入同一 key 的 look/spend，或每账号独立锁。

### 29. syncCatalogSoon 的 soon.n 计数与 SyncCatalogSettled 无超时，若某同步 goroutine 永不返回则 Settled 永久阻塞

- 位置：`internal/agent/sync.go:186`、`internal/agent/sync.go:193`、`internal/agent/sync.go:204`、`internal/agent/sync.go:206`
- 严重度：中 · 置信度：medium
- 现象与证据：SyncCatalogSoon 起 goroutine 执行 SyncCatalog，defer 里 `soon.n--` 并 Broadcast；SyncCatalog 内部 syncStep 遇到卡住步骤只等待 syncStall 后继续，但那个步骤 goroutine 本身永不返回（如 wsl.exe/文件锁/网络挂起），而 SyncCatalog 本身会等 syncStep 返回才结束——syncStep 超时后返回 false，SyncCatalog 继续下一轮并最终返回（不等待卡住的 goroutine），所以 SyncCatalogSoon 的 goroutine 会结束。但如果某个 step 既不结束也不在 syncStep 超时路径（例如其他 goroutine 占着 syncing.Lock 或 panic 后未释放），或 SyncCatalog 内 syncStep 的 `<-done` 前 t.C 已触发但检查 `ended` 时刚刚结束竞态，都可能延后。更明确的是：只要任何一次 SyncCatalog 自身卡在非 syncStep 的代码（如 `agent.Sync` 直接调用而非经 syncStep 的调用路径，例如 rename.go 的 SyncCatalog 直接同步执行）,调用 SyncCatalogSettled 的命令就会永久等待。
- 触发：某 agent 的 Sync 卡在阻塞的系统调用（WSL 命令/网络）、或 rename/CLI 路径直接调用 SyncCatalog 卡住时，命令末尾的 SyncCatalogSettled 无限等待。
- 影响：CLI 保存/退出/关闭命令挂起，用户进程无法结束。
- 修复方向：给 SyncCatalogSettled 增加 context/deadline 或让 soon 只计 SyncCatalogSoon 自己的 goroutine（与内部 step goroutine 解耦）；在等待循环里加超时并返回错误。

### 30. readClaim.told 绕过 nearCap.check 直接调用 lanes.readThrough，与 nearCapOf 的 usage+inReading 读取不在同一临界区

- 位置：`internal/gateway/cap_near.go:119`、`internal/gateway/concurrency.go:78`、`internal/gateway/concurrency.go:80`
- 严重度：中 · 置信度：medium
- 现象与证据：cap_near.go:118-122 wraps lanes.readThrough in s.nearCap.check because nearCapOf() reads allowances and lanes.out/inReading under that lock (gateway.go:5174, 5276; codex_backend.go:976) so the pair is consistent (#9237). But codex_limits.go calls toldReading(ctx) -> readClaim.told() -> c.l.readThrough(c.who,c.n) directly (concurrency.go:78-82) without taking s.nearCap.check.
- 触发：A Codex reply brings rate-limit headers (heardCodexLimits -> toldReading) while another request on the same account runs s.nearCapOf() in gateway.go:5175 (between the allowance read and lanes.out/inReading).
- 影响：A reading can be paired with a different inReading count than the usage belongs to (old usage + updated read count), the #9237 torn pair, letting an extra turn past the user cap or over-holding.
- 修复方向：Route readClaim.told through the server's readTold, or take the same nearCap.check mutex around readThrough inside toldReading, so the update and nearCapOf reads are mutually exclusive.

### 31. classify 的 askChat 用 context.Background() 脱离请求 context，客户端断开后分类器调用仍跑到超时

- 位置：`internal/gateway/classify.go:941`、`internal/gateway/classify.go:942`、`internal/gateway/classify.go:750`、`internal/gateway/classify.go:781`
- 严重度：中 · 置信度：medium
- 现象与证据：askChat builds its context as `ctx, cancel := context.WithTimeoutCause(context.Background(), wait, sideTimedOut{"decision model", wait})` (line 942) and then calls `s.serve(w, r, provider.Chat, body)` over an httptest recorder with that background ctx. askWaited(ctx) captures the request ctx only for noteWait/access.Caller (lines 759-780), never passing it into askClassifierIn/askChat. So when the agent cancels (client disconnect, Ctrl-C, timeout), the in-process classifier request keeps running until `ClassifyWait()` (default 8 s, settable up to 60 s) and its vendor call is billed.
- 触发：A routing group with an intent rule/effort auto where the classifier is slow: a client aborts the turn (or a fast failover/retry abandons it) while classify is in flight. The classifier sub-request is not canceled and continues to completion, holding a classifier slot and spending tokens for an abandoned turn; repeated aborts stack concurrent classifier calls.
- 影响：Wasted classifier spend and goroutines/connections after request cancellation; canceled turns still occupy the classifier up to the configured wait (up to 60 s), contrary to every other side call (vision/describeWith, sideDeadline) which cancels with the request.
- 修复方向：Thread the request context into askClassifierIn/askChat (e.g. askWaited's closure takes ctx or the classifier signature carries it) and use context.WithTimeoutCause(ctx, wait, ...), while keeping the shared inflight answer if desired by running the shared ask under a context that outlives only while other waiters exist.

### 32. wbImageModelsOf 并发 wait=true 时绕过 asking 标志，多个请求同时打 /v3/config，且失败后 asking 可能长期为 true

- 位置：`internal/gateway/draw_workbuddy.go:129`、`internal/gateway/draw_workbuddy.go:141`、`internal/gateway/draw_workbuddy.go:155`
- 严重度：中 · 置信度：medium
- 现象与证据：When `wait` is true the code unlocks and calls `wbAskImages(ctx, client, p, key)` directly (line 141) without setting `e.asking` or checking whether a background ask is already running; wbAskImages then does a blocking fetch and unconditionally sets `e.asking = false` (line 155). A concurrent background ask started by the `!wait` branch (line 129-135) that is still in flight will be clobbered: the foreground call can finish first and set asking=false, then the still-running background call finishes later and overwrites e.at/e.err (and possibly stale models), or two foreground calls race setting e.at.
- 触发：Two config-dependent requests for the same WorkBuddy provider arrive while its config cache is stale: one (e.g. wbDrawers/AutoDrawer via background !wait) starts a background ask, another (an edit/video with wait=true) starts a second concurrent fetch, both write e.models/e.err/e.at under the lock in completion order.
- 影响：Duplicate concurrent config fetches per request (each up to 30s), and last-finisher-wins writes can replace fresh models/error timestamp with a stale or failed result; e.asking can remain true for a while if the foreground path errors before wbAskImages runs.
- 修复方向：Have the wait=true path wait on e.asking / share one in-flight ask (e.g. a sync.Once-like done channel under the lock) rather than issuing a second fetch; only the single owner should flip e.asking to false.

### 33. holdWriter.Header() 无锁返回内部 h.header；try goroutine 的 `w.Header().Set` 与并发 `note()`/`keepAlive`/`heardUpstream` 对同一 map 的加锁读写形成数据竞态

- 位置：`internal/gateway/fallback.go:4434-4443`、`internal/gateway/fallback.go:3694-3702`、`internal/gateway/fallback.go:3718-3728`
- 严重度：中 · 置信度：medium
- 现象与证据：`func (h *holdWriter) Header() http.Header { return h.header }` 直接返回内部 map，无锁包装。`note()`（`h.mu.Lock(); h.header.Set(k,v)`，可在 `noteMember` / 自动选型回调中由另一 goroutine 调用）、`heardUpstream`（`h.mu.Lock(); h.header[k]=...`，由 provider HTTP 回调 `heardReply` 在 forward 的同一 goroutine 但多次重试时）以及 `keepAlive`（`h.mu.Lock` 后若 `h.status != 0` 则 `for k,v := range h.header`）都在锁内访问；但 `forward`/`retrieve*`/`sendWith` 通过传入的 `http.ResponseWriter`（即该 `*holdWriter`）调用 `w.Header().Set/Del`，直接无锁写这个 map。当一方的回调/重试在另 goroutine（如 watch/keepQueued 的 keepAlive，或 `noteMember`）读写 h.header 时，就触发 Go 的 concurrent map read and map write。
- 触发：一个被 hold 的请求在 keepHeldAfter 之后 watch 触发 keepAlive（或 status 已设后仍读 h.header），同时 try goroutine/回调通过 Header() 修改头（如 provider 回调 note()、重试中的 heardUpstream、或响应头设置）。
- 影响：潜在 fatal error: concurrent map iteration and map write（无法 recover，进程崩溃）或丢失 header/读脏。
- 修复方向：让 Header() 返回一个加锁代理或独立 map，在 writeHeader/pass 时合并；或保证 try goroutine 的所有 header 写入都经过 h.note/h.mu（让 forward 使用包装 writer），并让 keepAlive 在锁内 clone header 后再遍历。

### 34. mediaNamer 直接设置共享 settings.Shared() 返回值的 IDNames 字段，对其他请求/并发读取产生数据竞争

- 位置：`internal/gateway/gateway.go:2142-2152`
- 严重度：中 · 置信度：medium
- 现象与证据：`set := settings.Shared(); ... set.IDNames = true // the caller's own mode, not every agent's`。Shared() 注释（settings.go:2829）明确「Read only, as Shared is」并内部有 fileMu.RLock；返回的是共享的 Settings 值（`sharedFor(b)` 共享 map 但 Settings 是值拷贝？）。若 Settings 内含指向共享切片/map 的指针同时被其它 goroutine 读取（IDNames 是 bool 值字段），对值字段赋值只影响局部副本，不会影响其他 goroutine；但注释"not every agent's"说明作者认为修改全局，若 Shared 返回的是共享指针/缓存实例则此写构成数据竞争。核实 settings.Shared 返回 Settings value（含 map/slice 共享），IDNames 是值拷贝字段，局部赋值安全但不生效影响——即真正缺陷是此 caller 专属模式并未传给下游 provider.ShownName 以外的使用处（只影响 closure 内的 set），且如果 Shared 缓存可变则竞态。
- 触发：并发请求里一个带后缀模式、一个不带：mediaNamer 在不同 goroutine 对同一缓存 Settings 值做写入/读取；若 Settings.IDNames 被并发读取（其它调用方直接读 settings.Shared().IDNames），-race 报 DATA RACE。
- 影响：并发下 Settings 值拷贝或共享字段竞态/模型命名不一致；该"caller 的自己的模式"实际仅作用本函数闭包。
- 修复方向：不要修改 Shared() 返回值；把仅本请求生效的 IDNames 作为参数传给 provider.ShownName/绘制器，或使用 Settings 的带参副本。

### 35. keepThroughSilence 的 stop() 仅 close(done) 不等待 goroutine，且 keep 在持锁回调期间可能向已关闭连接写入

- 位置：`internal/gateway/gateway.go:13485-13520`、`internal/gateway/continuation.go:755-788`
- 严重度：中 · 置信度：medium
- 现象与证据：keepThroughSilence 起后台 goroutine，每 every 触发时 `lock.Lock(); keep(); lock.Unlock()`；第 13515-13518 行 stop 只 `close(done); <-over`，看似等待 goroutine，但在 guard 中 `if quiet >= translatedQuietLongest { continue }` 后 goroutine 仍会回到 select 等 done；stop 语义本身有等待。但 keep 回调持有调用方锁（continuation.go:754 的 wmu）执行 enc.keepalive()，若客户端已断开/写入阻塞，stop() 的 <-over 会无限等待后台 goroutine 返回值——只要负责写 keepalive 的底层 Write 卡住（慢/半开 TCP 且无写超时），stop() 阻塞 readSSEAlive 的收尾，请求 handler 无法退出。
- 触发：流式响应期间上游长时间静默（每 1s 触发 keepalive），客户端半开连接或代理背压导致 w 的 Write 阻塞；此时上游结束，continuation.go 调 stopKeep() 等待后台 goroutine 的 <-over，而该 goroutine 卡在 enc.keepalive() 的 wmu/写中。
- 影响：handler goroutine 及其持有的上游 slot、请求上下文泄漏，直到连接底层超时（可能数分钟或永久）；Stream 的读结束无法返回。
- 修复方向：keep 回调应带写超时（http.NewResponseController(w).SetWriteDeadline），或让 stop 通过 select/done 非阻塞退出并避免在 keep 回调里持锁做同步网写。

### 36. relayEvents 的 ticker 分支调用 enc.keepalive() 未检查锁/并发写，与 see 写 flow 存在并发竞态

- 位置：`internal/gateway/gateway.go:13525-13545`
- 严重度：中 · 置信度：medium
- 现象与证据：relayEvents 在单一 goroutine 里选择 events 与 tick.C；收到 tick 时若 `quiet() >= keepaliveEvery/2` 直接调用 enc.keepalive()。enc 是 encoder(proto, w, r, usage...) 返回的流式编码器，内部直接向 w（*sseWriter）写。但 relayEvents 的 events 通道来自哪、see 函数是否也会在别的 goroutine 写同一 w 不受此函数控制；若 see/events 路径（不同 goroutine）写 sw，则 tick 与事件写并发调用 sseWriter 无锁（见 sseWriter 若无互斥则写行交错/数据竞争）。
- 触发：流式响应静默超过 keepaliveEvery/2 且 relayEvents 的 tick 触发，同时 events 里有事件由另一路径写入 sw；两处并发调用 sseWriter 的 Write/Flush。
- 影响：SSE 事件行与 keepalive 注释交错或竞态写 header/连接，客户端解析失败或 -race 报错。
- 修复方向：把 enc.keepalive() 的写与事件处理放入同一把锁（如 wmu）或都由 relayEvents 单 goroutine 串行写出。

### 37. listen() 读取 s.tls 无 lnMu 保护，而 ListenAndServe 写 s.tls 在锁内，竞态且 Relisten 开始时可能用旧 TLS 配置

- 位置：`internal/gateway/lan.go:544-550`、`internal/gateway/gateway.go:1073-1075`
- 严重度：中 · 置信度：medium
- 现象与证据：ListenAndServe 在 `s.lnMu.Lock(); s.tls = cfg; s.lnMu.Unlock()`（1073-1075）写 s.tls；但 Server.listen（lan.go:544）被 Relisten 在持锁下调用（lan.go:565 锁住后调用 listen），也被 ListenAndServe 在**未持 lnMu** 时调用于 1081 行？核对：ListenAndServe 1081 `ln, err := s.listen(listenAddr())` 前已经 Unlock（1075），所以 s.listen 读 s.tls（546/549）无锁。Relisten 持锁调用，但 ListenAndServe 路径无锁读 s.tls，并发写/读竞态；且同一 Server 的 s.ln 赋值与 tls 更新也不原子。
- 触发：ListenAndServe 启动与另一 goroutine 调用 Relisten（例如设置页改了 LAN/TLS）同时发生，或 tests 并发；-race 报 s.tls 数据竞争。
- 影响：Race detector 报错、TLS 配置读取偶发不一致（可能以 nil 配置起明文监听）。
- 修复方向：让 s.listen 在内部读取 s.tls 时加 lnMu（或在调用方保证持锁），并对 s.tls 的读写统一用 s.lnMu 或 atomic.Pointer 保护。

### 38. NoteReordered 忽略 filelock.Lock 的 held 结果，超时后仍读写 account-reorders.json 并可能把文件改名为 .bad

- 位置：`internal/provider/account_order.go:58`、`internal/provider/account_order.go:59`、`internal/provider/account_order.go:62`、`internal/provider/account_order.go:66`
- 严重度：中 · 置信度：medium
- 现象与证据：`unlock, _ := filelock.Lock(path+".lock", filelock.Wait); defer unlock()` 丢弃 held。filelock.Lock 在等待超时或文件系统不支持锁时返回 `func() {}, false` 并继续执行。超时后另一进程可能正在写 account-reorders.json，本进程仍读→改→writePrivate 写回，且若读到对方半写文件，62-67 行会 `os.Rename(path, path+".bad")` 把整个文件改名，清空所有 provider 的重排时间戳。
- 触发：网关进程与 `magpie provider pool --accounts`/`magpie accounts switch` 并发调用 NoteReordered，一方持锁超过 10s（慢盘/杀毒扫描），另一方超时继续。
- 影响：account-reorders.json 被覆盖/改名成 .bad，所有 provider 的 ReorderedAt 丢失（会话回退到旧账号、prompt cache 失效）；重排后会话的缓存亲和判断错误。
- 修复方向：检查 held，未持锁时只更新内存 reorderedAt 并记录日志、跳过磁盘读写；避免对 .bad 的 rename 争用。

### 39. SetLoginAccessOnly 持 loginsMu 期间调用 liveLogin/codexHeldIn（读 keychain 与其它 CODEX_HOME 认证文件），阻塞所有账号读写

- 位置：`internal/provider/codex_access_only.go:93`、`internal/provider/codex_access_only.go:95`、`internal/provider/codex_access_only.go:104`、`internal/provider/codex_access_only.go:107`
- 严重度：中 · 置信度：medium
- 现象与证据：函数先 `savedTokenMu.Lock(); defer savedTokenMu.Unlock(); loginsMu.Lock(); defer loginsMu.Unlock()`（93-96 行），随后持锁调用 `liveLogin(agent)` 与 `codexHeldIn(l)`→`codexLoginIn(home)`（逐目录读 auth.json 并解析）。所有请求的 renewSaved 路径、writeLogins、Logins 等都需要 loginsMu（跨进程 filelock，Wait=10s），所以按注释“not while the account is being refreshed”把重活放进锁里反而阻塞所有请求的签名刷新与账号列表。
- 触发：macOS 上用户把保存的 ChatGPT 账号设为 Access-only，Codex keychain 尚未授权（系统弹窗等待）或存在多个 CODEX_HOME（网络盘/杀毒扫描慢）。
- 影响：gateway 在数秒至 10 秒+内无法读写 logins.json；所有需要刷新/切换签名的请求排队超时，其它 magpie 进程可能等锁超时后绕过锁写入。
- 修复方向：先在锁外读取 liveLogin/codexHeldIn 的快照（仅取 savedTokenMu），loginsMu 只包住 readLogins→比较→writeLogins 的最小临界区。

### 40. codex_app_server：endCodexAppServer 与 CodexAppDesk() 都在 codexApp.Lock() 临界区内执行，阻塞 GUI 的 CodexAppBack/Stuck 读

- 位置：`internal/provider/codex_app_server.go:831`、`internal/provider/codex_app_server.go:839`、`internal/provider/codex_app_server.go:883`、`internal/provider/codex_app_server.go:884`
- 严重度：中 · 置信度：medium
- 现象与证据：codexAppStep 在 831 行 `c.Lock(); defer c.Unlock()` 内循环调用 `endCodexAppServer(p)`（proc.End→endTree，需要发信号并可能等待/重试进程退出）；codexAppDeskStep 在 883-900 行持 c.Lock() 调用 `CodexAppDesk()`（agent 包全局回调，可能 stat/读 config）。持锁进行系统调用，而 GUI 轮询（api.go:4532/5286）每次 /api/state 都调用 CodexAppBack()/CodexAppStuck() 抢同一把锁。
- 触发：某个 app-server 进程不响应优雅退出，proc.End 耗时数秒；同时窗口每 15s 轮询 /api/state。
- 影响：GUI 状态请求被卡住数秒（页面卡顿/超时），同时下一轮 codexAppStep ticker 堆积延迟。
- 修复方向：锁内仅快照待结束 pid 与标记状态，释放 c.Lock 后逐个 endCodexAppServer，再重新加锁写 c.ended/endedAt；CodexAppDesk()/CodexAppDeskList() 在锁外调用。

### 41. KiroAuthOf 持全局 kiroAuthCache 锁期间执行最长 20s 的子进程与网络刷新，阻塞所有 Kiro 账号请求

- 位置：`internal/provider/kiro.go:270`、`internal/provider/kiro.go:300`、`internal/provider/kiro.go:350`、`internal/provider/kiro.go:307`
- 严重度：中 · 置信度：medium
- 现象与证据：KiroAuthOf 在函数入口 `kiroAuthCache.Lock(); defer kiroAuthCache.Unlock()`，随后在 `if !c.fresh() \|\| stale` 分支调用 refreshKiro；refreshKiro 会执行 `proc.CommandContext(rctx, bin, "debug", "refresh-auth-token")`（20s 超时）或 HTTPS kiroPost，且第 306 行 `if c.profile == ""` 还会在锁内网络请求 kiroProfile。锁是所有账号共用的单一 mutex（key 仅在 map 里，未分片）。
- 触发：某 Kiro 账号 token 将过期（<2 分钟）或收到 401 后 stale=true，同时有并发请求走其它 Kiro 账号（或 askKiroIdentity 后台刷新）。
- 影响：所有 Kiro 账号的认证调用被串行阻塞到该子进程/网络调用结束（最长 20s+），网关并发请求与 usage 读取超时。
- 修复方向：按 `key+"\x00"+home` 分片加锁（或 singleflight）；子进程/网络请求放到锁外执行（类似 vertexAccessToken 的 per-entry channel），只在锁内读写缓存。

### 42. lockMoves 陈旧锁判断条件 `len(f)==1` 对无主机信息的锁按本机 pid 判断可误删

- 位置：`internal/provider/migrate.go:547`、`internal/provider/migrate.go:548`、`internal/provider/migrate.go:549`、`internal/provider/migrate.go:550`
- 严重度：中 · 置信度：medium
- 现象与证据：`here := len(f) == 1 \|\| len(f) == 2 && f[1] == movesHost`；`pid, perr := strconv.Atoi(strings.Join(f[:min(len(f),1)], ""))`。当另一台机器/容器写的锁因主机名为空/含空格（或旧格式只写 pid）成为 1 个字段时，here 为 true，本机会用 `update.Alive(pid)` 查该 pid 是否存活；若本机无此 pid 即 `os.Remove(p)` 删掉对方仍持有的锁。
- 触发：共享同一配置卷/同步目录的两台机器（如两个容器或 WSL/宿主机）同时移动；对方主机名含空格（movesHost 为空时写 "-"，但若 host 读取失败/手写锁仅含 pid）。
- 影响：两台 magpie 同时进入 move，并发写 migrations.json/logins.json/plugin-auth，可造成重复导入、状态互相覆盖或回滚错乱。
- 修复方向：仅当锁记录的 host 等于 movesHost（或旧格式明确加标记）时才按 pid 存活判断；否则只用 15 分钟年龄兜底，不因 pid 不存在就删。

### 43. provider_order.ordered 原地 SortStableFunc 其输入切片未稳定保护所有调用者（部分调用方仅传共享 own.own），并发读时可能数据竞争

- 位置：`internal/provider/provider_order.go:45`、`internal/provider/provider_order.go:16`、`internal/provider/provider.go:1457`
- 严重度：中 · 置信度：medium
- 现象与证据：`ordered(ps, order)` 直接 `slices.SortStableFunc(ps, ...)` 修改并返回传入切片；在 provider.go:1457 `allProviders` 传 `out := slices.Clone(own.own)`（safe），autolist.go:401 传 `slices.Clone(own.own)`（safe），但函数自身的契约未要求调用者 clone，且自己的注释未注明会修改输入。当前如果有人在热路径直接传 `ownStored().own`（共享缓存仅读取）就会原地重排共享切片产生数据竞争/破坏 memo。
- 触发：未来调用者或现有任何直接传 ownStored().own / sharedAll() 切片的路径并发调用 ordered。
- 影响：潜在数据竞争和对共享 buffered own.own 的顺序破坏（排序结果取决于并发速度，可能让路由顺序与计数错乱）。
- 修复方向：在 ordered 内部始终先 clone（或在 len(order)==0 时也返回 clone），或将契约明确并加回归测试。

### 44. StartSignInWith / StartPluginSignInWith 在持 signIns 锁时无锁读取 o.st.Agent 并同步调用 o.finish，既构成数据竞争又在全局锁内做文件 IO

- 位置：`internal/provider/signin.go:295-305`、`internal/provider/pluginsignin.go:50-58`、`internal/provider/signin.go:677-720`
- 严重度：中 · 置信度：medium
- 现象与证据：`signIns.Lock(); for id, o := range signIns.m { if o.st.Agent == agent { o.finish(SignInState{State: "canceled"}); delete(signIns.m, id) } }; signIns.m[s.st.ID] = s; signIns.Unlock()`（pluginsignin.go:50-58 同型，读 o.st.Agent）。o.st 由另一个 sign-in goroutine 在 finish()/status() 中持 o.mu 写入（finish 在 702-703 行 `s.st = out`，status 只读），这里既不取 o.mu 也不复制就读取 `o.st.Agent`，按 Go 内存模型是对 s.st 结构体字段的无同步访问，并发 finish 时 -race 会报 DATA RACE。此外在持有全局 signIns 互斥锁期间同步调用 o.finish()，而 finish 的 done 分支（684-695 行）会做 ShowAccount 等文件读写，阻塞其他所有 StartSignIn/StartPluginSignIn/CancelSignIn/SignInStatus/SubmitSignInCallback。
- 触发：同一 agent 两个 sign-in 交叠：一个 sign-in 正在 finish()（写入 s.st），另一个线程调用 StartSignInWith/StartPluginSignInWith 持 signIns 锁遍历并读取 o.st.Agent；或旧 sign-in finish 路径中的 ShowAccount 慢时新 sign-in 被全局锁阻塞。
- 影响：数据竞争（-race 下 CI 红）；全局 signIns 锁在文件 IO 期间被占用导致所有登录操作卡顿；极端情况下旧 sign-in 的 finish 被重复触发/阻塞。
- 修复方向：遍历时先在 signIns 锁内收集要取消的 (id, *signInFlow) 快照并删除，解锁后再逐个调用 finish；读取 Agent 时在 o.mu 下取（或另存不可变的 agent 字段）。

### 45. artifactSampleQueue.enter 在返回 ctx.Err 时 ok=true（第三个返回值），调用方只看 err 但 ok 的语义混淆；且 sampleSlots 的 run channel 容量 2 与 waiting 计数在异常退出时可能不匹配

- 位置：`internal/gateway/artifacts_sample.go:363`、`internal/gateway/artifacts_sample.go:376`、`internal/gateway/artifacts_sample.go:380`、`internal/gateway/artifacts_sample.go:387`、`internal/gateway/artifacts_sample.go:390`、`internal/gateway/artifacts_sample.go:587`
- 严重度：低 · 置信度：low
- 现象与证据：enter 返回 (release, ok, err)：快路径拿到 run slot 返回 true,nil（373）；等待路径 context 取消时返回 `nil, true, ctx.Err()`（391）——ok=true 却 err 非 nil，release 为 nil。调用方 artifactSample（587-595）检查 err!=nil 就 return（不 defer release），所以本次可用；但返回 `ok=true` 配 nil release 违反了“ok 表示拿到 release 可调用”的隐含约定，且若将来有调用方先判 ok 再 defer release 会 nil 函数调用 panic。此外等待路径在 select 中 `case s.run <- struct{}{}:`（388）成功时 ok=true err=nil 且 release 非 nil，没有其他释放遗漏。缺陷属接口契约不一致。
- 触发：页面等待 sample 队列时客户端断开（r.Context 取消），enter 返回 (nil,true,context.Canceled)。
- 影响：当前调用方因先检查 err 而安全返回；但 ok=true 与 nil release 组合是易踩的 API 陷阱，任何按 ok 判断的调用者都会对 nil release 调用 panic。
- 修复方向：ctx 取消分支返回 `nil, false, ctx.Err()`（ok 应为 false），使 ok 始终等价于“拿到 release 且可以调用”。

### 46. vision.describeKeyed 对共享 in-flight 条目的 waiters 计数与 e.stop 存在竞态：最后离开者取消失败条目，但失败条目可能已被 forget 后又被 see() 重新 keep

- 位置：`internal/gateway/vision.go:517`、`internal/gateway/vision.go:545`、`internal/gateway/vision.go:562`
- 严重度：低 · 置信度：medium
- 现象与证据：In see(), after the model call finishes, it locks and (lines 562-567) re-keeps e under key if `s.sights[key] == nil`, then closes e.done. In the cancel path (517-533) the last waiter removes the entry with forgetSightLocked and calls e.stop(); if e.answered is true at that point, the cancel path returns without closing; otherwise see()'s later re-keep resurrects a stopped success result only when err==nil. For an err==nil answer that lands between the waiter's forget and see()'s relock, the next request won't see the answered entry until see runs again.
- 触发：A request is cancelled while a description is in flight (waiting==0 → forgetSightLocked + e.stop()); if the model call completes with err==nil just before cancel of work propagates, the entry was forgotten and then re-inserted by see() only if s.sights[key]==nil — any new request arriving in that window starts a duplicate description.
- 影响：Duplicate paid vision calls in a narrow race; no correctness loss but wasted tokens, and the re-kept entry may be shared without counting a waiter.
- 修复方向：Base re-keep on whether the entry is still wanted (e.g. mark cancelled and skip re-keep if it was forgotten due to cancellation) rather than on s.sights[key]==nil alone.

### 47. wire_headers 记录上游 URL 保存的是 req.URL 指针而非副本

- 位置：`internal/gateway/wire_headers.go:91`、`internal/gateway/wire_headers.go:167`
- 严重度：低 · 置信度：medium
- 现象与证据：t := headerTry{method: req.Method, url: req.URL, sent: req.Header.Clone(), plugin: plugin, start: time.Now()} 保存 *url.URL 指针；masked() 在 GUI「Recent calls / Routing」读时才 scrubURL(t.url) 解引用。若请求对象被重试/改写 URL 或并发访问，展示的 URL 与实际发送不一致，并可能构成数据竞争。
- 触发：网关重试/改写同一 *http.Request 的 URL，同时页面读取该调用的请求头展示。
- 影响：Upstream URL 展示错误，或 -race 报数据竞争。
- 修复方向：保存副本：u := *req.URL; t.url = &u，或在 upstreamBegins 时直接存 scrub 后的字符串。

## 数据丢失与持久化

### 48. Alma 的 /api/settings PUT 采用读-改-写整份对象，与 Alma 窗口自身保存并发时覆盖对方设置

- 位置：`internal/agent/alma.go:886`、`internal/agent/alma.go:899`、`internal/agent/alma.go:921`、`internal/agent/alma.go:965`、`internal/agent/alma.go:977`
- 严重度：高 · 置信度：medium
- 现象与证据：Alma 是运行中的本地 REST 应用，magpie 在 setDefault、putImage、unsetEmbed 里先 `GET /api/settings` 整份读出、修改 `chat.defaultModel`/`imageGen.model`/`memory.embeddingModel`，再 `PUT /api/settings` 整份写回（899、977、965 行）。读与写之间没有版本/ETag 校验，Alma 进程自身（以及用户在 Alma 窗口里）可能同时改写 settings；对方先写、magpie 随后 PUT 自己的旧快照就会把对方刚保存的内容覆盖。
- 触发：用户同时在 Alma 的窗口里保存另一项设置，与 magpie Agents 页选择模型/Sync 调用 setImage 的 GET→PUT 窗口重叠。
- 影响：last-writer-wins 丢设置：Alma 用户刚在窗口里保存的配置被 magpie 的旧快照覆盖，且无提示、无备份。
- 修复方向：改为写回前重新 GET 并比对非同目标键（或使用服务器端 PATCH/事务）；无法合并时在冲突时返回错误并重试，而不是静默覆盖。

### 49. claude unroute 先删 env 再读 stash 恢复，写回失败或用户改了 endpoint 时会丢弃原始 base_url/token

- 位置：`internal/agent/claude.go:2225`、`internal/agent/claude.go:2246`、`internal/agent/claude.go:2284`、`internal/agent/claude.go:2302`、`internal/agent/claude.go:2314`
- 严重度：高 · 置信度：high
- 现象与证据：unroute 在 2246 行先用 edit.DelJSON(path, keys...) 删除 env.ANTHROPIC_BASE_URL 和全部 claudeEnv 键，并在 2225 行用此时的 routed()（每次现读 settings.json）分支：当用户已把 ANTHROPIC_BASE_URL 改成自己的 relay 时走 !routed() 分支，若 keyOurs() 为真（env 里仍是 magpie 的 token，用户只改了 URL），它仅 DelJSON 全部 claudeEnv 后 return，不恢复 stash 的 claude.base_url/claude.auth_token。回到调用方 set("")，2325 行 unroute 返回后 2344 行直接 forget(at.key("claude.base_url"), at.key("claude.auth_token"), ...) 把 stash 中用户原始 endpoint/token 清掉。正常 routed() 分支在 2284 行 peek 后 2302 SetJSON 写回、2314 forgetValues。
- 触发：用户先被 magpie 接上 Claude Code（stash 保存原 ANTHROPIC_BASE_URL/AUTH_TOKEN）；随后手动把 settings.json 的 ANTHROPIC_BASE_URL 改为公司 relay 或其它 endpoint（但 ANTHROPIC_AUTH_TOKEN 仍是 magpie 的 key，keyOurs()==true），然后在 magpie 里把 model 设为 Default / 点 Disconnect。2225 行 routed()==false -> 2228 行 keyOurs 为真 -> 删除全部 env，且直接 return（不执行 2284 的 stash 恢复），set("") 2344 行再 forget 原始 stash。
- 影响：用户原先自己的 ANTHROPIC_BASE_URL 和 ANTHROPIC_AUTH_TOKEN 永久丢失（stash 已被 forget），且在 !routed 分支下被直接清空 env 而不恢复任何备份；用户原有 endpoint/token 再无法通过 Disconnect 还原。
- 修复方向：unroute 开头先 wasRouted := routed(); keyOurs := keyOurs() 并计算原值恢复的 back；在 !wasRouted 分支也把 stash 中 claude.base_url/claude.auth_token 写回（当前未恢复）；set("") 仅在 unroute 确认恢复/给出后 forget；或统一先 peek 再删再写回，成功后 forgetValues。

### 50. claude writeTiers 在 edit.SetJSON 之前写入 mainKey/mainWordKey/wroteAt/outputKey 归属 stash，写盘失败后下次 Sync 误判

- 位置：`internal/agent/claude.go:2505`、`internal/agent/claude.go:2553`、`internal/agent/claude.go:2560`、`internal/agent/claude.go:2563`、`internal/agent/claude.go:2584`、`internal/agent/claude.go:2591`
- 严重度：高 · 置信度：high
- 现象与证据：writeTiers 进行中先做多步写：dropAbout (2505)、dropClouds (2508)、DelJSON env.ANTHROPIC_MODEL (2521)、DelJSON none tiers (2554)、DelJSON subagent model (2560)；然后在 2563 行 stash({mainKey, mainWordKey, wroteAt})、2584 行 stash({outputKey})、2585 dropOutput，最后 2591 行才 edit.SetJSON(path, kvs...)。只要 2505-2591 之间任意一步失败（尤其 2591），stash 已经声称 magpie 写入了新 main model、tier 和 output token；而 settings.json 仍是旧值或已被中间 DelJSON 部分改掉。
- 触发：Claude Code 运行着并持有 settings.json 时，用户切换模型/打开 SyncCatalog（Windows rename 被拒、文件锁定、磁盘满或 settings.json 有 invalid JSON）；若 2591 行 SetJSON 返回错误或被 2554 行 DelJSON 的写失败中断。
- 影响：stash 与文件失配：下次 Sync 时 mainWord/wroteMain 不匹配文件；outputOurs/windowOurs/capsOurs 等用 env 值与 stash 比对失败，把 magpie 之前写的值视为用户自己的，不再更新也不清理；或者反过来 mainKey 记录新值，导致用户原本的 model 被后续 Disconnect 丢弃或写错。
- 修复方向：在 writeTiers 开头快照旧 stash 并在所有写入成功（2591 行 SetJSON 以及后续 writeWindow/writeCompact/writePct/writePicker/writeReview/writeSearch/writeExplore/writeCaps 全部完成）后再提交 stash（mainKey/mainWordKey/wroteAt/outputKey）。失败时不更新 stash。

### 51. dshMirrorHome 先 unstash 用户的 home-layer start 再 dshWrite，写失败后永久丢失用户配置

- 位置：`internal/agent/dsh.go:643`、`internal/agent/dsh.go:645`、`internal/agent/dsh.go:648`、`internal/agent/dsh.go:655`
- 严重度：高 · 置信度：high
- 现象与证据：dshMirrorHome 在 643-649 行处理 home layer 的 agent-default-model：当 items[i] 是 magpie 的且 web profile 无 magpie start（j<0 或 !dshOurs）时，645 行 `if old := unstash(dshStashKey(home, "agent-default-model")); old != ""` 读取并立刻从 stash 删除用户原始 start（stash.go:167-180 unstash 先 stashWrite 删除了 key），然后 646 行写回 items[i]=old 或 648 行从 items 切片删除；最后 655 行才 dshWrite(home, head, items)。若 dshWrite 失败（文件被 dsh 占用/只读/权限错误），用户旧 start 已从 stash 消失且文件未更新。
- 触发：用户使用 home cordis.patch.yml（$DSH_HOME/cordis.patch.yml）并保有自己 start；magpie 写入其 start 后用户再次修改/Disconnect（start=true 调用 dshMirrorHome），此时 home patch 文件被 dsh desktop/Models page 占用或不可写 -> dshWrite 返回错误 -> 645 已 unstash。
- 影响：用户原来的 agent-default-model 从 stash 和文件同时消失（若 old 为空则 648 行删除了条目且无法恢复），Disconnect 后 dsh 落到默认模型/无 start，用户丢失自己的配置且无法再恢复。
- 修复方向：同样改为 unstashPeek 读取 old，dshWrite 成功后才 unstash / forget；写失败保留 stash。

### 52. dshUnstart 先 unstash 每个 profile 的用户 start 再 dshWrite，中途失败造成多 profile 不可逆丢失

- 位置：`internal/agent/dsh.go:1563`、`internal/agent/dsh.go:1566`、`internal/agent/dsh.go:1571`、`internal/agent/dsh.go:1572`、`internal/agent/dsh.go:1575`
- 严重度：高 · 置信度：high
- 现象与证据：dshUnstart 在 1554-1574 循环每个 profile：1563 行 unstash(dshStashKey(f, "agent-default-model")) 读取并立即删除该 profile 的用户原始 start，然后 1571 行 dshWrite(f, head, items)。失败时 1572 return err，但 stash 已丢。循环处理多个 profile 时，先写的 profile 成功、后写的失败，状态在 profile 间不一致；调用方 Unpick 重试时，已处理的 profile 用户 start 已经不在 stash，下次走 else 直接删条目。
- 触发：用户有多个 dsh profile（web/desktop）且各自都有用户自己的 start，magpie 写入后某模型不再服务（Reseat -> dshUnstart / Unpick）；第 2 个 profile 文件被 dsh 占用或只读，dshWrite 失败；1563 已经 unstash 掉该 profile 用户 start，之前 profile 也可能已改，失败返回后留下半完成状态。
- 影响：用户原始 start 从 stash 永久消失，文件未被正确恢复；且下一次 dshUnstart 重试时对已处理/未处理 profile 的幂等性破坏，可能把用户 start 直接删掉。
- 修复方向：使用 unstashPeek 读取 old，只有 dshWrite 成功后才 unstash(f)；对多 profile 先全部计算再逐一写，失败时回滚已写的文件或用 edit.Atomically 包裹。

### 53. obsidian obsCopilotUnwire 默认模型恢复无条件写 defaultModelKey=unstash 值，stash 缺失时写入空串覆盖用户默认

- 位置：`internal/agent/obsidian.go:592`、`internal/agent/obsidian.go:593`、`internal/agent/obsidian.go:594`、`internal/agent/obsidian.go:596`
- 严重度：高 · 置信度：high
- 现象与证据：`before := unstash(obsCopilotStashKey(path)); if def := gjson.GetBytes(doc["defaultModelKey"], "@this").String(); mine[def] { sets = append(sets, edit.KV{Path: "defaultModelKey", Value: before}) }`。unstash 对不存在/已删的 key 返回空字符串，且会删除该 stash key；当 stash.json 被清理/迁移（或该 vault 的 key 从未写入，用户通过旧版本/手工写入 magpie provider 时）而当前 defaultModelKey 仍是 magpie 模型，断开时会把 defaultModelKey 写成 `""`（而不是删除或保留），Obsidian Copilot 读到空默认模型。
- 触发：用户使用过旧 magpie 版本或手动清过 stash.json 使 obsidian.copilot.default:<path> 丢失，当前 Copilot 的 defaultModelKey 仍是 magpie 的 configuredModelId；随后在 magpie 里断开 Obsidian。
- 影响：Obsidian Copilot 默认模型被清空，用户打开聊天需重选默认模型；如果 Copilot 对空 defaultModelKey 行为是选第一个模型，可能改用非预期模型。
- 修复方向：用 peek 判断 stash 是否存在：不存在时不写 defaultModelKey 或删除该键（由 Copilot 回退），只在有真实 before 值时恢复；避免把空串写入。

### 54. WholeBodies 模式下 attempt() 提前读走并删除 capture.whole 的 spool 文件，最终 usage 记录的整段响应体丢失

- 位置：`internal/gateway/observe.go:141`、`internal/gateway/capture.go:241`、`internal/gateway/capture.go:245`
- 严重度：高 · 置信度：high
- 现象与证据：observed.attempt() is called for every try (gateway.go:6376) before finishCapture() runs (gateway.go:7784). With usage.ObservedBodies()==WholeBodies and a passing reply, it calls `data, err := capture.whole.read()` (observe.go:141). (*spool).read() starts with `defer s.discard()` (capture.go:245), which closes and deletes the temp file and sets s.f=nil. When finishCapture() later reads capture.whole (gateway.go:3583) it gets (nil,nil), so call.wholeOut stays nil and withBodies(&rec,&call) falls back to c.ResponseBody, which is cut at 256 KiB.
- 触发：OTLP observer enabled with WholeBodies (usage.ObservedBodies()==WholeBodies) and any streamed call: the answering try's attempt() has already consumed the spool before the final usage row is assembled.
- 影响：The settled usage record for the request (ledger row / OTLP export) has BodyOut empty or truncated to 256 KiB even though the full response was spooled; only the per-attempt record carries the whole body.
- 修复方向：Do not consume the spool in attempt(): add a non-destructive snapshot (seek/read without discard) for attempt() and keep discard for finishCapture(), or let finishCapture() read once and have attempt() reference call.wholeOut.

### 55. SignIns.Except 忽略 Moved 字段：带 SignInsExcept 的同步/恢复流程会把 Moved 中的签名整体丢弃

- 位置：`internal/provider/signins_except.go:23-84`、`internal/provider/signins_carry.go:72`
- 严重度：高 · 置信度：high
- 现象与证据：SignIns 结构体包含 Moved map[string]json.RawMessage（signins_carry.go:72），Except 只按 except 划分 Logins、Plugins、Codex、Stay、Local 五类字段并构造新的 kept/held（31-79 行），完全没有复制或分配 s.Moved。因此只要 len(except) > 0 且 s 有 Moved，返回值 kept、held 的 Moved 都是 nil，原 s.Moved 内容被丢弃。
- 触发：用户配置了 SignInsExcept（例如不把 Claude、Grok 等签名同步）；另一台电脑导出的备份/同步文件中带有 SignIns.Moved（由 MoveSignIns 生成，如 codearts、minimax-code 或 browser 插件签名）。davsync 在推送前调用 `b.SignIns.Except(c.SignInsExcept)`（davsync.go:1300）或在恢复/合并时调用（davsync.go:2415），Moved 被清空。
- 影响：备份/同步文件中本应迁入的插件签名（Moved）在带 SignInsExcept 的电脑上被静默丢弃，接收端没有这些账号；写出的远端也丢失这些 tokens。
- 修复方向：在 Except 中把 s.Moved 按 plugin.ProviderOf(k) 同样分到 kept/held（镜像 Plugins 的处理），并在 held 的空判断中加入 len(held.Moved) == 0。

### 56. SignIns.With 同样不还原 Moved，同步合并时 held 里的 Moved 被丢弃

- 位置：`internal/provider/signins_except.go:88-132`、`internal/davsync/davsync.go:2415-2418`
- 严重度：高 · 置信度：high
- 现象与证据：With(held) 构造新的 out := &SignIns{}，只复制 Logins、Codex、Plugins、Stay、Local（92-131 行），没有复制或合并 Moved 字段。即使 Except 被修复把 Moved 放进 held，With 也会丢掉它；当前两条路径共同导致 Moved 在同步往返中消失。
- 触发：davsync.go:2415-2418 先 `theirs, held := remote.SignIns.Except(...)` 再 `merged.SignIns = merged.SignIns.With(held)`；held.Moved 不会被还原。
- 影响：Moved 中的签名在恢复/同步合并后被丢弃，接收端账号缺失。
- 修复方向：With 中把 held.Moved 合并到 out.Moved（冲突时保留已有 key），与 Plugins 的处理对称。

### 57. claude writeBudgets/writeWindow/writeCompact/writePct/putCaps 等在写盘前先 stash 归属记录，失败后永久不再识别自己的值

- 位置：`internal/agent/claude.go:1112`、`internal/agent/claude.go:1119`、`internal/agent/claude.go:1136`、`internal/agent/claude.go:1283`、`internal/agent/claude.go:1292`、`internal/agent/claude.go:1614`、`internal/agent/claude.go:1987`、`internal/agent/claude.go:1991`
- 严重度：中 · 置信度：high
- 现象与证据：writeBudgets 在 1110-1119 行先 stash(budgetsKey/defaultKey)，1136 行才 edit.SetJSON。writeCompact 1283 行先 stash(compactKey)（和 1285 compactLongKey）再 1292 SetJSON。writePct 1222 行先 stash(pctKey) 再 1226 SetJSON。putCaps 1614 行先 stash(capsKey) 再 1615 SetJSON。writeWindow 1987 行先 stash(windowKey) 再 1991 SetJSON。这些 stash 记录都是下一次判断归属的“我写过什么值”的锚点：一旦 SetJSON 失败，文件没有新值（或还是旧值），下次 windowOurs()/compactOurs()/pctOurs()/capsOurs() 会认为文件里的旧值（可能属于用户或更早的 magpie 值）不是 magpie 的，于是永远不再更新也不清理，或遗留僵死的窗口/预算条目。
- 触发：Claude Desktop 同时打开（desktopOn() 为真）或 main 为 [1m]/多 tier 时，每次 Sync 或切模型写 settings.json；此时文件被 Claude Code 占用/只读，导致 writeBudgets → SetJSON 或 writeWindow → SetJSON 失败。之后用户发现窗口/压缩百分比不对，手动修改 settings.json，magpie 把旧残留当用户值保留。
- 影响：modelSettings.<id>.autoCompactWindow 里的旧条目和 env CLAUDE_CODE_* 的旧值永远清不掉；用户改了值后 magpie 也不覆盖，形成错误的上下文窗口/压缩阈值，整条恢复（Disconnect 取消 autoCompactWindow）也不彻底。
- 修复方向：统一改为先读出旧记录、写设置文件成功之后才 stash 新记录；失败时保留/删除旧记录依据实际文件状态决定。可提取 helper saveOwnedKV(path, key, kvs) 先 SetJSON 后 stash。

### 58. codexOnto 把 Relabel/Retag 的部分成功 id 当作已迁移，后续 MovePacked 失败/预算截断时进入 codex.lent 记录错位

- 位置：`internal/agent/codex.go:3344`、`internal/agent/codex.go:3345`、`internal/agent/codex.go:3352`、`internal/agent/codex.go:3361`、`internal/agent/codex.go:3368`
- 严重度：中 · 置信度：medium
- 现象与证据：codexOnto 顺序执行 RelabelCodexThreads（原地改），再 RetagPagedCodexThreads（改 sqlite 行），再 MovePacked/MoveRecent；每个 err 只 log.Printf 并继续。三者返回的 ids 被统一 append 到 ids 并返回。bringOver/bringBeside/lendOwn 把 ids 写进 stash codex.lent / codex.brought（1023/1168/1694 行），之后 giveLent/giveBeside 用这些 ids 反向 RetagPaged+MoveCodexThreadIDs。若之前 RetagPaged 成功而 MovePacked 失败（文件被占用、budget 不够、磁盘错），该线程已在 sqlite 里变成目标 provider 但 rollout 文件未迁移；反向迁移时它不在 from 列表里，永久留下半迁移状态。
- 触发：Codex 线程历史大、packedBudget=128MB 被耗尽导致 MovePackedCodexThreads 返回 err 或部分不迁移；或 rollout 文件被 Codex 占用、磁盘写失败。前两步 Relabel/RetagPaged 已成功并把 ids 返回，调用方仍 stash codex.lent/brought。
- 影响：线程在 state 数据库和文件系统中的 provider 不一致，Codex resume 报 "This chat uses openai... current provider is magpie" 或文件丢失；codex.lent 记录的 ids 在下次反向时找不到对应行，反复迁移失败，用户线程列表错乱且难以自动恢复。
- 修复方向：codexOnto 只在每个 id 真正在目标 provider 的 state 和 rollout 都完成后才返回；各阶段失败要按 id 对账或回滚已改的行；调用方 stash 前再用 sessions.CodexThreadsBy/CodexThreadProviders 校验实际状态。

### 59. droidMerge 在 last==nil（stash 丢失/升级）时直接返回完整 magpie entry，用户之前删掉的字段被全部加回

- 位置：`internal/agent/droid.go:275`、`internal/agent/droid.go:277`、`internal/agent/droid.go:279`、`internal/agent/droid.go:297`
- 严重度：中 · 置信度：medium
- 现象与证据：droidMerge 的核心逻辑靠 `last map[string]json.RawMessage`（stash `keyWrote` 里记录的 magpie 上次写入的 droidKept 字段）来判断文件里的值与 magpie 上次写的是否不同；但开头 `if last == nil { return b }`：stash 丢失（升级、清理、换机）或该 entry 首次处理时 `last[e.ID]` 为 nil，函数直接返回 magpie 的完整 entry b，把用户对 provider/displayName/maxContextLimit/reasoningEffort 等字段的删减/修改全部覆盖回 magpie 值（而不是保留哪些字段）。注释说“With no record ... before the record, every sync wrote them over anyway”，但这是 data-loss 而非安全：用户改过的 displayName、reasoningEffort 等会被覆盖。
- 触发：用户手动改了 droid settings.json 中某个 custom:magpie/... entry 的 displayName 或 reasoningEffort，随后 stash.json 被清理/迁移（或该条目的 keyWrote 记录尚不存在，如新添加的模型、从旧版本升级）。
- 影响：用户自定义的 droid 条目字段在一次 Sync 后被静默覆盖回目录值，用户的个性化配置丢失。
- 修复方向：当 last 记录缺失时不要把整个 entry 覆盖：至少保留用户可能自定义的字段（displayName、reasoningEffort、maxContextLimit 等）的现有值，或仅在字段不存在时写入 magpie 值。

### 60. dshTidyMade 仅凭内容等于 dsh 模板就删除用户手写/ dsh 自建的空 profile 文件与目录

- 位置：`internal/agent/dsh.go:511`、`internal/agent/dsh.go:516`、`internal/agent/dsh.go:519`、`internal/agent/dsh.go:522`、`internal/agent/dsh.go:526`
- 严重度：中 · 置信度：medium
- 现象与证据：dshTidyMade 在 516 行比较 `strings.ReplaceAll(string(b),"\r\n","\n") != dshProfileTemplate`，相等且 519 行目录只含一个条目、490 行 dshUnbooted（无 package.json）就 os.Remove(f) 并 526 行尝试删除 profile 与 profiles 目录。dsh 的 initProfile 自己生成的文件内容与 dshProfileTemplate 完全相同（该常量即 PROFILE_PATCH_TEMPLATE），函数无法区分是 magpie 的 dshMakeProfile 创建的还是 dsh 或用户手写的空模板。它没检查 stash 中 magpie 是否写过此路径（如 dshEffortKey/dshStashKey）。
- 触发：用户手工创建 ~/.dsh/profiles/web/cordis.patch.yml（写入 dsh 模板）或 dsh 在 magpie 未触碰前创建该文件但尚未启动过该 profile（无 package.json）；Restore（Disconnect）调用 dshTidyUnopened/dshTidyUnbooted -> dshTidyMade 发现内容等于模板、目录只有一个文件 -> 删除文件和 profiles 目录。
- 影响：用户手建或 dsh 自建的空 profile 在 Disconnect 时被删除，用户 dsh 的 profile 消失（之后 dsh 启动会重建，但用户的 profile 选择/目录被移除）；若用户仅创建了此文件准备使用，数据丢失。
- 修复方向：dshMakeProfile 创建时在 stash 里记录该 path 由 magpie 写入（或写一个 magpie 私有标记/记录文件）；dshTidyMade 只有确认该记录存在时才删除，否则保留。

### 61. dshKeepPick 先 unstash 用户旧 start 再 dshWrite；写失败后原值永久丢失，下次 Disconnect 走 else 直接删条目

- 位置：`internal/agent/dsh.go:1602`、`internal/agent/dsh.go:1606`、`internal/agent/dsh.go:1612`、`internal/agent/dsh.go:1613`
- 严重度：中 · 置信度：high
- 现象与证据：dshKeepPick 在 1609-1611 把 magpie 的 agent-default-model 的 # magpie 标记剥掉（视为用户 pick），1612 行 unstash(dshStashKey(f,"agent-default-model")) 立即删除先前 stash 的用户旧 start，1613 行才 dshWrite(f, head, items)。若 dshWrite 失败（文件占用/只读/YAML 输出错误），用户原来的 start 从 stash 消失且文件仍是 magpie 的带 mark 条目；下次 Disconnect 再走本函数时 1602 仍为真（文件未改，仍是 magpie），但 unstash 返回空，1613 再次尝试写；原值已不可恢复。
- 触发：用户用 dsh 0.2 在 magpie 的 agent-default-model 条目上选了非 magpie 路由的模型（dsh 保存保留 magpie mark），之后点 Disconnect（Unwire -> dshKeepPick），cordis.patch.yml 恰被 dsh desktop 进程占用（Windows）或只读导致 dshWrite 失败。
- 影响：用户原配置丢失，Disconnect 后文件仍为 magpie 的 agent-default-model（带 magpie mark），下一次 Sync/round 又会把它当 magpie start 处理；用户只能在 dsh 里手动重新设置。
- 修复方向：用 unstashPeek 读取 old，仅在 dshWrite 成功后才 unstash；失败保留 stash 供下次重试。

### 62. dshEnv 无条件删除用户自己的 MAGPIE_GATEWAY_KEY .env 行（k == dshKeyRef 恒真），dshCredsPut 写失败也提前 stash 用户 key

- 位置：`internal/agent/dsh.go:1631`、`internal/agent/dsh.go:1633`、`internal/agent/dsh.go:1634`、`internal/agent/dsh.go:1708`、`internal/agent/dsh.go:1718`
- 严重度：中 · 置信度：high
- 现象与证据：dshEnv 1631-1638 行对 k in []string{dshKeyRef, dshOldKeyRef}：条件 `(k == dshKeyRef \|\| ourKey(v))` 对 k==dshKeyRef 恒真（不管 v 是什么），on=false 时一律 DelEnvFile。注释说 "the old name only as magpie left it"，但实际对 dshKeyRef 没有 ourKey(v) 或 equals dshKeyAt(dir,gw) 判定。因此用户在 ~/.dsh/.env 自己写的 MAGPIE_GATEWAY_KEY（例如指向另一个 magpie 实例）在 Disconnect 时被无任何 stash 备份地删除。另外 dshCredsPut 1708 行在 1718 行 SetYAML 之前 stash 用户原 key（非 ourKey 值）；若 SetYAML 失败（文件锁/只读/无效 YAML），stash 已保存但 store 未改，下次 dshCreds 再调 dshCredsPut 时若用户已改 store，会重新 stash 中间值覆盖原值。
- 触发：用户在 ~/.dsh/.env 写了自己的 MAGPIE_GATEWAY_KEY=other-key，magpie 对 dsh 执行 Disconnect/Unwire -> dshEnv(on=false) -> 1633 行 k==dshKeyRef 条件恒真 -> DelEnvFile 删除该行（且不 stash）。或 dshCredsPut 写入失败的场景（见 evidence）。
- 影响：用户 .env 里自定义的 MAGPIE_GATEWAY_KEY 被永久删除而不能恢复；dshCredsPut 失败后 stash 与 store 状态错乱，Disconnect 恢复的可能是中间值而非原值。
- 修复方向：dshEnv 删除条件对 dshKeyRef 也应要求 ourKey(v) \|\| v == dshKeyAt(dir,gw)（dshOldKeyRef 保留 ourKey(v)）；dshCredsPut 在 SetYAML 成功后才 stash 用户原值并先 unstashPeek 保留最早原始记录。

### 63. dshOutputsKept/dshDefaultOutputsKept 用全局 key "dsh:routes"，dsh 与 DS Bot 两个 home 互相覆盖用户 maxTokens 记录

- 位置：`internal/agent/dsh.go:2504`、`internal/agent/dsh.go:2508`、`internal/agent/dsh.go:2537`、`internal/agent/dsh.go:2541`、`internal/agent/dsh.go:3768`
- 严重度：中 · 置信度：medium
- 现象与证据：dshOutputsKept 的 stash path 固定为 "dsh:routes"（2504 行，仅 isGenKey(gw) 才加 @gw），dshDefaultOutputsKept 固定 "dsh:defaults"（2537），而 dshHomesRounds (3768) 对 dsh 自己 home 和 DS Bot 的 home 都传 gateway.URL()（非 genKey），两者共享同一个 stash 键。outputsKept 每次根据本 home 的 want 重写整个记录（output_kept.go:51-98），DS Bot 的 round 写 "dsh:routes" 会覆盖掉 dsh home 用户手改的 maxTokens 记录（或反之），导致 records 丢失，下一次另一 home 同步可能把用户手改值当作 magpie 的默认而覆盖。
- 触发：用户同时使用 dsh 和 DS Bot（安装多个基于 dsh 的应用），在 dsh home 的 models page 给某模型设了 maxTokens；KeepDshWired 每 30s 依次跑 dsh 和 DS Bot 两个 round，DS Bot 的 dshOutputsKept 用其模型的 want/have 重写 "dsh:routes"，覆盖 dsh home 的记录。
- 影响：用户手改的 maxTokens/defaultMaxTokens 被另一 home 的记录覆盖后丢失或下一次 Sync 被重置回 magpie 值；两个应用的输出上限行为互相干扰，产生难以排查的 token 截断。
- 修复方向：将 stash key 按 home/list 分区，例如 "dsh:routes:"+dir 或 "dsh:"+list+":routes"；dshDefaultOutputsKept 同理。

### 64. miniMax writeMiniMaxEntry 删除并重写用户手工设置的 limit 与 thinking 块，丢失 MiniMax Code 中调整的窗口/思考参数

- 位置：`internal/agent/minimax.go:294`、`internal/agent/minimax.go:295`、`internal/agent/minimax.go:319`、`internal/agent/minimax.go:321`
- 严重度：中 · 置信度：high
- 现象与证据：writeMiniMaxEntryAt 对每个共享模型 `yamlDel(mn, "limit")` 然后按 catalog `m.Context/m.Output` 重写 limit（294-303）；随后 `yamlDel(mn, "thinking")` 重建 thinking 块，只保留 defaultEffort 一个值，其它用户设置的 thinking 子键（如 providerOptionsByLevel、variants 等）被清除。注释称“a key the user or MiniMax Code put on it, or on one of its models, stays”，但 limit/thinking 被整体删除不符合该承诺。
- 触发：用户在 MiniMax Code 中为 magpie 的某模型手工设置 limit.output/context 或 thinking 参数；随后 magpie Sync 触发 writeMiniMaxEntryAt。
- 影响：用户模型窗口/输出上限/思考配置丢失，可能造成回复被截断或 compaction 时机改变。
- 修复方向：像 ZCode 的 outputsKept 一样读取已有值，只有在校验不到用户修改时才写目录值；对 thinking 块保留未识别子键，仅更新 name/effortOptions/defaultEffort。

### 65. zcodeKept 优先从 provider_config.json 读取远程地址，config.json 中用户设置的远程 magpie 地址被忽略并覆盖回本地网关

- 位置：`internal/agent/zcode.go:309`、`internal/agent/zcode.go:327`、`internal/agent/zcode.go:329`、`internal/agent/zcode.go:331`
- 严重度：中 · 置信度：medium
- 现象与证据：zcodeKept 先遍历 provider_config.json 的 providerRules，找到任意 `p.ProviderID == magpieID && onAnotherMachine(...)` 即 `return zcodeAddress(...)`；若没有远程匹配才回退读取 config.json 的 `provider.magpie.options.baseURL`。当用户较早在 config.json 里把 baseURL 指向另一台机器的 magpie（config.json 是较新 mtime，或被 ZCode 3.14 之前版本写入）而 provider_config.json 里的旧规则是 127.0.0.1 时，因为 providerRules 里没有远程地址，代码落到 config.json 并读 was——这没问题。真正缺陷是反向：provider_config.json 里存在旧的远程规则，用户在 config.json 里改成新的远程地址（或改回本地），zcodeKept 会优先返回 provider_config.json 里的旧远程地址，覆盖 config.json 的新值。
- 触发：用户用 ZCode 3.14 生成了含远程 magpie 地址的 provider_config.json，之后在 config.json（或 ZCode 旧界面）把 magpie 改到另一个远程地址/本地；magpie Sync 时 zcodeKept 返回旧 rule 的地址并写入两个文件。
- 影响：用户新的 gateway 地址被旧规则地址覆盖，请求发往错误/不可达的 magpie。
- 修复方向：比较两个文件的时间戳（zcodeFormat 已有 mtime 逻辑）选择较新的来源，或在两处都存在时只要任一 non-loopback 就以 mtime 较新者为准。

### 66. takeMatching 覆盖 Models/PickedFrom 时无锁读改写，且把原有 FreeOnly/BestInFamily/NoModels 展开成全量显式 picks

- 位置：`internal/provider/autolist.go:267`、`internal/provider/autolist.go:281`、`internal/provider/autolist.go:308`、`internal/provider/autolist.go:309`
- 严重度：中 · 置信度：medium
- 现象与证据：takeMatching 先从 `Find(id)`、`p.Exposed()`/`p.Available()` 生成 served/avail，再 `read()` 取文件，`q := &f.Providers[i]`，然后 `q.Models = append(slices.Clone(taken), served...)` 并 `q.NoModels, q.BestInFamily, q.FreeOnly = false, false, false`。两次读取之间没有版本检查/锁；此外如果 provider 原为 FreeOnly/BestInFamily/NoModels（未手动选模型，仅规则服务），served 会包含其 Exposed 的所有模型（vendor 列表全量），从而被固化为显式 Models，并把三种规则标志全部清空。
- 触发：启用 AutoInclude 并进行后台 Refresh（RefetchTaking->takeMatching），同时用户原本是 Free only/Best in family/Select none，或在 GUI 同时编辑模型列表。
- 影响：原规则语义丢失（以后 vendor 新增模型不会自动纳入），用户刚做的模型勾选在并发编辑中丢失； Models 被展开成大量显式列表。
- 修复方向：存盘前在锁内重读并在最新文件上合并（只把新匹配到的模型加入当前 Models/PickedFrom，不覆盖其他编辑）；保留 FreeOnly/BestInFamily/NoModels 语义或改用 AutoInclude 匹配在运行时计算而非写入 Models。

### 67. codex_request.go saveCodexPrompts 读-改-写 codex-prompts.json 无锁且直接 os.WriteFile 覆盖，并发保存会丢模型指令且读进程可能读到截断 JSON

- 位置：`internal/provider/codex_request.go:415-438`、`internal/provider/codex_request.go:456-471`
- 严重度：中 · 置信度：medium
- 现象与证据：saveCodexPrompts does a non-atomic read-modify-write with no lock: `if old, err := os.ReadFile(path); err == nil { json.Unmarshal(old, &all) }; for k, v := range fresh { all[k] = v }; out, _ := json.Marshal(all); ... os.WriteFile(path, out, 0o644)`. Two magpie processes (gateway serving requests and GUI syncing /codex/models) or two accounts' fetches in one tick each read the old map and write their merged copy; the later write drops the other's new models, and a concurrent reader (promptFile.get's os.ReadFile in another process) can observe the truncated file mid-write, yielding f.m=nil / no instructions fallback.
- 触发：Two Codex accounts' /codex/models answers arrive close together (see the code's own comment at line 435-436: 'Two writes in one tick share an mtime'), or the gateway and GUI both sync prompts while a Codex turn is being assembled by another process.
- 影响：A model's instructions silently disappear from codex-prompts.json (later overwritten with an older map), and a request may fall back to bundled/official instructions or a parse failure.
- 修复方向：Guard the read-merge-write with a file lock and write through a temp file + rename (writePrivate/steady.WriteFile) as logins.json does; drop the cache after rename.

### 68. groupdraft 的 draftOf 丢失 Group 的高级字段（EffortMaps/Caps/Off 等），Smart edit 保存可能清空原组设置

- 位置：`internal/provider/groupdraft.go:259`、`internal/provider/groupdraft.go:260`、`internal/provider/groupdraft.go:286`
- 严重度：中 · 置信度：medium
- 现象与证据：`draftOf(g)` 只返回 `DraftAnswer{Name: g.Name, ID: g.ID, Members: g.Members, Routing: g.Routing, Weights: g.Weights, Rules: g.Rules, Classifier: g.Classifier}`；`groupOfDraft` 据此只构造同名这些字段的新 Group（另加 Weights、Rules、Classifier），不复制 Before 的 EffortMaps、Caps、Off、Fast、Ultra、Standard、Pin、Review、Levels、Disabled 等。Smart edit（Before 为已保存群组）生成的新 Draft 会丢失原组的这些用户设置。
- 触发：用户对已有 EffortMaps/Caps/Off/Fast/Ultra/Review 等设置的 routing group 使用 Smart edit（Before=原组）生成草稿并保存。
- 影响：保存草稿后原组的高级设置被清空，用户未察觉的路由行为改变（如 Off 模型被重新放回、Caps 丢失、Review 关闭）。
- 修复方向：draftOf 序列化所有用户可编辑字段，并在 groupOfDraft 中把模型未提及的字段从 ask.Before 继承回 Draft.Group。

### 69. keys.go ReplaceKey 先 Save(provider) 再调用 moveQianfanKey 修改独立文件；后者失败时 key 已改而 Qianfan 登录状态仍挂在旧指纹

- 位置：`internal/provider/keys.go:878-883`、`internal/provider/keys.go:856-877`、`internal/provider/qianfan_plan.go:416-421`
- 严重度：中 · 置信度：medium
- 现象与证据：ReplaceKey migrates 17 keyed maps, calls `Save(*p)`, and only afterwards `return keyRef, now, moveQianfanKey(id, keyRef, now)`. moveQianfanKey edits the separate qianfan state file; if that write fails (file locked/unreadable), the provider's key has already changed and been saved while its Baidu Cloud console sign-in stays under the old fingerprint. qianfanKeyEntry lookups (qianfanKeyEntry(p.ID, keyID(p.Key))) then miss and the account appears signed out / cannot read its Token Plan, with no rollback though an error is returned.
- 触发：User rotates a Baidu Qianfan key via ReplaceKey (GUI key replacement) while the qianfan storage write fails (file in use / read-only on Windows); ReplaceKey returns an error but the provider's key field is already updated.
- 影响：The provider's key is new while the qianfan sign-in state still points at the old key, breaking the Qianfan Token Plan card; the caller sees an error and cannot retry cleanly.
- 修复方向：Do the qianfan move before Save, or roll back the provider key on failure (both writes in one flow, restoring on error).

### 70. removeKiroHome 仅检查 Rel 不以 ".." 开头，会删除 kiro 目录下任意子目录

- 位置：`internal/provider/kiro_accounts.go:111`、`internal/provider/kiro_accounts.go:112`、`internal/provider/kiro_accounts.go:127`
- 严重度：中 · 置信度：medium
- 现象与证据：`rel, err := filepath.Rel(kiroAccountsDir(), home); if err == nil && rel != "." && !strings.HasPrefix(rel, "..") { _ = os.RemoveAll(home) }`。只排除了 `..` 前缀，没有要求 rel 是单层目录名；`addKiroLogin`/`addSideLogin` 对重复账号触发 `dup` 回调时会把旧 savedLogin.Home 传入 removeKiroHome，而 Home 可从 logins.json（用户/同步/备份写入）来。
- 触发：logins.json 中某 Kiro 账号 Home 被设为 `kiroAccountsDir()` 下的其他子目录（如另一个账号的 home 或用户放在该目录的文件/子目录），之后同一账号重新登录触发 dup → removeKiroHome(l.Home)。
- 影响：会递归删除 kiro 目录下不属于该账号的任意子目录，造成其他账号登录文件或用户数据丢失。
- 修复方向：要求 rel 是单层目录名且符合 magpie 生成的前缀/模式：例如 `rel == filepath.Base(rel) && !strings.ContainsRune(rel, filepath.Separator) && validKiroHomeName(rel)`，并用 `filepath.EvalSymlinks` 再确认位于目录内。

### 71. dedupeLogins 合并重复账号时只合并少量字段，ID/Home/Plan/Project/Lapsed/Refused/AccessOnly/Hidden 等保留在旧记录上并随整条丢弃

- 位置：`internal/provider/logins.go:561-575`
- 严重度：中 · 置信度：medium
- 现象与证据：合并时 `keep := previous; if l.Seen.After(previous.Seen) { keep = l }`，之后只合并 On/Paused/OffUntil/First/Order。未合并的字段包括 ID、Home、AuthPlan、AccessSKU、Refused、AccessOnly、Pi、Hidden、Held、HeldAs、Renewed、Lapsed、Project、Token、SignInEnds 等。若较新的那条缺少这些元数据（例如来自导入/重新登录的 l），旧记录里的值（如用户设置的 Project、稳定 ID、被拒状态）在写回时被丢掉。
- 触发：logins.json 里同一 Claude/Codex 账号出现两条记录（历史遗留或同一账号重新登录产生），parseLogins→dedupeLogins 合并时较新记录缺字段，旧记录整条丢弃。
- 影响：账号的稳定 ID、Project、refused/lapsed 状态、Held 标记等丢失，影响网关 key 引用、配额与限制。
- 修复方向：合并时逐字段取合理值：ID/Project/Home/Plan/AuthPlan/Renewed/Lapsed 等取非零（或取较新记录的值再以旧记录非零补缺），不要整条丢弃旧记录。

### 72. switchSavedLogin 先把替换账号 upsert/写盘（包括把它的 On/Paused/OffUntil 改成目标的配置），之后凭证写入失败时不回滚，账号在离线状态被错改

- 位置：`internal/provider/logins.go:1780-1837`
- 严重度：中 · 置信度：medium
- 现象与证据：当当前 live 账号与目标不同：代码 `ls = upsertLogin(ls, live); for i := range ls { if ... live.User { ls[i].On, ls[i].Paused, ls[i].OffUntil = want.On, false, want.OffUntil } }; writeLogins(ls)`（1797-1806 行），随后才执行可能失败的 `saveCodexLogin(codexHome(), want.Auth)` / `putClaudeLogin(want)`（1813/1824 行）。凭证写入失败时函数返回 err，但 logins.json 已经把 live 账号的 On/Paused/OffUntil 改成了目标账号的配置且已落盘。
- 触发：live=A（On=true），目标 B（On=false 或 OffUntil 有值）；用户切换 A→B；writeLogins 成功后 saveCodexLogin（keychain 拒绝/不可写）或 putClaudeLogin（.claude.json/settings.json 写失败或权限问题）失败。
- 影响：切换失败后 A 的 On/Paused/OffUntil 被改成 B 的配置（例如 A 被置 Off 或 OffUntil 覆盖），网关路由会跳过原本在用的账号；用户看到的状态与实际凭证不一致。
- 修复方向：先完成本地凭证写入再写 logins.json；或者在写盘前保存旧 ls，失败时用旧状态回滚。不要在校验/写入凭证前修改 live 的 On/Paused/OffUntil。

### 73. migrate.move 失败时 putBack 忽略了 built-in 在移动期间被删除/重新登录的判断，可能恢复已被移除账号

- 位置：`internal/provider/migrate.go:976`、`internal/provider/migrate.go:983`、`internal/provider/migrate.go:1046`、`internal/provider/migrate.go:1057`
- 严重度：中 · 置信度：medium
- 现象与证据：`putBack` 的 skip 仅当 `signinHash(a) == ma.Sent` 或 built-in 在移动期间续期（renewedSince 非空时跳过该 key）才跳过写回。但 `renewedSince` 只在 built-in 的 auth 出现且与 Sent 不同才返回；若用户在移动期间从 built-in 删除/登出了某个账号（out() 不再包含它），`renewedSince` 为空，`mv.back(ls, ma.User, a)` 会把插件中的该账号重新写回 logins.json。
- 触发：move 进入 MoveMoving、插件导入与 keepOrder 完成后，在 commitMove/Check 阶段失败（如 renewedSince 非空、写 migrations.json 失败）；期间用户通过 magpie 删除或登出了 built-in 的某账号。
- 影响：被删除的账号在回滚后重新出现在 built-in 列表（复活已移除账号），违背用户操作；还可能把已失效/已撤销 token 恢复为用户可用账号。
- 修复方向：在 handBack/write 前重新读 built-in 当前账号列表（m.out()）；对 m.out() 中已不存在的账号跳过写回（仅保留元数据清理）。

### 74. setModelSpec 声称全量校验后写入，但 Output/Vision/Reasoning 已逐项落盘而 Context 写失败时留下部分更改

- 位置：`internal/provider/modelspec.go:211`、`internal/provider/modelspec.go:245`、`internal/provider/modelspec.go:249`、`internal/provider/modelspec.go:255`、`internal/provider/modelspec.go:259`
- 严重度：中 · 置信度：medium
- 现象与证据：注释写 `Every part is checked before anything is written, so a bad one writes nothing`，但函数在 line 211/218/225/238 分别调用 setOutput/setModelImage/setModelEfforts/setEffortOverride（每个都自己 settings.Load()+Save），最后 line 245-257 才调用 SetContext/DropContext（改 providers.json）。若最后一步失败（providers.json 读取/写入失败或被保护），前面的 settings 修改已经保存且无法回滚，函数却返回 error。
- 触发：用户一次性 `magpie model spec p/m --output 8192 --vision off --context 200000`，但 SetContext/DropContext 写 providers.json 失败（文件被占用、并发 store 冲突或只读）。
- 影响：命令报告失败，但 vision/output/reasoning 已生效；用户以为没改，重试或回滚时状态与预期不一致；多次部分提交更难排查。
- 修复方向：把所有修改聚合成一次 settings.Save 与一次 provider.Save（或先做所有可能失败的写前检查并在失败时回滚已写部分），使整个操作原子化。

### 75. Rename 在 providers.json 写入和 catalog 文件重命名后依次调用子系统迁移，任一失败无法回滚且重试失败

- 位置：`internal/provider/rename.go:99`、`internal/provider/rename.go:101`、`internal/provider/rename.go:106`、`internal/provider/rename.go:109`、`internal/provider/rename.go:112`、`internal/provider/rename.go:125`
- 严重度：中 · 置信度：medium
- 现象与证据：Rename 先 `os.Rename(catalog.LivePath(from), catalog.LivePath(to))`、`store(f)` 把 providers.json 中的 id 改为 to 并重写所有 model refs，随后才 `renameStepFun(from,to)`、`renameQianwen`、`renameQianfan`、settings.Save 和 renamedElsewhere。任一后续步骤失败时直接返回 err，但 providers.json 已是新 id；再次调用 `Rename(from,to)` 会因为 `Find(from)` 找不到 provider 而报错。
- 触发：重命名 provider 时 stepfun-auth.json、qwen/qianfan sign-in 文件或 settings.json 写入失败（IO 错误、权限、文件被占用）。
- 影响：provider 已更名成功但 StepFun/Qwen/Qianfan 登录或 settings 引用仍指向旧 id（部分子系统丢失），重试 rename 报 no provider，用户需手工修文件。
- 修复方向：把不可回滚的 store(f) 放最后，先验证/迁移子系统（或收集所有需变更并支持幂等重试），失败时回滚已做的文件重命名和 store。

### 76. signins_carry.go RestoreSignIns 在 ApplySignIns(plan) 之前就调用 plugin.Unmoved(back)，Apply 失败时 moved 保护表已被改写

- 位置：`internal/provider/signins_carry.go:636-674`、`internal/plugin/move.go:562-580`
- 严重度：中 · 置信度：medium
- 现象与证据：For `s.Moved`, RestoreSignIns collects `back` and calls `plugin.Unmoved(back)` at line 667 BEFORE `ApplySignIns(plan)` at line 674. plugin.Unmoved edits the moved-token guard list (moved.json). If ApplySignIns then fails (discoveryOff returns errAccountDiscoveryOff; applyPlugins's EditAuth error; signCodexIn error), RestoreSignIns returns an error but the moved-guard has already been lifted. The operation is not atomic; the host-side guard state now disagrees with the local sign-in store.
- 触发：A user imports an export containing Moved sign-ins with account discovery switched off, or when plugin-auth.json write fails (read-only/locked); RestoreSignIns returns an error after Unmoved has already removed the tokens from moved.json.
- 影响：Partial state: moved-guard changed despite restore failure, so host.js may serve or refuse tokens inconsistently; retrying may not restore the guard.
- 修复方向：Call plugin.Unmoved only after ApplySignIns succeeds, or re-add the tokens to moved.json when Apply fails.

### 77. forgetPluginAccounts 清理 logins.json 用 `keys[l.Home]` 与 `!own ||` 条件可能删除不属于被清除账号的行

- 位置：`internal/provider/forget_account.go:155`、`internal/provider/forget_account.go:183`、`internal/provider/forget_account.go:196`
- 严重度：低 · 置信度：medium
- 现象与证据：`keys[l.acct.Key], users[strings.ToLower(l.User)] = true, true` 只为 pluginLogins 返回的（非 Own 且 Hidden=="" 的）账号建 keys；`ls = slices.DeleteFunc(ls, func(l savedLogin) bool { return l.Agent == agent && (!own \|\| keys[l.Home]) && !l.own() })`。当 `own==true` 时该条件对所有非 own 行恒真（`!own \|\| ...` 的 `!own` 是 false，`keys[l.Home]`? wait own==true 时 `!own` 是 false，所以是 `keys[l.Home]`；当 own==false 时 `!own` 是 true 对所有非 own 行删除——这是有意“clear all signed in via plugin”）。真正问题是 Hidden 行（`l.Hidden != ""`）不在 pluginLogins 返回列表但在 logins.json 中，其 l.Home 仍在 keys 里会被删；以及同一 agent 下在 plugin-auth.json 中已不存在但 logins.json 遗留的行（plugins#404）也删——设计上似乎是有意的。较弱的点是 `!own` 时 keys 为空（如果没有非 own）...
- 触发：plugin provider 下有隐藏的账号（之前 Remove 过，Hidden 标记）或另一个 magpie 写了 plugin-auth 而本机 logins 过期；调用 ForgetAccount 清全部。
- 影响：Hidden 账号的保存设置（Proxy/On/Plan/Seen）被永久删掉，之后插件再签同一账号需重新配置代理/开关；与“Hidden 账号是用户移除但保留设置的”语义不符。
- 修复方向：删除前先由 pluginLogins 收集所有账（含 Hidden）的 keys，或仅删除 l.Home 属于本次 keys 的行并保留 Hidden 行的设置（或明确文档化全部清除）。

### 78. migrate_side 的 Devin back 在 home 复用旧凭证 key 相等时跳过写入，但 email 不同的新账号会沿用旧 home

- 位置：`internal/provider/migrate_side.go:67`、`internal/provider/migrate_side.go:73`、`internal/provider/migrate_side.go:88`
- 严重度：低 · 置信度：medium
- 现象与证据：`home := ls[i].Home; if home == "" { home = devinHomeWith(key) }`；若 home 非空且 `DevinAuthAt(home)` 读取的 key 等于插件给的 key，则不写新 credentials，直接 `ls[i].Home = home`。若 backInto 已按用户匹配到旧行（同 email）但其 Home 指向另一个账号的 home（logins.json 被手工/旧版本写错）而该 home 的 key 恰好等于新 key 的场景；或 `devinHomeWith(key)` 返回第一个 key 相同的 home（多账号共享同一 key 的复制登录），使两个账号指向同一 home。
- 触发：多个 Devin 账号或同一 key 在不同 home 中（复制 credentials.toml 的备份），或日志账号 Home 被写错后 back。
- 影响：多个账号指向同一个 home 文件，刷新某个账号 token 会覆盖其他账号的凭证，导致账号间互相踢出。
- 修复方向：当 home 属于另一个 savedLogin（不同 User/email）时不要复用（检查 `ls` 中其他行是否已占用该 home），并强制写入新的 devinCredentials；替换 `devinHomeWith` 时排除已被其它行占用或要求 email 匹配。

### 79. SetModelReasonless 打开时无条件删除 ModelEfforts，关闭后用户保留的推理级别子集丢失

- 位置：`internal/provider/modelprefs.go:336-359`、`internal/provider/modelprefs.go:271-291`、`internal/provider/models.go:4769`
- 严重度：低 · 置信度：medium
- 现象与证据：打开 reasonless 时执行 `delete(s.ModelEfforts, key) // none kept of none offered`（modelprefs.go:351）。此前用户为该模型挑过的“只保留某些级别”（如只留 high）被永久删除；关闭 reasonless 时（setModelReasonless on=false）只 `delete(s.ModelReasonless, key)`，并不恢复 ModelEfforts。函数注释（第 331 行）却写“Off gives it the levels it had again”，误导用户以为可逆。
- 触发：用户先设置某模型的 Efforts（例如只留 high），后因 422 打开 SetModelReasonless，问题解决后再关闭 reasonless。
- 影响：关闭后模型重新列出全部默认推理级别，用户之前定制的子集丢失且无提示。
- 修复方向：打开 reasonless 时把原 ModelEfforts 另存（如 ModelEffortsBeforeReasonless）或不要删除它在关闭时原地恢复；若坚持丢弃，更新注释/UI 明说不可恢复。

## 逻辑与协议正确性

### 80. Alma 嵌入模型置空对缺失或非对象 memory 字段做裸类型断言会 panic

- 位置：`internal/agent/alma.go:956`、`internal/agent/alma.go:964`、`internal/agent/alma.go:1066`
- 严重度：高 · 置信度：high
- 现象与证据：unsetEmbed 读取 /api/settings 得到 map[string]any，用 `if p, _, _ := strings.Cut(almaEmbed(m), ":"); p != pid { return nil }` 判断是否 magpie 的嵌入模型，随后直接写 `m["memory"].(map[string]any)["embeddingModel"] = ""`。当 settings 里没有 memory 键（Alma 的某些版本/空设置）、memory 为 null，或进程与用户在设置上并发读改导致读到非对象时，这个无 ok 的类型断言会 panic；set("") 的断开路径（1055/1066 行）和 Sync 都会调用它。
- 触发：用户在 Alma 中把 memory.embeddingModel 设为 "<magpie provider id>:<model>"，随后在 magpie 里断开 Alma（或在没有 memory 字段的 Alma 设置上 set("")），unsetEmbed 在 m["memory"] 缺失/为 null 时执行该断言。
- 影响：magpie 的 agent Sync/断开路径 panic（syncStep 只 recover 单个步骤，但 set("") 作为用户动作会直接崩溃）；Alma 的 memory 设置停留或写不回去。
- 修复方向：改用 comma-ok 断言：`mem, ok := m["memory"].(map[string]any); if !ok \|\| mem == nil { return nil }; mem["embeddingModel"] = ""`，并在写回前确认 memory 确实是对象。

### 81. codexProfileIn 缺少 FailingOver/TakeLeftovers/SideModel/Desk* 等回调，EndCodexFailover/TakeCodexLeftovers 在 profile 范围下 nil 函数 panic

- 位置：`internal/agent/codex_profile.go:324`、`internal/agent/codex_profile.go:368`、`internal/agent/codex.go:3513`、`internal/agent/codex.go:3533`、`internal/agent/codex.go:3614`、`internal/agent/codex.go:3641`、`internal/agent/codex.go:3652`
- 严重度：高 · 置信度：high
- 现象与证据：codexIn 构造的 Agent 设置了 FailingOver、EndFailover、TakeLeftovers、SideModel、DeskAt/DeskList/DeskMissing、HoldMatters、AppOut/AppOutOff、OwnVia、Routed、Beside、Joined 等（codex.go:2222-2293）。但 codexProfileOnly(at) 为真时 codexIn 直接 return codexProfileIn(at)（codex.go:275-276），而 codexProfileIn 里构造的 Agent（codex_profile.go:324-409）只设置了 ID、Dir、Path、Unwire、Routed、Sync、Check、LastUsed、Reached、Answered、Notice、Fields，没有任何 FailingOver/TakeLeftovers/SideModel/Desk* 等字段。EndCodexFailover() 3507-3520 调 a.FailingOver() -> nil 函数调用 panic；TakeCodexLeftovers() 3533 调 a.TakeLeftovers() -> nil 函数调用 panic；CodexOwnOnly/CodexModelNow/CodexSideModel 等路径同理；codexRetagOpenThreads 等。
- 触发：用户把 Codex 的「applies to」设为 codex -p magpie only（stash codex.scope=profile），codexProfileOnly 为真；之后退出 magpie（quit restore 调 EndCodexFailover）或卸载（uninstall 调 TakeCodexLeftovers），或 Drift 调 SideModel/DeskMissing/HoldMatters 时直接 nil panic。
- 影响：nil 函数调用导致 magpie quit/restore/uninstall 进程崩溃；即不 panic，profile 模式下 Drift 检测（answered/beside/desk list/SideModel）全部缺失，UI 状态不可靠。
- 修复方向：codexProfileIn 应设置与 codexIn 等价的 hook（FailingOver 返回 false/相应逻辑、EndFailover/TakeLeftovers/DeskAt/DeskList/DeskMissing/SideModel/HoldMatters/AppOut/AppOutOff 返回安全零值或实际实现）；或在 EndCodexFailover/TakeCodexLeftovers 等调用点检查字段是否为 nil。

### 82. zcodeRules 对规则数组元素直接做类型断言，非对象元素触发 panic

- 位置：`internal/agent/zcode.go:586`、`internal/agent/zcode.go:606`、`internal/agent/zcode.go:618`、`internal/agent/zcode.go:592`
- 严重度：高 · 置信度：high
- 现象与证据：`mine` 判定元素时先转 map 再检查 `m["providerId"]`，但对 manualProviderModelRules 写回 `byHand[r.(map[string]any)["modelId"]] = true`（606 行）和 providerModelRules 合并 `m := r.(map[string]any)`（618 行）都直接裸断言。JSON 数组里出现 null、字符串、数字等非对象元素（用户手改、ZCode 旧版本写坏、文件损坏）时，任何触发 zcodeRules 的 Sync 或字段 Set 都会 panic。
- 触发：用户手工编辑 ~/.zcode/v2/provider_config.json，使 manualProviderModelRules 或 providerModelRules 中出现一个非对象元素（如 null），随后触发 ZCode 的 Sync 或 provider 字段 Set。
- 影响：Agent 的 Sync/Set 在断言处 panic（syncStep recover 后该 agent 的同步被跳过），ZCode 行此后无法再写入。
- 修复方向：对这两个数组的遍历都先 `m, ok := r.(map[string]any); if !ok { continue }`，manualProviderModelRules 同时做同样守卫后再取 modelId。

### 83. shelve/shelveStopped 构造 savedSession 时漏掉 unpasted，claude -p(unpasted) 会话上架后变回普通模式

- 位置：`internal/gateway/claude_subscription.go:3262`、`internal/gateway/claude_subscription.go:3304`、`internal/gateway/claude_subscription.go:1176`、`internal/gateway/claude_subscription.go:1568`、`internal/gateway/claude_subscription.go:1316`
- 严重度：高 · 置信度：high
- 现象与证据：savedSession 有 unpasted 字段（3147-3150），branch()/retryBranch()/turnBranch() 的 run 分支都显式复制了 unpasted（3656/3791/3919），但 shelve（3262）与 shelveStopped（3304）构造 savedSession 时都没有 unpasted: run.unpasted。startRun 正是靠 from.unpasted 在 1176 调 asUnpasted(req) 保持 -p；丢失后 req.unpasted=false，wantTUI(req)=true，而 claudeTUI/claudePrint 不再拒绝，于是带 --resume from.session 以交互模式启动一个由 -p run 写出的会话（1316 的守卫只对 from==req.branch 生效）。
- 触发：交互模式开启时某个消息被判定 unpasted（interactive 模式没接住消息/图片 → 以 -p 运行并置 run.unpasted），该 run 应答完成为 one-off 或超过 idleMost 被 shelve，随后下一回合 unshelve 并走 startRun。
- 影响：本来固定走 -p 的会话在下一回合被塞进交互模式的 Claude Code，-p 的 prompt 与交互模式 prompt 不同导致缓存前缀不匹配、整段重写，且计费口径变化。
- 修复方向：在 shelve 与 shelveStopped 的 savedSession 字面量里补上 unpasted: run.unpasted；unshelve/get 路径在 wantTUI 且 !s.unpasted 时按 branch() 的规则处理。

### 84. codexUpstreamOn 为 /responses 重定义 end 闭包，提前失败分支只写路由 trace、漏记 Usage/Recent calls

- 位置：`internal/gateway/codex_backend.go:1324`、`internal/gateway/codex_backend.go:1401`、`internal/gateway/codex_backend.go:1548`、`internal/gateway/codex_backend.go:1625`、`internal/gateway/codex_backend.go:1765`、`internal/gateway/codex_backend.go:1816`
- 严重度：高 · 置信度：high
- 现象与证据：函数开头定义 end(status,msg,tokens,out) 会 s.record(call) 并 appendUsageWith(r, rec, rowExtra(r, rec))（1324-1346）。但 `if rest == "/responses"` 又在 1401 行给 end 赋了一个新闭包，只做 s.trace.update(t, ...)，不做 s.record 也不 appendUsageWith。此后 /responses 且 base==CodexBase 的所有早退失败分支——NewRequestWithContext 失败(1548-1551)、on.Sign/RevokedSignIn 失败(1560-1570)、s.client.Do 失败(1622-1627)、API Key 401(1749-1766)、vendor 4xx/5xx 的 codexSaidNothing 分支(1805-1817)——都走被覆盖后的 end：路由 trace 有结束记录，但 Usage 账本、Recent calls 与会话统计没有任何行。只有走到 1871 之后流式读取并在 2006-2022 收尾的请求才补记记录。
- 触发：Codex 向 POST /backend-api/codex/responses 发自带模型（如 gpt-6.1-sol）的请求，上游返回 400/403/429/5xx、连接失败、签名失败，或触发 codexSaidNothing 路径。
- 影响：最常出现的 Codex 失败请求在 Usage Requests、Sessions 与 Recent calls 里完全消失；Routing 页能看到 try 却无法在账本中核对，限流/超额/费用排查失真。
- 修复方向：把两个闭包拆为 updateTryEnd（只更新 trace）与 recordFailure（s.record + appendUsageWith）；或让 1324 定义的 end 保留记录动作并让 1401 的闭包转调它。确保每个早退分支恰好记录一次。

### 85. serve 在 zhipuImageRefusal 处理后 i-- 重试同一候选，但 markUnfit(webpRefused) 后下一轮 attemptBody 仍是未转换 body，分支再次命中形成死循环

- 位置：`internal/gateway/gateway.go:6838-6852`、`internal/gateway/gateway.go:5542-5548`
- 严重度：高 · 置信度：high
- 现象与证据：第 6838 行分支：当 badRequest、hw.mayAskAgain、zhipuImageRefusal 匹配时，若 `b := webpAsJPEG(from, attemptBody); !bytes.Equal(b, attemptBody)` 为非（attemptBody 里 webp 已转成 JPEG 或本次 attempt 在 5542 已因 fits(webpRefused) 标记过而转换），则判断为假直接 fall through；若为真：markUnfit(p.ID, webpRefused, from) 后 try.Fail=failShape、更新trace、i-- 并 continue。下一轮循环顶部 5542 `if !s.fits(c.p.ID, webpRefused, from)` 因已 markUnfit 为 false，不再自动 webpAsJPEG(from, body)；但 attemptBody 是从未改过的 body 重新生成（5529/5542 只对局部变量 attemptBody 转换，外层的 body 未被更新），所以 6838 再次 webpAsJPEG(attemptBody) 仍不等 -> 再次 i-- continue -> 无限循环（每次还产生一次真实上游请求）。
- 触发：provider 为 GLM/Zhipu 系且请求含 webp 图片，上游以命中 zhipuImageRefusal 的 400 拒绝；第一次把 attemptBody 转 JPEG 重发仍被同样拒绝（或 markUnfit 后第二轮 body 未变），分支无限 i-- 重试同一候选，不再前进到其他候选。
- 影响：对一个会拒绝 webp 的 GLM 账号，请求陷入无限重试/上游反复 400，最终超时；请求永远无法 failover 到其他 provider。
- 修复方向：用一次性标志（如 webpRetried bool）限制该分支只重试一次；或将转换后的 b 写回 body/attemptBody 并同时把 markUnfit 后的后续行为改为走下一候选（不要 i--）。

### 86. forwardTranslated 收到 400（tierValueRefused）时仅改 req 不清标记，可无限重试同一请求

- 位置：`internal/gateway/gateway.go:11950-11958`、`internal/gateway/gateway.go:11971-11985`、`internal/gateway/gateway.go:11450-11458`
- 严重度：高 · 置信度：medium
- 现象与证据：第 11950-11958 行处理 req.OwnTier && req.Tier=="priority" && provider.FastOffered && tierValueRefused：只复制 r := *req; r.Tier, req = "", &r; continue。它既没有 markUnfit(p.ID, tierField, to)，也没有把 req.OwnTier 置回 false；下一轮 build 前 11456 行 `if own := own && s.fits(p.ID, tierField, to)` 中 own 仍为 true（fits 未标记），11964-11967 行的 req.OwnTier && req.Tier != "" 分支也不命中（req.Tier 已被清空）；而 11464/11450 的 isOwnFast/req.Tier=="priority" 条件在 req.Tier=="" 时不再重设 Tier，看似能停；但若服务端 400 文本匹配 tierValueRefused 前 build 已再次带上 priority（例如 provider.FastOffered 且 isOwnFast(ctx) 为真，或 req.Tier 从原始 body 重新解析），请求会以 400 循环重发，直到 context 超时。
- 触发：用户对某模型勾选 Fast（FastOffered），请求带 service_tier=priority 到该 provider，上游对 priority 回 400 且错误文本命中 tierValueRefused（如 "priority is not available for this model"）；在 req.OwnTier=true、isOwnFast(ctx) 为真的路径（#1615 的 addedByAddress 或 FastOffered 成员）下重试不会收敛。
- 影响：请求循环重发耗尽上游配额/延长响应时间，最终以 context 超时或 502 结束；同时错误回执被 502 覆盖而非上游 400。
- 修复方向：在此分支同时把 r.OwnTier=false 并/或调用 s.markUnfit(p.ID, tierField, to)（或在外层记录 tried 标志），确保该次请求不再带 tier。

### 87. translate 收到流内 thinkingNeededRefusal 后递归调用 translate 无重试上限，可无限递归/栈溢出

- 位置：`internal/gateway/gateway.go:12944-12950`、`internal/gateway/thinking_needed.go:58-63`、`internal/gateway/gateway.go:12727`
- 严重度：高 · 置信度：medium
- 现象与证据：第 12944-12949 行：当流内错误（col.err）匹配 thinkingNeededRefusal 且 `s.fits(p.ID, thinkingNeeded(model), actual)` 为真（说明此前没记过）时，调用 s.markThinkingNeeded(p.ID, actual, model, upstream) 后直接 `return s.translate(w, r, p, from, to, model, body, u)` 递归重入。markThinkingNeeded 只标记 model 与 upstream 名；若请求带的是同名变体（例如首轮实际 wire 名为带别名/effort 后缀而 model 参数已归一化，或上游报错针对 wire 而对 model 的 unfit 判断仍在另一 proto 上），下一次递归的 fits 仍为真，形成递归循环；递归没有次数上限，每次重走 parse/forward。
- 触发：翻译路径（如 Anthropic→Chat/Gemini 或反向）上游在 200 流中返回含 thinkingNeededRefusal 的错误事件，且模型名/协议导致 markThinkingNeeded 后 fits(p.ID, thinkingNeeded(model), actual) 仍返回 true（如 model 与 upstream 不同且报错流对应到未标记的 alias，或请求首轮为 provider 聚合别名）。
- 影响：请求陷入递归重试，持续占用连接和上游配额，最坏情况下栈增长直至进程 OOM/栈溢出 panic。
- 修复方向：给递归加次数上限（如重试计数参数，1 次后放弃），且在重入前确认 markThinkingNeeded 已让 s.fits(p.ID, thinkingNeeded(model), actual) 变 false（标记前后均可判断），否则直接返回该错误。

### 88. geminiFreeObjects 用相对 gjson Index 当整包 body 偏移做字节替换：tools 不在首位或 schema 嵌套时改写错位或静默失效

- 位置：`internal/gateway/gemini_free_objects.go:139`、`internal/gateway/gemini_free_objects.go:148`、`internal/gateway/gemini_free_objects.go:156`、`internal/gateway/gemini_free_objects.go:186`
- 严重度：高 · 置信度：high
- 现象与证据：geminiFreeObjects 先 topGet(body,"tools") 得到 tools.Index（body≥32KB 时是 tools 在整包里的绝对偏移），再 tools.ForEach 遍历每个 tool，Inside 调用 tool.Get(at) 和 freeObjectSpots（s.Get("properties").ForEach / s.Get("items")）。gjson 的 ForEach/Get 只把当前 t.Index 加到子结果上：tool.Get("function.parameters") 的 Index 是相对 tool.Raw 的偏移再加 tool.Index，而 freeObjectSpots 里 visit(sub/items) 的 Index 又是相对 schema Raw 的偏移再加一层。于是 sp.node.Index 只有在 tools 是顶层第一个成员、且每层偏移恰好抵消时才指向 body 中的真实位置。守卫 `string(body[n.Index:n.Index+len(n.Raw)]) != n.Raw` 只是碰运气：若字段顺序是常见的 `{"model":...,"tools":[...]}`，n.Index 很小会落到 model 等前部字段上，raw 对不上→该 free object 被 continue 跳过，请求原样发给 Gemini，Gemini 仍按 `{"type":"object"}` 把参数填成垃圾/`arguments:{}`（正是注释要修的 #7363 现象）；若 n.Index 恰好命中了 body 里另一处相同字节（如 schemas 里重复的默认片段或前文工具 schema），守卫通过，替换就写到了请求里毫不相干的位置，破坏 JSON 语义。
- 触发：任何发往 Gemini 模型、工具 schema 含自由对象（如 Hermes `arguments:{"type":"object"}`）且顶层字段顺序不是 `tools` 第一（或 body 经过重写/压缩导致偏移变化）的 Chat/Responses/Anthropic 请求，经 forwardOnce -> geminiToolJSON -> geminiFreeObjects。
- 影响：要么该改写没有生效（Gemini 收到的声明仍是无属性 object，参数被填坏）；要么字节 splice 落在错误位置，把请求前文（model 名、早前消息）替换成 `{"type":"string",...}` 导致 400 或上下文损坏。
- 修复方向：不要用子容器的 gjson Index 直接切 body：从顶层的 tools 节点（topGet 返回的 r.Index 是绝对值）向下递归时自己累加相对偏移，或改为在 tools.Raw 内定位节点并在 splice 前用 `rawAt` 风格严格校验绝对偏移与父节点范围；校验失败时跳过（保持现状行为），不要猜测。

### 89. CodexServesWhileOut 把用户已关闭（On=false）的 Codex 账号当作可用备选

- 位置：`internal/provider/codex_app_out.go:88`、`internal/provider/codex_app_out.go:95`、`internal/agent/codex.go:2114`
- 严重度：高 · 置信度：high
- 现象与证据：CodexServesWhileOut 循环 `for _, l := range Logins("codex") { if !l.Active && l.Lapsed == "" && !codexHeldKnown(l.User) { return true } }` 只看 !Active/Lapsed/Held，从不看 `l.On`。对照同包 logins_on.go:183 的 alsoOn 写的是 `if l.Active \|\| l.first \|\| !l.On && !withOff { continue }`，即 Off 账号不会被路由。
- 触发：Codex 账号 A 处于 Active 且额度用尽；另一个保存的账号 B 被用户在 Accounts 页关闭（On=false，或处于 OffUntil 到期前的关闭状态）。agent/codex.go:2114 的 takeOverOwn 调用 CodexServesWhileOut("gpt-5.5")。
- 影响：返回 true，于是把 Codex 切到 magpie 的 codex/gpt-5.5 接管，app-server 被重启（可能两次），但网关路由时 B 因 Off 不承担请求，回落仍是已用尽的 A，请求持续 429/无可用账号。
- 修复方向：要求账号处于开启状态，并与 alsoOn 一致：`if !l.Active && l.On && l.Lapsed == "" && !l.first && !codexHeldKnown(l.User) { return true }`（另加 AccessOnly 过期判断）。

### 90. 规则 Effort=on 把明确关闭推理的请求当作“在推理”

- 位置：`internal/provider/grouprule.go:606-616`、`internal/gateway/chat.go:161-164`、`internal/gateway/responses.go:390-392`、`internal/gateway/ir.go:1337-1340`
- 严重度：高 · 置信度：high
- 现象与证据：MatchesBesidesIntent 的 Effort="on" 分支只看 `if !q.Thinking && q.Effort == "" { return false }`，完全不看 RuleRequest.Off（ThinkOff）。而 Chat Completions 请求带 reasoning_effort:"none" 时 chat.go:161 因 chatEffort 把 "none" 经 effortOf 映成 "low" 而设 r.Thinking=true、r.ThinkOff=true；Responses 的 reasoning.effort:"none" 同理（responses.go:390-392）。于是 q.Thinking=true、q.Off=true，Effort=on 规则命中；且 q.Effort="low"，带 Effort="low" 的规则也命中。对照 rulecond.go:141 的 Where `effort` 条件明确先看 `q.Off`，两套条件自相矛盾。
- 触发：路由组有一条 `Effort: "on"`（或 `Effort: "low"`）的规则，Agent 发出 reasoning_effort:"none" / reasoning:{effort:"none"} 的请求。
- 影响：明确关闭推理的请求被转到为“需要推理”准备的昂贵模型；规则作者无法用顶层 Effort 字段表达“推理开启”，只能改用 Where 条件。
- 修复方向：在 MatchesBesidesIntent 中把 q.Off 视为未推理：`case "on": if q.Off \|\| (!q.Thinking && q.Effort == "") { return false }`；default 分支同样在 q.Off 时返回 false（或把 q.Off 视作低于所有级别）。

### 91. Effort 级别比较对 persistent 等不在 Efforts 列表的级别返回 Index -1，规则永不匹配

- 位置：`internal/provider/grouprule.go:606-616`、`internal/provider/rulecond.go:165-188`、`internal/gateway/ir.go:1337-1346`、`internal/gateway/responses.go:1407-1412`
- 严重度：高 · 置信度：high
- 现象与证据：级别条件用 `slices.Index(Efforts, q.Effort) < slices.Index(Efforts, r.Effort)`；Efforts 只有 low..max。Codex 持久模式请求的 effort 经 effortOf("persistent") 原样返回 "persistent"（Responses 的 "disabled" 也被 responsesEffort 映成 "persistent"），Index 得 -1，`-1 < 2` 为真 → 任何 `Effort: high/medium/low/...` 规则都判不匹配。rulecond.go:176-183 的 `effort gte` 同样 `have := slices.Index(Efforts, level)` 为 -1。即最强推理级别反而永远不满足“至少 high”。
- 触发：Codex 以 persistent（或 Responses reasoning.effort:"disabled"）发起请求，路由组规则含 `Effort: "high"` 或 Where `effort >= high`。
- 影响：持久推理请求落不到目标模型（规则失效，回落到组内首个成员）；Trace/Replay 显示该规则不匹配。
- 修复方向：在比较前把 q.Effort 归一：将 "persistent" 视为高于 max（或在 Efforts 前置/映射到 max）再取 Index；q.Off 时判为低于 all；Index 为 -1 时按"最高级别"处理而不是 -1。rulecond.go 的 condEffort 同步处理。

### 92. KeyAllowance 只读取 provider.Key 的额度窗口，多 key provider 的 per-key 窗口完全不进入路由

- 位置：`internal/provider/key_allowance.go:169`、`internal/provider/key_allowance.go:185`、`internal/provider/key_allowance.go:189`、`internal/provider/key_allowance.go:464`
- 严重度：高 · 置信度：high
- 现象与证据：`keyAllowanceID(p)` 只使用 `p.ID + "#" + keyID(p.Key)`；`KeyAllowance(p)` 只按该 id 读/缓存一个 Allowance；`lastKeyAllowance(p)` 也只读 `keyCardTag(p)`（仍基于 p.Key）。provider 有多个 key（p.KeysOn() 返回多个）时，其他 key 的 plan/balance 窗口既不会被读也不会参与路由，路由只会用第一个 key 的 Allowance 对整个 provider 做限额判断。
- 触发：用户在一个 provider 下配置两个来自不同账号或 plan 的 key（KeyAccount.Plan 不同），第一个 key 的 plan 额度已耗尽或余量与第二个不同；routing 使用任一 key。
- 影响：routing 按第一个 key 的窗口误判整个 provider（可能错误阻断仍有额度的其他 key，或继续把请求发给已耗尽的 key）；per-key 额度卡与路由决策不一致。
- 修复方向：按实际请求使用的 key 生成 keyAllowanceID/读取并查询 Allowance；或让 KeyAllowance 遍历 KeysOn() 返回逐 key 的 Allowance 并在路由处按 key 查找；lastKeyAllowance 也需按各 key 的 tag 读取。

### 93. Group.Unlists 未考虑 Group.Match 模式，模式匹配到的模型不会被从列表中隐藏

- 位置：`internal/provider/models.go:4439-4473`、`internal/provider/group.go:429-435`、`internal/provider/groupmatch.go:487-514`
- 严重度：高 · 置信度：high
- 现象与证据：Group.Unlists 的注释（group.go:429）写明“keeps the models the group names, or its patterns match”。但 groupsKeeping/unlistedByGroups 构建隐藏集合时只遍历 `g.Members`（且跳过 group/ 前缀），完全不看 `g.Match`。而 withMatches/ownMembers/stored 把模式匹配结果存在 g.Matched 而不写入存储的 g.Members（groupmatch.go:491,507），因此当组以 Match 模式（如 `openrouter/*`）加 Unlists:true 时，这些被匹配到的模型既不在 Members 也不会被隐藏。
- 触发：用户在路由组里用 Match 模式加入模型（如 `provider/*` 或 `re:...`）并勾选 Unlists（组单独列出），期望这些模型不出现在各 Agent 的模型列表中。
- 影响：catalogKeeping/Catalog/CatalogFor/GroupStandIns/GroupKept/Unlisted 都不把匹配到的模型当作被该组隐藏：Agent 列表仍直接出现这些模型，而“组单独列出”的语义失效（同类函数还有 GroupKept、GroupStandIns）。
- 修复方向：在 groupsKeeping 中，除 g.Members 外对 `withMatches(entries, g)` 的 g.Matched（或对 entries 重新用 groupmatch.matchesIn 求值）也执行相同的 unlist 处理；统一用 g.routes()（group.go:106）并以 entries 索引解析。

### 94. claudeOnboard 吞掉 SetJSON 失败当作 false，onboard() 无错误感知；claudeUnonboard 忽略 DelJSON 失败

- 位置：`internal/agent/claude.go:238`、`internal/agent/claude.go:243`、`internal/agent/claude.go:259`、`internal/agent/claude.go:930`、`internal/agent/claude.go:934`
- 严重度：中 · 置信度：medium
- 现象与证据：claudeOnboard 通过 `return edit.SetJSON(file, edit.KV{Path: claudeOnboardMark, Value: true}) == nil` 把“写入失败”与“标记已存在”都折叠成 false（243 行），并且 239 行 HasJSON 已存在时也 false。onboard() 仅在 true 时 stash(onboardKey=1)；失败时没有日志、不报错、无 Drift 提示。claudeUnonboard 259 行 `_ = edit.DelJSON(file, claudeOnboardMark)` 完全忽略错误，若 DelJSON 失败，mark 留在文件但 stash 的 onboardKey 仍存在，下一次判断不一致。
- 触发：首次连接 Claude Code（~/.claude.json 尚无 hasCompletedOnboarding），Claude Code 正在运行并持有文件导致 SetJSON 失败（Windows 上 rename 被拒、文件只读或 .claude.json 半写/损坏）；或 Disconnect 时 DelJSON 失败。
- 影响：用户首次启动 Claude Code 仍卡在主题/登录向导，magpie 页面无任何告警且无法自动重试；或 Disconnect 后残留 onboarding 标记，Claude Code 下次启动行为异常。
- 修复方向：把 claudeOnboard 改为返回 (bool, error) 区分写入错误、已在、已写；onboard 对 error 记录/汇报并暂不写 stash；claudeUnonboard 返回 error 并让调用方处理或回退 stash。

### 95. claude staleAbout 在 settings.json 读取失败时也 stash(aboutKey=1)，永久跳过 tier 元数据清理

- 位置：`internal/agent/claude.go:976`、`internal/agent/claude.go:986`、`internal/agent/claude.go:1001`、`internal/agent/claude.go:1007`
- 严重度：中 · 置信度：medium
- 现象与证据：staleAbout 用 edit.GetJSON(path, "env."+k) 逐键判断；当 settings.json 暂时读不到或解析失败时，每个 has 都是 false（staleAbout.go 中 jsonHeld 返回 err/len(raw)==0 -> GetJSON false），keys 为空，但 dropAbout 1007 行无条件 stash({aboutKey:"1"})。于是 stash 声称已看过并处理了 tier 的 _NAME/_DESCRIPTION/_SUPPORTED_CAPABILITIES；实际文件里的旧 magpie 模型描述没被清理。随后 Sync 里 981 行 before=false 会走 claudeSameModel 判断可能跳过这些键，且之后永远不会再走 990 行 before&&v!="" 的备份分支。
- 触发：旧 magpie 曾在 env 写入 ANTHROPIC_DEFAULT_OPUS_MODEL_NAME 等 tier 元数据；新 magpie 第一次 Sync 时 settings.json 恰被 Claude Code/其他工具半写或解析失败；dropAbout 在 staleAbout 返回空 keys 的情况下仍 stash aboutKey=1。之后文件恢复可读，过期描述残留并一直显示在 /model 中。
- 影响：Claude Code 的 /model 显示过期的 tier 名称/描述（如 #1227 的 deepseek-flash 显示成 grok-4.5 类问题）；首次路由时用户自己设置的 tier 元数据未被备份到 claude.env.*，Disconnect 后丢失。
- 修复方向：staleAbout 需要区分“文件读取失败”与“读成功但无字段”；读取失败时 dropAbout 应返回错误并跳过 stash(aboutKey)。先检查 edit.Read 成功/JSON 可解析再置 aboutKey。

### 96. claudeProxyBase/claudeAsk 对任何带 path 的 loopback URL 都做 magpieProbe，写路径可能误认并阻塞

- 位置：`internal/agent/claude.go:3951`、`internal/agent/claude.go:3944`、`internal/agent/claude.go:3966`、`internal/agent/claude.go:3064`、`internal/agent/reach.go:257`
- 严重度：中 · 置信度：medium
- 现象与证据：claudeProxyBase 先 proxyBase(u, at.gw())（只要 u 是 loopback 带 path 且 host 是回环即返回 base），然后返回 base, claudeKeyed(at,path)。claudeKeyed 在 token 非空时调 keyHolds(tok, at.gwKey()) -> gatewayTakes(v) -> access.Authenticate(k) 对任意 tok 做认证；用户自己的 relay token 若碰巧等于任何 gateway key（shared/local/default），就返回 true。随后 claudeAsk 调用 magpieAsked(base) -> probedNow 同步 HTTP GET /?self=nonce（超时 3 秒），每个字段的 Set、Sync、Unwire 都会执行一次 ask()（3064-3067）。另外 claudeProxied 返回 ok && surelyMagpie(u, at.gw())，其中 surelyMagpie 对未探测的 magpieAt 返回 ok&&known 为 false，所以初测失败后可能反复探测。
- 触发：用户把 Claude Code 的 ANTHROPIC_BASE_URL 指向自己的本地代理（如 http://127.0.0.1:8788/relay），但保留了旧 magpie 写入的 ANTHROPIC_AUTH_TOKEN，或该代理接受该 token；之后每次在 magpie 侧写任何字段或 Sync 都调用 claudeAsk 发起同步探测；若该本地服务不返回 magpie 的 self-proof，surelyMagpie=false，claudeProxied=false，但 ask() 仍每次重试探测。
- 影响：每次写路径多出最多 3 秒的 HTTP 探测（在 file lock/UI 操作路径上阻塞），且对用户自己的本地服务发无谓请求；如果本地服务响应了相似 JSON（name=magpie+正确 self-proof 不可能，但错误配置下可能），claudeProxied 会误判并保留用户 URL 后写入 magpie 的 env key/model。
- 修复方向：claudeProxyBase 仅在 claudeKeyed() 为 true 且 base 确实已通过一次带缓存的 magpieAt 确认（或写前只做一次有界探测）时返回 ok；把 claudeAsk 从每个 Set/Sync 的同步路径移到异步预探测，探测失败后缓存否定结果避免每次阻塞。

### 97. codexEnableEfforts 与 putThreadTables 把 codexTopOf 解析失败静默 return nil，损坏 config.toml 完全不报

- 位置：`internal/agent/codex.go:2955`、`internal/agent/codex.go:2956`、`internal/agent/codex.go:2957`、`internal/agent/codex.go:1339`、`internal/agent/codex.go:1341`、`internal/agent/codex.go:1314`
- 严重度：中 · 置信度：high
- 现象与证据：codexEnableEfforts 在 codexTopOf 返回 err 时 2956-2957 直接 return nil；putThreadTables 1339-1341 同样 return nil；tidyTables 1313-1315 也 return nil。调用方 settle()/Sync 认为成功。namesMagpie() 用 edit.TOMLTables 解析可能也返回空；Check 只在 noProvider/namesMagpie 时提示，损坏的 config 不会报错。用户在 config.toml 手写错误或写入中被半写时，magpie 的修复动作全被跳过但 Agent 行仍显示 connected。
- 触发：用户手改 ~/.codex/config.toml 留下 TOML 语法错误，或 Codex 保存时短暂半写；SyncCatalog 运行 codexIn.Sync：deskList/tidyTables/putThreadTables/codexEnableEfforts 都因 codexTopOf 返回 err 而静默跳过，[desktop] enabled-reasoning-efforts 不补全，缺失的 [model_providers.magpie] 表也不写回。
- 影响：Codex 因配置损坏无法启动（"Model provider `magpie` not found" 或 TOML parse error），而 magpie Agents 页面无任何 drift 提示；模型列表/efforts 缺失，用户以为已连接，只能手工排查。
- 修复方向：codexEnableEfforts/putThreadTables/tidyTables 在 codexTopOf 返回解析错误时应把 err 返回给 Sync（并在 Check 中报告配置无法解析），不要用 nil 掩盖；Sync 中统一把这类错误暴露到 Agents 状态。

### 98. codexKeptGateway 仅凭 loopback+path 就认定为用户本地代理是 magpie 网关，未校验端口/自证

- 位置：`internal/agent/codex.go:3219`、`internal/agent/codex.go:3227`、`internal/agent/codex.go:3230`、`internal/agent/codex.go:3236`、`internal/agent/codex.go:416`
- 严重度：中 · 置信度：medium
- 现象与证据：kept(u, suffix) 用 `if !ok \|\| !onAnotherMachine(base) && !loopbackWithPath(base) { return "" }`，只要 base 不是“另一台机器”且是带 path 的 loopback（或 host 为空的情况走 loopbackWithPath）就接受。loopbackWithPath 只检查非 onAnotherMachine 且 path 非空且不是 LocalKeySegment；不检查端口是否等于 gateway.Port()，也不验证 base 是否真的回应 magpie 的自证。codexKeptGateway 用 suffix "/v1" 读取 [model_providers.magpie].base_url、用 suffix gateway.CodexPath 读取 openai_base_url，随后 at.base 被设为这个 base，viaBase() 比较 at.host()（由 base 的 host 决定）。所以用户本地任意 relay 只要 URL 带 /backend-api/codex 或 /v1 后缀就被当成 magpie 网关。
- 触发：用户配置 `openai_base_url = "http://127.0.0.1:8788/backend-api/codex"`（自己的本地 relay），或 [model_providers.magpie] base_url 指向用户自建 http://127.0.0.1:8788/v1 且带一个被接受的 key；codexIn 的 onHere 分支又把 at.base = codexKeptGateway(path)，viaBase() 返回 true，Sync 将其当 magpie 写入 magpie 的模型列表/路由。
- 影响：用户自己的本地代理被误当作 magpie 网关，magpie 写入/覆盖模型列表、改 model、向该 relay 发送 gateway key 等；Check 显示 connected 且无 drift，用户无法发现真实请求没有经过 magpie。
- 修复方向：对于 loopback 地址，仅当端口等于 gateway.Port() 且 path 等于 gateway.CodexPath（或 /v1）的精确拼写，或调用一次有缓存的 magpieAt(base) 自证成功才保留；未知 loopback 路径应返回空。

### 99. codexLogRead 用字典序取 logs_*.sqlite 最新库，logs_10.sqlite 排在 logs_9.sqlite 之前被丢弃

- 位置：`internal/agent/codex.go:3763`、`internal/agent/codex.go:3767`、`internal/agent/codex.go:3768`、`internal/agent/codex.go:3769`
- 严重度：中 · 置信度：medium
- 现象与证据：logs, _ := filepath.Glob(filepath.Join(dir, "logs_*.sqlite")); slices.Sort(logs); path := logs[len(logs)-1]。按字符串字典序 logs_10.sqlite < logs_2.sqlite（也不如 logs_9.sqlite 大），一旦出现两位数编号，会选中旧库；同时 reachedKey 用 path + size/mtime 做 memo 键，不校验新库出现。对 logs_1..logs_9 没问题，这是边界条件缺陷。
- 触发：Codex 日志轮转生成 logs_10.sqlite（或 logs_10 与 logs_2 并存），codexReached/codexAnswered 通过 codexLogRead 选中日志并按 reachedMemo 缓存，不再读新的 logs_10；Drift 误判 bypassed/answered。
- 影响：Drift 误报用户请求没有经过 magpie 或显示过期的 answered 状态，导致错误的重启提示；新写入的请求/应答检索不到。
- 修复方向：按文件名中的数字后缀排序（解析 logs_<n>.sqlite 的 n 取最大值）；或按 mtime/CTime 选取最新库，必要时合并所有日志库查询。

### 100. dshCheck 忽略 profile 的 dshLook 错误，解析失败的 profile 被当成无漂移（绿色）

- 位置：`internal/agent/dsh.go:1321`、`internal/agent/dsh.go:1322`、`internal/agent/dsh.go:1344`、`internal/agent/dsh.go:1345`、`internal/agent/dsh.go:1353`、`internal/agent/dsh.go:1359`
- 严重度：中 · 置信度：medium
- 现象与证据：dshCheck 1321-1322 行 `profile := dshLead(dir, lead); _, items, _ := dshLook(profile)` 丢弃 err；若 profile 文件不可解析/被占用，items 为 nil。1340-1352 循环其他 profile 时 1344-1345 行 `if err != nil \|\| dshWired(dshOver(dir, items)) { continue }` 把读错误当成已连接跳过；1353 行 routes := dshRoutesIn(...) 为空，1359 行 `len(routes)==0 && !dshOldWiring(items) && dshStartsOnMagpie(dir, items)` 因 items 空 dshStartsOnMagpie 也空 -> 继续循环后返回 ""；1362 dshOldWiring(items) 也为 false。整体返回空 -> Drift 认为没有 unwired/问题。
- 触发：用户在 dsh Models page 中保存或手改 cordis.patch.yml 时弄坏 YAML（缩进错误等），或文件正在被 dsh 半写；Agents 页 15s 轮询 Drift 调 dshCheck，dshLook 返回 parse err 被忽略；dshCheck 返回空字符串，页面显示 connected 无 drift。
- 影响：损坏的配置文件不会被报告，dsh 实际会启动失败或读不到 magpie route，但 magpie 不提示也不触发修复（dshWiredWith 对读错误同样静默跳过）。用户只能自己发现 dsh 报错。
- 修复方向：dshCheck 检查 profile 的 dshLook 错误并返回明确提示（如 "DeepSeekRuntime's profile ... can't be parsed"）；循环内对 err != nil 的 profile 也报告错误，不应 continue 当作 connected。

### 101. dshSetLocked 在 v=="" 时跳过删除 settings.yaml 的 agent-default-model，0.1.x 的旧 magpie 起始模型残留并覆盖 patch list

- 位置：`internal/agent/dsh.go:1528`、`internal/agent/dsh.go:1530`、`internal/agent/dsh.go:1531`、`internal/agent/dsh.go:1161`、`internal/agent/dsh.go:1162`
- 严重度：中 · 置信度：high
- 现象与证据：dshSetLocked 在 1528-1533 行处理 dsh 0.1.x 的 settings.yaml 中的 agent-default-model：`if v != "" && edit.GetYAMLMap(settings, "agent-default-model") != nil { return edit.DelYAML(settings, "agent-default-model") }`。当 v==""（用户把模型设为 dsh 自己的默认/Disconnect 走 dshSetFile 之外的分支）时不会删该键；而 dshStartSel（1160-1167）读 settings.yaml 的 agent-default-model 优先于 patch list 的 agent-default-model，dsh 0.1.x 会按旧值启动。同时 dshUnstart 只在最后处理 settings.yaml 的 ours 情况，dshSetFile 的 v=="" 分支不碰 settings.yaml。
- 触发：用户在 dsh 0.1.x 时期选了一个 magpie 模型（写入 ~/.dsh/settings.yaml 的 agent-default-model）；升级/使用后 magpie 写入 0.1.5+ profiles 的 patch list，用户把 magpie 的模型设为默认（field.Set(""）-> dshSetLocked v==""）或 Disconnect。profiles 的 start 被移除，但 settings.yaml 的旧 agent-default-model 仍在；dshStartSel 优先读它，dshStart 返回旧的 magpie/<model>，会话仍启动在旧模型（或已不存在的模型上失败）。
- 影响：用户选择 dsh 默认模型或 Disconnect 后，dsh 0.1.x 仍启动在旧 magpie 模型（可能已不在 route 列表中，报 no such configured model）；Agents 页显示已断开/默认，但实际行为不一致。
- 修复方向：在 v=="" 时也检查 settings.yaml 的 agent-default-model：若其 provider 属于 magpie 的 route（names.ours(sel["provider"]) 或 sel["model"] 是 magpie 的），则 DelYAML 删除；用户自己的 dsh pick 保留。即把 1530 行条件改为：settings.yaml 的 agent-default-model 是 magpie 的（或 v 非空要接管旧 pick）时删除。

### 102. dshSyncFresh 在 modern dsh 无 profile 时 fresh() 返回路径却因 len(files)==0 直接 return nil，新 profile 从不创建

- 位置：`internal/agent/dsh.go:3510`、`internal/agent/dsh.go:3512`、`internal/agent/dsh.go:3513`、`internal/agent/dsh.go:3517`、`internal/agent/dsh.go:3525`、`internal/agent/dsh.go:3552`
- 严重度：中 · 置信度：high
- 现象与证据：dshSyncFresh 3512-3516: 若 files 为空且 fresh() 返回非空路径（modern dsh -> dshWebFile 或 desktop app -> dshDesktopFile），就把值写入 made 然后继续；3517 行 dshCarried(dshGetLegacy(config.yaml), files) 因为 files 为空且 dshGetLegacy 返回 "" 为 false 跳过；3525 行 `if len(files)==0 { return nil }` 直接返回。dshMakeProfile(made) 只在 made != "" 的 3518-3522 分支（dshCarried 为真时）调用；否则 fresh() 的路径完全没用。结果：没有 profile 的 modern dsh 上 SyncCatalog 调 dshSyncFresh 什么都不做，dsh 行号称 Sync 成功却无 cordis.patch.yml。
- 触发：DeepSeekRuntime Desktop 安装但尚未打开（~/.dsh 无 profiles）或 dsh CLI 0.1.5+ 已装但从未启动过（无 profiles/web）；magpie 启动时 SyncCatalog 对 dsh 调 Sync -> dshSyncFresh 返回 nil，不创建 dshWebFile （对比 model.Set 在 272-278 行遇到 len(dshProfiles)==0 会 dshMakeProfile(f)）。
- 影响：首次使用 dsh 的应用场景下 Sync 不建 profile，dsh 第一次启动会创建不带 magpie route 的 web profile，Agents 显示未连接/dsh 内看不到 magpie 模型；必须用户手动在 magpie 点选一次模型才会写入。
- 修复方向：在 len(files)==0 且 made != "" 时先 dshMakeProfile(made)，再重新 dshProfiles(dir) 或直接写 profile 的 route 并继续后续流程；不要 3525 提前 return nil。

### 103. dshSetEffort 先 dshPutLevel 改写全部 profile/home/settings 的 route reasoning，再写 start；任一步失败导致级别与 start 不一致

- 位置：`internal/agent/dsh.go:4412`、`internal/agent/dsh.go:4414`、`internal/agent/dsh.go:4419`、`internal/agent/dsh.go:4448`、`internal/agent/dsh.go:4330`
- 严重度：中 · 置信度：medium
- 现象与证据：dshSetEffort 在 4412-4418 行若 viaGateway && v!="" 且 route 有 level，则先调 dshPutLevel(dir, route, v) 遍历 append(dshProfiles(dir), dshHomePatch(dir)) 修改每条 route 的 reasoning（4314-4323），再对 settings.yaml 调 edit.EditYAMLNode（4328）。随后 4419-4452 才逐个 profile 写 agent-default-model；若 4448 dshWrite 失败或在 4414 dshPutLevel 中途某文件写失败（4320），route 的 reasoning 已改而 start 未改（或反过来 route 已改、other profile start 未改）。此外 4435-4437 每次只要当前 start 非 magpie 就重新 stash 覆盖旧 stash（原始值丢弃）。
- 触发：用户在 magpie 里设 effort 且该 route 有用户自己的 reasoning level（dshRouteLevel != ""）；某个 profile 的 patch list 被 dsh 占用/只读或主目录不可写，dshPutLevel 在第一个文件改写成功、第二个失败返回 err，后续 start 循环不再执行；或 dshPutLevel 成功但 start 写入失败。
- 影响：profile 间/route 与 start 的 thinking effort 不一致，dsh 会话以错误级别启动；stash 中用户原 start 记录被中间值覆盖，Disconnect 无法还原原始值。
- 修复方向：dshSetEffort 应先完成所有 start 文件的读与计算，再统一写（或用 edit.Atomically 保护多文件）；dshPutLevel 失败时回滚已改文件或放在所有 start 写成功之后；stash 用 unstashPeek 并仅在成功后更新。

### 104. dshRoutesOnOwnAPI 的 dshOwnAPIs 返回 changed 但 dshWrite 未检查该函数自身的副作用就写整个 patch 文件，可能丢并行改动或误判

- 位置：`internal/agent/dsh_protocol_pick.go:131`、`internal/agent/dsh_protocol_pick.go:147`、`internal/agent/dsh_protocol_pick.go:159`、`internal/agent/dsh_protocol_pick.go:163`
- 严重度：中 · 置信度：medium
- 现象与证据：dshRoutesOnOwnAPI 遍历 profiles 使用 `dshRead`/`dshWrite` 自行读-改-写文件，同时它在函数开头加了 `dshWrites.Lock()`；但后续 `edit.EditYAMLNode(dshSettings(dir), ...)` 是在锁内做，却没走同一个 dshWrites 的 dshWrite，而是 edit 自己的 Read+WriteAtomic；dsh 其他写路径（dsh.go 的多处 dshWrite）有些未取 dshWrites 锁。最明确的缺陷是 147 行 `if !dshOwnAPIs(...)` 返回 false（无变化）时 `continue` 跳过；但 dshOwnAPIs 已在内存中的 yaml.Node 上修改了 `v.Value`/`v.Style`——如果它返回 true 就进入 dshWrite，返回 false 说明无变化。可 `dshOwnAPIs` 的 `yamlKey(yamlKey(n,"config"),"providers")` 只处理 profile patch 的嵌套结构，而 settings.yaml 走的是 `yamlKey(n,"providers")`，dshPiRow 的 yaml node 结构不一致时会漏改，导致协议选择后旧 api 残留。
- 触发：用户在一个 dsh 的 profile 里通过 dsh 自己的 Models 页设了某路由 api（如 anthropic-messages），再在 magpie 选择 protocol=Chat（让 dshRoutesOnOwnAPI 把它们设回 own api）；若该路由写在非 dshPiRow 条目或其他结构里，`i := dshConfigIndex(items, dshPiRow); if i < 0 { continue }` 跳过，旧 api 保留，下一次 Sync 的 dshAPI 逻辑认为用户设置优先。
- 影响：用户的旧协议选择残留，magpie 的 protocol 选择不生效；dsh 仍按旧路由发送请求。
- 修复方向：dshConfigIndex 找不到 dshPiRow 时检查其它含 providers 的条目或给出提示；确保 profile 与 settings.yaml 两种 node 形状都被覆盖，并对漏改路径记录。

### 105. grokLikeIn 的 effort 下拉用 efforts(cur["model"]) 时未剥离 :level 后缀与 Group 模型，校验失败或失效

- 位置：`internal/agent/grok.go:418`、`internal/agent/grok.go:421`、`internal/agent/grok.go:423`、`internal/agent/grok.go:553`
- 严重度：中 · 置信度：medium
- 现象与证据：efforts 函数 `ref, ok := strings.CutPrefix(model, magpieID+"/"); ... catalog.Efforts(sharedModels(k.id), ref)` 直接拿 ref 查 catalog；但 `models.default` 里的值可能带 `:high` 之类后缀（Grok 的 `default_reasoning_effort` 与 `:level` 两种写法；该 adapter 自己写 `default_reasoning_effort`Separate，但用户也可在 default 中写后置冒号级别——Kimi/Grok 的 model 引用可带后缀）。带后缀时 catalog.Efforts 查不到，Options 返回 nil，effort 字段退化成静态 low/medium/high，且 519 行切换模型时 `efforts(v)` 也会错误地判断 effort 不在列表并删除用户的 default_reasoning_effort。
- 触发：用户在 ~/.grok/config.toml 写 `default = "magpie/google/gemini-3-pro:high"` 或通过其他工具写入带级别后缀的值；再在 magpie 切换模型或查看 effort 选项。
- 影响：effort 下拉显示默认静态项且切换模型会删除/改写用户的 default_reasoning_effort 设置。
- 修复方向：在 efforts() 内先调用 ompLevel/grok 的 split-suffix 解析剥离 `:level` 再查 catalog.Efforts；并统一 model 引用带后缀时的处理。

### 106. grok/kigi 的 model 字段强制断言模型引用必须带 magpie/ 前缀，用户选择带前后空白的模型或旧拼写时被拒绝并残留

- 位置：`internal/agent/grok.go:507`、`internal/agent/grok.go:520`、`internal/agent/grok.go:532`、`internal/agent/grok.go:554`
- 严重度：中 · 置信度：high
- 现象与证据：model 字段 Set 用 `if ref, ok := strings.CutPrefix(v, magpieID+"/"); ok && isMagpie(ref)` 判断是否写 magpie 表；non-magpie 走 `dropMagpie()` 然后 `edit.SetTOMLKey(path, "models", "default", v)`。问题在于对 magpie 模型 `v` 若含 thinking suffix（如 `magpie/x:high`）时 `isMagpie(ref)` 直接用带后缀的 `x:high` 查 catalog，找不到（isMagpie 不剥离后缀），于是进入 non-magpie 分支：执行 dropMagpie() 删掉全部 magpie 表，再写入 default 为该值。
- 触发：用户通过 magpie 的 model 字段（或 CLI `magpie grok model magpie/google/gemini-3-pro:high`）传入带 `:effort` 后缀的模型引用；`1` 行 `hasPrefix` 后 `isMagpie("google/gemini-3-pro:high")` 因 id 带后缀返回 false。
- 影响：用户选带思考等级的 magpie 模型会触发 dropMagpie() 删除所有 magpie 模型表并使该模型失效，grok 配置被破坏。
- 修复方向：与其它 adapter 一致，先经 `ompSplit`/`grok` 的 suffix 解析把模型和 level 拆开，再用 `isMagpie(model)` 校验并把 level 拼回；确保 dropMagpie 只在真正非 magpie 模型时执行。

### 107. hanakoBack 在运行时找不到旧模型时递归回退到第一个 own 模型，可能把 agent 改到用户未选的第三方 provider

- 位置：`internal/agent/hanako.go:485`、`internal/agent/hanako.go:487`、`internal/agent/hanako.go:490`、`internal/agent/hanako.go:498`、`internal/agent/hanako.go:501`
- 严重度：中 · 置信度：medium
- 现象与证据：hanakoBack 用 GET /api/models 的结果恢复 prev；当 prev != "" 且遍历所有模型未匹配时，`if pick == "" && prev != "" { return hanakoBack(dir, agent, "") }`（498-500 行）递归以空 prev 调用，此时循环第一步满足 `if pick == "" && prev == ""` 就把模型列表里第一个非 magpie 的模型作为 pick 写回。注释说“when magpie has none for this agent ... agent goes to the first model of OpenHanako's own”，但这是设计行为；真正缺陷在于 `m.Provider == "" \|\| m.Provider == magpieID \|\| m.ID == ""` 只跳过 magpie，用户自己的多个 provider 中列表顺序不可控，选择“第一个”可能不是用户期望的原模型，且如果 prev 指向一个已被删除/不可用的 provider，用户原配置的语义被静默替换为任意模型。
- 触发：用户在 OpenHanako 里用的模型来自一个已被移除/改名的 provider（或 stash 里的原模型已不在 /api/models 中），随后在 magpie 关闭 OpenHanako 连接（reset）。
- 影响：断开后 agent 被切到一个用户未选择的第三方模型；下一次打开 OpenHanako 即用它发请求，造成意外计费/行为改变。
- 修复方向：找不到 prev 时不要递归到任意第一个模型；保留 prev 的值（或错误提示用户手动选择），至少按 provider 名称/偏好匹配或只回退到明确标注的默认模型。

### 108. ompKept 只在 out 的 headers 中删 User-Agent 后 maps.Copy 会写回原始大小写键，可能并存两个同名头

- 位置：`internal/agent/omp.go:955`、`internal/agent/omp.go:960`、`internal/agent/omp.go:962`、`internal/agent/omp.go:970`
- 严重度：中 · 置信度：low
- 现象与证据：`theirs` 收集的是文件里 `strings.EqualFold(k, "User-Agent") && !ompOwnUserAgent(s)` 的项，保留其原大小写键（可能为 `user-agent`）；随后 `for k := range headers { if strings.EqualFold(k, "User-Agent") { delete(headers, k) } }` 清掉 out 中所有等价键，再 `maps.Copy(headers, theirs)`。`headers` 与 `theirs` 都是 map[string]any，但 `theirs` 若键为 `user-agent` 只写入一个键；与此同时 out 可能来自 yamlDecode 的 map，其键是原文件写的 `User-Agent`（已删）或用户自定义的 mixed case；合并后 headers 中不会出现两个等价键（删除了全部等价的），但若用户自定义键为 `USER-AGENT`，map 的 key 就是 `USER-AGENT`，随后 `len(headers)>0` 写回，yaml 序列化的是用户大小写。真正遗留问题：若用户没有自定义 User-Agent 而 `e.Headers["User-Agent"]` 为空，out 中原有的 `User-Agent`（来自 yamlKept 的 keep）已被删除，不会恢复（按注释“none”是有意）。
- 触发：用户在 omp models.yml 的 providers.magpie.headers 写入小写 `user-agent: foo`，同时 omp<18.1.6 需要 User-Agent 头时，写入 merged headers 的只有用户的；omp>=18.1.6 时 e.Headers 为空，用户头被保留（设计如此）。
- 影响：用户头大小写与 map 合并行为不一致，可能导致不同 omp 版本发送不同大小写 User-Agent；用户头被保留或清除取决于版本。
- 修复方向：统一用规范键 `User-Agent` 存用户值或保留用户键但确保不重建/覆盖；明确注释预期，写单测覆盖小写/大写/混合大小写。

### 109. openPencilUnwire 在删除最后一个条目且文件无其他键时直接 os.Remove，绕过 edit.Remove 的符号链接/硬链接处理

- 位置：`internal/agent/openpencil.go:298`、`internal/agent/openpencil.go:306`、`internal/agent/openpencil.go:309`、`internal/agent/openpencil.go:310`
- 严重度：中 · 置信度：medium
- 现象与证据：`if len(rest) == 0 { return os.Remove(path) }` 直接在 settings.json 仅剩 version/builtin_agents 时删文件。但 `edit.Remove(path)`（internal/edit/file.go:392）对符号链接/硬链接做特殊处理（不跟随链接，硬链接用 WriteAtomic 清空而非 os.Remove）；openPencilUnwire 用 os.Remove 会直接删掉用户配置目录里的链接（若 settings.json 是 symlink/硬链接，可能删错目标或打断链接）。此外在 Windows 上文件被 OpenPencil 打开时，os.Remove 不像 WriteAtomic 那样有重试，会失败。
- 触发：用户把 OpenPencil 的 settings.json 做成符号链接（例如 dotfiles 管理）且仅含 magpie 的条目，断开 OpenPencil；或 Windows 上 OpenPencil 正占用该文件时断开。
- 影响：符号链接被替换成普通文件/删除链接目标，或断开在 Windows 上因文件占用而失败，留下不完整状态。
- 修复方向：改用 edit.Remove(path)，它对 symlink/硬链接与平台占用做了正确处理；并在删除前再次确认文件内容只含 magpie 创建的部分（已有 rest 检查）。

### 110. tinycastWrite/PopAgent 的 defaults delete unpick 忽略错误，断开后 pick 残留指向已删除的 magpie connection

- 位置：`internal/agent/popagent.go:381`、`internal/agent/popagent.go:382`、`internal/agent/popagent.go:383`、`internal/agent/tinycast.go:464`
- 严重度：中 · 置信度：medium
- 现象与证据：popAgentWrite 的 unpick 分支 `for _, k := range []string{"provider", "modelId", "modelSelection"} { defaults("delete", popAgentDomain, k) // one not there is fine }` 丢弃了 defaults 返回的错误（defaults 变量返回带 CombinedOutput 的 error）；同文件 earlier `defaults("delete", popAgentDomain, popAgentDocKey)` 却检查错误。若 cfprefsd 权限/路径问题导致删除失败，magpie 的 connection 已删但 PopAgent 的 provider pick 仍指向 custom-<magpieID>，下次启动 PopAgent 选中不存在的 provider。tinycastWrite 的 unpick 检查了错误，popagent 没有。
- 触发：macOS 上断开 PopAgent 时 defaults delete 对 provider/modelId/modelSelection 之一返回非零（例如 cfprefsd 拒绝或 key 名称变化），函数仍返回 nil。
- 影响：PopAgent 重启后显示/尝试使用已移除的 magpie provider，模型不可用且状态与 magpie 不同步。
- 修复方向：收集 unpick 循环的 error 并返回（至少返回第一个非 ErrNotExist 错误），与删除 doc key 的处理一致。

### 111. qwenpawIDOK 的括号优先级错误与字节索引使含非 ASCII 字符的 agent id 校验失效/越界

- 位置：`internal/agent/qwenpaw.go:198`、`internal/agent/qwenpaw.go:199`、`internal/agent/qwenpaw.go:202`、`internal/agent/qwenpaw.go:204`
- 严重度：中 · 置信度：medium
- 现象与证据：遍历 rune `for i, r := range id` 时用 `if !alnum && (i == 0 \|\| i == len(id)-1 \|\| r != '_' && r != '-')`：`i` 是字节偏移（range 的索引）而 `len(id)-1` 是字节长度减一；对含多字节字符的 id（例如中文），末字符的字节偏移不等于 len-1，`i == len(id)-1` 不成立；且首/尾字符判断用字节偏移，非 ASCII 字符落到 alnum=false，若不在 i==0 且不在末尾（multi-byte 中间字节偏移不会是 len-1）会进入 `r != '_' && r != '-'` 为真 → 返回 false（拒绝），但对以多字节结尾的 id，最后 rune 的 `i` 可能不是 len-1（若 rune 长度>1），它既非首也非末偏移，逻辑仍因 r 非 alnum 而拒绝。更直接缺陷是注释要求 2-64 个字符（rune），代码用 `len(id)` 字节长度限制，导致 33 个汉字的 id 被判 >64。
- 触发：QwenPaw 的 agent_id 含非 ASCII 字符（中文名）或恰好 33+ 个多字节字符：QwenPaw 自身按其正则可能接受/拒绝不同结果，而 magpie 用字节长度和字节偏移判断，可能错误拒绝合法的 2-64 字符 id 或接受 QwenPaw 拒绝的 id。
- 影响：QwenPaw 的 agent 行缺失或错误出现；含多字节 id 的 agent 无法被 magpie 同步/显示。
- 修复方向：改用 `rune` 切片或 `utf8.RuneCountInString` 计字符数、用 rune 索引判断首尾（`runeCount` 循环或 []rune）；或直接用与 QwenPaw 完全相同的 `^[A-Za-z0-9](?:[A-Za-z0-9_-]{0,62}[A-Za-z0-9])?$` 正则且限制为 ASCII。

### 112. artifactEvents 丢掉 PagePublishes 的 publishes 返回值：声明 artifact:{publish:false} 的页面仍收到版本事件并被 shell 重载

- 位置：`internal/gateway/artifacts_api.go:205`、`internal/gateway/artifacts_api.go:214`、`internal/gateway/artifacts_api.go:231`、`internal/gateway/artifacts_api.go:253`、`internal/gateway/artifacts_api.go:265`、`internal/gateway/artifacts_api.go:284`、`internal/gateway/artifacts_self.go:137`、`internal/artifact/caps.go:445`
- 严重度：中 · 置信度：medium
- 现象与证据：第 205 行 artifactAPIOpen 接受 "db"、"artifact"、"self" 任一能力；第 214 行 `_, versions := a.Version(n).Capabilities.PagePublishes()` 丢弃了第一个返回值 publishes，只保留 declared。caps.go:445-457 的 PagePublishes 对 {"artifact":{"publish":false}} 返回 publishes=false, declared=true。于是 events 流仍订阅版本号（231/265/284 的 versions && ... 均触发）并推 {"version":n}；但 artifactPublish（artifacts_self.go:134-140）对该版本返回 403 not_granted。页面会收到版本变化、shell 会按 version>latest reload（shell.js:1794-1803），但页面无权发布任何版本，publish:false 的“固定快照”语义被破坏。
- 触发：artifact 某版本 capabilities 为 {"artifact":{"publish":false}}，另一 agent 或页面发布该 artifact 的新版本；页面持 token 订阅 /_api/events。
- 影响：不可自发布的页面仍被推送版本变化并触发 shell 重载切换内容，用户正在查看的页面被外部新版本切换，违背 publish:false 声明的冻结/只读语义。
- 修复方向：在 artifactEvents 中取 `publishes, declared := ...PagePublishes()`，仅当页面确实可发布（publishes 为真）时才将版本变化事件推给页面；只读/远端可读的页面不应收到要求它 reload 的版本事件。

### 113. sampleInner 丢失页面原请求的 caller/agent：catalogFor(sampleInner(r,nil)) 用 SampleAgent 的 caller 选目录，与页面实际 agent 的模型/分组限制不一致

- 位置：`internal/gateway/artifacts_sample.go:567`、`internal/gateway/artifacts_sample.go:687`、`internal/gateway/artifacts_sample.go:696`、`internal/gateway/artifacts_sample.go:697`、`internal/gateway/gateway.go:2433`、`internal/gateway/gateway.go:2436`
- 严重度：中 · 置信度：medium
- 现象与证据：第 567 行 `shown := catalogFor(sampleInner(r, nil))`。catalogFor（gateway.go:2433-2437）用 agentOf(r) 后调 keyListed(r, shown, provider.ModelOff(agent))。sampleInner（687-698）构造全新 *http.Request，只设 x-api-key=TokenFor(SampleAgent)（= "...-artifacts"）和 anthropic-version，并把 context 里的 callerCtx 覆盖为 callerFrom(in)；它不复制页面请求的 User-Agent/agent 头（仅设 Content-Type/Accept），所以 agentOf 得到 "artifacts"（SampleAgent）而非页面原本的 agent。当用户按 agent 配置了 differs 的模型目录（ModelOff(agent) 或 CatalogFor agent 专属列表）时，sampleModel 在错误的目录里选模型。
- 触发：用户在 Settings›Models 为 artifacts agent（或页面所对应 agent）设置了不同的模型列表/关闭某些模型，然后页面调用 claude.use("sample")。
- 影响：sampleModel 从 artifacts 的目录（而非真实页面请求的目录）挑模型，可能选中用户本来对 artifacts 关闭/不该用的模型，或漏掉页面环境下可用的模型，路由与页面预期不一致。
- 修复方向：在计算 shown 时先使用页面请求的 agent（原 r 的 agentOf/caller）得到显示目录，再用 SampleAgent 身份发内层请求；或让 sampleInner 保留原页面的 agent 头/上下文 caller 而不是覆盖为 SampleAgent。

### 114. sampleRound 将非 SSE 的 200 响应（如上游错误文本页）当成 502 触发换模型重试，浪费配额且最终仍报 upstream_error 而非真实内容

- 位置：`internal/gateway/artifacts_sample.go:821`、`internal/gateway/artifacts_sample.go:824`、`internal/gateway/artifacts_sample.go:843`、`internal/gateway/artifacts_sample.go:854`、`internal/gateway/artifacts_sample.go:856`、`internal/gateway/artifacts_sample.go:859`、`internal/gateway/artifacts_sample.go:718`
- 严重度：中 · 置信度：medium
- 现象与证据：843 行 `case tap.status != 0 && tap.status != http.StatusOK \|\| !tap.sse:` 把“状态 200 但非 SSE”视为失败。854-857：`status := tap.status; if status == 0 \|\| status == http.StatusOK { status = http.StatusBadGateway }`，随后 fail(status, msg) 返回 failed 结果；sampleTryNext(502, code)（725-726）对 >=500 返回 true，循环于是换下一个模型再试（最多 artifactSampleModels=3 次）。对上游以 200 text/plain 返回内容页/网关错误页的场景，每次都是“换模型重试”——消耗其他模型的配额，而页面最终只收到 502 upstream_error（first 的 status），正文被丢弃。
- 触发：上游（或中转）以 HTTP 200 与非 SSE（text/plain / text/html）返回一段内容（例如网关拦截页、Cloudflare 200 页），页面调用 sample。
- 影响：同一调用连带消耗最多 3 个模型的配额；页面收到泛化的 upstream_error 而非上游实际文本/空答复，难以诊断。
- 修复方向：对 tap.status==200 && !tap.sse 的情况，若 body 不是 JSON error，应作为“空/非流式答复”直接向页面报告并截取 body 片段，不触发 sampleTryNext 换模型重试（除非明确识别为可重试错误）。

### 115. sampleRound 在超时且已输出后用 `res.stop, res.truncated = "max_tokens", true` 但未验证 res.content 与 got.text 对齐，且内容块重建仅遍历 order（按 content_block_start 顺序）丢失 thinking 块的顺序与 signature 回传

- 位置：`internal/gateway/artifacts_sample.go:758`、`internal/gateway/artifacts_sample.go:768`、`internal/gateway/artifacts_sample.go:798`、`internal/gateway/artifacts_sample.go:872`、`internal/gateway/artifacts_sample.go:878`、`internal/gateway/artifacts_sample.go:879`、`internal/gateway/artifacts_sample.go:882`
- 严重度：中 · 置信度：medium
- 现象与证据：sampleRound 用 map[int]*block 收集块（752），但 order 只在 content_block_start 时 append（772）；872-892 行按 order 重建 res.content。Anthropic 的 thinking 块在 content_block_delta 里同时有 thinking_delta 与 signature_delta（795-800），代码把 thinking 文本与 signature 分别拼好后在 879 行输出 `map{"type":"thinking","thinking":b.text,"signature":b.sig}`。但 thinking_delta 也写进了 b.text（797），若一个块先 thinking 后 signature，signature 为空时仍发 "signature":""（879 行无条件写入），而契约要求——更关键的是：sampleBlocksOK（302-322）允许页面回传 thinking 块（308 行），但重新发送时 sampleRequest 不会过滤 thinking 块是否带 signature（它原样放入 messages）。对于 thinking 块 signature 为空或缺失的模型，回传会触发上游 400。缺陷点：879 行把空 signature 一并发出。
- 触发：页面调用带 tools 的 sample（多轮），上一轮模型输出 thinking 块且本次流未带 signature_delta（或 signature 分片先后顺序导致 b.sig 为空）；页面按 sampleEnd.Content 回传给下一轮。
- 影响：下一轮请求把空 signature 的 thinking 块作为 assistant 历史发给 Anthropic，被上游以 invalid signature/thinking block 拒绝（400），整轮 sample 失败或触发重试换模型。
- 修复方向：879 行仅在 b.sig != "" 时写入 signature 字段（或用 omitempty 的 struct 序列化）；并在 sampleRequest/回传前对 thinking 块校验 signature 非空，否则转成纯 text 或丢弃该 thinking 块。

### 116. artifactPublish 的 FileConflict 分支用 c.Base（全文件 ifMatch 时被置 0）算 changed，409 里 changed 永远缺失

- 位置：`internal/gateway/artifacts_self.go:158`、`internal/gateway/artifacts_self.go:164`、`internal/gateway/artifacts_self.go:178`、`internal/gateway/artifacts_self.go:180`、`internal/gateway/artifacts_self.go:328`、`internal/gateway/artifacts_self.go:329`
- 严重度：中 · 置信度：medium
- 现象与证据：artifactFiles 返回 guarded 计数后，158-162 行“所有文件都带 ifMatch”时把 p.Base 置 0 并保持 p.IfMatch 非 nil；164 行只在 `p.Base<=0 && p.IfMatch==nil` 时补 latest.N，所以全文件 ifMatch 场景下 p.Base 仍为 0。PublishPage 返回 *FileConflict 时 178-180 行 `more["changed"] = artifactChanged(a.ID, c.Base, fc.Newest)` 用 c.Base（=0）作为起点；artifactChanged（328-331）对 `from <= 0 \|\| to <= 0` 直接返回 nil。于是 409 conflict 响应里的 changed 字段恒为 null，页面无法得知哪些文件丢了。
- 触发：页面以 files 发布且每个文件都带 ifMatch（every 场景），其中一个文件在页面读过之后被其他写者修改，导致 PublishPage 返回 *FileConflict。
- 影响：409 响应缺少 changed 文件列表（null），页面无法区分哪些文件是被他人改动/丢失，只能整页重读重算，契约中的 lost/changed 反馈失效。
- 修复方向：在 FileConflict 分支不要用可能为 0 的 c.Base：在全文件 ifMatch 场景用 fc.Newest 与发布者 hashes 对应版本（可在 p.Base 置 0 前保存原始 base 或记录 ifMatch 所基于的 latest）来计算 changed；或 artifactChanged 支持传入已给的 IfMatch 期望值。

### 117. stopThread 取消运行中的 thread 后不立即清除/标记 artifact.Run，取消与完成竞争时 sendOne 仍可能把回复发布并把状态写回 done

- 位置：`internal/gateway/artifacts_send.go:266`、`internal/gateway/artifacts_send.go:272`、`internal/gateway/artifacts_send.go:273`、`internal/gateway/artifacts_send.go:277`、`internal/gateway/artifacts_send.go:330`、`internal/gateway/artifacts_send.go:336`、`internal/gateway/artifacts_send.go:342`
- 严重度：中 · 置信度：medium
- 现象与证据：stopThread 对运行中的 thread 只取 sends.cancel[id\x00tid] 然后 cancel()（276-280），不调用 artifact.SetRun 清除或标记 run；也没有“用户已停止”的标记。sendOne 仅在 `errors.Is(ctx.Err(), context.Canceled)` 时清空 run（330-331）。若 agent 子进程恰在 cancel 前退出（sendAgent 返回 answer, err=nil），而 ctx.Err() 可能尚未观察到或已为 Canceled 但代码先走 err==nil 分支继续到 336 发布回复、342 SetRun(done)，用户的 Stop 无效；若 cancel 后 ctx 已取消但 sendAgent 返回的 err==nil，330 行判 Canceled 会清 run 但 336-341 已在 return 前被跳过？代码 330 行 Canceled 分支直接 return，所以 cancel 被观察到时不会发回复。竞争窗口在 cancel 未反映到 ctx/err 时。
- 触发：用户点击 Stop/cancel 时 agent 子进程刚好结束并返回文本；cancel() 与 sendAgent 返回的竞态取决于时刻。
- 影响：Stop 后线程仍可能发布 agent 回复并变 done，或不立即更新 Run 状态，用户看到已经取消的任务其实完成了（或状态残留 working）；Stop 并非即时生效，UI 与后台状态可能矛盾。
- 修复方向：stopThread 在 cancel 前/后在 sends 中标记该 thread 为 stopped 并立即 artifact.SetRun(id,tid,nil 或 State:"stopped")；sendOne 检查 stopped 标记后不得发布回复或写 done。

### 118. sendOne 在运行失败或超时（err!=nil）且输出非空时仍把截断/部分答案作为 agent 回复发布到 thread，同时运行状态标 failed

- 位置：`internal/gateway/artifacts_send.go:320`、`internal/gateway/artifacts_send.go:325`、`internal/gateway/artifacts_send.go:330`、`internal/gateway/artifacts_send.go:333`、`internal/gateway/artifacts_send.go:336`、`internal/gateway/artifacts_send.go:340`、`internal/gateway/artifacts_send.go:342`
- 严重度：中 · 置信度：high
- 现象与证据：sendOne 先写 Run{State:"working"}（317-318），sendAgent 返回后：325 行构造 State:"done" 的 run，330-332 对 context.Canceled 清空 run 并 return；否则 333-335 若 err!=nil 设 run.State="failed"、run.Error。随后 336-341 独立于 err 判断：只要 `answer != ""` 就把 answer（agent 输出、可能是失败/超时前被截断的半句话）作为 `artifact.Reply(id, tid, "agent:"+ag, ag, answer, false)` 写进 thread，342 再 SetRun(failed run)。对 context.DeadlineExceeded（sendFor 20 分钟超时）或代理非零退出但有 stdout 的情形，部分答案被当作正式 agent 回复发出。
- 触发：agent 运行超过 sendFor（20 分钟）被 context 取消并返回部分 stdout，或 agent 退出码非零但 stdout 有内容（opencodeText/agyResult 能抽出文本），sendOne 进入 err!=nil 分支。
- 影响：thread 中出现被截断的半截 agent 回复，用户可能据此操作；同时 Run 状态显示 failed，回复与失败并存，viewer 无法区分这条消息是否可信。
- 修复方向：只有在 err == nil 时调用 artifact.Reply 发布 answer；失败/超时路径把部分输出放到 Run.Error 或单独的 truncated 字段并提示用户，不写入正式回复。

### 119. agySendAllow 未包含 edit_file(*)，发评论给 agy 修改 artifact 时会因权限被拒而失败

- 位置：`internal/gateway/artifacts_send.go:573`、`internal/gateway/artifacts_send.go:580`、`internal/gateway/artifacts_send.go:581`、`internal/gateway/artifacts_send.go:583`、`internal/gateway/artifacts_send.go:681`、`internal/gateway/artifacts_send.go:686`
- 严重度：中 · 置信度：medium
- 现象与证据：注释 573-575 自己写明“editing files (agy asks write_file for edit_file too, and reads without asking)”，但 agySendAllow（580-586）只放行 "write_file(*)" 与 mcp(...) 工具，没有 "edit_file(*)"。sendAgy 681-686 在 r.Denied 非空时返回 “It needed <names>, which it can't ask for when a comment is sent to it.”；agy 以无窗口模式运行（run without a window turns down what it would ask for），任何需要 edit_file 的改动都会被列入 denied_actions，评论发送失败。
- 触发：agy 发布了某 artifact，用户对其发一条要求修改页面文件内容的评论（Send），agy 尝试调用 edit_file 修改文件。
- 影响：agy 无法编辑 artifact 发布文件，评论运行失败并回报“It needed edit_file…”，Send-to-agent 对 agy 的编辑类评论基本不可用。
- 修复方向：在 agySendAllow 中加入 "edit_file(*)"（与 write_file 并列），或按 agy 实际工具名补齐所有编辑工具的 allow。

### 120. body_cap 的 historyOf/imageWithText 只识别 provider.Gemini，CodeAssist 协议请求不识别图片，字节上限收缩对 Code Assist 请求失效

- 位置：`internal/gateway/body_cap.go:423`、`internal/gateway/body_cap.go:422`、`internal/gateway/body_cap.go:459`
- 严重度：中 · 置信度：medium
- 现象与证据：historyOf returns "contents" only for provider.Gemini and defaults to "messages" for everything else; imageWithText has cases only for Responses/Chat/Anthropic/Gemini. Code Assist is a distinct Protocol (provider.CodeAssist) that carries Gemini-shaped `contents` and is treated as Gemini elsewhere (geminiKin in continuation.go:169; gateway.go:11589 shows `to == provider.CodeAssist` reaches forward()). For to==CodeAssist, getIn(body,"messages") finds nothing and imageWithText always returns "", so historyImages is always empty and capFit/withoutOldImages/refitOverCap cannot remove any image.
- 触发：A request forwarded with to == provider.CodeAssist hits the provider's byte cap (413 / request body too large); refitOverCap calls withoutOldImages(to=CodeAssist, ...), finds no removable images and immediately answers 413 instead of dropping older inline images.
- 影响：Large Code Assist conversations (same screenshots represented as Anthropic/Gemini) are refused as over-cap and never auto-fitted, while the same body on the Gemini protocol has its oldest images replaced.
- 修复方向：Use `to == provider.Gemini \|\| to == provider.CodeAssist` (geminiKin) in historyOf and imageWithText and handle the Code Assist envelope shape if needed.

### 121. chatCallIDs 仅按“位置+函数名+参数”生成 id，streamCallIDs.mend 却用 newID() 随机 id，导致流式回复的工具调用在下一轮历史中与请求侧的稳定 id 不一致，破坏上游提示缓存

- 位置：`internal/gateway/chat_call_ids.go:53`、`internal/gateway/chat_call_ids.go:86`、`internal/gateway/chat_call_ids.go:111`
- 严重度：中 · 置信度：low
- 现象与证据：chatCallIDs（请求侧）的注释强调 id 必须“由调用在请求中的位置和内容决定，绝不随机”，使下一轮历史逐字节一致、上游 prompt cache 仍命中（placedCallID 用 sha256(msg.index, call_index, name, args)）。但流式回复侧 streamCallIDs.mend 给无名 id 的工具调用发的是 `c["id"] = "call_" + newID()`——每次流随机。客户端把该 id 写回下一轮请求历史后，请求侧 chatCallIDs 发现 id 已存在（callIDsSet 为真）就不重写；下一轮的调用与首次请求工具调用片中的随机 id 绑定。若客户端在重试/重新生成时重发同一历史（或无状态重放），同一调用序列每次生成的随机 id 不同；更重要的是 #2611 注释说“下一轮发送的历史逐字节一致、prompt cache 仍命中”，但随机 id 本身进入历史后仍与上一轮不同——其实上一轮客户端拿到的就是同一个随机 id，所以历史稳定；真正的问题是 magpie 在客户端重试且未保留回复时无法复现同一 id。该点影响有限。更实质：mend 在 `!s[key]` 时即使已有 id 也把 key 标记为 seen，后续分片如果 id 为空则删除；如果首个分片带 id、后续分片又带空 id，则删掉空 id 没问题；但若上游首个分片不带 id、后续第二个分片也不带 id，则第一次生成随机 id，第二次因为 s[key] 已存在且 `has && callID(idRaw)==""` 不成立（无 id 字段）→ `else if has && callID==""` 为假，没改，OK。结论：随机 id 与 placedCallID 的确定性设计矛盾，影响不致命。
- 触发：流式 Chat 回复中上游工具调用无 id，magpie 随机补一个；客户端把回复历史回传时该随机 id 与请求侧 placedCallID 规则不一致，无法由位置复现。
- 影响：请求侧与回复侧 id 生成规则不一致，重放/缓存复现性受损（低）。
- 修复方向：统一为确定性 id（按 choice/index/name 派生），或在注释中澄清限制。

### 122. streamCallIndexes.give 对带显式 index 的 fragment 不检查 id 冲突就把 o.open/o.id 覆写，且 renumber 用 upID 判重时同一 index 上不同 id 的后续 fragment 会被重编号到新 index

- 位置：`internal/gateway/chattidy.go:621`、`internal/gateway/chattidy.go:663`、`internal/gateway/chattidy.go:672`
- 严重度：中 · 置信度：medium
- 现象与证据：give() 对带 index 的 fragment 调 `o.renumber(n, id, namesFunction(c["function"]))`；renumber 条件 `!known \|\| starts && id != "" && o.upID[n] != "" && id != o.upID[n]` 会在同一 n 上出现“新 id 且带了函数名”的分片时把它当作新调用，给它分配一个新的 index（out=o.next）。但如果上游只是常规流：首片 `{index:0,id:"call_a",function:{name:"f"}}`，后续分片偶尔重发 id 字段或首片 id 带 `call_` 而后续片带了不同形式的 id（或某些中转在参数分片里给 id 加后缀），每个这样的后续分片都被当成新调用、被重新编号到新的 index，客户端于是看到同一调用被拆成多个工具调用。更直接的是：`o.upID[n] = id` 对已知 index 的每个带 id 的 fragment 都覆盖（line 631-633），若某中转在首片用 id "call_1"、后续参数片复用 index 0 却带不同 id（如空串除外，空串不覆盖），仍触发重编号。
- 触发：带显式 tool_calls[].index 的 Chat 流（如 OpenDesign amr-link 之外的 OpenAI 兼容中转）在同一 index 的后继分片中携带与首片不同的非空 id。
- 影响：一个工具调用被拆成多段、参数分裂到不同 index，客户端解析出的工具调用数量/参数错误。
- 修复方向：只在 `starts`（首片带函数名）且 o.upID[n] 与 id 不同的情况下触发重编号，并且对已存在的 index 不再用后续分片的 id 覆盖 upID[n]（或在覆盖时保留首个 id 作为判定基准）。

### 123. chatTidy 对同一流中先“无名调用被丢”再出现同名索引的新调用时索引状态不复位：t.bad/t.seen 以 (choice,index) 为键永久保留

- 位置：`internal/gateway/chattidy.go:720`、`internal/gateway/chattidy.go:761`、`internal/gateway/chattidy.go:108`
- 严重度：中 · 置信度：medium
- 现象与证据：nameless 用 `key := [2]int{choice, idx}` 记录 t.seen/t.bad，一旦某个 index 的首个 fragment 没名字就把 t.bad[key]=true 并丢弃后续所有同 key fragment（`if t.bad[key] { changed=true; continue }`）。但 index 是上游按一个回合内的调用顺序编号的；上游（如某些 OpenAI 兼容网关）先发一个匿名/空名调用（被 drop），随后同一 choice 再以 index 0 开始一个新的、带名字的合法调用时，t.seen[key] 已为 true、t.bad[key] 仍 true，后继分片继续被丢，直到流结束：真实工具调用全部丢失，而 finish_reason 因 t.named[choice] 可能为 false 被改成 "stop"，客户端以为模型只是说了话。
- 触发：Chat 流中（同一 choice）先出现一个无函数名的 tool_call 分片（#1475 场景），随后上游复用同一 index 发起新的有效工具调用。
- 影响：后续有效工具调用及其参数被静默丢弃，回合以 stop 结束，工具调用丢失。
- 修复方向：当同一 key 出现新 id（与之前已记录的不同）或 seen 且当前分片带新 id/name 时，把该 key 视为新调用并清除 t.bad[key]；或仅在连续分片（同 id）的范围内应用 bad 标记。

### 124. classify.readIntent/readEffort 的 firstNumber 正则取回答里第一个数字，模型答语带编号或复述题号时分类错误

- 位置：`internal/gateway/classify.go:648`、`internal/gateway/classify.go:653`、`internal/gateway/classify.go:655`、`internal/gateway/classify.go:914`
- 严重度：中 · 置信度：medium
- 现象与证据：`var firstNumber = lazyre.New(`\d+`)` (648); readIntent does `n, err := strconv.Atoi(firstNumber.FindString(answer))` (654) and readEffort the same (914). Any prose or formatting before the final number (e.g. "1. There are 2 kinds here: ... 2", or reasoning-model chatter mentioning token counts/ages/numbers) makes the first digit run win; there is no trimming to a whole-number answer or taking the trailing/last number.
- 触发：A chat classifier model answers "There are 3 kinds. The message is kind 2." or starts with a numbered list "1. ..." — readIntent returns 3 (or 1) instead of 2, picking the wrong intent for the routing rule; readEffort similarly returns the wrong effort level.
- 影响：Routing rules with intents/effort auto send turns to the wrong group member or effort tier whenever the classifier model's answer is not a bare number (common with reasoning models or when a relay ignores 'number only').
- 修复方向：Prefer an answer matching `^\s*\d+\s*\.?\s*$`, else take the last standalone integer (or the number after the last sentence), else answerError; apply the same to readEffort.

### 125. startRun 的 -p→交互模式守卫只看 from == req.branch，unshelve 得到的 -p 会话会被交互模式 --resume

- 位置：`internal/gateway/claude_subscription.go:1316`、`internal/gateway/claude_subscription.go:1322`、`internal/gateway/claude_subscription.go:1412`、`internal/gateway/claude_subscription.go:1416`
- 严重度：中 · 置信度：medium
- 现象与证据：1316 用 `if from != nil && from == req.branch && !from.tui && wantTUI(req)` 判断“-p 会话不能给交互模式”，但 from 并非总等于 req.branch：从 shelf unshelve 回来的 savedSession 也是 -p（tui=false）却不满足 from==req.branch。此时 claudeTUI(req,binary) 为 true，代码走到 1375 `--resume from.session`，1416 用 renderClaudeTurn 拼出交互模式的 prompt。
- 触发：用户在会话 shelve 期间关掉“-p 模式”（ClaudePrintMode 关闭 → 交互模式开启）；随后该会话 unshelve 命中，from.tui=false、wantTUI=true、from!=req.branch。
- 影响：交互模式 Claude Code 恢复一个 -p 写出的会话，提示词/缓存前缀不同，首回合全部重写 Anthropic 缓存（原注释 1317-1320 明说这不可接受）。
- 修复方向：把守卫放宽到所有 from（例如 `if from != nil && !from.tui && !from.unpasted && wantTUI(req)`），或在 unshelve 取回时做与 branch() 相同的模式检查。

### 126. branch() 的 shelved 循环丢弃 find() 返回的 unread 调用 id，未设置 cutCalls，side request 可能 --resume 整个含未完成 tool_use 的会话

- 位置：`internal/gateway/claude_subscription.go:3670`、`internal/gateway/claude_subscription.go:3671`、`internal/gateway/claude_subscription.go:3686`、`internal/gateway/claude_subscription.go:1337`
- 严重度：中 · 置信度：medium
- 现象与证据：live run 路径把 find 的 unread 传入 savedSession.cutCalls（3636/3656），startRun 1337-1338 会用 cutSessionBeforeCalls(from.sessions, from.session, from.cutCalls) 在调用行之前切出副本；shelved 路径却写 `at, _, said, _ := find(lines)`（3671）把 unread 丢掉，3686 的 found 也没有 cutCalls（cut=""、cutBefore=pending）。此时 startRun 的 `from.cut != "" \|\| len(from.cutCalls) > 0` 为假，直接 --resume 未切的原会话。
- 触发：一个 shelved 会话里最后一次回复带客户端工具调用且该调用的 session 行尚未被读到（l.uuid==""，unread 非空，如 #6128 的 AgentSummary 场景），此时 side request 走 branch() 的 shelved 循环。
- 影响：分支没有在未完成调用之前切出：Claude Code  resumed 的会话里保留着被 side request 删掉的 tool_use 行，与随后拼接的 prompt/结果错位，模型面对悬空调用，可能改写/丢上下文或缓存前缀不一致。
- 修复方向：与 live run 路径一致：`at, _, said, unread := find(lines)`，并在 3686 的 savedSession 字面量里带上 `cutCalls: unread`。

### 127. branch() 对已上架(savedSession)分支既不放行 unpasted 的 -p 会话也不复制 unpasted

- 位置：`internal/gateway/claude_subscription.go:3679`、`internal/gateway/claude_subscription.go:3686`、`internal/gateway/claude_subscription.go:3639`
- 严重度：中 · 置信度：medium
- 现象与证据：live run 分支用 `run.tui \|\| run.keepsPrint() \|\| !wantTUI(req)`（3639）并复制 unpasted（3656）；但处理 shelved 会话的分支条件是 `s.lean != req.leanPrompt \|\| !s.tui && wantTUI(req)`（3679），没放行 s.unpasted，且 3686 构造的新 savedSession 也未带 unpasted（即使 s.unpasted 为真）。
- 触发：交互模式开启，某 unpasted -p 会话被 shelve 后，出现“工具调用已被另一请求先答答”的并发分支请求（Claude Code 的 AgentSummary/fork）走到 branch() 的 shelved 循环。
- 影响：已上架且有可切分支的 -p 会话被判定为 another mode 跳过，回退为全新 Claude Code 整段重放（缓存命中归零）。
- 修复方向：3679 条件改为 `s.lean != req.leanPrompt \|\| (!s.tui && !s.unpasted && wantTUI(req))`，并在 3686 的 savedSession 字面量里补 `unpasted: s.unpasted`。

### 128. retryBranch 的 shelved 分支同样拒绝并丢失 unpasted 的 -p 保存会话

- 位置：`internal/gateway/claude_subscription.go:3808`、`internal/gateway/claude_subscription.go:3809`、`internal/gateway/claude_subscription.go:3824`
- 严重度：中 · 置信度：medium
- 现象与证据：live run 循环以 `run.tui \|\| run.keepsPrint() \|\| !wantTUI(req)` 并复制 `unpasted := run.keepsPrint()`（3768/3770/3791）；shelved 循环只判 `!tui && wantTUI(req)`，且未从 s 读/写 unpasted（3800-3824 的 savedSession 字面量没有 unpasted 字段）。
- 触发：交互模式开启；一个 unpasted -p 会话被 shelve；客户端连接断开重试同一回合（retryBranch）时扫描到该 shelved 会话。
- 影响：该 shelved 分支被跳过或以 loss of unpasted 的方式重开；重试的 run 不再以 asUnpasted 走 -p，导致与 seq 2 相同的模式/缓存错配。
- 修复方向：shelved 循环读出 s.unpasted，放行条件加入 `s.unpasted`，并在 3824 的字面量里补 `unpasted: s.unpasted`。

### 129. cutBefore 把目标行在会话首行时返回 0，被 cutSessionWhere 当作“未找到”而必然超时失败

- 位置：`internal/gateway/claude_subscription.go:4190`、`internal/gateway/claude_subscription.go:4195`、`internal/gateway/claude_subscription.go:4144`、`internal/gateway/claude_subscription.go:4145`
- 严重度：中 · 置信度：medium
- 现象与证据：cutBefore 对某 uuid 行找到后返回 `bytes.LastIndexByte(b[:end-1], '\n') + 1`（4195）；当该行就是文件第一行时 LastIndexByte 返回 -1，结果为 0。而 cutSessionWhere 里 `end := at(b, last); if end <= 0 { continue }`（4144-4146）把 0 与 -1 一起当作“还没找到”，重试到 cutWait(2s) 后仍报 `... isn't in session ...`。
- 触发：cutSessionBefore / cutReply 的 uuid 恰为会话文件第一行（新建会话首条 assistant 行或首行即目标行时），调用方走 cutSessionBefore(<-p 分支 cutSessionBefore) → cutSessionWhere。
- 影响：本可成功切出的分支永远失败：调用方要么等满 2s 再退回“整段对话重放”，缓存前缀全失，要么分支被丢弃。
- 修复方向：cutBefore 找不到时返回 -1；cutSessionWhere 区分“未找到(-1)”与“有效切点(>=0，含 0 表示整文件不保留)”，或让 cutBefore 在 0 时返回特殊有效值/直接返回空内容表示。

### 130. Cline 非流式回复被 64MiB LimitReader 静默截断，读取出错也把半截 body 当正常回复返回

- 位置：`internal/gateway/cline_envelope.go:31`、`internal/gateway/cline_envelope.go:39`
- 严重度：中 · 置信度：high
- 现象与证据：b, err := io.ReadAll(io.LimitReader(res.Body, 64<<20))；LimitReader 到上限即返回 EOF（err==nil），后续 topGet(b,"success") 取不到 true/false 就 return set(b)，把被截断的 JSON 原样当 200 回复；err != nil 分支（第 39-41 行）同样 return set(b)，把读了一半的 body 当成功体返回，吞掉真实读取错误。
- 触发：Cline provider 返回超过 64MiB 的非流式 JSON 长回复，或读 body 中途连接被重置。
- 影响：客户端收到 200 的截断 JSON 无法解析；读取错误被吞，日志与上游都看不到失败。
- 修复方向：读上限+1 字节并在 len(b) > 64<<20 时返回 502 错误 JSON；err != nil 时也返回 502/错误体，不要 set(b) 半截数据。

### 131. codexMgmtUsage 只取前两个非 model 窗口作为 primary/secondary，多余窗口静默丢弃；且 spend_limit 识别依赖 Limit>0 与固定 Name，缺失时被当普通 rate 窗口

- 位置：`internal/gateway/cliproxy_mgmt.go:301`、`internal/gateway/cliproxy_mgmt.go:306`、`internal/gateway/cliproxy_mgmt.go:312`、`internal/gateway/cliproxy_mgmt.go:330`、`internal/gateway/cliproxy_mgmt.go:337`、`internal/gateway/cliproxy_mgmt.go:352`
- 严重度：中 · 置信度：medium
- 现象与证据：codexMgmtUsage（301-341）遍历 ws，把 `w.Model=="" && w.Name==CodexSpendLimit && w.Span==0 && w.Limit>0` 识别为 spend_control，否则在 `w.Model != "" \|\| len(main)==2` 时 continue——即 Model 为空的所有非 spend 窗口只取前 2 个，其余丢弃。若账户卡有第三类窗口（如 Codex 同时返回 5h/weekly + 额外模型/额度窗口），后面的被静默忽略；若 spend 窗口 Limit 为 0/未填或 Name 稍有不同，会被当作 rate_limit 窗口输出 used_percent（可能值为 0-100 但语义错位）塞进 primary/secondary。另 338 行 `spend["used_percent"].(float64) >= 100` 假定 codexMgmtSpend 一定产出该键（确实产出），但若 w.Limit<=0 未识别时无影响。
- 触发：Codex 配额卡包含第三个非 model 窗口，或 spend_limit 窗口的 Limit 字段缺失/为 0；T3 Code 通过 CLIProxyAPI 风格读取该账户 usage。
- 影响：T3 Code/CLIProxyAPI 客户端看到被截断或错位的 rate_limit 窗口（丢失后面的窗口，或 spend 被当时间窗百分比），显示的额度/重置时间不正确。
- 修复方向：按 span/Name/Unit 分类输出而非按顺序截前两个；spend 窗口以 Name==CodexSpendLimit 识别且不强依赖 Limit>0（Limit/Amount 缺失时跳过或给空对象），把其余空 Model 窗口按 span 映射到对应字段而不是静默丢弃。

### 132. codexModels 对 identified 但 Authorization 为空的调用直接 401，破坏本机无 key 的模型目录访问

- 位置：`internal/gateway/codex_backend.go:2873`、`internal/gateway/codex_backend.go:2899`、`internal/gateway/codex_backend.go:2901`、`internal/gateway/lan.go:804`、`internal/gateway/lan.go:990`
- 严重度：中 · 置信度：medium
- 现象与证据：keepCodexListAuth（2873-2893）无论 identified 成功与否都给 context 写入 codexListAuth key（identified=false 或 Authorization 不是 bearer 时为空串）。lanGuard 在 remote\|\|managedKey 时调 identifyCaller（lan.go:804）；if ok=false 仍保留 key present。codexModels 在 2899 看到 `kept==true && auth==""` 即 writeError(401, "a ChatGPT sign-in is required for the Codex backend model list") 并 return（2901）。而 tests 里的本机从 loopback 无网关 key、或携带非 bearer 登录（x-api-key/x-goog-api-key/x-openai-actor-authorization 被 2909-2911 清掉）的请求此时 auth 为空。
- 触发：无浏览器、无网关 key 的本机 loopback 请求 GET /backend-api/codex/models（或用 x-api-key 头携带而非 Authorization: Bearer），lanGuard 未识别 key。
- 影响：Codex 模型目录读取返回 401，picker 退化为本地配置，magpie 模型不出现在目录中；而设计上本机访问不应被要求「a ChatGPT sign-in」。
- 修复方向：只在 remote/shared 且 identified 时要求 auth；loopback 本机无 key 时回退到 cached 列表或无 auth 列表逻辑（不再因 kept==true 且 auth=="" 直接 401），或保持原请求 Authorization 透传。

### 133. codexCompact 在 previousModelCompaction 时对 401/403/429 也本地兜底返回 200 摘要，吞掉凭据/限额错误

- 位置：`internal/gateway/codex_backend.go:4481`、`internal/gateway/codex_backend.go:4532`、`internal/gateway/codex_backend.go:4383`
- 严重度：中 · 置信度：medium
- 现象与证据：previousModelCompaction(r, body) 为真（compaction.reason 为 model_downshift/comp_hash_changed）时，`if prev && local == "" && (rec.status >= 400 \|\| err != nil)`（4481-4493）无条件 localSummary 并把 rec 重置为 200/empty；4532 又兜底一次。这里不区分 401/403/429（凭据失效/限额）与 5xx，同样 roleRefused 在 4458 也会被绕过（prev 分支先命中）。
- 触发：Codex 在线程切到更小窗口模型/compaction hash 变化之前对旧模型做 previous-model compaction，旧模型/账号返回 401（令牌失效）、403（账号被禁或暂停）或 429（限额）。
- 影响：真实错误被静默吞掉并返回 200 的本地摘要，用户看不到凭据/限额问题，后续请求继续失败；失败也未计入 compactFails 与 usage 的失败态。
- 修复方向：在 prev 兜底前先对 401/403/429 及 failQuota/failCredit 类错误直接返回/记录，仅对 5xx/超时/模型不可用情形本地兜底；至少把这类失败记入 compactFails/usage 并在响应错误中体现。

### 134. codexCompact 把客户端取消（Codex 断开）记入 compactFails，3 次取消后同一对话 5 分钟内被 400 拒绝

- 位置：`internal/gateway/codex_backend.go:4592`、`internal/gateway/codex_backend.go:4601`、`internal/gateway/codex_compact_guard.go:73`、`internal/gateway/codex_compact_guard.go:83`
- 严重度：中 · 置信度：high
- 现象与证据：codexCompact 在 `if client.Err() != nil`（Codex 已离开/取消）时执行 `s.compactFails.failed(key, 499, why)` 并 return（4592-4603）。compactFails.failed 只排除 401/403（compact_guard.go:83-86），499 被计入失败并刷新 last；达到 compactFailsMost=3 后 held(key, model) 在 compactHeldFor=5min 内为真，4378-4382 直接 writeError 400。注释描述 guard 针对「failing 的摘要请求」，但这里把客户端取消也当失败。
- 触发：同一 prompt_cache_key 对话在 5 分钟内 3 次被 Codex 取消/断开（client context 取消）而触发 compaction 的 client.Err()!=nil。
- 影响：5 分钟内合法的 compaction 被 400「Couldn't compact the conversation...」拒绝，Codex 对 400 不重试，对话无法压缩。
- 修复方向：client.Err()!=nil 分支不计入 compactFails（或 failed() 对 499 这类客户端取消显式忽略），只记日志/取消行；仅上游真实失败计入 guard。

### 135. codexHolds 的 overload 条目丢失 x-codex-* 头与 Content-Type，过期项只在命中时清理

- 位置：`internal/gateway/codex_held.go:147`、`internal/gateway/codex_held.go:170`、`internal/gateway/codex_held.go:204`、`internal/gateway/codex_held.go:98`
- 严重度：中 · 置信度：medium
- 现象与证据：noteCodexOverload 构造 codexHold 时只写 until/status/why/body，不保存 header 的 x-codex-* 和 Content-Type（对比 noteCodexHold 97-103 行保存 codex: windows 与 ctype）。writeCodexHeld 的 overloaded 分支（204-205）直接 writeError，丢失 x-codex-* 窗口头；rate-limit 路径（207-212）会回写这些头。另外 codexHeld（163-175）只删除自己命中的那个 key 的过期项，codexHolds.m 里其他过期键在无对应请求时不回收。
- 触发：ChatGPT 后端对某账号/模型报 overloaded（vendorOverloaded），noteCodexOverload 写入 hold 后，后续请求由 writeCodexHeld 的 overloaded 分支应答；或长期运行留下大量不再命中的旧 key。
- 影响：Codex 客户端拿不到 overload 响应的 x-codex-* 窗口信息，与 rate-limit 路径行为不一致；codexHolds.m 的过期条目不被回收造成缓慢内存滞留。
- 修复方向：在 noteCodexOverload 复用 noteCodexHold 的 header 提取（保存 x-codex-* 与 Content-Type），writeCodexHeld 的 overloaded 分支同样回写这些头；codexHeld 读取时或定时清理全部过期项。

### 136. codexTurnState 仅在 byState>4096 时清理，byTurn 残留；codexTurnStateOf 接受过期与跨 turn 的 X-Codex-Turn-State

- 位置：`internal/gateway/codex_turnstate.go:73`、`internal/gateway/codex_turnstate.go:102`、`internal/gateway/codex_turnstate.go:114`
- 严重度：中 · 置信度：medium
- 现象与证据：heardCodexTurnState 只在 `len(codexTurnStates.byState) > 4096` 时清理 byState/byTurn 过期项（73-84）；byTurn 的写入不依赖 byState 阈值，可能无界增长。codexTurnStateOf 对 byState 命中仅检查 `o.acct == acct && now.Sub(o.at) <= codexTurnStateFor`（不校验当前 turn 是否与 o 的 turn 相同）；byTurn 命中检查过期只是不返回，跨 turn 复用同一 state 会被上游视为同一 turn 的延续。
- 触发：长期运行下大量带 x-codex-turn-state 的响应/大量 thread turn；或客户端/中间层在同一账号上复用上一个 turn 的 X-Codex-Turn-State 头。
- 影响：byTurn 过期条目不回收（内存缓慢增长）；过期或跨 turn 的 state 可被发往上游，错误关联成旧 turn 的 continuation，影响路由/配额/缓存归属。
- 修复方向：codexTurnStateOf 的 byTurn 分支也判断 `now.Sub(o.at) > codexTurnStateFor` 后删除并返回 ""；byState 命中时校验 turn 归属（记录并比较 turn）；清理改为无论阈值定期进行。

### 137. continuation.unecho 的状态匹配以字节前缀比较：若续写回显的文本在前缀处被截断（echo 带尾部空白被 trim 后，上游从 trim 位置继续而非从 echo 开头），seen 不匹配 echo 前缀则整段（含 echo 部分）都当作新文本发给客户端，导致重复

- 位置：`internal/gateway/continuation.go:452`、`internal/gateway/continuation.go:507`、`internal/gateway/continuation.go:512`、`internal/gateway/continuation.go:518`
- 严重度：中 · 置信度：medium
- 现象与证据：prefillText 用 `strings.TrimRightFunc(c.text.String(), unicode.IsSpace)` 去掉尾部空白作为 echo；由上游（如 Anthropic prefill）把 echo 发回时通常原样回显 trim 后的文本，unecho 正常剥离（`strings.HasPrefix(c.seen, c.echo)` 时只取剩余）。但如果上游在回显中包含被 trim 掉的尾部空白（例如原文本以 "\n" 结尾，echo 去掉了，上游却把 "...\n" 回显），seen 会是 echo + "\n" + 新内容，`strings.HasPrefix(c.seen, c.echo)` 为真，剩余 `"\n" + new` 发出——OK（多一个换行）。如果上游的回显被规范化（例如把 echo 中的 CRLF 变成 LF，或去重空白），则 seen 不以 echo 为前缀，也不以 seen 为 echo 前缀，`else { s = c.seen }` 会把整个回显（含客户端已有文本）当作新内容发出，造成回复文本整段重复。Anthropic/DeepSeek prefill 是否原样回显并不可控，这是已知的现实风险（不同 vendor 的空格/换行规范）。
- 触发：截断续写时上游模型回显 prefill 文本但对空白做了规范化（例如多个空行折叠），与 echo 不完全字节一致。
- 影响：客户端收到重复的整段文本（之前已有文本再次出现），输出乱码。
- 修复方向：在 echo 失配时做容差匹配（如按空白归一化比较，或比较去空白后的前缀），至少检测 seen 是否“近似” echo；或者只发 echo 之后的尾部，不重发全文。

### 138. continuation.streamTranslated 中 continuation.possible()/再次尝试状态在首轮失败于 200 但非 SSE（didNotStream）分支时未重置 cont.resume，且 resp 的整体继续条件只按 cut 判定，可能把‘上游返回整包而非流’当成截断去续写

- 位置：`internal/gateway/continuation.go:430`、`internal/gateway/continuation.go:438`、`internal/gateway/continuation.go:732`
- 严重度：中 · 置信度：low
- 现象与证据：流式请求但上游返回非 SSE 200（!sse）：读取 1MB body，failed = p.Name + " " + didNotStream + ...；`if !cont.resume { return writeError(...) }`，若处于 resume（上一轮被截断的续写）则不立即返回，failed 置为“did not stream”，然后进入下面的错误处理：`if errSent \|\| p.PassesErrors() \|\| !cont.again(failedStatus, failedCode, again, r.Context())`。failedStatus 为 0（非 HTTP error path），cont.again 检查 code==""/status 0/again<streamRetries/ctx ok/possible()，若 possible() 仍为真会再次 resume 重试（same mode）——对非流式响应做 prefill 续写大多会被上游当普通请求再回答一遍，cont 继续可能再次拼出重复文本。这只是边界（上游临时返回非 SSE）。更明确的 bug：`if err == nil { request.Free = free; ...}` 在 resume 失败后不重置；且 `u.RequestID = requestID(res.Header)` 每轮覆盖。低。剔除。
- 触发：n/a
- 影响：n/a
- 修复方向：n/a

### 139. copilot_opaque 流式解析只处理到换行，末行无换行时 reasoning_opaque 丢失

- 位置：`internal/gateway/copilot_opaque.go:283`、`internal/gateway/copilot_opaque.go:259`
- 严重度：中 · 置信度：medium
- 现象与证据：look() 用 bytes.IndexByte(t.buf, '\n') 切行；Read() 的 EOF 分支（第 259-263 行）只有 t.whole 时才调用 readWhole。SSE 流的最后一条 data: 行若没有结尾换行（EOF 时仍留在 t.buf 里），永远不会传给 readChunk，最后一 chunk 里的 reasoning_opaque 与 tool_call id 不会保存。
- 触发：Copilot Chat 上游返回的 SSE 在最后一个 data: 事件后没有换行就 EOF。
- 影响：该 tool_call 的 reasoning_opaque 不落盘，下一轮 Copilot 打不开之前的推理，丢失工具调用间的模型思维。
- 修复方向：Read() 在 err == io.EOF 且 !t.whole 且 !t.done 且 len(t.buf) > 0 时把剩余 buf 当作一行送 readChunk 后再收尾。

### 140. decide.go 的 readJev 对 effort 答案不给 Type 时 `a.Type == ""` 且 Score 为 0 会被读成最低档 low 并当作已答

- 位置：`internal/gateway/decide.go:304-314`、`internal/gateway/decide.go:362-366`、`internal/gateway/decide.go:367-375`
- 严重度：中 · 置信度：medium
- 现象与证据：`case k != "effort" && (a.Type != "" && a.Type != "choice" \|\| a.Choice == ""), k == "effort" && a.Type != "" && a.Type != "score": declined[k] = ...; delete(out.Answers, k)`。当 effort 答案形如 `{"score":0}` 而类型字段缺失（`a.Type == ""`）时，`k == "effort" && a.Type != "" && ...` 为 false，不会进入 declined，`out.Answers["effort"]` 保留；随后 362-366 `i := int(math.Round(a.Score)); ... v.Effort, v.Score = jevLevels[0].effort, a.Score` 把它读成 `low` 且 `rated=true`，`effortFailed` 不触发。类似地 `a.Choice==""` 的 intent 答案被 `a.Choice == ""` 判 declined 正确，但 effort 的缺失 type/缺失 score（`Score` 零值）无区分。
- 触发：一个 decision provider 对 `effort` 问题返回没有 `type` 字段且 `score` 缺省/为 0 的答案（如某些 relay 裁掉 type）。
- 影响：用户设置的 `Effort auto` 会被无条件当低档，模型收到低 reasoning 而非按实际；无 `type` 的错误结构被当有效答案且不触发 `effortFailed` 日志。
- 修复方向：对 `k == "effort"` 要求 `a.Type == "score"` 或显式 `a.Score` 字段存在（用 `*float64` 接收区分缺省 vs 0），缺 type 且缺 score 时计入 declined。

### 141. decide.go 的 jevLevelled 缓存键只含 model+intents 而不含 provider，且 `levelled.m` 无容量上限；多 provider 同名 intents 共享错误分类结果

- 位置：`internal/gateway/decide.go:424-445`、`internal/gateway/decide.go:438-492`
- 严重度：中 · 置信度：medium
- 现象与证据：`key := model + "\x00" + strings.ToLower(strings.Join(intents, "\x00"))` 只把 model 名（不是 provider ID）和 intents 拼接成缓存键，`levelled.m[key] = l` 永久保存且从不清理。两个不同的 decision provider 若提供同名 model（Jev 的 `jev-latest` 与另一 relay 的 `jev-latest`）或同一模型在更换 base URL/endpoint 后能力不同，`jevLevelled` 会直接返回先前 provider 的 `levels`/`work` 缓存结果（不再向新 provider 询问），导致该组被错误判定是否 levels 或错误的工作量评分。同时 `levelled.m` 没有容量 prune（与 classify 的 4096 清理不同），在长期运行并频繁编辑组 intents 时会无界增长。
- 触发：用户配置了两个 provider 均提供同 id 的 decision model（或把同一 provider 的 base 换到不同行为的 relay），组规则 intents 不变时切换 provider；或长期编辑多条组 intents 组合。
- 影响：分类器对 intents 的“是否等级/工作量”判断沿用错误 provider 的结果，影响 Effort auto 与级别选择；levelled map 内存随不同 intents 组合泄漏。
- 修复方向：缓存键加入 provider ID（`p.ID+"\x00"+model+...`）或 base 指纹；给 `levelled.m` 加容量上限+按时间淘汰，并在 provider settings 变更时清空。

### 142. askDecideTries 用 context.Background() 派生 classifier 超时，不继承请求的取消/截止时间，客户端断开后仍向决策模型继续发起远端调用并占着 key/预算直到超时

- 位置：`internal/gateway/decide_group.go:447-481`、`internal/gateway/decide_group.go:375`
- 严重度：中 · 置信度：medium
- 现象与证据：`func (s *Server) askDecideTries(wait time.Duration, cs []candidate, ...) (v verdict, err error) { full := classifyTimeout(); ctx, cancel := context.WithTimeout(context.Background(), wait); defer cancel(); for _, c := range cs { if ctx.Err() != nil { break } ... s.askJev(context.WithValue(ctx, decideSeat{}, c), ...) } }`。`context.Background()` 不继承上游（`askWaited(ctx)` 调用链中的 r.Context()）。`askWaited` 用 `min(classifyTimeout(), left)` 给每层，但请求 r 被取消后 `askDecideTries` 的 ctx 仍存活直至 `wait` 到期；每轮 `askJev` 内的 `s.systemOne` → `postDecideSent` 以该 ctx 发出 HTTP 请求（`p.Do`），会真正发给 vendor；而且在取消的请求里还会把一个候选 rest（`s.decideFailed`）记上（因 `askJev` 返回的 err 是 context deadline exceeded，`askDecideTries` 走 default 分支 `s.decideFailed(c, http.StatusBadGateway, ...)` 把它当作 502 错误 rest 账户）。
- 触发：一个带路由组的请求在 classifier 等待期间被客户端取消（agent 断开/超时），`askWaited` 调 `askClassifierIn` → `askDecider`/`askDecisionGroup` → `askDecideTries`。
- 影响：取消后仍继续向 vendor 发付费调用直到 `wait`；更严重的是若 `askJev` 因 ctx 结束返回 deadline 错误，`askDecideTries` 的 `case errors.As(err, &refused)`/`answerError`/`context.Canceled` 都不匹配 context.DeadlineExceeded，走 default `decideFailed(c, 502, nil, err)` 把正常候选当作 502 失败并可能 rest（取决于 retryable(502) 为 true → restAfter 记休息），错误地把好账户打入冷却。
- 修复方向：从调用方传入 `context.Context`（`askWaited(ctx)` 的 ctx）并用 `context.WithTimeout(parent, wait)`；在 `askDecideTries` 中对 parent 取消时直接返回、不 `decideFailed`。

### 143. Volcengine 图片生成 URL 基址顺序与 arkRoot 相反，图片请求落到 Chat 基址

- 位置：`internal/gateway/draw_volcengine.go:173`、`internal/gateway/draw_volcengine.go:68`、`internal/gateway/video.go:253`、`internal/gateway/native.go:173`
- 严重度：中 · 置信度：high
- 现象与证据：drawArk 用 cmp.Or(p.MediaBase(), strings.TrimRight(p.Base(provider.Chat), "/"), strings.TrimRight(p.Base(provider.Responses), "/")) + "/images/generations" 拼地址，Chat 基址排在 Responses 之前；同文件 arkRoot(p)（第 67-69 行，video.go:253 与 native.go:173 都用它）是 cmp.Or(MediaBase, Base(Responses), Base(Chat))，Responses 在前。同一 provider 同时配置 Chat 与 Responses 基址且路径不同时，两处给出不同根。
- 触发：provider 为 Ark（MediaAPI=ark 或 host 为 ark.*.volces.com）且同时填了不同前缀的 Chat 与 Responses 基址（例如 Responses=/api/v3、Chat=/api/v3/chat），客户端调用 POST /v1/images/generations。
- 影响：drawArk 把图片请求发到 Chat 前缀下的 /images/generations，Ark 返回 404 或非 API 页面，绘图失败（视频/原生路由走 arkRoot 正常）。
- 修复方向：第 173 行改为 url := arkRoot(p) + "/images/generations"，与 video.go/native.go 共用同一基址计算。

### 144. effort_accounts.takesEffort 只用 `c.p.Account != nil` 才检查拒绝记录和账户等级列表，key 形式的候选永远返回 true；对 key 型 provider 的 `Unsupported value` 400 响应不会降级 effort 也不会重试其他 key

- 位置：`internal/gateway/effort_accounts.go:63-84`、`internal/gateway/effort_accounts.go:88-93`、`internal/gateway/effort_accounts.go:202-210`
- 严重度：中 · 置信度：medium
- 现象与证据：`func takesEffort(c candidate, e string) bool { if e == "" \|\| c.p.Account == nil { return true } ... }`；`effortMate(left, c, e)` 也要求 `x.p.Account != nil`。因此对于多 key 的 API provider（`Account==nil`、`Key!=""`）——Ollama 云、MiniMax、Synthetic 或仅由 key 提供的 OpenAI 兼容 relay——即使某个 key 的模型返回 400 "Unsupported value: 'high' is not supported"，`effortMate` 返回 -1，`noteEffortRefused` 记忆的键 `c.who()+"\|"+c.model` 也因 `takesEffort` 早退 `c.p.Account==nil` 而不再读取，下一次请求仍把同一 effort 发给同一 key；同时 `takesTier`/`tierMate` 同样 `c.p.Account == nil` 直接 `return true`。
- 触发：一个由 API key 提供的 relay/云 provider 配置了 2 个 key，其中一个 key 的模型不支持 reasoning effort high（返回 400 unsupported value）；请求带 reasoning_effort=high 时首选到该 key。
- 影响：每次请求都会首选到不支持的 key 得到 400（或由上层回退到其他 key 但每次浪费一次调用并可能对该 key 记失败）；tierMate 对 key 提供的账户也不会换 key 去支持 Ultrafast 的键。
- 修复方向：把 `c.p.Account == nil` 的限制改为按 `c.who()` 查找 `effortRefusals`（key 也有唯一 who），并让 `effortMate` 接受同 provider/model/effort 的其他 key；takesTier 对 key 的 `Account.Tiers` 不可用时从 provider 模型元数据的 tiers 读取或保持 true 但让 tierMate 在 `Tiers` 未知时跳过。

### 145. perKeyEvery 在账号分支把 noURL 候选漏掉，导致协议不匹配的 provider 账号静默消失

- 位置：`internal/gateway/fallback.go:482-519`、`internal/gateway/fallback.go:548-556`
- 严重度：中 · 置信度：medium
- 现象与证据：账号分支（`if p.Account != nil`）只返回 `out, nil, left, barred`，从不使用 `noURL`；而 keys 分支（551-556 行）在 `len(on)==0 && len(barred)==0` 时生成 `candidate{p:p, model, rest:p.ID, noURL:noURL}` 幻影候选用于在 UI 标出“所有 key 都指向 provider 没有 URL 的协议”。账号分支若 `p.AccountsFor` 因 provider 无对应协议 URL 返回全部 off/unlisted（或 p.Account 存在但路由协议无 URL），会直接返回空 out/aside/left/barred 且不标 `noURL`，上层只看到空计划。`capHoldOf` 之外，`keys` 分支的 `noURL` 候选在 568 行 `sort.SliceStable(out...)` 之后 570 行 `out[0].p.KeyProtocol` 取值前是安全的，因为 `len(on)>0` 才走到 557；但账号分支缺少同类 noURL 兜底，且 551 行的兜底在账号分支根本不存在（函数 486 行早返回）。
- 触发：一个 subscription provider（`p.Account != nil`）全部账号因 `p.AccountsFor` 前的 `p.Serving`/URL 筛选返回空列表（比如 provider 只配置了 Chat URL 但请求的模型/source 是仅为另一协议配置的账号）。
- 影响：`plan` 的 `pl.order` 为空且无任何 `pl.left` 解释，请求得到笼统的 503 "no key or account of ... may be asked" 而非说明“没有该协议的 URL”，用户无法从 Routing 页诊断；同时 `plan` 的 CapStop 分支（678 行）对此空计划不生效，fallback 静默继续。
- 修复方向：账号分支在 `len(out)==0 && len(aside)==0 && len(left)==0 && len(barred)==0` 时同样检查 provider 的协议 URL 并生成带 `noURL` 的候选，或在 `AccountsFor` 返回空时回退到整 provider 的 candidate 并标注原因。

### 146. perKeyEvery 的 out 按 keyFit 排序后以 out[0].p.KeyProtocol 为基准建池，排序会改掉用户 rank 顺序并破坏 “In order” 语义

- 位置：`internal/gateway/fallback.go:568-576`、`internal/gateway/fallback.go:469-475`、`internal/gateway/fallback.go:444`
- 严重度：中 · 置信度：medium
- 现象与证据：`sort.SliceStable(out, func(i, j int) bool { return keyFit(out[i].p, model, from) < keyFit(out[j].p, model, from) })` 后 `for _, c := range out { if c.p.KeyProtocol == out[0].p.KeyProtocol { pool = append(pool, c) } else { aside = append(aside, c) } }`。这使 keyFit 相同的 key 保持原顺序，但 `keepAtOnce(p.AtOnce(), out, aside)` 已在 `perKeyBarred`（386 行）对 perKeyEvery 返回的 out/aside 做了截取；由于 perKeyEvery 是在 perKeyBarred 内部调用的（先 perKeyEvery 再 keepAtOnce），所以 `keepAtOnce` 的 `byRank` 用的是 `c.rank`（来自 `keyCandidate` 的 `k.Rank`），这没问题。但 `perKeyEvery` 直接对 `out` 做 keyFit 排序发生在 `keepAtOnce` 之前，`pl.order` 的 `weigh` 会以排后的顺序作为“In order”基础；对 `Routing=Ordered` 的 provider，用户期望按 rank 顺序而非按 keyFit 重排。`keyFit` 的注释只承诺“适合的协议池排前、其它作为 aside 之后按适合度”，并不该改变同一协议池内或 In order 的键序——实际 568 行排序对同协议同 fit 稳定，但对不同协议 key 会先按 fit 排再切池，等于把 In order 的键序改了。
- 触发：一个 provider 的 keys 同时有 Chat 和 Anthropic 协议（`KeyProtocol`），用户按 rank 把 Anthropic key 放第一，请求是 Anthropic 协议（`from=Anthropic`）且 `Routing=Ordered`。
- 影响：In order 路由仍会用 keyFit 把 Anthropic key 排前（符合注释：适合的键先走），但当 `from=Anthropic` 而 model 是 GPT 时 `keyFit` 对 Chat 返 2、Anthropic 返 2，`out[0].p.KeyProtocol` 取决于稳定排序后原 rank 顺序，可能把另一协议键误当主池、其余设 aside，路由顺序未按用户 rank 拉开与预期不符。更实际的是当 `keyFit` 相等时 `out[0]` 依赖稳定排序，切换请求协议会切换“主池”基准，`keepAtOnce` 的 AtOnce 名额分配随协议而变（rank 靠后的键可能因协议池基准不同被保留或成 reserve）。
- 修复方向：将 `keyFit` 作为键的排序主键但保留同 fit 时的 rank 比较（`if fi != fj return fi < fj; return out[i].rank < out[j].rank`），并明确 `sort.SliceStable` 不改变 In order 的 user rank（或仅在 `from` 对应协议恰好 1 种时使用）。

### 147. quotaHeld 对 402 Payment Required 且无 vendor 文案的配额休息返回 false，而 timedHeld 只认 429；导致该类休息账号不被整组早拒，每个请求仍被送去尝试

- 位置：`internal/gateway/fallback.go:1849-1870`、`internal/gateway/fallback.go:1892-1913`、`internal/gateway/fallback.go:1988-1998`
- 严重度：中 · 置信度：medium
- 现象与证据：`quotaHeld` 要求 `r.Why == failQuota \|\| r.Why == failCredit`、`quotaStatus(r.Status)`（429/402）且 `r.said != ""` 才计入；`timedHeld` 要求 `vendorTimed(r)` 即 `r.Status == 429` 且 By 是 retry-after/resets；`overloadHeld` 只允许 overload/vendorTimed/quota 且仍需 overload 分支命中。一个 402 Payment Required（`quotaStatus` 为真）被 `restAfter` 记为 failQuota 但 body 无 message（`r.said==""`）的候选：`quotaHeld` 因 `r.said==""` 返回 false，`timedHeld` 因 Status!=429 返回 false，三者皆不早拒；该休息候选在每个请求中仍被作为 cands[0] 尝试（`probeOne` 只留一个 resting 仍会选它），重复 402 往返。
- 触发：一个上游返回 HTTP 402 Payment Required 且响应体无 message（或 message 为空）的账户被标记 failQuota 休息（quotaStatus 认可 402），该休息持续期间每个请求都会再被送到它。
- 影响：休息期间每个请求都被送到已明确无额度的账号，浪费一次往返与延迟；若该账号是组内唯一成员，agent 得到反复 402 而不是带 Retry-After 的早拒。
- 修复方向：让 `quotaHeld` 对 `r.Status == http.StatusPaymentRequired` 不要求 `r.said != ""`（或把 `vendorTimed` 扩展到 402），并把 `overloadHeld` 的 `failQuota` 分支视为可 hold。

### 148. noteAskedResting/askedLately 以 restKey（provider 或 provider@user）为键，未区分 model；模型级休息被记后会把同 provider 其他模型在 handOnEvery(30s) 内也视作“刚问过”

- 位置：`internal/gateway/fallback.go:2100-2126`、`internal/gateway/fallback.go:2176-2183`
- 严重度：中 · 置信度：medium
- 现象与证据：`restingUntil.askedResting[c.restKey()] = now` 与 `at, ok := restingUntil.askedResting[c.restKey()]` 均用 `restKey()`，而 `restingOf`/`briefLeftOf` 用的是 `restID()`（`restKey/model`）判断具体模型休息。`nextBrief` 调用 `askedLately(m)` 时若同 provider/账户的另一个模型刚刚因 brief 被 note，也会被判为最近问过，即便该模型的休息是独立的模型级 rest。
- 触发：同一 provider/账户有两个模型 m1、m2 都处于 failRate 休息；请求 A 在 `nextBrief` 中抽到 m1 并 `noteAskedResting(m1)`（写 restKey），紧接着 30 秒内请求 B 的 `briefLeftOf` 里 m2 也是候选但 `askedLately(m2)` 为 true。
- 影响：m2 在 30s 内不被探活，增加失败到恢复的延迟；rest 恢复路径上的 `delete(restingUntil.askedResting, key)`（routing.go:252）用 restKey 一致但不同模型无法分辨。
- 修复方向：`askedResting` 用 `c.restID()` 做键（与 `restOf` 检查顺序：restKey 存在时也按 restKey+model），并在 `restingOf`/`briefLeftOf` 取 `restID` 时同步。

### 149. takeSlowAsk 持有的 slowAsks 标记直到整次请求结束才 via defer 释放（候选 continue 路径不提前 let），流式请求会长期阻塞同模型其他组的探活

- 位置：`internal/gateway/fallback.go:2140-2155`、`internal/gateway/fallback.go:2161-2166`
- 严重度：中 · 置信度：medium
- 现象与证据：`takeSlowAsk` 在 `restingUntil.note[id].Why == failSlow` 时设置 `slowAsks[id] = true` 并返回 `id`；调用方 `gateway.go:4954-5016` 用函数级 `var slowAsk string` + `defer` 释放，但循环内发生 `continue`（如 5002-5016 的 `takeSlowAsk` 成功后继续、或 5057-5073 的 `continue`、或 5128-5130 继续下一 cands）时 `slowAsk` 仍持有，靠 defer 直到整个 serve 返回才 let；期间若对另一候选 `c.restID() != slowAsk` 则 5003-5006 先 letSlowAsk。真正泄漏路径：`takeSlowAsk` 返回 `ok=true` 后 `gateway.go:5011-5012` 赋值 `slowAsk=held`；若随后 `letSlowAsk` 在 5004 前的 `continue` 分支（如 4996 lanUnreachable、5035 busyHere→不 continue、5041-5057 的 continue 在 5003 之后? 顺序是 5003 先于 continue）——检查 5003-5006 在 4996-4998 的 lanUnreachable `continue` 之前未执行！即：若 `slowAsk` 已持有候选 A，下一轮循环到 i+1 时若 `lanUnreachable(c.p)` 为真，代码在 4996-5001 直接 `continue`，**跳过 5003 的 `letSlowAsk`**，也未重置 `slowAsk`；进入再下一轮时 `slowAsk != ""` 且与新候选 restID 不同则 5003 释放。但若紧接着的候选恰好 restID 相同（同 model 的另一个 key？restID 是 restKey+model 不同 restKey）——不会。真正缺陷是 `slowAsk` 只在函数返回 defer 或 5003 切换时释放，若持锁期间所有后续候选都是 `continue`（lanUnreachable、busyAt、laneMate、takeSlowAsk ok=false 的 continue）并且最终函数结束后才释放，期间其他 goroutine 的 `takeSlowAsk(A)` 都返回 `ok=false`，将它们挡在 A 外直到整个请求完成——可能数分钟（流式响应全程持有 `slowAsk`，注释说「given back as another candidate is asked or the request ends」，但请求可能持续很久）。
- 触发：调用方在拿到 held 非空后 HTTP 客户端断开让 handler 提前 return 某分支没走到 `letSlowAsk`；或将来新增分支遗漏。
- 影响：同模型（restID 相同）的其他组/请求在整个长流式请求期间被 `slowAskedSaid` 跳过，直到首个请求结束；若首请求是 4 分钟以上的流，模型恢复后的探活被延迟数分钟。
- 修复方向：把 `takeSlowAsk` 改成返回 `release func()` 并在调用方 `defer release()`，或在 `takeSlowAsk` 内用 `sync.Once` 闭包绑定自动释放并加超时（如 `time.AfterFunc(2*firstToken, letSlowAsk)`）。

### 150. serve 中 hw.slow 触发后 lastCut 重试时对 i-- 未 reset try 状态，可能重复追加失败 trie 或状态串扰

- 位置：`internal/gateway/gateway.go:6318-6339`、`internal/gateway/gateway.go:5770-5777`
- 严重度：中 · 置信度：medium
- 现象与证据：hw.slow&&lastCut 分支设置 lastCutDone=true, freshNext=r.Context().Err()==nil 后 6336 `if freshNext { i--; continue }` 重试同一 candidate。但外层循环顶部会再 s.trace.update(tr, append Try{...})（5770-5772），上一条 slow 的 try 已被 watched.attempt+update 记账；该分支没有像 errMoved 那样 pop 之前 Try，而是新建一条，因此同一 candidate 的 cut 尝试与前一条 slow try 都会保留（预期可能如此）。真正的缺陷：当 freshNext 为 false（ctx 已取消）时未 break 或设置 call.Status，落入 6340 后续检查 `if hw.budgeted \|\| isGroup && ...`，若都不满足则 6349-6353 把错误塞进 other 并 `continue`——可 6336 前刚设置 freshNext，若 r.Context().Err()!=nil 则 freshNext=false，循环继续到下一 candidate 时 r.Context() 已取消，重复外部处理。
- 触发：最后候选流式超时（firstToken 无输出），客户端此时取消（ctx.Err()!=nil），freshNext=false；分支不 break，落入后续逻辑继续迭代并尝试调用下一个（无 next）或重复计错。
- 影响：取消后的请求仍继续尝试后续候选、产生多余上游调用或重复记账；取消语义（499）被覆盖为 504/其他错误。
- 修复方向：hw.slow 分支在 lastCut 且 freshNext=false（ctx 已取消）时设置 call.Status/Error=canceled 并 break；同时确保只在 freshNext=true 时 i--。

### 151. serve 外层 last 的错误分支对 call.Status 可能残留 200 导致失败请求被记为成功（未设置 Status 直接 failTo）

- 位置：`internal/gateway/gateway.go:7576-7655`、`internal/gateway/gateway.go:7850`
- 严重度：中 · 置信度：medium
- 现象与证据：try 循环中 call.Status 在每次 attempt 前由 6065 赋值；但若干兜底分支仅改写 call.Error/try.Fail 而不改 call.Status。例如 7646 `if call.Status < 400 && call.Error != ""` 分支里把 try.Fail 改为 failureOf，但 call.Status 仍是 200；随后 7850 failedWith(&rec, call.Status, call.Error...) 若 call.Status<400、Error非空可能仍按 200 记行。更明确的: 7576/7582 的 hw.refused / hw.turnedAway 分支调用 failTo 时 failTo 返回 status 但未赋回 call.Status；例如 7588 `call.Status = turnedAwayStatus` 有赋，但 7594/7607/7622 的 failTo(w, kept, from, fallbackStatus,...) 中部分分支调用 failTo 前该行 call.Status 被 f := failure(call.Status...) 依赖；若保底 7595 用 resort.Status 较好。真正未同步处：7846-7850 记录 ledger 时用 call.Status 与 call.Error。
- 触发：最后候选上游返回 4xx/5xx 后经某分支仅改 Error/try.Fail 或 failTo 写响应，call.Status 未被更新为同一状态；ledger/Recent 行出现 status=200 且 error 非空的矛盾记录。
- 影响：Usage/Routing 页面把失败请求记为成功（200），影响统计、误判路由健康与配额核算。
- 修复方向：统一在调用 failTo/writeError 时把返回值赋给 call.Status，并在 7850 前若 call.Error!="" && Status<400 则回填对应状态。

### 152. forwardTranslated 中 filledOutput/refusesFormat/other 重试多次 continue 无上限，特定 400 可触发多轮重复上游调用

- 位置：`internal/gateway/gateway.go:11664-11968`
- 严重度：中 · 置信度：medium
- 现象与证据：forwardTranslated 的 for 循环（11279-12004）中存在约二十条 `continue` 重试路径（filledOutput 11664、idlessReasoning 11674、LoadedInPlace 11683、hourMarks 11694、sampling 11704、thinkingNeeded 11732、Gemini levels 11742、prefill 11757、thinkingConfig 11768、googleFields 11782、historyTools 11789、rootUnion 11799、requiredNull 11808、itemIDs 11817、format 11828、effort 11846/11855/11880、signature 11910、toolChoice 11919、toolsWithoutEffort 11926、image tool 11941、tier 11950/11960、cacheKey 11972...）。每个分支只靠 s.markUnfit 某个键来避免下轮再入，但多条分支共用一个宽泛的 `badRequest(res.StatusCode)` 且错误文本匹配是启发式 regex；若上游对同一请求稳定返回一个能匹配多条 regex 的 400（例如同时含 "format" 与 "prompt_cache_key" 的通用错误），每轮不同分支依次 markUnfit 后 continue，总重试次数可达 ~20 次。
- 触发：翻译路径请求，上游稳定返回 400 错误文本同时能匹配多个 refusal regex（或 markUnfit 标记键与下轮 fit 判断的键不一致的任一分支），导致每轮换一个分支 continue 而非返回，连续对同一上游发送多次相同 400 请求。
- 影响：单次客户端请求造成十几次上游重发，增加延迟和配额消耗；且每轮都是完整 build+forward 开销。
- 修复方向：引入每请求重试总次数上限（如 maxRewriteRetries=6），超过后返回最后的响应；并复核各分支 markUnfit 与 fits 判断的键是否一致。

### 153. forwardTranslated 在 11971-11985 的 prompt_cache_key 分支把 dropped 置 false 后仍 continue，可能反复重试同类 400

- 位置：`internal/gateway/gateway.go:11971-11999`
- 严重度：中 · 置信度：medium
- 现象与证据：11971 行算出 ownKeyKept；11972 若 req.CacheKey != "" && !badRequest 等进入：当 refusesField(...) 为真时 markUnfit 并清 CacheKey；否则 dropped=true 并清 CacheKey 后 continue。注意 `dropped=false` 在 11986 行才重置，且在 continue 前 11979 已置 dropped=true。下一轮循环中若上游依旧 400，因为 req.CacheKey 已空，11972 条件不再成立（req.CacheKey != "" 为 false），走到 11986 dropped=false 后按 normal failure 返回——看似收敛。但关键是 11991 行的 `cacheOnly \|\| wrongEndpoint` 分支：只有当 11972 没 continue 时才到；若 `refusesField` 为真且 req.CacheKey 清空后下一轮仍 400 且 wrongEndpoint 为真，则 markUnfit(p.ID, model, to) 并换 API。逻辑本身多数路径会停，但还有一种：ownKey 计算于循环外（11256 行前），continue 回到 for 顶部 11300 行 `if ownKey != ""` 会把 CacheKey 重新设为 ownKey（当 fits(cacheKeyField) 为 true 时）；若 refusesField 因报错文本偶然含 prompt_cache_key 但并不稳定，会每轮重设再清再重试（continue）、最多四次或无限。
- 触发：翻译路径对带 ownCacheKey 的 provider（AddedByAddress/Mistral/OpenAI），上游 400 报错文本不稳定匹配/不匹配 refusesField(prompt_cache_key)：若首轮不命中 markUnfit 而只 dropped=true，下一轮 11300 重新写入 ownKey，重复同一 400 循环。
- 影响：持续重发 400 请求，浪费上游配额并拖慢/卡住响应（直到 context 超时）。
- 修复方向：在 dropped 分支也 markUnfit（或把 ownKey 置空不再重设）并对重试计数限制一次；避免循环顶部重新注入刚被丢弃的 CacheKey。

### 154. freeTidy chat 流式在含 finish_reason 的同一 chunk 里追加完整 arguments，产生同 index 的空参数占位与完整参数两个 tool_calls 条目

- 位置：`internal/gateway/gemini_free_objects.go:609`、`internal/gateway/gemini_free_objects.go:616`、`internal/gateway/gemini_free_objects.go:566`
- 严重度：中 · 置信度：medium
- 现象与证据：对自由对象工具，chat() 把每个 arguments 分片置空（fn["arguments"]=""，409-412 行）并写入 t.text[key]；当看到 finish_reason（`if fr, _ := cm["finish_reason"].(string); fr != "" && len(t.order) > 0`）时调用 `held := t.chatHeld(ci, nil)` 后执行 `d["tool_calls"] = append(calls, held...)`。若上游把 arguments 分片和 finish_reason 放在同一个 chunk（OpenAI 兼容的若干中转如此，delta 里已有 tool_calls 且 finish_reason 同为 "tool_calls"/"stop"），前面的循环已把该 delta 的 `tool_calls` 放进 `calls`（其 arguments 已被清成空串），append(held) 又在同一 delta 追加一个 index 相同的 `{"index":0,"function":{"arguments":"完整参数"}}`。客户端按 index 合并会得到空串+完整串（侥幸可读），但按数组元素计数/覆盖式合并的客户端（Vercel AI SDK、部分 Go/Python SDK）会把同一 index 视作两个调用，产出空参数调用或 JSON 解析失败。同理，多 choice 时 `t.chatHeld(ci,nil)` 按 ci 过滤后，其他 choice 的 held 调用留到 drain() 变成新的无 finish_reason 的 chunk。
- 触发：Gemini 模型（Chat 协议中转）流式返回，工具 schema 含自由对象，某 chunk 同时带 delta.tool_calls（function.arguments）与 finish_reason。
- 影响：同一 tool_call index 出现两条 fragment，客户端按条目列表组装出两个调用（一个空参数），或反序列化失败导致该轮工具调用丢失。
- 修复方向：持有参数时不要保留空 arguments 的占位 fragment（或遇到 finish_reason 时先删掉同 index 的占位再追加合并后的）；仅当 chunk 没有 finish_reason 时持有，或按 choice 分别 flush 并避免在 finish chunk 的 delta 上再 append。

### 155. group_plan 中手动/插件路由组的 PlanRow.Member 恒为空且按预算 skip 导致 Rows 与 Out 索引错位

- 位置：`internal/gateway/group_plan.go:88-91`、`internal/gateway/group_plan.go:67-83`、`internal/gateway/group_plan.go:105`
- 严重度：中 · 置信度：medium
- 现象与证据：`for i, c := range cs { if i >= len(pl.order) { break } out.Rows = append(out.Rows, PlanRow{Weighed: pl.order[i], Member: cmp.Or(c.member, memberOf(pl.order[i]))}) }`。但 `c.member` 仅在 `planLevel` 的 cs/aside/left/barred 路径里被赋值（fallback.go:936-938），而 `planGroupAs` 返回的顶层 `cs` 来自 `planLevel` 子组返回的 `slices.Concat` 与 `aside` 拼接（`planGroupAs`: `out = append(out, asides...)`），`aside` 候选从未设置 `c.member`，只是权重 `Via` 正常。对 `Manual` 组，`provider.MembersOf` 只返回被选中的单个成员；若该成员还有 protocol-aside 候选，aside 追加到 out 尾部但 `c.member==""`，`memberOf` 被迫按 provider/model/via 回查可能匹配多个成员，返回错误的 Path[0]。只要有一个 unit 含 `aside`，`out[i]` 与 `pl.order[i]` 还可能因 planGroupAs 的 `peaks`/`sinks`/`standInsOut` 重排而不再同序，`Rows[i]` 使用 `pl.order[i]` 的 Weighed 却附上 `out[i]` 的 member，`Paused` 行从 `ms` 补 append 时又把已存在于 Rows 的 member 重复列到 Out。
- 触发：在 Routing 页打开一个成员带多协议 key（或嵌套组）的组编辑器触发 `GET /api/group/plan`（`PlanGroup`）。
- 影响：预览里 PlanRow 的 `member` 缺失或张冠李戴；`Share` 计算（`shareOut` 按 `r.Member` 去重，空串会把所有无 member 行当作同一个成员，total/weight 错）；用户看到错误的成员归属与份额。
- 修复方向：`PlanRow.Member` 改用 `c.member`（`planGroupAs` 内对 `asides`/`unlisted` 也统一填 `member`），并在 `planGroupAs` 返回前按最终的 `pl.order` 重建并保证 `len(out)==len(pl.order)`；`shareOut` 跳过空 Member。

### 156. localKeyed/KeyHere 在 settings.LocalKey 为 true 但本地 key 文件不可读或为空时退回 Token，导致本机所有请求被拒且没有可用的补救

- 位置：`internal/gateway/localkey.go:112-130`、`internal/gateway/localkey.go:54-89`
- 严重度：中 · 置信度：medium
- 现象与证据：KeyHere() 返回 settings.LocalKey（112-118）；若 LocalKey() 因写文件失败（MkdirAll/OpenFile 失败或 edit.WriteAtomic 返回 err）返回 ""，OwnKey 退回 `return Token`（129 行）。而 lanGuard 783 行在 !remote && KeyHere() 分支先 localKeyed(r)（不匹配 Token 除非 wslToken 比对本地 key），再 keylessHere，最后 identifyCaller；但此时客户端发送的是 Token（"magpie"），identifyCaller 只认 gateway key（access.Check），普通 token 不被 accepted → 401 keyHereRefusal。即本机自有命令和 agent 全部 401，而非退回旧行为。
- 触发：settings.json 开启 LocalKey（Require a key on this computer），同时 local-key 文件因只读目录/磁盘满/权限错误无法生成或读取；OwnKey 返回 "magpie"，自调用被 lanGuard 拒 401。
- 影响：本机所有 magpie 自有命令/agent 请求被 401 拒绝，且每次 KeyHere 仍为真，直到文件可写；无降级路径。
- 修复方向：OwnKey 在 KeyHere() 为真但 LocalKey()=="" 时返回空并让调用方明确失败，或在 KeyHere 中把无法生成 key 视为未启用（回退不要求 key 并记录错误）；至少不要悄悄返回 Token 冒充本地 key。

### 157. mistralImageLimit 统计的是 `"image_url"` 文本出现次数（含用户文本、工具 schema 里的字面量），超过 20 会触发重写并把“非图片”消息也当作被丢弃对象？实际按 part.Type==image_url 过滤，但门槛用的是 bytes.Count(body, "image_url")

- 位置：`internal/gateway/mistral_images.go:34`、`internal/gateway/mistral_images.go:64`、`internal/gateway/mistral_images.go:69`
- 严重度：中 · 置信度：low
- 现象与证据：`if bytes.Count(body, []byte(`"image_url"`)) <= mistralMaxImages { return body }` 用字面量计数作为快路径门槛；但真实计数是在遍历中只看 content 数组里 `Type == "image_url"` 的 part。如果消息文本/系统提示/tool schema 中出现了 `"image_url"` 字面量（例如 schema 描述里含 image_url 字段名，或用户把 JSON 贴进对话），bytes.Count>20 会进入慢路径，然后 `images` 列表（len<=20）通过 line 69 `if len(images) <= mistralMaxImages { return body }` 正确早退——最终结果正确但白做一次完整 JSON 解码与重建。反之亦然：快路径只看字面量计数，若正文含超过 20 次的 "image_url" 而真实图片少，只多花一次解析；若真实图片 >20，正文里必然有对应 `"image_url"`（每张图片一个，除非写成别的键名，但 image_url 是唯一表示），所以不会漏。结论：不算 correctness 缺陷，只是性能浪费。低价值，剔除。
- 触发：n/a
- 影响：n/a
- 修复方向：n/a

### 158. mistralResponsesFit 不删除 `reasoning: null` / 非对象 reasoning，且对 `background: null` 同样不处理（只认 false），Mistral schema 可能拒绝 null

- 位置：`internal/gateway/mistral_responses.go:86`、`internal/gateway/mistral_responses.go:93`、`internal/gateway/mistral_responses.go:100`
- 严重度：中 · 置信度：medium
- 现象与证据：fits 函数：`{"background", func(raw []byte) bool { return string(raw) == "false" }}`。Mistral 的 schema 对 background 只接受 false（注释说“background but false”）；若客户端发 `"background": null`（常见于可选字段序列化），fits 返回 false → withoutTopMember 删除，OK。store：接受 false 与 null，正确。truncation：只接受 `"disabled"`，null 会被删，OK。top_logprobs：接受 "0"/"null"，OK。reasoning：99-115 行只在 raw 以 `{` 开头时处理；`"reasoning": null` 时 raw 为 "null"，不走处理，字段保留。Mistral 的 CreateResponseRequest 类型对 reasoning 是可选对象（未见过接受 null）；若其 schema 收到 null，可能 422。
- 触发：发往 Mistral Responses API 的请求里 reasoning 为 null 或字符串。
- 影响：Mistral 以 422/schema 错误拒绝整个请求。
- 修复方向：在处理 reasoning 时对 null/非对象也 withoutTopMember(body, "reasoning")。

### 159. probeTail.see 对每条事件重置 p.named=false，但 event: 行标记的 named 由 sniff.line 在事件流外提前设 true，随后每次 see 都把它清掉，导致带 event: 名的上游事件（含 Responses/Anthropic 正常 SSE 均有 event:）永远被 named=false 覆盖

- 位置：`internal/gateway/probe_cap_relay.go:17`、`internal/gateway/probe_cap_relay.go:37`、`internal/gateway/probe_cap_relay.go:130`、`internal/gateway/sniff.go:139`、`internal/gateway/sniff.go:140`、`internal/gateway/sniff.go:248`、`internal/gateway/sniff.go:250`
- 严重度：中 · 置信度：medium
- 现象与证据：sniff.go 的 line（139-141）在遇到 `event:` 行时 `s.probe.named = true`（表示上游显式命名了事件，不是匿名探测，不能据其尾部补结束帧）；随后 flushEvent→parse→`s.probe.see(b)`（sniff.go:248-250）。但 probeTail.see 第 37 行 `p.named = false` 在处理每个事件开头就把 named 重置为 false！于是凡带 `event:` 行的上游（Anthropic/Responses SSE 标准都带 event:）在 see() 里 named 被清，end()（130 行 `if p.invalid \|\| p.named \|\| !p.spent { return nil }`）的“named 则不补帧”保护失效；反过来，无 event: 行时 named 一直为 true（line 未设），end() 也返回 nil——保护逻辑正好反了：显式命名的事件反而可能被补结束帧，未命名探测的事件反而被抑制。
- 触发：Anthropic/Responses 流式探测（req.MaxTokens 或 capped <= cutVoidTokens）在输出被截断于 max_tokens 边界且无正常结束事件时到达 end()。
- 影响：probeTail.end 可能对已显式命名事件名的上游流（正常 SSE，非匿名）补写伪造的 message_delta/response.incomplete 帧，或对匿名探测流不补帧，导致客户端看到错误/重复的结束事件或缺少结束帧。
- 修复方向：see() 不应在缓冲区处理入口清 p.named；把 named 的“每事件重置”放到事件开始时由 sniffer 负责（在 line 处理 event: 前清零再置位），或让 see 只读取 named 不修改它，且 end() 的判定与 sniff.line 的标记语义对齐。

### 160. recallThinkingInto 在 callInput 为空时与 Chat 来源(ins 为空)的 recallEntry 误匹配，跨协议回灌别家 thinking

- 位置：`internal/gateway/reasoning_recall_messages.go:90`、`internal/gateway/reasoning_recall_messages.go:91`、`internal/gateway/reasoning_recall_messages.go:141`、`internal/gateway/reasoning_recall_messages.go:143`、`internal/gateway/reasoning_recall_messages.go:155`
- 严重度：中 · 置信度：medium
- 现象与证据：recallThinkingInto 用 `e.input(t.ID) == callInput(t.Input)`（91）。同一 reasoningRecall 里 Chat 路径 `remember` 写入的 recallEntry 没有 ins（e.ins 为 nil），`e.input(id)` 在 `len(e.ins)==0` 时返回 ""（141-148）；而 Messages 侧 `callInput` 对缺失/非法 input 也返回 ""（155-159）。两端都为空串时相等，于是只凭 id+name 就命中另一条 Chat 记录的 thinking。
- 触发：同一 gateway key/agent 作用域内先有一个带 tool_use 的 Chat 回复被 remember（例如经 Chat 协议的中转模型），随后一个 Messages 请求的 assistant tool_use 块缺少 input 字段（或 input 非法 JSON）且 id/name 与前者相同。
- 影响：把 Chat 协议模型的 thinking 作为 thinking block 注入 Messages 请求（且签名判定按 provider ID 决定），可能是别的供应商的推理文本；同时把该消息标为已有 thinking。
- 修复方向：比较前显式拒绝空值：仅当 callInput(t.Input) != "" 且 e.input(t.ID) != "" 才匹配（并在 recallEntry 里对非 Messages 来源记录不可用标记）。

### 161. responses.go readResponsesFor：instructions 与 input 中 system/developer 文本重复进入 systemParts，且 replies=false 的 developer 文本被追加到 r.System 时未同步 systemParts，导致 routing 规则看不到部分 system 文本

- 位置：`internal/gateway/responses.go:381`、`internal/gateway/responses.go:448`、`internal/gateway/responses.go:471`、`internal/gateway/rules.go:319`
- 严重度：中 · 置信度：medium
- 现象与证据：r.systemParts 先由 `if q.Instructions != "" { r.systemParts = []string{q.Instructions} }` 设置（381 行）；遍历 input 项时对 role system/developer 的每个 Text part 都执行 `r.systemParts = append(r.systemParts, p.Text)`（448 行）。之后若 replied==false 且非 keepInstructions，同一个文本又通过 469-477 行拼进 r.System（`r.System += "\n\n" + t`）——但 471 行拼接的文本来自 `text(parts)`（一个消息所有 part 的连接），其内容已在 448 行按每个 part 加入 systemParts，所以 systemParts 与 r.System 在“未 reply”情形下是重复但一致的（systemTexts 被 rules 读取用于规则匹配，重复无害）。而在 replied==true 情形下，system/developer 文本走 465 行转成 <system-reminder> 用户消息；但 448 行仍把每个 part 加进了 systemParts——于是 systemTexts() 会把**历史中回复之后的 developer 提醒**当作顶层系统提示返回给路由规则（`q.System = req.systemTexts()`），这与 r.System（仅前置 instructions）不一致；路由规则按 system 条件匹配时会看到本不该算作 system prompt 的对话中 developer 消息（如 Codex 切换模式时的 `<collaboration_mode>` developer 提醒），可能误触发规则。此外 keepInstructions=true 时 system/developer 消息保留在 r.Messages（459 行）却仍被加入 systemParts，同样重复计入。
- 触发：Responses 请求（Codex）中 conversation 已有 assistant 回复，之后又带 developer/system 消息（如模式切换提醒），且配置了读取 system 条件的路由规则。
- 影响：路由规则的 system 条件匹配到对话中途的 developer 文本，选错路由/模型；或同一文本被重复计入。
- 修复方向：只在把文本并入顶层 r.System 的分支里追加 systemParts（或在 replied==true、keepInstructions==true 分支不 append 到 systemParts）。

### 162. responsesEncoder.dropIncompleteCustom 清空 open/text 但未重置 e.input，且之后 e.col.add(ev) 继续累积；finish() 里 res.Stop 为 length/filter 时 dropIncompleteCustom 掉调用，但 output_item.added 已发出、未发 done，客户端可能留存半个 custom_tool_call item

- 位置：`internal/gateway/responses.go:3012`、`internal/gateway/responses.go:3019`、`internal/gateway/responses.go:3040`
- 严重度：中 · 置信度：medium
- 现象与证据：KToolStart 时 e.openItem(ToolCall, itemPrefix(item), item) 已把 `response.output_item.added`（type 为 custom_tool_call 或 function_call）发给客户端。若流随后以 length 或错误截断，dropIncompleteCustom（3012-3022）只把 `e.open, e.text, e.thinkUp` 清空、e.sig/e.bare 与 e.input 复位，不补发任何 `response.output_item.done` 或终止事件；finish() 接着调用 closeItem()——因为 e.open 已被清空, closeItem 返回，什么也没发。客户端（Codex）拿到一个只有 added、没有 done 的 custom_tool_call item，然后在 response.incomplete(response.completed 也可能?) 里 e.output 不含该 item。Codex 对 added-without-done 的行为是丢弃或报错；至少它收到的 output 列表与流中 item 不对应。更糟：工具参数是合法的部分 JSON 但截断的（不是 custom 工具则不会走 drop），对 custom 工具（apply_patch）的截断流，原来会发 done，现在被 drop，行为看起来正确（不把损坏包装当完成）；但“发过 added 却无 done”违反 Responses 事件配对约定（Codex 的 `output_item.added` 用于建立 item 状态，直到 done 才完成；截断的 incomplete 应该带该 item 在 output 里且状态 incomplete 或至少发 done）。
- 触发：向 Codex 客户端翻译流式回复，上游模型调用 custom 工具（apply_patch / exec），流因 max_output_tokens 截断（stop=length）或 error 时，其 arguments JSON 包装不完整。
- 影响：客户端收到孤立的 output_item.added 却无 done；部分客户端会把该 item 当成已开始的调用并在下一轮抛出/丢失；事件序列不一致。
- 修复方向：在 dropIncompleteCustom 清空前发一个终止的 `response.output_item.done`（status=incomplete）或 `response.failed`/`incomplete` 事项，或避免在参数不完整时提前发 added；至少保证 added 必有 done。

### 163. 数值型 Retry-After 未做上界即转换为 time.Duration，超大值溢出为负使 RetryAfterCap 与远端 429 改写同时失效

- 位置：`internal/gateway/retry_after_cap.go:114`、`internal/gateway/retry_after_cap.go:134`、`internal/gateway/retry_after_cap.go:55`
- 严重度：中 · 置信度：medium
- 现象与证据：capRetryAfter parses the untrusted Retry-After with strconv.ParseFloat and converts immediately: `wait = time.Duration(n * float64(time.Second))` (line 128). For n > ~9.22e9 seconds the float->int64 conversion is out of range (on amd64/arm64 yields MinInt64, negative). Then `if wait > time.Duration(*most)*time.Second` (line 134) is false, so the original huge Retry-After is sent uncapped; farReset (called at line 55) also sees a negative wait <= farWait and skips the far-429 end-turn rewrite.
- 触发：Settings RetryAfterCap is set, and a vendor/relay returns a 429/503 with a numeric Retry-After like "9223372037" or "1e10".
- 影响：Agents receive the huge Retry-After instead of the configured cap (SDKs may sleep it out), and the far-reset handling (X-Should-Retry:false / usage_limit_reached / reset hints) is skipped.
- 修复方向：Clamp before conversion like retryAfterSaid does: if n > float64(*most) or n > float64(math.MaxInt64/int64(time.Second)) treat as over-cap (set capped value); reject NaN/Inf and n<=0.

### 164. DashScope 转写 200 带空 output 时被当作空文本成功返回（应为错误）

- 位置：`internal/gateway/speech_dashscope.go:276`、`internal/gateway/speech_dashscope.go:283`
- 严重度：中 · 置信度：high
- 现象与证据：The answer closure reads text from res.Output.Text, res.Output.Sentence.Text and choices; then only reports a vendor error when `text == "" && !bytes.Contains(b, []byte(`"output"`))` (line 283). A DashScope error response that still carries an `output` object (e.g. an upper-level `{"output":{"code":"InvalidParameter",...},"request_id":...}` or a 200 with an empty output) has text==""; because `"output"` is present, dashScopeSaid(b) is skipped entirely and the function falls through to `json.Marshal({"text":""})` with nil error, returning 200 and an empty transcript.
- 触发：POST /v1/audio/transcriptions with model dashscope/qwen-audio-…-asr and an audio the vendor answers with {"output":{"task_status":"FAILED","code":"DataInspectionFailed","message":"..."}} or an empty output.
- 影响：Vendor failures are silently reported as a successful empty transcript; the caller gets 200 {"text":""} instead of the error message and never retries.
- 修复方向：When text is empty, always call dashScopeSaid(b) (and check output.code/message), and return the error when said != "" regardless of whether an `output` key exists; only treat empty text as success if output contains a positive completion signal.

### 165. stampTier 对 Remote magpie provider 也按 `servedTierAt(p.VendorHost(),"default")==""` 设置 X-Magpie-Tier-Unsaid，覆写掉远端 magpie 明确说过的真实 tier（如 OpenAI API 的 default）

- 位置：`internal/gateway/tier_record.go:145-155`、`internal/gateway/tier_record.go:29-34`
- 严重度：中 · 置信度：medium
- 现象与证据：`func stampTier(h http.Header, p provider.Provider, sent string) { if !p.IsRemoteMagpie() \|\| h.Get(tierSentHeader) == "" { h.Set(tierSentHeader, cmp.Or(sent, tierNone)) }; if !p.IsRemoteMagpie() { h.Del(tierUnsaidHeader) }; if servedTierAt(p.VendorHost(), "default") == "" { h.Set(tierUnsaidHeader, "1") } }`。`servedTierAt(host,t)` 只在 `host == provider.HostOf(provider.CodexBase)`（chatgpt.com/backend-api/codex）时把 auto/default 视作无意义；对 Remote magpie provider，`p.VendorHost()` 是远端 magpie 的主机（例如 127.0.0.1:3425），必不等于 CodexBase → `servedTierAt` 返回 "" → 无条件 `h.Set(tierUnsaidHeader,"1")`。即使远端 magpie 的 provider 是 OpenAI API（`tierSentHeader` 有值、其回复语义上 "default" 是真 tier），这一行也会强行把 unsaid 标上；随后 `servedThere`（tier_record.go:194-206）读到 `tierUnsaidHeader=1` 就把远端正确的 "default" 清成 ""。
- 触发：本机把一个 Remote magpie provider 指向远端（其背后 provider 是 api.openai.com 而非 codex backend），请求 service_tier 为 default；本机 stampTier 把 unsaid 标为 1。
- 影响：远端 magpie 明确报告的 service_tier=default 在本机的 Usage/Route 记录里变成未知（""），丢失权威 tier 信息，影响计费/快慢统计。
- 修复方向：152 行加 `!p.IsRemoteMagpie() &&` 条件（远端 magpie 是否 unsaid 已由它自己的 tierThere 头表达）；或仅在 `!p.IsRemoteMagpie()` 时由本地 VendorHost 推导。

### 166. videosContent 通过 URL 拉取视频时把响应头里的 Content-Length 原样透传，但正文按 maxVideoBytes 截断，导致客户端等待超过已发送字节

- 位置：`internal/gateway/video.go:1766`、`internal/gateway/video.go:1770`、`internal/gateway/video.go:1834`、`internal/gateway/video.go:1838`
- 严重度：中 · 置信度：medium
- 现象与证据：Both handlers set `Content-Length` from `res.ContentLength` when >0 (1766-1768, 1834-1836) and then copy `io.Copy(w, io.LimitReader(body, maxVideoBytes))` (512MB). If the vendor's video is larger than maxVideoBytes, the client sees a Content-Length equal to the full size and receives only 512MB then EOF — net/http will log 'wrote less than declared Content-Length' and the client hangs/fails reading the remainder, or gets a truncated mp4.
- 触发：A vendor serves a video >512MB (e.g. 4K long clip) at its URL: GET /v1/videos/{id}/content sets Content-Length to the full size, streams only 512MB and closes.
- 影响：Truncated video downloads that break the client's length expectations; in HTTP/1.1 the connection is unusable and the user sees a corrupt mp4.
- 修复方向：Either cap Content-Length to min(res.ContentLength, maxVideoBytes) or stream the full body (no arbitrary cutoff) / omit Content-Length when truncating.

### 167. MiniMax 视频任务返回未知状态原样透传，videoObject 把非终态未知值当作 queued 永久轮询

- 位置：`internal/gateway/video_minimax.go:299`、`internal/gateway/video.go:918`、`internal/gateway/video.go:949`、`internal/gateway/video.go:958`
- 严重度：中 · 置信度：medium
- 现象与证据：minimaxVideoStatus copies `t.Task.Status` verbatim (line 299) and only fills Error when status == "failed"; videoObject (video.go:912-924) maps only done/succeeded, running, failed/expired/cancelled, and leaves ANY other value at "queued" (with st.Progress==0). A vendor status like "preparing", "queueing" maps to queued (fine), but an unexpected failure state (e.g. "timeout" or a capitalized "FAILED") is shown as queued forever with progress 0; and when status maps to failed (e.g. cancelled) the vendor's own Error.Message is replaced by the canned string (video.go:958-960).
- 触发：MiniMax status query returns a task status other than the exact lower-case tokens the code knows (e.g. "Cancelled" or "FAILED"): GET /v1/videos/{id} reports "queued" forever instead of failed, or reports failed with a canned message rather than the vendor's.
- 影响：Clients polling the video never see the terminal state (or lose the vendor error message), and image_mcp's video polling waits until its 20 s window every time.
- 修复方向：Normalize status with strings.ToLower and map unknown terminal-looking states to failed with the raw vendor status; preserve st.Error.Message when set instead of overwriting.

### 168. weightedKept 对 group seats 的交叉循环会多次 MoveRound 同一 round，且 `members` 重复时 Round 权重累加失真

- 位置：`internal/gateway/weighted.go:59-69`、`internal/gateway/weighted.go:63-68`、`internal/routes/round.go:82-95`
- 严重度：中 · 置信度：medium
- 现象与证据：`func weightedKept(picked, kept candidate) { if routingOf(picked.p.Routing) == provider.Weighted && picked.p.ID == kept.p.ID && picked.rest != kept.rest { routes.MoveRound(picked.p.ID, picked.rest, kept.rest) }; for _, s := range picked.seats { for _, t := range kept.seats { if s.round == t.round && s.member != t.member { routes.MoveRound(s.round, s.member, t.member) } } } }`。`weightedUnits`(weighted.go:82-92) 以 `members := make([]string, len(units))` 作为 `routes.Round(pool, members, weights, rests)` 的 keys；`planLevel` byWeight 的 unit 在 1003-1024 行中：`ownRouting(m.Provider,g)\|\|byWeight` 走 `add(unit{..., member: m.Path[depth]}, firstAwake(cs))`，普通 candidate 走 `add(unit{m: m}, c)` 时 **unit.member 零值**。而 byWeight 为 true 时 `ownRouting(...) \|\| byWeight` 恒真，所以 unit.member 都是 `m.Path[depth]` 非空 —— 但当嵌套子组 `len(m.Path) > depth+1` 时 `m.Path[depth]` 是该子组在**上层 Path 的位置**（如外层 group 的 member id），若该子组在多个 unit 里由不同 model/effort 拆成多个 unit 共享同一个 `m.Path[depth]`，`members` 出现重复字符串。`routes.Round` 用 `r.cur[k]` 按字符串累加 (round.go:65 `r.cur[k] += weights[i]`)，重复 key 会把权重叠到同一个 current 上，`best` 选出后 `r.cur[keys[best]] -= total` 只扣一次，导致该重复成员被反复选为第一（份额远高于权重），且 `MoveRound` 的 `r.last != picked` 对重复 key 定位歧义。
- 触发：一个 By weight 外层组包含多个 unit 共享同一 `member` 字符串（如同一 model 因多 effort key 拆成多个 unit，或同一 provider 的多个 model 列为不同成员但 `Path[0]` 在嵌套子组时取到外层相同值）。
- 影响：weighted 轮转的份额失衡（某成员被连续选中），`Share` 预览与实际分配不符；`weightedKept` 的 MoveRound 也可能因 last 被覆盖而记到错误成员。
- 修复方向：`weightedUnits` 用唯一的 unit key（如 `member + "#" + model + effort` 或 unit 下标）并对 `members` 去重；或用 `routes.Round` 支持重复 key 的索引版本。

### 169. account_models.listServes 把 AccountModels 中的空切片当作“无列表”，放行全部模型

- 位置：`internal/provider/account_models.go:88`、`internal/provider/account_models.go:90`、`internal/provider/account_models.go:546`
- 严重度：中 · 置信度：medium
- 现象与证据：`ms, ok := p.AccountModels[accountKey(ref)]; if !ok \|\| len(ms) == 0 \|\| slices.Contains(ms, model) \|\| p.servesUnlisted(model) { return true }`。map 中存在空切片（手工编辑 providers.json、旧版本或测试构造 `{"a@b.com": []}`）本应表示该账号不服务任何模型，normalAccountModels 正常保存路径会丢弃 len==0 的条目（546 行 `if u == "" \|\| len(ms) == 0 { continue }`），但内存里若出现则被 listServes 当成“无列表=全放行”。
- 触发：providers.json 中某账号的 accountModels 为 []（未规范化的旧数据或手工编辑），或调用方构造 Provider{AccountModels: map[string][]string{user: {}}} 后路由。
- 影响：该账号会收到用户明确想排除的全部模型；AccountServes 中 newToList 的“谁按自己列表服务新模型”判断也因此错误地把该账号当作全服务者，压过其它账号真正的限制。
- 修复方向：去掉 `len(ms) == 0 \|\|`：只在 `!ok`（没有列表）或明确包含或 servesUnlisted 时返回 true。

### 170. SetAccountModels 在模型目录尚未加载（Exposed 为空）时写入 AccountModelsSeen 为仅已选模型，新模型被永久当作“见过但未选”而挡住

- 位置：`internal/provider/account_models.go:409`、`internal/provider/account_models.go:411`、`internal/provider/account_models.go:414`、`internal/provider/account_models.go:115`
- 严重度：中 · 置信度：medium
- 现象与证据：SetAccountModels 用 `for _, m := range p.Exposed() { seen = append(seen, m.ID) }` 生成“用户见过的模型”。当目录没加载/列表获取失败时 Exposed() 返回空，见到的只有 offered+ms 追加后的已选模型（414 行）。写成 AccountModelsSeen[key] 非空后，newToList（111-122 行）对以后任何不在 seen 里的新模型返回 isNew=false（“不是供应商新增，只是没列出”），于是该账号永远不自动接受新模型。
- 触发：magpie 刚启动/目录同步失败或该 provider 的模型列表尚未取回时，用户通过 GUI 或 `magpie accountmodels` 保存某账号的模型子集。
- 影响：用户之后升级客户端/供应商发布新模型时，该账号的 seen list 把新模型判成“用户见过但没勾”，AccountServes 返回 false，新模型无法路由到这个账号（除非用户手动重新保存模型列表）。
- 修复方向：Exposed() 为空时不要写 AccountModelsSeen（保留原值或删除该 key），让 newToList 走 models.dev 日期回退；或用 `if len(seen) == 0 { seen = nil }` 保护。

### 171. AccountNameOf/CodAccountName 对没有 storedPicks 的 provider 返回空（plugin/moved 账号命名丢失）

- 位置：`internal/provider/account_names.go:102`、`internal/provider/account_names.go:106`、`internal/provider/account_names.go:241`
- 严重度：中 · 置信度：medium
- 现象与证据：`AccountNameOf(id, user)` 只查 `storedPicks(id)` 的 `s.AccountNames`，否则直接返回 ""；而 `Provider.AccountName(user)` 当 `p.AccountNames == nil` 时才取 storedPicks，否则用 `p.AccountNames`（内存中 Find 的 provider，含 AccountNames 正常）。但 `withAccountNames(qs)` → `AccountNameOf(labelProvider(q.Provider), q.User)`；对 plugin provider 的卡 q.Provider = PluginID(pid) 如 "grok-plugin"（或 moved 后 "grok"），AccountNameOf 用该 id 找 storedPicks；若插件卡的 q.Provider 是 plugin id 而用户设置的 AccountName 存在以 plugin id 的 Provider（plugin Accounts 的 provider 是插件 id），storedPicks 找不到 provider（plugin provider 不在 providers.json 而由插件动态列出）→ AccountNameOf 返回空。
- 触发：用户给某个 plugin provider 的账号设置了别名（SetAccountName 对 plugin provider 的 id），然后 Usage 页/卡片通过 withAccountNames 渲染该卡（q.Provider 为 plugin id）。
- 影响：插件账号的自定义名称在卡片/列表/日志过滤中不显示（回退到 vendor 名），rename 失效；与注释“shown wherever the account is”相悖。
- 修复方向：AccountNameOf 在 storedPicks 未命中时，从当前 `All()`/Find 的 provider 的 AccountNames 查（或让 withAccountNames 用 Provider.AccountName(q.User) 而不是 AccountNameOf）；确保 plugin provider 名在内存有 AccountNames。

### 172. SetAccountOrder 的键分支在 order[0] 找不到 KeyID 或键重复时会置空 p.Key / 丢键

- 位置：`internal/provider/account_order.go:159`、`internal/provider/account_order.go:173`、`internal/provider/account_order.go:176`、`internal/provider/account_order.go:177`
- 严重度：中 · 置信度：medium
- 现象与证据：键分支 `keys := map[string]KeyAccount{}; if p.Key != "" { keys[keyID(p.Key)] = p.first() }; for _, k := range p.Keys { keys[keyID(k.Key)] = k }`，之后 `if keys[order[0]].Off` 和 `p.setFirst(keys[order[0]]); p.Keys = nil; for _, ref := range order[1:] { p.Keys = append(p.Keys, keys[ref]) }`。validateAccountOrder 只按 length 与集合检查 available（KeyList），不检查 keys map 是否覆盖每个 order 项；若 p.Key 为空而 p.Keys 有项，或 p.Key 与 p.Keys 重复导致 map 覆盖，order[0] 可能对应不到或 p.first() 的 key 为空导致 setFirst 把 p.Key 置空，且 p.Keys=nil 后原键覆盖丢失。
- 触发：providers.json 被手工/迁移成 `Key:"", Keys:[k1,k2]` 或多 key 中 p.Key 与 p.Keys 含相同 key 时，在 GUI 拖动排序或执行 `magpie provider pool <id> --accounts`。
- 影响：排序后 provider 的 p.Key 变为空（请求直接报“needs an API key”）或某个 key 从 Keys 中永久消失（用户丢失 API key 配置）。
- 修复方向：构建 keys 时对空 Key 跳过；用 `k, ok := keys[order[0]]; if !ok { return fmt.Errorf(...) }` 校验；validateAccountOrder 同时拒绝 available 中重复并在 map 构建时保持一一对应。

### 173. AccountWindowUsed 在 stop=0 或 ≤20 时 age>=1min 即触发后台读，与 stop 语义相反

- 位置：`internal/provider/account_window.go:119`、`internal/provider/account_window.go:97`
- 严重度：中 · 置信度：high
- 现象与证据：defer 条件为 `!known \|\| age >= 10*time.Minute \|\| (age >= time.Minute && used >= stop-20)`；注释说明 stop 为调用方持有 key 的阈值、0 表示无。当 stop=0 时 `stop-20=-20`，任何 used≥0 的读数在 age≥1min 时都满足，触发 `readAccountWindows(now)`；stop 在 (0,20] 时同样永远满足。
- 触发：调用方传 stop=0（无阈值）或小阈值，读数 age 在 1~10 分钟之间。
- 影响：本应最多每 10 分钟刷新一次的读数会在 1 分钟内就触发后台重读（随后每分钟一次），多个 key/窗口组合放大了厂商配额端点请求，也违背该函数仅“近停时提前读”的设计。
- 修复方向：把近停条件限制为 stop>20：`probeNear := stop > 20 && used >= stop-20` 并在 defer 中用 `probeNear`。

### 174. new-api 账户查询（带 access token）仍配 key 查询 URL 时只报配置错误，不会自动改走 /api/user/self，账户余额永远读不到

- 位置：`internal/provider/balance.go:1994-2001`、`internal/provider/balance.go:232-235`、`internal/provider/balance.go:325-342`
- 严重度：中 · 置信度：high
- 现象与证据：balanceReadMain rejects `src.token != ""` with a key-query URL: `if src.token != "" && p.BalanceURL != "" { switch balanceURLPath(p.BalanceURL) { case newAPIKeyUsage: return ..., errKeyUsageWithToken(p.BalanceURL) ... } }`. This mirrors keyQueryOf, which auto-rewrites a saved account query to the key query when the token is missing, but there is no inverse: when a BalanceToken is added to a provider whose saved BalanceURL is the key query, the code only errors. TakesBalanceToken returns true for every provider with a BalanceURL, so the editor allows this exact combination, and errKeyUsageWithToken itself knows the account-query URL the token should be used with.
- 触发：A new-api relay user sets Balance URL to */api/usage/token (the editor's key query) and later pastes an access token in the Advanced BalanceToken field. Every balance poll returns 'the Balance URL ... takes the API key, not the access token ...' instead of asking */api/user/self with the token.
- 影响：The balance card stays permanently in error and never shows the account quota; users must hand-edit the Balance URL to a URL magpie already can derive.
- 修复方向：In balanceReadMain, when src.token != "" and the path is newAPIKeyUsage/sub2APIKeyUsage, rewrite the URL to the same origin's account query (newAPIUserSelf/sub2APIProfile) and read the account quota with the token (the inverse of keyQueryOf).

### 175. keyNotToken 先剥掉 Bearer 前缀再与 p.Key 比较，显式写成 "Bearer <key>" 的 BalanceToken 被误删，余额请求发成裸 key

- 位置：`internal/provider/balance.go:2272-2281`、`internal/provider/balance.go:2544-2552`
- 严重度：中 · 置信度：medium
- 现象与证据：keyNotToken strips the 'bearer ' prefix before comparing with p.Key: `t := strings.TrimSpace(p.BalanceToken); if len(t) > 7 && strings.EqualFold(t[:7], "bearer ") { t = strings.TrimSpace(t[7:]) }; if t != "" && t == strings.TrimSpace(p.Key) { p.BalanceToken = "" }`. The documented purpose is to drop a token that is 'only its own key pasted there'. A user who writes BalanceToken as 'Bearer <key>' (a valid Authorization header value that balanceAuthorization passes through verbatim) has it deleted; balanceAuthorization then sends the bare key as Authorization (the new-api access-token style), which the comment says vendors wanting 'Bearer <key>' refuse.
- 触发：A custom provider with BalanceToken 'Bearer <api-key>' and Key '<api-key>' (the UI test explicitly allows a token pasted with its scheme: balance_test.go:507). keyNotToken clears it; the request goes out as bare `Authorization: <key>`.
- 影响：The relay expecting `Bearer <token>` refuses the balance read (401) even though the user pasted the exact header value it asked for.
- 修复方向：Only clear BalanceToken when it equals p.Key exactly as documented, or preserve the scheme separately so a 'Bearer <key>' token stays valid.

### 176. 余额趋势耗尽时间用 Duration(days*24h) 计算，days 极大时溢出为过去时间并被误判为“现在耗尽”

- 位置：`internal/provider/balance_history.go:409-418`
- 严重度：中 · 置信度：high
- 现象与证据：`days := -icept / slope` 之后执行 `out := t0.Add(time.Duration(days * 24 * float64(time.Hour)))`。time.Duration 是 int64 纳秒，days 超过约 106751（约 292 年）时 float64→int64 越界（amd64 上为 minInt64，即负值），t0.Add(负) 得到过去时间；紧接着第 412 行 `if out.Before(now) { out = now }` 把它改成 now，`out.Sub(now)=0 <= balanceRunsOutMax` 成立，tr.RunsOut 被设为当前时刻。
- 触发：余额曲线只剩大于 0 的余额、拟合斜率 slope 为极小负数（例如 7 天拟合里每天只降 $0.00001），-icept/slope 约 1e8 天；任意一次 noteBalanceHistory→balanceTrend 即触发。
- 影响：本应因超过 365 天上限而不显示耗尽时间的余额卡片，错误显示“即将耗尽/现在耗尽”，误导用户；趋势预测数据错误。
- 修复方向：转换前先检查 `if !math.IsFinite(days) \|\| days > float64(balanceRunsOutMax)/(24*float64(time.Hour)) { return tr }`，不要依赖 int64 溢出后的 out.Before(now) 兜底。

### 177. balanceUndetected 把一次 6 小时内的历史 miss 永远当作确定未检测，网络错误/429/取消同样误报“没有余额查询”

- 位置：`internal/provider/balance_probe.go:117-125`、`internal/provider/balance_probe.go:326-379`
- 严重度：中 · 置信度：medium
- 现象与证据：balanceUndetected returns true whenever a stored probeFound has `f.url == "" && time.Now().Before(f.until)`. probeBalance returns early on `err != nil` from askProbe (line 339-341) and on `ctx.Err() != nil` (355-357) without updating or clearing the stored entry, so an earlier 6-hour miss (balanceProbeMiss) survives a later transient 429/5xx/network failure or a canceled context. It cannot distinguish 'both relay queries answered and gave no balance' from 'could not be reached'; and the miss is never re-probed during the wait, so a relay that adds a usage endpoint is reported undetected for 6 hours.
- 触发：A hand-added relay returned 404 for both /v1/usage and /api/usage/token once (stored miss for balanceProbeMiss=6h); the relay then enables the new-api usage endpoint, or the next read hits a 429/5xx; BalanceProbeState still returns undetected=true and the balance is not read until the cache expires or Check balance is pressed.
- 影响：Providers editor shows 'no balance query found at this address: give its Balance URL in the provider's settings' and the balance card stays absent for hours after recovery.
- 修复方向：Record in probeFound whether the miss was definitive (every path answered HTTP); treat err != nil / ctx.Err() as unknown and don't cache or report it as undetected; retry misses sooner.

### 178. siwcFresh 对已刷新凭证的复用条件要求新 Expires 仍大于 margin，force 重试时会重放旧 refresh token 触发 refresh_token_reused

- 位置：`internal/provider/chatgpt_api.go:485-511`
- 严重度：中 · 置信度：medium
- 现象与证据：`if n, ok := siwcLookup(user); ok && n.Refresh != c.Refresh && time.Until(n.Expires) > siwcMargin { return n, nil }`。另一请求已刷新并写入新 refresh token 时，只有当新 token 仍满足 time.Until(n.Expires) > siwcMargin 才命中；若新 token 的 expires_in 短（或写入后文件缓存尚未重读导致 siwcLookup 仍返回旧 c），本请求继续用旧 c.Refresh 去 POST /oauth/token，命中 siwcDead 中的 refresh_token_reused，随即 editSideLogin(... Lapsed = ...) 把账号标记为过期。
- 触发：两个并发请求同时进入 siwcFresh(user, true)（401 后强制刷新，或后台 keepalive 与请求并发）；第一个刷新旋转了 refresh token，第二个在 n.Expires-margin 不足或 filememo 尚未重读时仍拿旧 token 再刷。
- 影响：本可自动恢复的 ChatGPT API 账号被标成 ChatGPT sign-in has expired — sign in again，用户被迫重新登录。
- 修复方向：持锁重读后，只要发现凭证已被别人更新（n.Refresh != c.Refresh 或 n.Access != c.Access）且新 token 未过期，就应直接返回 n，不要附带 `time.Until(n.Expires) > siwcMargin` 条件；只有 n 本身也已过期时才继续刷新。

### 179. siwcOwnTools 删掉 hosted 工具时，若 tool_choice 仍指向被删工具，整个请求会被 OpenAI 400 拒绝

- 位置：`internal/provider/chatgpt_api.go:794-801`、`internal/provider/chatgpt_api.go:810-816`
- 严重度：中 · 置信度：medium
- 现象与证据：`if tools, ok := m["tools"].([]any); ok { if tools = siwcOwnTools(tools); len(tools) == 0 { delete(m,"tools"); delete(m,"tool_choice") } else { m["tools"] = tools } }`。只有在 tools 全部删空时才删 tool_choice；当一部分 hosted 工具被删、仍有遗留工具时，若 tool_choice 是对象或字符串指向已删工具（如 {"type":"image_generation"}），它被原样保留。
- 触发：Responses 请求带 tools:[{"type":"image_generation"},{"type":"function","name":"foo"}] 且 tool_choice:{"type":"image_generation"}；siwcOwnTools 删掉 image_generation 后保留了指向它的 tool_choice。
- 影响：发往 OpenAI 的请求因 tool_choice 引用不存在的工具被 400 拒绝，该轮请求失败。
- 修复方向：在 siwcOwnTools 之后检查 tool_choice：若其 type 属于 siwcHostedTools（或引用的 name 已被删），删除 tool_choice 或降级为 auto。

### 180. Claude 5-hour limit 文案不含 session/5-hour 时按 7 天 span 解析 reset，且未知 rate-limit type 硬编码 24h

- 位置：`internal/provider/claude_said_out.go:119`、`internal/provider/claude_said_out.go:121`、`internal/provider/claude_said_out.go:122`、`internal/provider/claude_out_soon.go:589`、`internal/provider/claude_out_soon.go:592`
- 严重度：中 · 置信度：high
- 现象与证据：claudeSaidResetAt 默认 span=7d，仅当整句 lower(said) 包含 `session` 或 `5-hour` 才改为 5h；Claude Code 的 5 小时限额文案可以是 `You've hit your limit · resets 5pm`（没有 session 字样）或 Anthropic 的 rate_limit 事件提供 q.Type 但文字无日期。claudeRefusalUntil 在 q.Type 非 `five_hour` 且非空时一律 `at.Add(24 * time.Hour)`，对 seven_day/weekly 窗口明显短于实际 7 天。
- 触发：Claude Code 对 5 小时窗口给出无 'session' 字样的文案且 q.ResetsAt=0；或 weekly limit 拒绝未带 q.ResetsAt 且 q.Type='seven_day'。
- 影响：claude-limits.json 把账号错误标记为 5 小时/24 小时/7 天不同时长，可能过早解除 out 后再次被拒，或把 5 小时窗口标为 7 天后导致 spare 长期不可用。
- 修复方向：在 claudeSaidResetAt 中把 'weekly'/'week' 映射 7d、'5-hour'/'hour'/'session'/'usage' 映射 5h；claudeRefusalUntil 按 q.Type 映射实际 span（seven_day/weekly → 7d、five_hour → 5h，model 限按对应窗口），未知 type 取保守不小于 7d 或 read q.ResetsAt。

### 181. accessOnlyToken 用 Lapsed 文案字符串相等作为“已失效”哨兵，重新导入同名更新令牌后仍被立即拒绝

- 位置：`internal/provider/codex_access_only.go:57`、`internal/provider/codex_access_only.go:62`、`internal/provider/codex_access_only.go:73`
- 严重度：中 · 置信度：medium
- 现象与证据：账号过期时 73-76 行把 `ls[i].Lapsed = accessOnlyLapse(user)` 写成固定文案。之后 `if lapsed == accessOnlyLapse(user) { return "", "", refreshRefused(lapsed) }`（62 行）不管当前 AccessToken 是否已更新，直接拒绝。`if stale != "" && tok != stale` 的“已重新导入”分支排在 62 行之前，但仅在 stale 非空时生效；普通请求 stale=="" 时必然命中 62 行。
- 触发：用户把一个 access-only 过期的 ChatGPT 账号用新导出的 auth.json 同名重新导入，导入/合并路径未清 Lapsed（或保留了相同文案）。
- 影响：刚导入的新访问令牌仍被报“access token has expired… import it again”，账号一直不可用，用户反复导入无效。
- 修复方向：用独立字段（如 AccessOnlyLapsedToken 存被拒时的 token 指纹/哈希）代替人类可读文案作哨兵，导入/写入新 Auth 时清空该字段。

### 182. codex_app_crash：snag 清理条件在旧 snagPids 已退出或为空时立刻清掉 snag，错误页提示提前消失

- 位置：`internal/provider/codex_app_crash.go:98`、`internal/provider/codex_app_crash.go:138`、`internal/provider/codex_app_crash.go:157`
- 严重度：中 · 置信度：medium
- 现象与证据：`if err == nil && (len(snagPids) > 0 \|\| len(pids) > 0) && !slices.ContainsFunc(pids, func(p int) bool { return slices.Contains(snagPids, p) }) { codexAppUnsnag() }`。第 138 行 `pids, _ := codexAppServersOn(...)` 忽略错误，失败时 pids 可能为 nil 并被记进 snagPids（157 行）；之后只要列出成功且 pids 中不含旧 pid（app 已退出、旧 app-server 被结束而新 app-server 尚未启动），snag 立即被清掉。
- 触发：Codex app 显示 fatal_error_broadcasted 错误页且自动重启失败（snag=true）。随后 app 退出/被用户关闭，或旧 app-server 被结束而新 app-server 还没起来，下一轮 codexAppStep 列出 pids=[]。
- 影响：Agents 行的“请重启 Codex app”提示（CodexAppSnagged）在 app 实际未恢复时就消失，用户看到错误页却没有任何指引。
- 修复方向：把清理条件改为“成功列出且至少存在一个不在 snagPids 中的新 app-server”：`err == nil && slices.ContainsFunc(pids, func(p int) bool { return !slices.Contains(snagPids, p) })`。

### 183. Codex app 卡住标志 c.stuck 只在路由变化时清零，用户按提示手工重启 app 后仍长期显示“请退出重开”

- 位置：`internal/provider/codex_app_server.go:499`、`internal/provider/codex_app_server.go:786`、`internal/provider/codex_app_server.go:835`、`internal/provider/codex_app_server.go:842`
- 严重度：中 · 置信度：medium
- 现象与证据：c.stuck 在 endCodexAppServer 失败（ErrDenied，842 行）、尝试 codexAppTries 次仍失败（835 行）或 codexAppGotNone 失败（786 行）时被置 true。清除它的唯一位置是 721 行 `c.stale, c.stuck = map[int]int{}, false`，该行只在 `changed` 分支（route/account 切换、首次进入 takeover）执行。用户手动重启 Codex app 后 route/out 不变、c.seen 仍为 true，没有任何路径把 stuck 恢复 false。
- 触发：一次自动重启 app-server 失败（如权限不足/进程不响应），stuck=true；用户按 Agents 行提示退出并重开 Codex app，app-server 正常启动，但之后无账号切换或路由变化。
- 影响：CodexAppStuck() 长期为 true，GUI（api.go:5286）一直展示“Codex app 卡住”的提示与 Restart 按钮，即使用户已完成手动恢复；直到下一次账号切换才消失。
- 修复方向：codexAppStep 每次列出 pids 后，若旧 stale 进程都已不在（或出现非 stale 的新 app-server），同时清掉 c.stuck 与 c.stale。

### 184. codexAppDeskStep 在 takeover/back 期间直接推进 c.desk，该次模型列表命名在 takeover 结束后永不触发重启

- 位置：`internal/provider/codex_app_server.go:884`、`internal/provider/codex_app_server.go:885`、`internal/provider/codex_app_server.go:931`
- 严重度：中 · 置信度：medium
- 现象与证据：`fresh := !at.IsZero() && !at.Equal(c.desk)`，紧接着 `if fresh && (takeover \|\| c.back != nil) { c.desk, fresh = at, false }` 把当前命名记为已处理（c.desk=at）。takeover 结束（out 变 false）后再次进入 codexAppDeskStep 时 `at.Equal(c.desk)` 为真，fresh=false，永远不会为这次列表命名去结束旧的 app-server；注释称 “that naming is noted and nothing ended for it”，但没有留下待办。
- 触发：magpie 接管已用尽账号（out=true）期间，magpie 的模型列表被命名/更新（CodexAppDesk 返回新时间）；随后额度重置或用户关闭 Takeover，进入正常（takeover=false, c.back==nil）循环，但 c.desk 已等于该时间。
- 影响：Codex app 的模型选择器停留在 takeover 前的旧列表，缺少新命名的模型，直到用户手动 Restart Codex app 或下一次列表命名产生新时间。
- 修复方向：takeover/back 期间只记录 pendingDesk（不推进 c.desk），在 `!takeover && c.back == nil` 时若 pendingDesk 非零则按它正常处理 stale 与结束。

### 185. codex_device_signin.go 轮询把网络错误计入 5 次终端失败，短暂网络抖动/代理重置即可提前终止 15 分钟设备登录；且 token 轮询无单次请求超时

- 位置：`internal/provider/codex_device_signin.go:126-145`、`internal/provider/codex_device_signin.go:44-62`
- 严重度：中 · 置信度：medium
- 现象与证据：The poll loop counts a network error (err != nil) toward `misses`, ending the whole sign-in after `codexDevicePollMisses=5` consecutive errors with `fail("couldn't ask ChatGPT whether the code was entered: " + err.Error())`; with the vendor interval ~5s, a ~25s proxy/DNS hiccup kills a 15-minute device-code flow and the user must restart. HTTP 403/404 (not entered yet) resets misses, but transport failures do not distinguish transient from terminal. Also codexDevicePost uses the flow ctx with no per-request timeout, so one stalled backend connection blocks the poll until the 15-minute deadline.
- 触发：A user starts device sign-in (e.g. on a server behind a flaky proxy) and enters the code slowly while 5 consecutive poll requests fail at the transport layer, or one poll connection hangs.
- 影响：Sign-in fails prematurely with 'couldn't ask ChatGPT whether the code was entered'; a hung poll delays the result up to 15 minutes.
- 修复方向：Use a per-request timeout, don't count plain transport errors as terminal misses (retry with backoff until the deadline), and keep misses only for non-network refusals.

### 186. windowsUsed 未排除 Text 行，文本展示窗口被当作已用量导致提前花掉 reset

- 位置：`internal/provider/codex_expiring.go:262`、`internal/provider/codex_expiring.go:143`、`internal/provider/codex_expiring.go:254`
- 严重度：中 · 置信度：high
- 现象与证据：`windowsUsed` 只判断 `if !w.Aside && w.Used > 0`，而同一文件 `expiringResetSpent` 的 `usedUp`/`backAt` 只检查真实窗口，`allowanceOf`（routing.go:1716）和 `accountWindowUsed`（account_window.go:134）都明确以 `w.Text` 排除文本行（如 claude_usage_cli.go:242、factory_usage.go:98 的 Text 行）。
- 触发：账号的 q.Windows 中只有 Text:true 的展示窗口（Used>0）而真实用量窗口为 0/尚未返回时，`check` 或 `resetRunsOut` 走到 `windowsUsed(windows)` 返回 true。
- 影响：账号其实没用量（或只有展示文本），但 expiring check 会认为 windowsUsed=true 从而提前耗尽 reset（花掉它并不 start 任何东西）；resetRunsOut 还会让路由的 Restarts 误以为窗口会在此时重置（routing.go:254→Restarts），影响 Use/Smart 选路。
- 修复方向：循环条件加上 `!w.Text`：`if !w.Aside && !w.Text && w.Used > 0`。

### 187. sharedGlobals 在项目仅按文件夹映射到已有 project（as[id]=mine）时提前 return，跨身份的 threads/排序等关联不会被 graft

- 位置：`internal/provider/codex_projects.go:497-521`、`internal/provider/codex_projects.go:531-565`
- 严重度：中 · 置信度：medium
- 现象与证据：`for _, id := range seq { if _, ok := all[id]; ok { continue }; p := union[id]; if k := codexRootKey(p); k != "" { if mine, ok := roots[k]; ok { as[id] = mine; continue }; roots[k] = id } ... }` 之后 `added := 0; for id, to := range as { if id == to { added++ } }; if len(removed) == 0 && added == 0 { return g, false, nil }`。当 union 中每个新项目都因 folder 已存在而映射到 another identity's id（as[id]=mine 且 id!=to）时 added 保持 0，函数直接返回 g、did=false，导致后面的 codexGraft 循环（531-565 行，用 as 把其他身份的 thread-project-assignments、sidebar-thread-metadata、project-order 等关联映射到本身份的 project id）完全跳过。
- 触发：owner 身份有 project A（folder /work），另一个身份有 project B（同一 folder /work），并在 B 下有 pinned threads/thread-project-assignments 等；union 里 B 被映射到 A（as[B]=A，不增加 added）。sharedGlobals 因而提前返回，这些关联不 graft 到 A，也不会为 owner 写入对应 globals。
- 影响：同一目录在不同身份下 id 不同的项目，其关联（thread 归属、排序、pinned 等）不会共享给 owner/其他身份；用户切换账号后看到项目但缺少 thread 关联/排序。
- 修复方向：将 `if len(removed) == 0 && added == 0 { return g, false, nil }` 改为同时检查是否有 `as` 中映射到不同 id 的条目（例如 `grafted := false; for id,to := range as { if id != to { grafted = true } }; if len(removed)==0 && added==0 && !grafted { return g, false, nil }`），或在 `as` 非空时继续执行 graft 逻辑。

### 188. NextLogin 在所有 spare 读数都 stale 时仍返回 stale 账户进行切换，可能切到早已耗尽的账户

- 位置：`internal/provider/codex_switch.go:487-507`、`internal/provider/codex_switch.go:625-634`
- 严重度：中 · 置信度：medium
- 现象与证据：循环中当 spare 读数已过期（old=true，由 claudeSpare 的 staleSpare 得出）且旧读数未 usedPast 时：`if old { if stale == "" { stale = l.User }; continue }`（488-494 行）。循环结束后先返回 best，再 `if stale != "" { return from, stale, false, true }`（504-506 行）——即使 stale 的 old 读数不可信，也无条件返回该账号切换。
- 触发：Claude 的 spare 账户只有 stale 的 /usage 读数（claudeSpare 返回 old=true）且旧读数显示未耗尽；当前账号耗尽触发 NextLogin 时，会返回该 stale spare 并切换。
- 影响：把一个可能实际已耗尽的账户切换为当前登录，请求立即失败并再次触发切换/抖动；旧读数误导路由决策。
- 修复方向：old 为 true 时不要直接返回 stale 账号；只有在有可信当前读数时才切，或保留 stale 但不切的判定并让调用方重读。

### 189. decideListDue 对“标记决策模型但当前没有”的本地服务永远为 true，导致每分钟重复抓取

- 位置：`internal/provider/decide.go:658-679`、`internal/provider/decide.go:1515-1546`、`internal/catalog/live.go:477-482`、`internal/catalog/live.go:234-240`、`internal/catalog/live.go:573-582`、`internal/provider/models.go:995`
- 严重度：中 · 置信度：high
- 现象与证据：对 omlx/mlxserve/ollama/llamacpp（serverMarksDecisions）抓取到空决策列表时，listedOMLXDecide 等返回 `[]catalog.Model{}`，fetchDecide 调用 catalog.SaveLive(decisionsID(p.ID), …, ms)；saveLive 对空列表执行 `os.Remove` 而不落盘（live.go:573），下一次 LiveShared 读不到文件返回 ok=false，于是 decideListDue 的 `if p.serverMarksDecisions() { return !ok }`（decide.go:676）恒为 true。注释“a server with no decision model loaded lists none, for good”与实际相反。newDueWaiting 因此每次都把该 provider 列为 due（fetchDue 走 fetchDecide），成功后又删除 newFailed，newFetchWait=1 分钟，于是每分钟重抓；fetchNewHeld 还因 `f.decide` 恒置 missing=true。
- 触发：本地 oMLX/MLX-Serve/Ollama/llama.cpp 已配置但未加载任何决策模型，FetchNew 循环运行。
- 影响：每分钟一次对本地服务的额外 /models(/status\|/api/tags) 抓取与日志；FetchNew 永远报告 missing=true（magpie 认为模型列表尚未就绪）。
- 修复方向：serverMarksDecisions 的“空即已答”需要可持久化的标记：例如空列表也写一个带 `fetched` 的空 live 文件（或 SaveLive 增加 SaveLiveEmpty / 记录独立时间戳），decideListDue 改为检查该时间戳而非 LiveShared 的 ok；openrouter 决策列表为空时同理。

### 190. PickerDeciders 的 keep() 认不出带 :effort / #account 后缀的组成员，固定 effort 命名过的决策模型会被隐藏

- 位置：`internal/provider/decide.go:1215-1223`、`internal/provider/decide.go:1178-1192`、`internal/provider/groupeffort.go:44-68`、`internal/provider/groupaccount.go:30-35`
- 严重度：中 · 置信度：medium
- 现象与证据：PickerDeciders 收集 named 集合时直接存入 g.Members 的原始字符串（可以是 `provider/model:high`、`provider/model:low+high`、`a/m:high#acct`）；而 deciders() 过滤时以 `keep(p.ID+"/"+m.ID)` 传入裸 `provider/model`。对固定了 effort（或带 account）的决策模型成员，`named` 中只有带后缀的串，keep 恒为 false，于是只要该 provider 有 picks（p.picking() 为真），这个被组命名过的决策模型就不在 OfferedDeciders/PickerDeciders 里。
- 触发：OpenRouter（或自定义带 picks 的决策 provider）已有 picks；某路由组的成员写成 `openrouter/liquid/d1:high`（固定 effort）或带账户后缀，Routing 页的分类器/成员选择器或模型 Effort 选择器打开时。
- 影响：已配置在组里的决策模型在决策模型选择器里消失（注释声称“一个组已经命名的决策模型总会被提供”），用户无法再选它/误以为被移除。
- 修复方向：在 PickerDeciders 构造 named 时先对每个 member 用 memberEffortIn(entries, id) 与 MemberAccount 去掉 `:effort(+levels)`、`#account` 后缀再入集合（或 keep 侧同样剥离），使裸 provider/model 能匹配。

### 191. DecideNames.Answer 先按答案 key 查 options、后还原 question 名，重命名问题与选项混用时选项映射失配

- 位置：`internal/provider/decide_names.go:286`、`internal/provider/decide_names.go:303`
- 严重度：中 · 置信度：medium
- 现象与证据：DecideAskNamed 在问题 k 被重命名时把 `names.options[key] = back`（key 是发送的新问题 key）。Answer 遍历答案 mapping 的 k：先用 `opts := n.options[k]` 恢复选项，再 line 303 `if was, ok := n.questions[k]; ok { k = was }` 还原问题名。如果 provider 返回的 answer key 已经是原问题名（未按发送 key 或模型改名），options 的 k 查不到，选项保持短 id；如果先还原问题名再查 options 才能覆盖两种情况。
- 触发：一个问题 key 需要重命名且其 choice options 也有超长 id 需要重命名，模型/供应商在答案中用原问题名（或与发送名不同的大小写/格式）返回。
- 影响：返回的 System One answer 中 choice 仍是短 id（optionID），非原始选项文本；调用方无法匹配选项，路由/分类器判断错误。
- 修复方向：先在循环开头用 n.questions 还原原始 question name，并用发送 key 与还原名两种查 options；同时将 n.options 兼按原始 question name 索引。

### 192. devinVariantIn fast-run 分支 in tier 循环在 levels 为空时 index out of range panic

- 位置：`internal/provider/devin.go:714`、`internal/provider/devin.go:715`、`internal/provider/devin.go:718`、`internal/provider/devin.go:888`
- 严重度：中 · 置信度：medium
- 现象与证据：在 tier 循环中 `by, levels := f.byLevel(tier), f.efforts(tier)`；先尝试 `by[devinNearest(effort, levels)]`，随后 `return by[levels[0]]`。`f.tiers()` 只按 `f.byLevel(t.word)` 非空判断，但 `f.efforts(tier)` 只遍历 `cursorLevelRank`（cursor_models.go:36 的固定列表）；若某 family 的 tier 变体 ID 末尾 level 词不在 cursorLevelRank（例如厂商新增/自定义 level 词，`devinLevels` 中的 "fast"/"priority" 之外的已含词都不在 rank，`min`→minimal 在 rank，但 `none/xhigh/max/minimal` 在 rank；`devinLevels` 与 rank 不一致：devinLevels 有 `xhigh`、`max` 而 rank 有，但若出现 rank 外 level 如自定义），`levels` 为空，`levels[0]` panic。
- 触发：请求带有 tier 的模型 `f.UID+"-fast"`（或 `-priority`）并指定 effort，某个 family 的 tier 变体 level 不在 cursorLevelRank（如 `min`→ `devinLevel` 返回 minimal 在 rank；但任何不在 rank 的 level 词，包括 devinLevels 里新增的）时，len(levels)==0 → panic。
- 影响：请求处理 goroutine panic（net/http 恢复并断连或进程内 panic 日志），该 Devin 模型请求全部失败，且可能影响并发中的请求上下文。
- 修复方向：进入 tier 逻辑前检查 `if len(levels) == 0 { continue }`（或回退到 f.efforts("") / f.Models[0].ID），避免直接索引 levels[0]。

### 193. groupeffortmap.cleanEffortMaps 丢弃成员固定 effort 的映射，但 memberEffortIn 对带 ':' 的模型判断可能把 model 名拆错

- 位置：`internal/provider/groupeffortmap.go:105`、`internal/provider/groupeffortmap.go:108`、`internal/provider/groupeffortmap.go:112`
- 严重度：中 · 置信度：medium
- 现象与证据：cleanEffortMaps 的 rename 回调内调用 `memberEffortIn(entries, id)`；id 为 cleanMember 后可能含 `group/...` 或成员带 `model:level`。如果 member id 的 model 名本身以 `:high` 结尾（例如 OpenRouter 的模型 `deepseek/deepseek-r1:free` 末尾不是 level，但某些 model 名可能以 `:high` 是合法后缀，如 `some-model:high`），isModel(entries, id) 未检查时会被当作 effort 拆开，且该成员的 EffortMaps 被清空。
- 触发：分组包含一个模型 id 本身以 `:high`/`:low` 等后缀结尾的模型（模型名真的以 `:high` 结尾），用户给它设置 EffortMaps。
- 影响：该成员的映射被误判为固定 effort 而丢弃；路由时 level 映射失效，模型收到错误 effort。
- 修复方向：在 cleanEffortMaps 中先查原成员 id 是否真实模型（isModel(entries, id)），若为模型则保留其全名不做 effort 拆分；检查顺序与 memberEffortIn 一致。

### 194. importapps.go ImportFromApps 以 mode=="key" 把条目加入已有 provider 时丢掉协议限制（AddKey 传空 Protocol），Anthropic-only relay 的 key 会被用于 Chat/Gemini 端点

- 位置：`internal/provider/importapps.go:170-187`、`internal/provider/keys.go:608-632`
- 严重度：中 · 置信度：medium
- 现象与证据：In the `mode == "key"` branch, after checking the entry shares a host with the existing provider, the code calls `AddKey(it.KeyOf, p.Name, p.Key, "")` — passing the empty Protocol. A relay entry imported from CC Switch with api=anthropic has p.Anthropic set and p.Preset empty (ccSwitchEntry line 809-820); joining that key with Protocol "" (any) means WithKey does not narrow endpoints, so the gateway may send this key to Chat or Responses endpoints on the relay that only accept Anthropic, yielding 404/401. AddKeys(higher-level) uses the same default.
- 触发：A relay provider already in magpie has Chat+Anthropic endpoints; the user imports another CC Switch entry (api=anthropic, same host, different key) and picks 'add as key' (KeyOf mode).
- 影响：Requests routed to the newly joined key via Chat/Responses protocol fail at the relay (Anthropic-only key); routing repeatedly rests it.
- 修复方向：Derive a Protocol from the endpoint kind the imported entry declared (Anthropic/Responses/Gemini) and pass it to AddKey; leave empty only when the entry declared Chat.

### 195. importapps.go ImportFromApps 忽略 AppImport.Off（Alma 里被停用的条目），用户选入后默认以启用状态加入 magpie

- 位置：`internal/provider/importapps.go:194-218`、`internal/provider/importapps.go:979-981`
- 严重度：中 · 置信度：medium
- 现象与证据：readAlma records `it.Off = "turned off in Alma"` when the provider was disabled there, and the picker's default selection skips Off entries (gui/importapps.go:42 `it.Off == ""`). But ImportFromApps never applies Off: in the default branch it calls `Save(p)` where p.Off is false, so a provider the user explicitly picked (still turned off in Alma) is added to magpie switched ON and starts taking traffic.
- 触发：A user who turns off an Alma provider and then picks it in the import dialog (or imports it explicitly); magpie adds and enables it.
- 影响：A provider the user had disabled in Alma immediately becomes active in magpie.
- 修复方向：When it.Off != "", set p.Off = true (or ask in the picker); reflect the flag on Save.

### 196. importapps.go merge() 只按首个 URL 的 host 判断或 sameProvider 合并；同一 key 但各协议 host 不同的两条条目会被错误合并并静默丢掉第二条的端点

- 位置：`internal/provider/importapps.go:691-710`、`internal/provider/importapps.go:712-719`、`internal/provider/importapps.go:340-363`
- 严重度：中 · 置信度：medium
- 现象与证据：merge folds an entry into an existing one when `h.Key == it.Provider.Key && h.Key != "" && (sameProvider(*h, it.Provider) \|\| hostOf(firstURL(*h)) == hostOf(firstURL(it.Provider)))`, then only fills empty endpoint slots: `for _, f := range ... { if *f.dst == "" { *f.dst = *f.src } }`. sameProvider returns true if ANY host in a matches ANY host in b (union); firstURL only inspects the first non-empty URL in fixed order (Chat, Responses, Anthropic, Gemini). Two entries sharing a key where h already has Chat=relayA and it has Chat=relayB (or it.Responses=relayB while h has Responses=relayC) pass the OR clause via some other matching host and are merged, silently discarding it.Provider's differing URL and appending only `From`.
- 触发：CC Switch has two entries with the same API key: one for Claude Code (Anthropic endpoint on anthropic.relayA) and one for Codex (Chat/Responses endpoint on relayA), where h already filled that protocol slot from a different host; or two entries sharing a key on a relay serving chat and anthropic on different hosts.
- 影响：A merged provider loses one endpoint silently; requests for that protocol go to the wrong host or fail, and the picker shows one merged entry.
- 修复方向：In merge, require sameProvider OR equal hosts AND only merge when the non-empty protocol URLs agree; if it.Provider has a protocol URL differing from h's, return it as a separate entry.

### 197. readKiroFile 忽略 ExpiresAt 解析错误并把缺 clientID 的 IdC 账号误判为 social

- 位置：`internal/provider/kiro_accounts.go:151`、`internal/provider/kiro_accounts.go:156`、`internal/provider/kiro_accounts.go:160`
- 严重度：中 · 置信度：medium
- 现象与证据：`c.expires, _ = time.Parse(time.RFC3339Nano, t.ExpiresAt)` 丢弃错误（空/格式不同 → 零值时间，是否 fresh 需看 fresh() 实现，但零值通常视为已过期）；`if strings.EqualFold(t.AuthMethod, "IdC") && c.clientID != "" { c.method="idc" } else { c.method, c.social = "social", true }` 把 AuthMethod=IdC 但 clientID 缺失的账号静默改为 social 并用 social 刷新流程（应为 idc 方式或明确报错）。
- 触发：kiro-auth-token.json 的 expiresAt 缺失/非 RFC3339Nano（旧格式），或 AWS SSO (IdC) 账号的 clientId/clientSecret 字段缺失（导入/手工编辑/旧备份）。
- 影响：ExpiresAt 为空时 token 被立即当作过期而频繁 refresh（可能 refresh token 轮换竞争）；IdC 账号缺 clientId 被按 social 刷新，vendor 端拒绝导致登录反复失败且错误信息误导。
- 修复方向：解析失败时把 expires 设为零并让 fresh() 判定为需刷新（或直接返回 err 让调用方报错）；AuthMethod=IdC 而 clientID 为空时返回明确错误而不是降级为 social。

### 198. login_import 用 e.refreshToken 做去重 key，但导入刷新后 token 已被旋转，同一文件再次导入识别不了且会报 refresh 被拒

- 位置：`internal/provider/login_import.go:503-549`、`internal/provider/login_import.go:771-781`
- 严重度：中 · 置信度：medium
- 现象与证据：importLogins 用 `key := e.refreshToken`、`have[e.refreshToken]`、`seen[e.refreshToken]` 去重；但 importLogin 的 codex 分支 `codexRefresh(ctx, raw, codexRefreshForced)` 会把 raw 中的 refresh_token 旋转成新值（account.go:1715-1717），返回的 l.Auth 里是新 token。下一次导入同一份旧文件：e.refreshToken 是旧值，而 have 是 logins.json 里收集的新 refresh token，have[旧] 为空，不会命中 exists；于是再次用旧 token 刷新，得到 refresh_token_reused 并失败。
- 触发：用户将同一份 Codex auth.json / CLIProxyAPI / codexbar 导出文件导入两次（第一次刷新旋转了 token）。
- 影响：第二次导入同一文件得到 refused 失败记录，可能让用户以为账号被登出；多账号文件中的失败也可能掩盖其余结果。
- 修复方向：导入去重同时按 email+account_id 匹配已有账号（导入前先检查 exists 而不刷新），或在刷新成功后把旧 refresh token 记录到一个 used 集合供下次去重。

### 199. loginsNow 对 list 为 nil 的 retired 内置（grok/zcode/kiro 等）在 PluginServes 返回 false 时直接调用 nil 函数 panic

- 位置：`internal/provider/logins.go:1357-1374`
- 严重度：中 · 置信度：medium
- 现象与证据：`for _, b := range []struct{ id string; list func() []Login }{ {"grok", nil}, {"copilot", copilotLoginList}, {"zcode", nil}, ... } { if !PluginServes(b.id) { side = append(side, b.list()...); continue } ... }`。对于 list 为 nil 的条目（grok、zcode、kiro、devin、workbuddy、WorkBuddyAIID、CommandCodePlanID、qoder、QoderCNID、zed、factory、MiMoID），若 PluginServes(b.id) 为 false（例如迁移状态不是 plugin、movers 注册缺失或 BuiltinRetired 判断为 false），会直接 b.list() 解引用 nil 函数，panic。
- 触发：任意一个 list 为 nil 的 agent 在 PluginServes(id) 返回 false 时进入该分支（例如 migration 状态不是 plugin 或测试/裁剪构建下 movers 未注册），loginsNow 调用 nil 函数 panic。
- 影响：进程在 Logins("") 时 panic 崩溃。
- 修复方向：对 b.list == nil 的条目跳过或保护：`if b.list != nil { side = append(side, b.list()...) }`；或把这些 id 的判断改为直接检查 BuiltinRetired。

### 200. loginsNow 对正在使用的 Codex 账号忽略 l.Lapsed 且不检查 AccessOnly 过期，过期账号仍显示可用

- 位置：`internal/provider/logins.go:1462-1479`
- 严重度：中 · 置信度：medium
- 现象与证据：对 using 的 Codex 账号，`lg.Lapsed = revokedLapse(l)`（1463 行）只反映 revoked 状态；而 !using 分支才检查 l.Lapsed 和 AccessOnly（1466-1477 行：lg.Lapsed = l.Lapsed，if l.AccessOnly { ... accessOnlyExpired(...) { lg.Lapsed = accessOnlyLapse(...) } }）。因此当 Codex 当前登录的账号本身带 Lapsed（如被 savedRefreshFailed 标记过期）或是 AccessOnly 且 token 已过期，列表仍显示为可用/已登录。
- 触发：Codex 当前签名在账号 A（liveLogin 返回 A）；A 的 refresh 已被拒绝写了 Lapsed，或 A 是 access-only 且 access token 过期。Logins("codex") 返回 A.Active=true 且 A.Lapsed 为空。
- 影响：Providers 页/面板把已失效的当前账号显示为正常；用户看不到需要重新登录的提示，请求失败时难以定位。
- 修复方向：using 分支同样合并 l.Lapsed（Lapsed 非空时保留）并对 l.AccessOnly 调用 accessOnlyExpired/accessOnlyLapse；将两种分支的 lapsed 计算抽成公共函数。

### 201. ServedPricesAt 以常量键缓存并把 at 闭包进结果，滑动/时段价格窗口在一分钟内不生效

- 位置：`internal/provider/models.go:3855-3878`、`internal/provider/hold.go:365-404`、`internal/budget/hold_price.go:39`
- 严重度：中 · 置信度：medium
- 现象与证据：ServedPricesAt(at) 用 `heldOf("served prices", func() []catalog.Price { return keptOf("served prices", func() []catalog.Price { ... priceIn(s, all, e.Provider.ID, e.Model, at) ... }) })`，缓存键完全不含 at。keptOf 在 Stamp 不变时保留最多 keptFor（1 分钟）且 heldOf 再保留最多 heldFor（1 秒）。priceIn 在 `!at.IsZero()` 时按 at 套 RateAt(p.pricedWindows(s, model), at)，所以 at 落在不同时段（RateWindow 的开/闭边界）时结果不同，而注释“a rate window that opens meanwhile is seen by the next build”只在 keptFor 到期后才成立。
- 触发：provider 配置了时段价格（RateWindows，如峰谷价），预算封顶（网关 key 成本上限）请求恰好跨越窗口边界前后一分钟（或持锁请求内传入不同 at）。
- 影响：hold_price 用旧时段价格估算“最贵模型”来截断/放行预算，跨窗口后最多 1 分钟使用错误价格（低估时可能放过超预算请求，高估时误挡）。
- 修复方向：把 at 纳入键（如按分钟截断 `at.Truncate(time.Minute)` 或价格窗口边界切分，或只在 at 为零/同一窗口内复用），至少直接把 `at` 的窗口归属加入 keptOf/heldOf 的 key。

### 202. Ollama legacy session 窗口 spans 为 0，被 windowsRunning 无条件跳过

- 位置：`internal/provider/ollama_usage.go:65`、`internal/provider/ollama_usage.go:107`、`internal/provider/warm_now.go:154`、`internal/provider/warm_now.go:157`
- 严重度：中 · 置信度：high
- 现象与证据：`ollamaLimit.window("Session limit", 0)` 生成 `Span: 0` 的 QuotaWindow；`warm_now.go:154` 的 `windowsRunning` 首先 `if w.Span <= 0 \|\| w.Aside \|\| w.Text ... { continue }`，因此 session 窗口永远不计入运行中窗口。注释明确说 legacy plan 的 session 没有 span，但会被 `windowsRunning` 当不存在。
- 触发：Ollama Cloud legacy plan 账号的 session 窗口刚启动（ResetsAt 在未来、已 idle 判断为运行），用户点击 Warm up all。
- 影响：windowsRunning 忽略 Session limit（只剩 Weekly）；若 Weekly 已 idle 则返回 false，重复发 warm-up 抢跑已启动窗口；若只有 session 则 n=0 永远返回 false，每次 Warm up all 都发请求。
- 修复方向：windowsRunning 不要仅凭 Span<=0 跳过：对 Span==0 的窗口按 ResetsAt 是否在未来（或 `!idle(asOf(w, now), now)`）判断是否运行中；或给 Ollama session 一个真实 span。

### 203. pickmatch.ruleTakes 对 free: 规则与 provider 模式匹配了不匹配的大小写/ID 名，且 free 只检查 catalog.Model.Free 而 pick 中的模型可能无该标志

- 位置：`internal/provider/pickmatch.go:58`、`internal/provider/pickmatch.go:66`、`internal/provider/pickmatch.go:70`
- 严重度：中 · 置信度：medium
- 现象与证据：`ruleTakes` 返回 `r.ids.MatchString(p.ID+"/"+m.ID) \|\| r.ids.MatchString(m.ID)`；compileRule 的 pattern 对 free 规则用 `free:` 前缀时把 free 标志和 scope 拆开。但匹配规则中的 `r.ids` 对 ASCII glob 是不区分大小写（asciiStarMatcher），而对 `re:` 是 `(?i)^...$` 除了 `(?-i)`；没问题。真正问题：对于 `free:workbuddy/*`（free=true），`ruleTakes` 先 `if r.free && !m.Free { return false }`，但如果 catalog 的 m.Free 字段只在来自 catalog 时被填充而 Aval 来自 plugin/relay 的模型 m.Free 未填（如静态 preset 或随 list 来自不同来源），按 `Free` 判断可能误滤。另外 `MatchedOf` 未考虑 provider.ID 大小写（p.ID 可能非小写，但 normalize 小写）。
- 触发：provider 使用 `free:*` 的 Match 模式，且其 Available 模型来自不携带 Free 标志的列表（自定义 relay 模型或 plugin 列表）。
- 影响：free 规则无法匹配本应免费的模型，或反之；用户无法用 free 规则自动选中免费模型。
- 修复方向：确认 Catalog.ViewModel.Free 在所有来源都填充（或在 MatchedOf 中按 provider 的 freeModel 判定回调统一计算 free，而不是只信 m.Free）。

### 204. pluginProtocol 不认 @ai-sdk/google-vertex，Gemini 的 Vertex 直连插件模型被误当成 OpenAI Chat 协议

- 位置：`internal/provider/plugins.go:310`、`internal/provider/plugins.go:311`、`internal/provider/plugins.go:315`
- 严重度：中 · 置信度：medium
- 现象与证据：switch m.NPM 只列了 `@ai-sdk/anthropic`, `@ai-sdk/google-vertex/anthropic`, `@ai-sdk/openai`, `@ai-sdk/azure`, `@ai-sdk/google`, `@ai-sdk/github-copilot`，其余一律 return Chat。AI SDK 中 Gemini-on-Vertex 的包名是 `@ai-sdk/google-vertex`，不是 Chat：magpie 会按 chat completions 构造/解析响应，而插件按 Google Vertex 的 Gemini 原生 body/streamGenerateContent 发送。
- 触发：插件声明一个 Gemini-on-Vertex 模型，npm 字段为 `@ai-sdk/google-vertex`（如 gcp-ai / vertex 类插件）。
- 影响：该模型的协议列表为 Chat：请求体翻译、SSE 解析与 /v1/models 的 API 宣告都错；请求到插件/上游格式不匹配返回 400/404，或响应被按 chat chunk 误解析导致空内容。
- 修复方向：在 switch 增加 `case "@ai-sdk/google-vertex": return CodeAssist`。

### 205. pluginRequestBase 只按 m.URL 是否以 /v1 结尾补 /v1，忽略 m.URL 的非 /v1 路径前缀，Anthropic 插件模型会被发到错误 URL

- 位置：`internal/provider/plugins.go:1081`、`internal/provider/plugins.go:1085`、`internal/provider/plugins.go:1086`
- 严重度：中 · 置信度：medium
- 现象与证据：`base := strings.TrimRight(firstOf(loader, m.URL, pp.API, npmBase[m.NPM]), "/")`；随后仅 `if ... && strings.HasSuffix(strings.TrimRight(m.URL, "/"), "/v1") && !strings.HasSuffix(base, "/v1") { base += "/v1" }`。当 loader 非空（插件 loader 返回厂商根地址）而模型的 m.URL 带路径前缀（如 `https://host/api/anthropic/v1`）时，函数直接丢弃 m.URL 的路径，只得到 `https://host` 或 `https://host/v1`。
- 触发：插件为 Anthropic 协议模型（npm 为 @ai-sdk/anthropic 或 @ai-sdk/google-vertex/anthropic）声明带路径前缀的 url，同时 loader 返回该厂商的裸根地址。
- 影响：pluginFetch 拼出的 URL 少了 `/api/anthropic` 之类的路径前缀，上游返回 404/重定向失败，该插件模型全部不可用。
- 修复方向：当 m.URL 与 loader 同 host 且 m.URL 路径不是 `/`、也不是 `/v1` 根时，以 m.URL 路径为前缀拼接：`base = strings.TrimRight(loader, "/") + pathOf(m.URL)`。

### 206. quotas group 的 percent 模式允许 limit<=0，产生负 Amount 或 0 限值卡片

- 位置：`internal/provider/quota_groups.go:213`、`internal/provider/quota_groups.go:217`、`internal/provider/quota_groups.go:221`、`internal/provider/quota_groups.go:230`
- 严重度：中 · 置信度：high
- 现象与证据：percent 分支 `case percent: w.Used = used * 100` 在 g.Limit != "" 时调用 `readQuotaLimit` 但没有检查 limit > 0；`w.Limit, w.Amount = limit, used*limit`。默认分支 line 230 对 limit <= 0 返回错误，percent 分支缺同样校验，负或零的 limit 会写入卡片并使 Amount 为负/零；用于上限比较时 Limit=0 窗口永远显示 0/0。
- 触发：自定义 provider 设置配额组 `used: "data.used%"` 且 `limit: "data.total"`，返回 JSON 中 data.total 为 0 或负数。
- 影响：卡片显示 Limit=0、Amount<0 或无法理解；路由按 Used/Limit 判断可能误判额度（0 限值永远满或空）；用户看不到有效限额。
- 修复方向：在 percent 分支当 g.Limit != "" 时检查 limit <= 0 返回错误（与下面 default 分支一致），并对 used 和 limit 做 [0,1]/[0,limit] clamp。

### 207. quota group 的 periodEnd 固定用 time.Local，与 Settings 时区的 Quotas/ResetClock 不一致

- 位置：`internal/provider/quota_groups.go:285`、`internal/provider/quota_groups.go:286`、`internal/provider/quota_groups.go:292`、`internal/provider/quotas.go:331`
- 严重度：中 · 置信度：high
- 现象与证据：`periodEnd` 执行 `now = now.In(time.Local)` 并用 `time.Local` 构造 day/month 边界；而 `quotas.go:331` 的 `ResetClock` 和 `settings.Location()` 以用户设置时区为准。当 Settings 时区（如 Asia/Shanghai）与 OS 本地时区（UTC）不同，quota group 的 period month/week 的 ResetsAt 会偏到机器时区，显示及窗口起止错位。
- 触发：用户在 Settings 设置自定义时区（与系统时区不同）并为自定义 provider 定义 `period: month` 或 `week` 的 quota group。
- 影响：额度组重置窗口的边界和显示日期按错误时区计算，周/月重置可能整体偏几小时，跨日附近导致用量统计窗口错误。
- 修复方向：periodEnd 使用 `settings.Location()`（`now = now.In(settings.Location())` 并以该 loc 构造时间），与 Quotas/ResetClock 统一。

### 208. RemoteHubs/noteRemoteHub 要求 p.Key 非空而不像 updateUpstreams 那样回退到 p.Keys，导致仅用 Keys 保存 key 的 Remote magpie 被忽略

- 位置：`internal/provider/remote_hub.go:50`、`internal/provider/remote_hub.go:62`、`internal/provider/remote_update.go:24`、`internal/provider/update_upstreams.go:24`
- 严重度：中 · 置信度：medium
- 现象与证据：`RemoteHubs`/`noteRemoteHub` 条件均为 `p.IsRemoteMagpie() \|\| p.SelfAnswered() \|\| p.Key == "" \|\| p.Anthropic == ""`；同包 `updateUpstreams` line 24-29 对 remote magpie 会在 `p.Key == ""` 时遍历 `p.Keys` 取第一个 !Off 的 key，remoteMagpieEndpoints/remoteMagpies (remote_quotas.go:300) 也只用 p.Key。若 remote magpie 的 key 存于 p.Keys 而 p.Key 为空（继承/同步/手工编辑产生），RemoteHubs 返回空，noteRemoteHub 直接 return，AskRemoteHub 也不动作。
- 触发：Remote magpie provider 的 key 在 `Keys` 数组而顶层 `Key` 为空（例如从别的电脑同步/复制或手工编辑 providers.json）。
- 影响：该 Remote magpie 的 MCP router（RemoteHub 桥接）不建立、不探测、不提示；同 magpie 的自动更新也同样被 UpdateRemotes 跳过（remoteMagpies 检查 p.Key != ""），功能静默缺失。
- 修复方向：在 RemoteHubs/noteRemoteHub/remoteMagpies 中像 updateUpstreams 一样在 p.Key=="" 时回退取 p.Keys 中首个未 Off 的 key。

### 209. pace 的 shortPace 选取未跳过不足 1 小时的分钟级限速窗口，与后面的 shorts 循环不一致

- 位置：`internal/provider/routing.go:1075-1086`、`internal/provider/routing.go:1112-1116`、`internal/provider/routing.go:1124-1131`
- 严重度：中 · 置信度：medium
- 现象与证据：主循环把任何 `l.Span != 0 && l.Span < budgetSpan` 的窗口送入 shorts 并更新 shortPace/shortDue（line 1082），而末尾的 shorts 修正循环明确 `if s.l.Span < time.Hour { continue // a rate cap of minutes, not an allowance }`。当账户只有这类短窗口（!any）时，line 1113-1114 直接返回 `paceRead{pace: shortPace, due: shortDue}`，分钟级限速窗口（如 5 分钟 100% 额度）的 pace 被算成 atReset/until 的小时数——满额时约 1200（%/小时），远高于任何周窗口的 ~0.6，且 due 为分钟后的重置时间。有预算窗口时该窗口又被跳过，行为不一致。
- 触发：插件/供应商返回 span 为分钟级（>0 且 <1h）的配额窗口且账户没有 >=24h 的预算窗口，Smart/Use-before-expiry 等按 Pace 排序。
- 影响：账户排序被分钟级限速窗口主导（几乎满额时仍排最前，或按错误 due 排序），Smart 路由在限速窗口边界附近频繁切账户。
- 修复方向：主循环的 short 分支同样加 `if l.Span >= time.Hour` 才更新 shortPace/shortDue（或把 minutes 窗口只计入 used/shorts 供 rate 判断），使两条路径一致。

### 210. allowanceOf 为 pool 窗口构造的 Limit 丢失 Free/Of/Amount/Unit，FreeLeft 与按量的窗口上限失效

- 位置：`internal/provider/routing.go:1744-1753`、`internal/provider/routing.go:1779-1798`、`internal/provider/account_caps.go:277-286`、`internal/gateway/routing.go:3733`、`internal/provider/plugin_usage.go:362-421`
- 严重度：中 · 置信度：medium
- 现象与证据：pool 窗口被转成 `pl := Limit{Used: w.Used, Span: w.Span, Name: w.LineName(), Resets: resets(w)}`，没有复制 `Free`、`Of`（w.Limit）、`Amount`、`Unit`。而 FreeLeft 遍历 capLimits()（含 l.pool）只在 `l.Free && l.Used < 100` 时返回 true，pool 条目 Free 恒 false；CapHeldWithin/NearCap 的 limitShare 对按量上限要求 `of > 0`（account_caps.go:278），pool 条目 Of=0、Amount=0，导致设在 pool 窗口名（LineName）上的 AccountWindowAmounts 上限被忽略。
- 触发：插件返回带 Pool/Family 的配额窗口并标了 Free（或用户对 pool 窗口设置按量上限 AccountWindowAmounts），比如带免费池额度的订阅账户。
- 影响：FreeExpiring/FreeCheapest 路由的 `a.FreeLeft(m)` 看不到剩余免费 pool 额度，账户不会被当作免费额度优先；pool 窗口的按量上限不生效。
- 修复方向：在构造 pl 时补齐 `Amount: w.Amount, Of: w.Limit, Unit: w.Unit, Free: w.Free`（如需要还可复制 RunsOut/Outlasts/Credits），与主窗口 Limit 字段集保持一致。

### 211. side_logins.go switchSideLogin 只给旧活动账号置 On=true，切换到已关闭(On=false)的账号后其仍为 off，与 UseKey 语义不一致

- 位置：`internal/provider/side_logins.go:239-257`、`internal/provider/side_logins.go:263-294`
- 严重度：中 · 置信度：medium
- 现象与证据：switchSideLogin sets `saved[j].First = j == i` and `saved[j].On = true` only for the previously active account (j == w); the newly chosen account i never gets On=true. setSideLoginOn allows turning a non-first account off (`saved[i].On = false`), leaving it selectable. Switching to that off account makes it First while On stays false; listSideLogins then forces out[first].Active/On=true for the page, but code reading savedLogin.On (e.g. account list JSON, pausedOwn, switching math) sees it turned off, and any later path that clears First (another switch) returns it to the off state silently. keys.go's UseKey explicitly turns the chosen key on ('makes one of a provider's keys the first, and turns it on').
- 触发：A user turns off a Copilot/Google/ChatGPT-API/plugin account (On=false, not first) and later clicks Switch/Use on it; saved.First becomes true but saved.On remains false.
- 影响：The UI's own state and API JSON show the chosen active account as turned off; a subsequent switch leaves it off without warning, so the user expects it to be 'on'.
- 修复方向：In switchSideLogin set `saved[j].On = true` for j == i (turning the chosen account on), as keys.go UseKey does.

### 212. login_import 导入 Codex 时 codexLogin 用 id_token 的 chatgpt_account_id 覆盖文件里的 account_id，workspace 可能落到错误账号

- 位置：`internal/provider/login_import.go:777-781`、`internal/provider/signin.go:928-947`
- 严重度：中 · 置信度：medium
- 现象与证据：importLogin 把文件读到的 e.accountID 传给 codexLogin，但 codexLogin 里 `if a := claimString(id, "https://api.openai.com/auth", "chatgpt_account_id"); a != "" { accountID = a }` 无条件用 id_token claim 覆盖显式传入的 accountID。Codex 的 workspace 切换只改 access token、保留 refresh token（见 logins_on.go:406-418 注释），因此文件 auth.json 的 account_id 与 id_token 的 chatgpt_account_id 可能不同：文件里的 account_id 才是当前 workspace。
- 触发：导入一个 account_id 与 id_token 内 chatgpt_account_id 不同的 Codex auth.json（用户在 Codex App 里切过 workspace 后导出），例如文件 account_id=B 而 id_token claim=A。
- 影响：导入的账号被记到错误 workspace，后续请求打到别的 workspace，卡片/限流归属错乱。
- 修复方向：codexLogin 优先采用显式传入的非空 accountID，仅在其为空时回退到 id_token claim。

### 213. AskUsage 在后台刷新进行中调用时不触发新读取，SubscriptionUsage 仍等待旧 pending 并返回早于本次请求的读数

- 位置：`internal/provider/subscription_usage.go:496-554`、`internal/provider/subscription_usage.go:1186-1204`
- 严重度：中 · 置信度：high
- 现象与证据：AskUsage sets `c.at, c.asked = time.Time{}, true` and clears loginUsageCache entries. The next SubscriptionUsage sees `if c.asked && !held { have, c.asked = false, false }`, then `if !fresh && c.pending == nil` — with a background refresh already in flight (c.pending != nil) no new refresh starts; the caller selects on `<-pending` and after the old refresh closes returns c.data fetched BEFORE the user's ask. The claudeAskGeneration guard (line 515) only clears c.at after that refresh lands, so the next call re-reads — this call still returns the stale pre-ask reading, contradicting the doc 'the next SubscriptionUsage waits for it'.
- 触发：User opens the Usage page or runs `magpie quota` (AskClaudeUsage/AskUsage) while a periodic/background refresh is still pending (startup warm-up or another page poll); the returned cards are the pre-ask snapshot and a fresh read only happens on the following call.
- 影响：The Usage page shows stale allowances right after pressing Refresh (no error); `magpie quota` reports values predating the ask.
- 修复方向：Record the ask generation with the pending refresh; if the pending refresh started before the ask, start a follow-up refresh when it lands and have the caller wait for that one.

### 214. claudeWindows 在 /usage 成功返回时用开读前的 e.heard 整条覆盖 c.m[key]，丢失读取期间新到的 rate_limit_event（noteClaudeLimits 写入的新 heard/heardSeq/statuses）

- 位置：`internal/provider/subscription_usage.go:1348-1354`、`internal/provider/subscription_usage.go:1326-1327`
- 严重度：中 · 置信度：medium
- 现象与证据：During a successful /usage read (which can take seconds), noteClaudeLimits (claude_limits.go) may store a newer rate_limit_event into c.m[key] (new ws/heard/heardSeq/statuses/err). On success claudeWindows writes `c.m[key] = claudeUsageEntry{at: now, ws: ws, heard: e.heard, statuses: c.m[key].statuses, tried: now, asked: asked, wait: e.wait, whole: true}` using the stale snapshot e.heard and its locally computed ws — discarding the heard windows/statuses written meanwhile (only the statuses map is read fresh, and only if the same key was reassigned). In the error path the code explicitly re-reads the map and keeps newer headers (`e = f // headers received while /usage ran are newer than e`), but the success path does not re-read e.heard/heardSeq from c.m[key] before overwriting.
- 触发：While Claude Code's /usage runs (a few seconds), a concurrent request through the gateway receives a rate_limit_event with a newer 5h/week window or overage status and calls NoteClaudeLimits; then claudeWindows overwrites the entry with the older pre-read `heard`.
- 影响：The newer header reading is lost; routing/Usage page shows the older window/status until the next event, and withHeardClaude's heardSeq ordering is reset (the overwritten entry loses heardSeq).
- 修复方向：Re-read c.m[key] under the lock before the write and merge: keep a newer heard/heardSeq/statuses when e.heardSeq < current.heardSeq (as the error path does).

### 215. dshWiredWith/dshRouteAgainSaid 静默吞掉 profile 读取和解析错误，损坏文件不被报告也不修复

- 位置：`internal/agent/dsh.go:3992`、`internal/agent/dsh.go:3995`、`internal/agent/dsh.go:3615`、`internal/agent/dsh.go:3620`、`internal/agent/dsh.go:3627`、`internal/agent/dsh.go:3628`
- 严重度：低 · 置信度：medium
- 现象与证据：dshWiredWith 3992-4000 对 dshRead(f) 返回 err 的 profile 直接 `case err != nil:` 空过（不加入 trouble），且后面 4009 行 dshRouteAgainSaid(f,...)：3615-3618 `raw, err := edit.Read(f); if err != nil { return "", nil }`、3619-3621 dshParse 返回 err 时 `if err != nil \|\| !dshWired(items)` -> 3627 行 `if err != nil \|\| ... { return "", nil }` 把 parse error 作为空返回。KeepDshWired 的轮询遇到这种 profile 得不到 trouble，r.done 可为 true 并 keep round，不再重试也不告警。
- 触发：某个 profile 的 cordis.patch.yml 被用户手改坏（YAML 语法错）或在被 dsh 写入中（半写），KeepDshWired 30s round 调用 dshWiredWith -> dshRead 返回 parse/read error 被忽略；dshRouteAgainSaid 返回空；日志无输出，trouble 空，round 被记录为完成。
- 影响：dsh 的 route 长期缺失而 magpie 日志/状态无任何异常；用户 dsh 启动报配置错误，Agents 页仍绿色；文件一直不会自动修复（直到手动修好）。
- 修复方向：dshWiredWith 对 dshRead error 追加 trouble；dshRouteAgainSaid 区分 fs.ErrNotExist（可忽略）与 parse/read 错误（返回 error），让 dshWriteError 记日志并阻止 r.done。

### 216. zcodeDefaultLevel 在 levels 为空（所有 level 都是 disabled）时 levels[0] 越界 panic

- 位置：`internal/agent/zcode.go:528`、`internal/agent/zcode.go:532`、`internal/agent/zcode.go:534`、`internal/agent/zcode.go:186`
- 严重度：低 · 置信度：low
- 现象与证据：`zcodeDefaultLevel(levels)` 先 `slices.Contains(levels, "medium")`；否则 `on := slices.DeleteFunc(slices.Clone(levels), func(l string) bool { return l == "disabled" })`；`if len(on) == 0 { return levels[0] }`。zcodeLevels 来自 `m.Efforts`，若某模型的 Efforts 只有 `"none"`（被转换为 disabled）或为空切片，levels 是 `["disabled"]`，on 为空，返回 levels[0]="disabled"，此时不会 panic；若 levels 为空切片（len 0），`levels[0]` panic。`zcodeProviderJSON` 只在 `levels := zcodeLevels(m.Efforts); levels != nil` 时调用 zcodeDefaultLevel；zcodeLevels 对空 efforts 返回 nil（var out []string），对非空但都是「none」的返回 ["disabled"]。因此 panic 条件：zcodeLevels 返回非 nil 空切片不可能（out 只有 append 后非空），但 zcodeDefaultLevel 应被防住空切片——其他调用者（将来/测试）也风险。当前直接触发点不存在，改为 medium/low。
- 触发：模型 Efforts 异常包含空字符串或调用方传入空 levels（如 zcodeLevels 行为变化、或单元测试直接调用 zcodeDefaultLevel(nil)）。
- 影响：潜在 panic / 返回非法默认级别。
- 修复方向：在函数开头 `if len(levels) == 0 { return "" }`，并对 on 为空时返回 levels 中安全的第一个非空值或空字符串。

### 217. BucketArchiveCap 对 RequestArchiveMB 直接左移无上界，超大设置溢出为负导致 prune 清空整个归档

- 位置：`internal/gateway/archive_bucket.go:40`、`internal/gateway/archive_bucket.go:184`、`internal/gateway/archive_bucket.go:189`、`internal/gateway/archive.go:66`
- 严重度：低 · 置信度：medium
- 现象与证据：archiveLimit clamps RequestArchiveMaxMB (min(mb,1024)) and LocalArchiveCap clamps (min(mb,1<<20)), but BucketArchiveCap does `return int64(mb) << 20` with no upper bound. For RequestArchiveMB > 8796093022207 the shift overflows int64 to negative; pruneBucketArchive then sees total > most always and goal = most-most/10 is also negative, so pruneBucketOnce deletes every archived object except the just-uploaded kept one.
- 触发：RequestArchiveMB in settings.json is set to a huge/overflowing value while the S3/Azure archive is enabled.
- 影响：The next prune pass deletes the whole existing archive in the bucket (data loss), and each upload keeps triggering prune passes because total never fits a negative cap.
- 修复方向：Clamp the same way as LocalArchiveCap (e.g. if mb > 1<<20 { mb = 1<<20 }) and reject non-positive/overflowing values before shifting.

### 218. sampleCache 键只含 artifact 与调用内容，不含模型/设置，答案被复用于不同 modelTier 或不同账户/供应商变化的同一页面

- 位置：`internal/gateway/artifacts_sample.go:416`、`internal/gateway/artifacts_sample.go:418`、`internal/gateway/artifacts_sample.go:556`、`internal/gateway/artifacts_sample.go:559`、`internal/gateway/artifacts_sample.go:561`、`internal/gateway/artifacts_sample.go:652`
- 严重度：低 · 置信度：low
- 现象与证据：sampleKey（416-421）哈希 [id, c.JSON, c.Messages, c.Tier, c.Model, c.Effort, c.Images]——看起来含 Tier/Model。缺陷是 c.Cache.Refresh 与 c.Cache.Off 未纳入 key（合理，刷新本来绕过），但 sampleCache 是进程级全局 map，key 含 artifact id，因此同一 artifact 的页面 A 调 sample 后，页面 B（同一 artifact 的另一版本/不同用户）只要消息/Tier/Model 相同就命中同一个缓存答案。更实际的问题是：缓存命中时（561 行）不检查当前调用方是否还允许使用那个 cached 的 named 模型（sampleEnd.Model 可能指向已被用户禁用的模型），也不重新检查额度/速率；缓存有效期最长 gcTime（默认 5 分钟，最长 24h），期间策略变化被忽略。
- 触发：页面先用 modelTier=default 发起 sample（缓存答案，named=某模型），随后用户禁用该模型或切换供应商，页面在 gcTime 内再次发同一调用。
- 影响：仍返回旧模型/旧答案，包括已被禁用的模型名和旧价格/统计口径，页面看到过期结果。
- 修复方向：在 sampleCached 命中时校验 cached.named 是否仍被允许（未被禁用/不在 ModelOff 列表），或在 key 中加入模型目录/禁用版本的指纹；并将缓存作用域限制在 artifact 版本或当前会话。

### 219. artifactSample 重试轮换时把 tier 调整到 c.Tier 的逻辑对未知 tier 用 map 零值比较，且 named 为空时 sampleEnd.Model 留空

- 位置：`internal/gateway/artifacts_sample.go:640`、`internal/gateway/artifacts_sample.go:641`、`internal/gateway/artifacts_sample.go:644`、`internal/gateway/artifacts_sample.go:645`、`internal/gateway/artifacts_sample.go:649`、`internal/gateway/artifacts_sample.go:161`
- 严重度：低 · 置信度：medium
- 现象与证据：640-647 行：`got.Tier, got.Model = tier, named`；当调用方未指定 model（c.Model==""，走 tier 自动选模型），sampleModel 返回 `pick.ID, sampleTierOf(...), ""`（206 行），named 为空，于是 sampleEnd.Model 为空字符串（649 行），页面永远看不到实际服务的模型名。644 行 `if t := c.Tier; sampleTierRank[t] > sampleTierRank[got.Tier]` 当 c.Tier 是未知/空串时 sampleTierRank[t]=0，若 got.Tier 也是未知（如模型名不含 quick/complex/sonnet 时 sampleTierOf 返回 "default"，rank=1），0>1 为假——但若 c.Tier=="inherit"（sampleTierRank 无此 key=0）且 got.Tier=="quick"（rank 0），0>0 为假，可接受。真正问题是 got.Model 恒空（未命名情形）与 c.Tier 与 got.Tier 的语义：页面拿不到实际服务模型，且 Tier 报告的是所选档位而非模型实际档位（sampleTierOf(pick) 已计算，但当 c.Tier 更高时被强制抬到 c.Tier）。
- 触发：页面以 modelTier=complex 调用 sample，但目录中只有 quick 模型（或 sampleSpent 选出 quick），got.Tier=quick，644 行把 Tier 报成 complex（c.Tier rank 2 > quick rank 0），与 649 行实际 serving 不符；同时 Model 为空。
- 影响：sampleEnd.Tier/Model 报告失实：声称 complex 档实际是 quick 模型，且 Model 缺失，页面显示与用量分层不准确。
- 修复方向：named 为空时用 pick.ID 的实际模型 ID 填充 Model（例如 sampleModel 额外返回 pick.ID）；Tier 报告实际所选档位，不要用 c.Tier 把它抬高，或在两者不一致时分别字段说明。

### 220. billing_line 的 system 为字符串时不保留原转义，整串经 json.Encoder 重编码，违背“其余字节原样”约定

- 位置：`internal/gateway/billing_line.go:87`、`internal/gateway/billing_line.go:140`、`internal/gateway/billing_line.go:72`
- 严重度：低 · 置信度：medium
- 现象与证据：For a JSON string `system`, systemWithoutBilling decodes sys.Str (unescaping) and re-encodes the whole string with billingJSON (json.Encoder, SetEscapeHTML(false)) and withoutBillingLine splices that in place of sys.Raw. Any \uXXXX escapes, \/ etc. elsewhere in the system prompt are rewritten (\u4e2d -> raw UTF-8, \u003c -> <), contradicting the comment at lines 56-59 ("Everything else goes as it was sent, byte for byte"). The array-block branch preserves untouched blocks as raw slices.
- 触发：A non-Claude/Claude-relay request whose `system` is a JSON string (not array) that starts with Claude Code's billing line and contains escaped non-ASCII or HTML-character escapes elsewhere.
- 影响：The re-serialized system prompt changes bytes beyond the billing line, which can break prompt-cache prefix matching against the agent's prior turns and violates the stated byte-for-byte contract.
- 修复方向：Strip only the leading billing-line bytes from the decoded string and rebuild the JSON string while preserving untouched escapes, or splice the raw string bytes when the line is a clean prefix (scan raw string content for the billing line before the first escape).

### 221. capSent 重新估算已发送字节时未套用 withinImageCap，与 forwardOnce 实际发出的体不一致

- 位置：`internal/gateway/body_cap.go:361`、`internal/gateway/body_cap.go:268`、`internal/gateway/body_cap.go:309`
- 严重度：低 · 置信度：medium
- 现象与证据：forwardOnce applies withinImageCap(p,to,path,body) (gateway.go:8485) before withinCap (gateway.go:8497), so the bytes actually sent can be much smaller than capSent assumes. capSent only re-applies codexImagesFit/imagesShrunk/capFit (line 362) and never withinImageCap; refitOverCap feeds that estimate into pageCapLeast/bedrockByteCapLeast thresholds, acceptedPageSize and `len(fitted) >= sent`, so comparisons use a body that was never sent.
- 触发：A provider with a known MaxImages/image cap removes older images (withinImageCap) and then returns a byte-cap refusal (413 / proxy 502 page) for a large body.
- 影响：sent is overestimated: a body shrunk below 4 MB by withinImageCap is still treated as >= pageCapLeast, statedCap can pass `n < sent` only because sent is inflated, or fitted is re-sent though not smaller than the real payload.
- 修复方向：Make capSent mirror the forwardOnce pipeline exactly (include withinImageCap), or record the actual sent length when the request body is built.

### 222. bodyPace 把剩余时间直接 float->time.Duration，极慢上传估算过大时溢出为负并打印反常时长

- 位置：`internal/gateway/body_from.go:90`、`internal/gateway/body_from.go:108`
- 严重度：低 · 置信度：medium
- 现象与证据：bodyPace computes `left := time.Duration(float64(d-n) / rate * float64(time.Second))` with rate = n/span seconds. For a slow trickle (e.g. n=100 bytes over 10h -> ~0.0028 B/s) and d-n of hundreds of MB, the nanosecond product exceeds int64 (>292 years) and the float->Duration conversion overflows (negative/implementation-defined), so left.Round() yields a bogus value in the 408 message.
- 触发：A client uploads a large declared body (Content-Length known, d large) at an extremely slow pace for hours so the idle watch reports the pace in the 408 error text / held report.
- 影响：The 408 text shows a nonsensical or negative "about ... more at that pace" estimate instead of a sane upper bound.
- 修复方向：Saturate before converting: clamp the float seconds to math.MaxInt64/time.Second (or cap at e.g. 999h) like retryAfterSaid does.

### 223. chatCallIDs 的请求侧 id 判定 callIDsSet 对含 `tool_calls` 但调用字段不是 id 字符串（如 id 为 null/数字）的请求返回 all=false 并进入 giveCallIDs；但 giveCallIDs 中 `case "assistant"` 的 decodeJSON 失败或 len==0 return false 不重置 open，导致紧随其后的 tool 消息被配上上上轮遗留的 open id

- 位置：`internal/gateway/chat_call_ids.go:39`、`internal/gateway/chat_call_ids.go:43`、`internal/gateway/chat_call_ids.go:63`
- 严重度：低 · 置信度：medium
- 现象与证据：giveCallIDs 闭包持 `open []string`。assistant 分支在成功解析出 tool_calls 后 `open = nil` 再遍历；但若 assistant 消息 `decodeJSON(m["tool_calls"], &calls) != nil \|\| len(calls)==0` 会 `return false`——**不重置 open**。于是如果上一条 assistant 的某调用没被 tool 消息全部回答（open 残留），下一条 assistant（无 tool_calls 或 tool_calls 为 null 的普通回复）不会清空 open；再下一条 role="tool" 消息（无 tool_call_id 或空）会被配上前一条残留的 open[0]。虽属畸形输入（历史里 tool 结果跨过无调用的 assistant 消息），但 Chat 请求被编辑/分叉后真实可达：“assistant(有调用)` -> 被截断的tool结果 -> assistant(纯文本) -> tool(孤立结果,无id)”；该孤立 tool 被配上早已回答过的旧调用 id，而不是保持空或被视为孤立。
- 触发：Chat 历史中一个未答完的 tool_calls 后紧跟无 tool_calls 的 assistant 消息，再跟一条缺 tool_call_id 的 tool 消息。
- 影响：孤立 tool 消息被错误绑定到旧调用 id，破坏 tool_call_id 成对性检查，或被上游发现 id 重复而拒绝。
- 修复方向：assistant 分支无论是否能解析 tool_calls 都先 `open = nil`（或仅在 role==assistant 时始终重置 open）。

### 224. toolImagesFollowToolMessages 在 tool 消息与用户消息合并失败（appendUserContent 返回 false）时仍可能把 toolEdits 留到后面分支；更关键的是新插入的 user 消息用 `at = last.Index+len(last.Raw)` 插在最后一个 tool 消息之后，但若最后一个 tool 消息的 content 被改成 string，插入位置正确；而若 `rawAt(body,c)` 为假则 edit 没加，toolEdits 也不加（正确）

- 位置：`internal/gateway/chat_text_parts.go:160`、`internal/gateway/chat_text_parts.go:181`、`internal/gateway/chat_text_parts.go:185`
- 严重度：低 · 置信度：low
- 现象与证据：逐段检查：第 169-179 行当 j<len(messages) 且 messages[j] 是 user 时，调用 appendUserContent(moved, c)；只有 ok && rawAt(body,c) 才把 toolEdits 与 user 编辑一起提交，并 `i = j; continue`。若失败（例如 c 是 gjson 不支持的形状），它会落到 181 行 `last := messages[j-1]`，此分支插入新 user 消息（把 toolEdits 落回）。注意此处 `i = j`，下一次循环 i 指向刚才那条 user 消息（role != tool → i++）。若 appendUserContent 失败是因为 `c.Index` 偏移不对（rawAt false），会走 181，last 的 rawAt 也可能 false，于是 toolEdits 没加，但循环仍把 `i = j`，然后 `i++`，不报错。逻辑总体正确，唯一漏洞：多个连续 tool 消息之间夹着 user 后，如果 appendUserContent 成功但 `rawAt(body, c)` 为 false，会 fall 到 181 分支，插入新 user 消息 `at = last.Index+len(last.Raw)`，而 `c` 的偏移不可信意味着 body 可能不是原始布局（topView 的 Index 对短 body 来自 gjson.GetBytes 相对 body 的绝对偏移，一般正确）。确定性不足，剔除。
- 触发：n/a
- 影响：n/a
- 修复方向：n/a

### 225. textPartsAsString 对含未知字段的 text part 的循环里 `isText = false; return false` 提前结束，但 plainTextParts 仍以 ok = isText && hasText 收尾：对含多个 part 的列表，最后一个 part 的情况才生效，其它 part 的 type 检查被覆盖

- 位置：`internal/gateway/chat_text_parts.go:335`、`internal/gateway/chat_text_parts.go:345`、`internal/gateway/chat_text_parts.go:351`
- 严重度：低 · 置信度：low
- 现象与证据：plainTextParts 遍历 content 的每个 part，用 ForEach 遍历 part 的字段：`case "type": isText = v.Str == "text"`；`default: isText = false; return false`。ForEach 的返回值为 false 会停止该 part 的字段遍历，之后 `ok = isText && hasText` 仍是基于最后看到的值。问题在于：若 part 的字段顺序是 {"text":"...","type":"image_url"}（text 先于 type），遍历先设 hasText=true 并 append texts，再设 isText=false；ok=false → 整个函数返回 false（正确）。若字段顺序是 {"type":"text","text":"a","foo":1}，default 分支把 isText 置 false 并 return false，ok=false（正确）。真正的问题：当 part 是 `{"text":"hello"}`（缺失 type）时，isText 初始为 false，hasText=true，`return isText \|\| k.Str == "text"` 因为 k=="text" 返回 true 继续遍历，最终 ok = false && true = false（正确）。再看 `{"type":"text","text":"a"}` 之后 ForEach 返回 `isText \|\| k.Str=="text"` → type 分支 isText=true 返回 true，text 分支返回 true，循环正常结束，ok=true。所以逻辑基本正确；但在 `default` 后 ForEach 停止，随后外层 `ok = isText && hasText; return ok` —— ok 在此已 false，外层 ForEach 返回 ok=false 停止，函数最后 `if !ok \|\| len(texts)==0` 返回 false。结论：无 bug，只是早退被外层重复处理。可以剔除该条。
- 触发：n/a
- 影响：n/a
- 修复方向：n/a

### 226. shapeChatTools 把 MCP/Responses 形状工具的 strict/description 等字段搬入 function 对象，但未删除顶层保留字段（如 type 保留、其余字段如 namespace/execution 留顶层），对严格 Chat 上游（SenseNova 等）仍可能 400

- 位置：`internal/gateway/chat_tool_shape.go:52`、`internal/gateway/chat_tool_shape.go:71`
- 严重度：低 · 置信度：low
- 现象与证据：shapeChatTools 对每个未成形的工具：把 name/description/strict 移到 fn 并 delete；把 parameters/inputSchema/input_schema 移到 fn["parameters"] 并 delete；随后 `m["type"]="function"; m["function"]=f`。注释说“a tool's other fields stay beside its function”。对于 Responses 扁平工具 {"type":"function","name":...,"parameters":...,"strict":...} 这没问题；但对 MCP 形状 {"name":...,"description":...,"inputSchema":...} 或 Anthropic {"name","input_schema"} 也没问题——非上述字段（如 "cache_control":{"type":"ephemeral"} 见测试）保留在工具顶层。若上游 Chat 严格模式只接受 {type,function}（多数 OpenAI 兼容实现如此，忽略未知顶层字段，但某些 pydantic strict / extra="forbid" 会 400），保留的顶层字段就会造成拒绝。测试 chat_tool_shape_test.go:99 明确断言 cache_control 保留（“a tool's other fields stay beside its function”），说明这是有意的；但这种保留对 #2622 的 SenseNova 等是否安全无保障。属于有意设计，剔除。
- 触发：n/a
- 影响：n/a
- 修复方向：n/a

### 227. chatTidy.line 里用 json.Marshal 重建 chunk，把上游 SSE 原文里的 < > & 转义成 \u003c 等，破坏逐字节透传并可能改变字符串内容比较

- 位置：`internal/gateway/chattidy.go:505`、`internal/gateway/chattidy.go:503`、`internal/gateway/chattidy.go:509`
- 严重度：低 · 置信度：medium
- 现象与证据：chatTidy.line 对任何被 needs() 判为需要修补的 chunk 都走 `c["delta"], _ = json.Marshal(delta)` 与 `chunk["choices"], _ = json.Marshal(choices)`、`json.Marshal(chunk)`。encoding/json 默认 EscapeHTML=true，会把 delta.content 里原本的 `<`、`>`、`&`（例如模型输出的 HTML、`a < b`、`AT&T`、XML 片段）改写为 `\u003c` 等转义形式。客户端 JSON 解析后文本相同，但：(1) 所有“字节级不变”的承诺在这一行失效（如保存的 raw chunk、基于原始字面的哈希/对比）；(2) 对 `delta.tool_calls[].function.arguments` 里的 JSON 字符串，`<` 变成 `\u003c` 仍是合法 JSON 字符串，但若客户端按原始字节做增量 JSON 拼接/校验会有差异；(3) chatTidy 的注释明确说其他字节“as they came”，但 line 内重建整个 chunk 丢掉了成员顺序与数字格式。compare with freeTidy/marshalPlain 都显式 SetEscapeHTML(false)。
- 触发：任何 chatTidy 需要修补的 chunk（如上游多发一个空 reasoning_content 或 finish_reason:""）且该 chunk 内容含 `<`/`>`/`&` 字符。
- 影响：SSE 字面差异；依赖原始字节或对输出做二次解析（如嵌套 JSON arguments 里有 `<`）的客户端行为可能改变。
- 修复方向：改用 marshalPlain（SetEscapeHTML(false)）或对未改动的字段原样拼接，保持成员顺序与转义风格。

### 228. toolPairsOut 把消息解码为 map 后原地改写 m["tool_calls"]，joinSplitChatCalls 把后一条 assistant 的 tool_calls 追加进前一条 map 共用底层切片，后续再被 pairToolMessages 复用

- 位置：`internal/gateway/chattidy.go:1383`、`internal/gateway/chattidy.go:1564`、`internal/gateway/chattidy.go:1388`
- 严重度：低 · 置信度：medium
- 现象与证据：toolPairsOut 解码 messages 后把每个消息的 tool_calls 转成 []map[string]any 写回 m；随后 `q["messages"], _ = marshalPlain(pairToolMessages(joinSplitChatCalls(msgs)))`。joinSplitChatCalls 执行 `prev["tool_calls"] = append(chatCalls(prev), chatCalls(m)...)`：若前一条 assistant 的 tool_calls 切片容量大于长度（解码器分配时常见），append 会原地写进它的底层数组并把后一条的调用混入前一条已共享该数组的其他引用；而该 msgs 切片此后只用于此一次 marshal，所以实际影响限于 joinSplitChatCalls 内部，不算严重缺陷。缺点：prev 在前一次迭代中被 out 持有（同一 map 指针），此 append 改写的是 prev 的字段值，语义上正确。另外 joinSplitChatCalls 把后一条的 content/reasoning_content 并入前一条（prev[k] = add），但未处理 reasoning（OpenRouter 字段）与 reasoning_text，也没有清理后一条消息本身——后一条 m 不再加入 out（意图如此）。此处被跳过的消息若带 tool_calls 已被并入 prev，但其 `content` 若为非字符串（如数组 parts）会被直接丢弃（`add, _ := m[k].(string)` 取不到 true，continue），内容丢失。
- 触发：Chat 请求中两条连续 assistant 消息都带 tool_calls，且后一条的 content 为数组型 parts（非 string），toolPairsOut 判定未配对后合并。
- 影响：后一条 assistant 的数组型 content 文本在合并时丢失（只有字符串 content/reasoning_content 会被并入）。
- 修复方向：合并时对数组型 content 也做拼接或转换为文本；或在不可合并时保留后一条消息原样而不是静默丢弃。

### 229. claudeClones 会话表满时随机删一条（map 迭代），而非最旧/UNREF

- 位置：`internal/gateway/claude_clones.go:128`、`internal/gateway/claude_clones.go:129`、`internal/gateway/claude_clones.go:130`、`internal/gateway/claude_clones.go:131`
- 严重度：低 · 置信度：medium
- 现象与证据：`if _, ok := cloneSessions.m[id]; !ok && len(cloneSessions.m) >= cloneSessionsMax { for k := range cloneSessions.m { delete(cloneSessions.m, k); break } }`（129-133）：注释说 "an old session is dropped for a new one"，但只保留 id→agent 无时间戳，删除的是 Go map 迭代到的任意项。
- 触发：一个长驻网关看到超过 4096 个不同 claude-cli session（含 omp 克隆）后，新会话到来触发淘汰。
- 影响：可能删掉刚刚还在活动会话的 clone 标记，使其后续无 system prompt 的旁路请求（title/commit message）不再被识别为 omp，Routing/使用记录把调用算成 Claude Code。
- 修复方向：记录写入时间（或维护 FIFO/有序队列），淘汰最旧的一项；至少不要淘汰最近写入者。

### 230. withoutClaudeSeals 对无法解码的 Claude 密封 reasoning item 直接 continue，静默丢弃该条输入

- 位置：`internal/gateway/claude_seal.go:77`、`internal/gateway/claude_seal.go:78`、`internal/gateway/claude_seal.go:79`、`internal/gateway/claude_seal.go:80`
- 严重度：低 · 置信度：medium
- 现象与证据：循环里先 `changed = true`，当 summary/content 非空而 `decodeJSON(it,&m) != nil` 时执行 `continue`（78-80），即既没把原 item 追加回 out，也没保留它；该 function 仅在其它分支 `out = append(out, it/b)`。注释说明 item 应“保留 summary，仅去掉 encrypted_content”。
- 触发：发往非 Claude Responses API 的请求里带有一个 reasoning item：encrypted_content 满足 claudeseal.Is，但整条 JSON 因 gjson 能解析而 decodeJSON 失败（例如重复 key/非对象/深层 shape 触发 decodeJSON 路径失败）。
- 影响：该 reasoning item 被静默从 input 中删除，模型丢失历史推理上下文（且无日志）。
- 修复方向：decodeJSON 失败的分支应 `out = append(out, it)`（原样保留该 item）而不是丢弃。

### 231. unpasted 用 UnixNano 存时间、失去单调时钟：系统时钟回拨会让 12 小时 -p 模式异常延长

- 位置：`internal/gateway/claude_subscription.go:9425`、`internal/gateway/claude_subscription.go:9631`、`internal/gateway/claude_subscription.go:9632`、`internal/gateway/claude_subscription.go:9633`
- 严重度：低 · 置信度：medium
- 现象与证据：9425 把 `time.Now().UnixNano()` 存入 unpasted atomic；imagesUnpasted 用 `time.Since(time.Unix(0, at)) < unpastedFor`（9632-9633）。经 UnixNano→time.Unix 往返后丢掉了 Go 的单调时钟读数，time.Since 退化为墙钟差；NTP/手动校时把时钟回拨后差值变小甚至为负。
- 触发：机器时钟向前漂移后再被 NTP 校正回拨（或用户改时间），期间记录过 unpasted。
- 影响：所有带图片的回合都被强制走 claude -p（计费×2、无交互缓存）远超 12 小时，直到墙钟追上；反之向前跳变会让优化提前失效。
- 修复方向：用 time.Now() 保存墙钟基准并在进程内另存单调起点（或 time.Since 时以包级 time.Now 的单调读数作起点），不要经 UnixNano 往返。

### 232. processAppOver 在连接上缓存 userNames(as) 结果，用户中途修改设置对该连接不生效

- 位置：`internal/gateway/client_process.go:104`、`internal/gateway/client_process.go:109`
- 严重度：低 · 置信度：medium
- 现象与证据：connCaller 的 c.named[as] 只算一次 userNames(as)（注释 once a connection）；用户之后把该 library id 加入/移出 AgentSuffix、路由规则、ClientAgents 等设置，复用同一 keep-alive 连接的后续请求仍按旧值判定。
- 触发：用户运行中修改某 client id 的 clientAgents/路由规则等设置，而 agent 复用已有 HTTP/1.1 keep-alive 连接。
- 影响：新设置对该连接后续请求不生效，直到连接重建，行为与设置页不一致。
- 修复方向：让缓存随 settings 变更版本失效，或每次请求都查（只是小 map 查询）。

### 233. withLastField 不校验 body 是合法 JSON 对象就按首尾花括号切片插入字段

- 位置：`internal/gateway/cline_pin.go:35`、`internal/gateway/cline_pin.go:44`
- 严重度：低 · 置信度：low
- 现象与证据：end := bytes.LastIndexByte(body, '}'); start := bytes.IndexByte(body, '{')；withLastField 不校验 body 是合法对象，只按首 '{' 到末 '}' 之间非空就加逗号并追加字段。在当前调用链 requestModel 已通过 decodeRequest 解析并校验 model 字段，所以正常流量下 body 必为含 model 的 JSON 对象；但若有 route 在 model 校验后、调用前（例如中间件/插件 hook 改写或其它调用方 openrouter_upstream）传入了字符串中含 '}' 或非对象的 body，会把 provider 插到错误位置。
- 触发：插件/中间件或其它调用方在 model 校验之后改写 body 为非对象/含未配对花括号的 JSON，再经 clinePin/openRouterUpstream。
- 影响：改写后的 body 非法导致上游 400，或字段错位。
- 修复方向：先用 jsonCheck/topGet 验证 body 是合法对象，或复用 rewriteTopMember 的成员偏移逻辑再追加。

### 234. codexUpstreamOn 用 redactedHits 包装 w 后，在 200 流式分支写到原 w 或 extra headers 的顺序不当，masking 还原可能不完整

- 位置：`internal/gateway/codex_backend.go:1242`、`internal/gateway/codex_backend.go:1833`、`internal/gateway/codex_backend.go:1855`、`internal/gateway/codex_backend.go:1895`
- 严重度：低 · 置信度：medium
- 现象与证据：1242 行 `w, body, unmask, maskedHits, err = redactedHits(maskedFor(...), w, body)`，此后 w 是 masking writer（或原 writer）。1833-1856 把 res.Header 写进 out.Header() 并 WriteHeader；1242 的 unmask 通过 defer 在函数返回时执行，若流式响应期间上游原样回写占位符，masking writer 的 Write 负责还原。问题在于 1242 的 w 也可能是 redactedHits 在 `n==0` 时返回的原 w（redact.go:96-98 只在 n==0 时把 o.b=body），而调用方仍按 masked 处理；且 stream 路径中 1888 `out.Write(buf[:n])` 里 out=w 或 hw（newHoldWriter(w)），holdWriter 包的是 masking 后的 w，还原/延后写出顺序依赖 holdWriter 的 flush/settle。
- 触发：Codex 的 /responses 请求满足 masking 命中（或 n==0 但仍有占位符需要还原）并且上游回复走 holdWriter/流式路径。
- 影响：占位符未被还原（或已被还原但记录成 masked）导致响应中露出掩码文本或隐藏真实内容，统计与实际不一致。
- 修复方向：确认 redactedHits 返回的 w 在所有路径（包括 hw=newHoldWriter(w) 与 1833 的 header 写入）都使用同一 writer；在 n==0 时用明确的 no-op 而非原 w；测试覆盖 masked 命中 + 200 SSE + overload hold 组合。

### 235. codexUpstreamOn 的 handOn 记录 Time/Millis 以最后一次 try 的 began 为基准，多轮重试后逐次失败行时间归属错位

- 位置：`internal/gateway/codex_backend.go:1482`、`internal/gateway/codex_backend.go:1499`、`internal/gateway/codex_backend.go:1507`、`internal/gateway/codex_backend.go:1957`
- 严重度：低 · 置信度：medium
- 现象与证据：askAgain 在 1507 把 began 设为新 try 起点并在 trace 里追加 try；但 handOn（1474-1490）写 usage.Record 时 `Time: began` 并 `Millis: time.Since(began)`，而 handOn 是 askAgain 开头调用、began 尚未更新的时刻——它用上一个 try 起点记录本次失败。每次重试后的最终 `call.Fallback`（tried 的拼接）和 `call.FirstReasoning = first.reasonedFrom(start, nt.sentAt(began), ...)` 都按最后 try/总 start 归属。
- 触发：一次 Codex /responses 请求因 overload/429/5xx 触发一次或多次 askAgain 重试后成功或失败。
- 影响：Routing 页/Usage 里 handed-on 行的开始时间和批量耗时错位；最终行的 TTFT/耗时归属可能指向错误 try，难以判断慢在哪一次重试。
- 修复方向：handOn 接收当前 try 的 try.Start（在 askAgain 更新 began 之前记录）；让最终行引用真实 try.Start，逐次重试的 Fallback 与 try 列表一一对应。

### 236. codexCompact 返回本地摘要时不检查 r.Context().Err() 之外还有 late() 与 client.Err() 竞争，边界时可能向已关闭连接写 200

- 位置：`internal/gateway/codex_backend.go:4451`、`internal/gateway/codex_backend.go:4592`、`internal/gateway/codex_backend.go:4615`
- 严重度：低 · 置信度：low
- 现象与证据：codexCompact 用 budget=context.WithCancelCause(client) 与 timer 触发 sideTimedOut；`late()` 只判断 budget 的 cause 是否 sideTimedOut。若 client 此时已取消但 budget 的 cause 先被 sideTimedOut 覆盖（或计时器窗口内 r.Context() 刚被取消而 client.Err() 检查在 4592 之后才做），lateSummary 仍会调 localSummary、设置 local，并继续走到 4615 的 200 SSE 写出。
- 触发：Codex 等待 compaction 摘要接近 5 分钟超时/连接中断的边界时刻。
- 影响：可能为已断开的客户端生成无意义的本地摘要并写出 200（丢弃/浪费），或把失败状态标成成功。
- 修复方向：在 late() 之后、localSummary 之前先检查 client.Err() != nil 并早退（不生成摘要、不计成功）；把 budget 的取消原因与 client.Err() 分开判断。

### 237. localSummary 丢弃全部 tool call/output 与 reasoning，最近的工具交互不在兜底摘要里

- 位置：`internal/gateway/codex_backend.go:4889`、`internal/gateway/codex_backend.go:4903`、`internal/gateway/codex_backend.go:4809`
- 严重度：低 · 置信度：medium
- 现象与证据：localSummary 只把 role=="user" 的项（含 agent_message）收进 asked，role=="assistant" 覆盖 last；itemText 对 function_call/custom_tool_call/function_call_output 返回 role 分别是 "tool call"/"tool output"，两者都不在匹配里，全部被丢弃。若 compaction 前模型最后一条输出是一次 tool call（role 为 "tool call"）而非 assistant 文本消息，last 为空。
- 触发：Codex 对话在一次长工具调用后触发 compaction，模型最后一条输出是工具调用而非文本消息，且走了本地兜底（403 后、超时、未知错误）。
- 影响：兜底摘要缺少最近工具调用与结果状态，Codex 恢复后可能重复已完成的编辑/命令或丢失当前进展。
- 修复方向：把最近的 tool call/output（先截断）纳入摘要，例如 last 为空时取最近 tool output 的文本；或在摘要头部保留最近一条工具结果。

### 238. codexCompact 的 compactFails guard 对 hold 期间的 previousModel 跳过，但又把多个 key 共享于所有模型/对话组合导致跨对话误伤有限

- 位置：`internal/gateway/codex_compact_guard.go:53`、`internal/gateway/codex_compact_guard.go:61`、`internal/gateway/codex_backend.go:4378`
- 严重度：低 · 置信度：low
- 现象与证据：compactKey 为 `model + "\x00" + prompt_cache_key`；prompt_cache_key 缺失时返回 "" 且 held/failed 都早退不计数（这正是「无 key 不计数」的文档意图）。但 Codex 的部分侧请求（标题、prediction 等）可能共享 prompt_cache_key，或同一对话换模型后再切回时旧 key 的失败计数仍残留（failed 每 5 分钟重置一次 n，但 last 会续上）。
- 触发：同一 prompt_cache_key 在换模型/多次 compaction 后交错失败（例如压缩模型临时 429 后换回）。
- 影响：hold 计数把不同模型的失败混在同一 key 维度（实际含 model 所以分开），但对话在换回原模型时仍可能落在旧守卫窗口内，被 400 拒绝。
- 修复方向：确认 Codex 侧请求的 prompt_cache_key 是否共享；若共享则 key 应加 kind（仅对话本身的 compaction 计数），或在 successful compaction 后尽快清除同对话的旧模型计数。

### 239. imageHeardOf 用 l.Resets.After(now) 判定图像窗口新鲜度，仅带 reset-after-seconds 的 header 会留下零值 Resets 而被永久判过期

- 位置：`internal/gateway/codex_image_limits.go:89`、`internal/gateway/codex_image_limits.go:93`、`internal/gateway/codex_limits.go:174`、`internal/gateway/codex_limits.go:186`
- 严重度：低 · 置信度：medium
- 现象与证据：headerLimitsOf（codex_limits.go:174-195）在缺 reset-at 时用 reset-after-seconds 计算 l.Resets，两者都缺时 Resets 保持零值。imageHeardOf（codex_image_limits.go:89-94）以 `ok && l.Resets.After(now)` 判有效；零值 Resets 使 After(now) 恒 false，即使 image window 实际刚听到 used_percent。
- 触发：ChatGPT 图像 API 的响应头只给 reset-after-seconds 而不含 reset-at（或两者都未解析到）。
- 影响：该账号的图像窗口被 imageHeardOf 判为已过期/无听闻，图像用量的 UI 与判定丢失刚学到的窗口，可能误判可用或强行重读。
- 修复方向：imageHeardOf 在 Resets 为零值时按 window_minutes 推出截止（now+window）或用 l.Used 与 window 判断，而不是直接判过期；补无 reset-at 的回归测试。

### 240. codexLimitsTap 以总缓冲 64KiB 判定超时，事件行跨 Read 或超过上限时被丢弃且此后不再解析

- 位置：`internal/gateway/codex_limits.go:259`、`internal/gateway/codex_limits.go:280`、`internal/gateway/codex_limits.go:249`
- 严重度：低 · 置信度：medium
- 现象与证据：look 只在缓冲中出现 `\n` 时切行；当 `len(t.buf) > codexLimitsScan`（64KiB）仍无完整行时置 done=true 并丢弃整个 buf。若 codex.rate_limits 的 `data:` 行本身 >64KiB 或前缀有 >64KiB 非事件数据，事件被丢且永不再读；Read 的 `if n > 0 && !t.done` 之后不会继续扫描。
- 触发：ChatGPT 账号回复的首个 codex.rate_limits SSE 事件长度超过 64KiB，或流开头有较长的非事件部分。
- 影响：账号限额与 credits 的实时学习被跳过，用量上限/credits 状态更新滞后。
- 修复方向：按行累积 data: 直到换行再解析，把扫描上限按事件最大长度设置并允许超长 data 行分片累积；区分「已扫描范围」与 done。

### 241. codexSocket 的 codexKeepPut 在 codexKeepMax 超限时选 evict 未保护 evict==nil 时会用零值指针访问

- 位置：`internal/gateway/codex_socket_keep.go:218`、`internal/gateway/codex_socket_keep.go:224`、`internal/gateway/codex_socket_keep.go:232`
- 严重度：低 · 置信度：low
- 现象与证据：codexKeepPut 在 `len(codexKeepPool) > codexKeepMax` 时用 `for _, e := range codexKeepPool { if evict == nil \|\| e.used.Before(evict.used) { evict = e } }` 选最旧条目。map 元素是 *codexKept，若范围内有任何条目的 used 是零值或全部非空，evict 非 nil；只有 map 为空时才可能 nil，但那与 len>max 矛盾。唯一风险是之后 map 被并发改成空（同锁下不可能）。
- 触发：codexKeepPool 超过 32 个条目时插入新条目。
- 影响：当前逻辑下不会发生 nil 解引用；但该 evict 选取依赖 map 非空（len>max 保证）且没有对 `evict == nil` 的显式保护，若未来条件/并发语义变化则会在 224/232 处 nil 解引用。
- 修复方向：在 `if evict != nil { delete...; evict.close() }` 处保持 nil 检查，并显式 `if evict == nil { return }` 或省略未排序条目的 used 比较。

### 242. commitJSON 对 JSON 应答只按必需键取值，缺少 message/title/body 时不回退到整体文本，返回空

- 位置：`internal/gateway/codex_titles.go:184`、`internal/gateway/codex_titles.go:169`、`internal/gateway/codex_titles.go:242`
- 严重度：低 · 置信度：medium
- 现象与证据：commitJSON 解析模型文本为 fields。`whole := t; if len(fields) > 0 { whole = given("message") }`，`title, body = given("title"), given("body")`。当模型输出形状不同（如 {"subject":...,"description":...}）且 names 是 message 时，v=whole 为空 → v=title 为空 → 242 行 `if v == "" { return "" }` 返回空，也不尝试把整段 t 当 message。
- 触发：模型在 commit_message/pull_request_message 侧调用返回 JSON 但键名不是 message/title/body。
- 影响：Codex 得到空 commitJSON（no usable text），commit message 生成失败，尽管模型给了可用文本。
- 修复方向：当 fields 非空但关键键皆空时，回退到原始 t（或 fields 中第一个非空字符串值）作为 message/title；仅当 fields 确有对应字符串才走 JSON 路径。

### 243. predictionJSON 失败（ok=false）时 codexPrediction 丢弃 ok 仍写出 200 {"suggestion":null}，与 check 记为失败不一致

- 位置：`internal/gateway/codex_titles.go:623`、`internal/gateway/codex_titles.go:587`、`internal/gateway/codex_titles.go:720`
- 严重度：低 · 置信度：medium
- 现象与证据：check（581-592）在 predictionJSON(messageText(res)) 返回 ok=false 时返回 noPrediction（在 P2P 记为失败）；但 623 行 `p, _ := predictionJSON(...)` 忽略 ok，p 为 noSuggestion，随后 predictionItem(id, p) 照常写出 200 SSE。check 与写出判定不一致。
- 触发：object 模式下模型返回非 JSON 或 JSON 但 suggestion 类型非法/缺失。
- 影响：用量/路由页记作失败（noPrediction）而客户端收到 200 的 {"suggestion":null}；两处判定不一致，后续调整 predictionJSON 返回形状时可能将非法值写入响应。
- 修复方向：用 ok 决定是否构造 predictionItem，ok=false 时与 !object 分支一致输出空 out，并让 check 与写出共享同一判定。

### 244. summaryJSON 对键名不在列表的 JSON（如 {"text":...}）返回空并判失败，即使模型给了可用摘要

- 位置：`internal/gateway/codex_titles.go:785`、`internal/gateway/codex_titles.go:764`、`internal/gateway/codex_titles.go:523`
- 严重度：低 · 置信度：medium
- 现象与证据：summaryJSON 先 labelled(fields, summaryLabels) 找 summary/摘要/总结/總結/要約/요약；找不到时 t 仍是原 JSON 字符串（以 '{' 开头），`if t == "" \|\| strings.HasPrefix(t, "{") { return "" }` 直接判空。合法 JSON 但键不在列表（如 {"text": ...}）的内容被当废答，codexShaped 的 check 触发 missing(noSummary)。
- 触发：经 Chat/Anthropic 翻译路径的模型在 thread_summary 请求里输出 {"text": "..."} 等未列入 summaryLabels 的键。
- 影响：明明有可用摘要却报「summary: no summary in the model's answer」，Codex 线程的活动摘要更新失败。
- 修复方向：labelled 失败且 t 以 '{' 开头时，回退为取对象中第一个/唯一的非空字符串值作为摘要；或在 JSON 不含已知键时按原文本处理。

### 245. streamTranslated 空回复/loop 重试在重置 kept/stop 时不清空 `relooped` 已发的 enc.keepalive 状态；以及 empty 重试的 before/this 计算（continuation 与 empty 共用）在 empties++ 后未重置 `spoke`/`said`，导致后续第二次 empty 判定用旧的 said 值

- 位置：`internal/gateway/continuation.go:562`、`internal/gateway/continuation.go:592`、`internal/gateway/continuation.go:856`
- 严重度：低 · 置信度：low
- 现象与证据：每轮 try 开始（663 行 for 循环）变量 `spoke, relooped` 声明在循环外（569 行），循环体重置了 failed/failedCode/failedStatus/cut/serr/errNamed/failedVendor/spent，但没有重置 `spoke`。`spoke` 由 emit 里的 `spoke = spoke \|\| saysSomething(ev)` 更新，仅用于 h.onLoop 回调（loopReasks 判断）——若第一轮没有说出任何内容但被 loop 回调（relooped）打断，`spoke` 仍 false，第二轮正常；若第一轮说了什么后截断续写，spoke=true，续写轮不再允许 loop 重试（合理）。`said` 在 592 行同样在外层；KStop/KUsage 前的 kept 逻辑用 `!said`；empty 重试 continue 时（864）`kept, stop = nil, ""` 但 `said` 未重置——若这一轮在 KStop/KUsage 前收到 saysSomething(ev) 会把 said 置 true，而空回复条件要求 !said，所以 said=true 不满足；只有当 saysSomething 为 true 但 empty 仍触发？empty 条件是 `!said`，既然 said 已 true 就不会进入 empty 重试。OK。`spoke` 在成功/重试间不重置可能让后续 try 的 loopReask 失效（第一轮 spoke=true 后续即使第二轮还没说话也不允许 loop 重试）——很小的边界。剔除。
- 触发：n/a
- 影响：n/a
- 修复方向：n/a

### 246. draw_workbuddy / draw_muse 等 eachDrawing 并发分支共享 replySink 的 heardHeaders 但未合并响应头，首个成功分支的 headers 可能为空导致丢失厂商响应头

- 位置：`internal/gateway/draw.go:2571`、`internal/gateway/draw.go:2587`
- 严重度：低 · 置信度：low
- 现象与证据：eachDrawing picks `headers = r.headers` when `headers == nil \|\| len(out.Images) == 0 && len(r.out.Images) > 0`. For results that have images in r.out, it assigns headers; but if the first result processed has len(images)==0 and a later one has images, the condition is true and headers is replaced — ok. However for results with zero errors it returns code 200 and `sink.put(headers)`; headers could be nil if all results had no headers (empty map non-nil since initialized `http.Header{}`), so fine. The bug is that `sink.put(headers)` uses a single result's headers, dropping headers of the other concurrent answers (e.g. a provider's rate-limit/request-id from another branch).
- 触发：n=2 drawing on a vendor answering each in parallel: only one branch's passed reply headers reach the HTTP response, the other branch's headers (e.g. X-Request-Id) are lost.
- 影响：Minor: reply headers from one of several concurrent image answers are dropped.
- 修复方向：Merge non-empty header sets from branches in result order, preferring the first that has images.

### 247. settleTier 在 resolution=auto 且 size 为档位（如 2K）时同时丢掉 tier 与 size，按模型默认尺寸绘制

- 位置：`internal/gateway/draw_tier.go:75`、`internal/gateway/draw_tier.go:78`、`internal/gateway/draw.go:704`
- 严重度：低 · 置信度：medium
- 现象与证据：`if st := tierOf(d.Size); st != "" && t == "" && !strings.EqualFold(resolution, "auto") { t = st }` (line 75): when the request explicitly sends resolution "auto" and size "2K"/"4K", t stays "". Then `shape()` returns "" for any size that is a tier (draw.go:704-709), so neither `resolution` nor `size` reaches the vendor: `imagesAPISize` returns d.Size ("2K") only if d.Tier != ""? imagesAPISize: `if d.Tier == "" ... return d.Size` → returns "2K"; but `fields` only sets size when value non-empty → "2K" is sent as size! Hmm actually imagesAPISize returns d.Size="2K" so size "2K" is sent. Let me re-check: draw.go:1851 `size := imagesAPISize(p, model, d)`; with d.Tier "" returns d.Size = "2K"; then req["size"]="2K" for images API (vendor sees size 2K, not a WxH). For chat/Gemini, chatImageConfig uses d.Tier "" then `imageSizeOf(d.Size)` → "" for "2K" (needs WxH); aspectOf(d.shape()) "" (shape returns ""). So on chat/Gemini image models an explicit resolution auto + size "2K" sends no image_size/aspect at all — model default.
- 触发：POST /v1/images/generations {"model":".../gemini-3-flash-image","prompt":"...","size":"2K","resolution":"auto"} (or an images API relay): settleTier clears the tier because resolution is auto, and for chat/Gemini paths imageSizeOf("2K") is "", so no imageSize is sent and the image draws at default rather than 2K.
- 影响：Explicit 2K/4K size is silently dropped on chat/Gemini/CodeAssist image paths when resolution is auto; images API relays get literal size "2K" which many reject (expect WxH).
- 修复方向：Treat resolution=="auto" as 'no override' only for the resolution field: still allow tierOf(d.Size) to set d.Tier when d.Size is a tier, or have shape()/imageSizeOf accept a tier string.

### 248. dshCompactFits 对 group 条目 e.Provider==nil 的防护不完整，allResting 与 compactOut 判定口径不一致

- 位置：`internal/gateway/dsh_compact.go:133`、`internal/gateway/dsh_compact.go:153`、`internal/gateway/dsh_compact.go:171`、`internal/gateway/dsh_compact.go:98`
- 严重度：低 · 置信度：low
- 现象与证据：dshCompactFits 的守卫 `e.Context < need \|\| e.Group == "" && (e.Provider == nil \|\| e.Provider.ID == out)` 只在 e.Group=="" 时检查 e.Provider==nil；group 条目（e.Group!=""）即使 Provider 为 nil 也能通过 139 行 `if e.Group == "" && s.compactOut(*e.Provider, ...)` 的短路，潜在空指针在未来逻辑扩展时触发。另 compactOut 先用 allResting 短路，若 allResting 通过 quotaHeld/timedHeld 返回 true 而逐项 restingOf 判断因 candidates 为空或 rest.Why 不是 quota/credit/rate 返回 false，两者结论冲突。
- 触发：PickOrder 中 routing group 条目的 Provider 为 nil；或 DSH compaction 时所有候选因 quotaHeld 判 true 而逐项扫描返回 false（或相反）。
- 影响：潜在 panic 只在未来扩展时暴露；后者让 DSH 的 compactOut 结论与 allResting 相反，compaction 被发往已 out 的 provider 而失败，导致切换到更小上下文模型的切换失败。
- 修复方向：把 e.Provider == nil 的检查放到 Group 分支之外（或统一在 e.Provider==nil 时 continue）；让 compactOut 在 allResting 为 true 时直接 true，并让逐项判断与 allResting 语义一致，补组条目/creditsHeld 单测。

### 249. peakBehind 的 passes 判定把“同模型但 magpie 无法判断计划的 key/按量付费 key”错误阻断，且会把不同模型都当可跳过边界

- 位置：`internal/gateway/fallback.go:139-156`、`internal/gateway/peak.go:114`、`internal/gateway/peak.go:119-160`
- 严重度：低 · 置信度：medium
- 现象与证据：`for j := i+1; j < len(out); { e:=j; ... passes, plan := true, false; for k:=j; k<=e; k++ { switch { case same[k] != same[i]: passes=false; case offPeak(k): plan=true; case until[k].IsZero(): passes=false } }; if !passes { break } ... }`。`offPeak(k)` 只在 `!until[k].IsZero()` 时调用，而 `until[k].IsZero()` 是普通 PAYG 或无计划 key 的情况，返回 `passes=false` 并 `break`，因此峰值成员只能越过第一个“在峰值的成员或 off-peak 计划成员”，一旦遇到同模型但 `BillingKind()` 为空且无 allowance（magpie 无法判断）的成员就停在它前面；这与注释第 20-23 行“它在 off-peak plan 之前或同样在峰值时才会越过”其实相符（不能越过花钱 key），但问题在于 `plan=true` 只在 `offPeak(k)` 为真时才把 `to` 向后推，若中间夹着另一个同模型在峰值的成员 `until[k]!=0` 且不是 off-peak，`offPeak(k)` 为 false 且 `until[k].IsZero()` 为 false，`passes` 保持 true 但 `plan` 保持 false，结果 `to` 不更新，最终 `to<0` 直接 `continue`，使该峰值成员不会被移到后面哪怕之后紧跟一个 off-peak plan 成员。
- 触发：组顺序为 [peak-A, peak-B, offpeak-C]（三个同模型，A/B 都处于峰值 plan，C 在 off-peak plan）。
- 影响：A 与 B 本应都排到 C 后面（或至少 A 越过 B 与 C），但 `to` 只在经过 C 时才=上 e，循环到 C 时 `offPeak(C)=true` 会把 `to` 设到 C，因此 A 实际会移到 C 后面——等等，验证：j=i+1 (B) passes=true plan=false → to=-1, j=e+1; k=C offPeak true → plan=true → to=idx(C)。所以确实能越过 B 直达 C。真正缺陷是当 B 是 `until[k].IsZero()` 且 `offPeakPlan` 为真也不行：`case offPeak(k)` 先于 `case until[k].IsZero()` 判断，`offPeak(k) = until[k].IsZero() && offPeakPlan(out[j])`，若 `offPeakPlan` 因 `BillingKind` 无法判断返回 false，`until[k].IsZero()` 分支把 passes 置 false，break，即便后面 C 是 off-peak plan 也被阻断。
- 修复方向：对 `until[k].IsZero()` 且非 off-peak plan 的候选视作“透明”（不阻断，仅不贡献 plan），或将阻塞条件改为仅当 `same[k] != same[i] \|\| (until[k].IsZero() && !offPeakPlan(...))`；同时注释应与实现对齐。

### 250. fallback.go:planPaused 的 `everyAt` 只在出现全局 fallback 时设置，若 p.Fallback 里的条目全部无效/重复被跳过，后续 everyOne 标记会漏掉或错位

- 位置：`internal/gateway/fallback.go:687-726`、`internal/gateway/fallback.go:658`
- 严重度：低 · 置信度：medium
- 现象与证据：`everyAt := -1; for n, id := range provider.Fallbacks(p) { if n == len(p.Fallback) { everyAt = len(out) }; if g, ms, ok := provider.FallbackGroup(id); ok { ... out = append(out, planFallbackGroup(...)); continue }; fp, fm, ok := provider.ResolveRoute(id); if !ok \|\| seen[...] { continue }; ... out = append(out, add(fp, fm, true)...) }; if everyAt >= 0 { for i := range out[everyAt:] { out[everyAt+i].everyOne = true } }`。问题：`everyAt = len(out)` 是在 `n == len(p.Fallback)` 的循环迭代开始处取的；如果 `n == len(p.Fallback)` 的那条全局 fallback 因为 `ResolveRoute` 失败或 `seen` 重复被 `continue` 跳过，`everyAt` 仍被设为 `len(out)`（此时可能等于 p.Fallback 全部展开后的长度），后续全局 fallback 正常 append，everyOne 标记范围正确；但若 p.Fallback 长度 > 0 且 `provider.Fallbacks(p)` 返回的切片长度恰好等于 len(p.Fallback)（即全局 settings.Fallback 为空或全部被去重），`everyAt` 会在最后一次迭代 `n==len(p.Fallback)` 时被设为 `len(out)`，循环结束时 `out[everyAt:]` 为空——无问题。真正缺陷：若 `p.Fallback` 的第一批 add() 里某个 provider 被 `perKeyBarred` 返回 0 个候选（模型已禁用/无账号），其 `add` 不追加任何 candidate，但 `everyAt` 仍在该迭代后 `len(out)` 计算，导致 everyOne 的边界改为落在错误的候选上。
- 触发：p.Fallback 有若干项（某些项解析后无候选），同时全局 settings.Fallback 非空；一个本应非 everyOne 的 fallback 项展开出的候选被误标 `everyOne=true`（或反之），影响 `onlyEveryOnes`。
- 影响：`onlyEveryOnes` / `everyOne` 分类错误，进而影响路由组优先于全局 fallback 的排序（「围绕该模型建的路由组在 every-provider 的 fallback 之前」）。
- 修复方向：记录 `everyAt` 时应在遇到 settings.Fallback 第一项的**有效**结果前、且按 `p.Fallback` 的实际条目数对齐（例如先单独处理 p.Fallback 循环，再单独遍历 global），不要依赖 `n == len(p.Fallback)` 的寄存器位置。

### 251. planPaused 对 fallback 的 fallback 组只去重 provider/model，不同 effort/levels 的同一模型被视为重复而被丢弃

- 位置：`internal/gateway/fallback.go:703-710`、`internal/gateway/fallback.go:683-721`
- 严重度：低 · 置信度：medium
- 现象与证据：`seen := map[string]bool{p.ID + "/" + model: true}` ... `ms = slices.DeleteFunc(ms, func(m provider.Member) bool { k := m.Provider.ID + "/" + m.Model; if seen[k] { return true }; seen[k] = true; return false })`。去重键忽略 `m.Effort`/`m.Levels`/`m.Account`（`provider/membersFound` 的 `key` 本身包含 effort 与 acct，这样同模型不同强制 effort 的成员是独立成员），但此处把 `provider/model` 当唯一键。
- 触发：p 的 Fallback 先指向某个 model（如 `openai/gpt-6:high`），又有一个 fallback 组包含 `openai/gpt-6:low` 或该模型在固定 account 上的另一成员。
- 影响：fallback 组里不同 effort 的同一模型被当作重复而剔除，不再作为独立候选出现，与组内 “同模型不同 effort 是不同成员” 的语义矛盾；用户配置的 fallback 顺序失少一个备选。
- 修复方向：将 seen 键改为包含 effort/levels/成员路径（复用 `m.ID` 或 `m.Provider.ID+"/"+m.Model+":"+m.Effort+...`），与 `membersFound` 的 key 语义一致。

### 252. standInsOut 在 standInsOut(asides, wAsides, ...) 中对 asides 逐个按 wAsides[i] 访问，两切片不等长时 panic

- 位置：`internal/gateway/fallback.go:741-755`、`internal/gateway/fallback.go:853`
- 严重度：低 · 置信度：low
- 现象与证据：`planGroupAs` 中：`out, pl.order, pl.left, other = standInsOut(out, pl.order, pl.left, false)`，紧接着 `asides, wAsides, pl.left, _ = standInsOut(asides, wAsides, pl.left, other)`。`asides` 来自 `planLevel` 的 `*asides = append(*asides, aside...)`，`wAsides` 来自 `for _, w := range asideOf(aside, m.Provider, false, from) { *wAsides = append(*wAsides, w) }`——`asideOf` 对每个 aside 恰好生成一个 Weighed，正常等长；但 `planLevel` 的 byWeight / ownRouting 分支在 991-996 行把子组的 `sub.left/sub.unlisted/sub.capped` 合并，而没有把子组 `sub.order` 的 aside 权重带出（`sub.order` 只用了 `sinkOwn`，`asides` 由递归 `planLevel` 的指针参数共享追加，`wAsides` 也共享）。`standInsOut` 函数本身 `for i, c := range cs { ... w := order[i] ... }` 在 `len(order) < len(cs)` 时直接 index out of range panic（Go 无保护）。若任何后续分支让两个指针参数不同步（例如将来 byWeight 分支或 ownRouting 分支提前 continue），`asides` 与 `wAsides` 长度就不等，导致 `planGroupAs` panic；当前 planLevel 的 1003-1021 行 `ownRouting\|\|byWeight` 分支中 `cs` 不往 asides 加内容，确实与 wAsides 同步，但 985-1001 的嵌套子组 `sub` 递归对 `asides/wAsides` 是共享指针，`sub` 内部 `asideOf` 时 `w.Aside=true` 的 Via 未设——`sub` 里 950-953 行设置 `w.Via = m.Groups()` 使用子组内 m.Groups() 而非外层组拼接，`planGroupAs` 之后 `via(pl.order[at:])` 只对 pl.order 加 prepend，不影响 asides 的 Via，造成 asides 的 Via 路径缺外层 g.ID。
- 触发：一个内部有嵌套子组的组进行预览或路由，子组内有 aside（protocol 另类 key）；`standInsOut(asides, wAsides, ...)` 时若 `wAsides` 长度因任何原因短于 `asides`（如 planLevel 的 1003 分支或后续重构让 asides 与非同步的 wAsides 进出）即 panic。
- 影响：潜在 panic 让整个请求/预览崩溃；即使不 panic，嵌套子组 aside 的 `Via` 也缺外层组 id，Routing 页把 aside 归到错误成员/层级。
- 修复方向：`standInsOut` 入口检查 `len(order) < len(cs)` 并补零 Weighed（或返回）；子组递归返回后统一在 `planGroupAs` 用 `via` 补齐所有 asides 的 Via。

### 253. planLevel byWeight 的 unit.member 用 `m.Path[depth]`，对嵌套子组两个 model 共享同一子组字符导致 weightedUnits/Round 的 keys 重复（与 12 同根）

- 位置：`internal/gateway/fallback.go:1027-1039`、`internal/gateway/fallback.go:985-1000`、`internal/gateway/fallback.go:936-938`
- 严重度：低 · 置信度：medium
- 现象与证据：`members := make([]string, len(units)); for i, u := range units { members[i] = u.member }`；`u.member` 来自 `m.Path[depth]`（998 行 etc.），对嵌套子组 `m.Path[depth]` 是子组 id 的字符串，**子组内的每个 model 的 unit 都用同一个 m.Path[depth]**（因为 `planLevel` 在 depth 递归处理子组时，`m.Path[depth]` 已是 `group/sub` 固定值，而 `m.Path[depth+1]` 才是子组内成员）。故 byWeight 外层组里一个嵌套子组无论有几个 model，全用同一个 key 参与 Round，互相累加权重。
- 触发：By weight 外层组含一个嵌套子组（group/inner），子组有 2 个 model。
- 影响：Round 的 key 重复→权重累加错误，组内份额与 Round 的 last 记账失真（同 12）。
- 修复方向：嵌套子组 unit 的 `member` 应使用其完整的唯一标识（`m.Path[0]` 或子组 id 加 unit 序号），与 `wrrSeat.member` 保持唯一；并在此处对 members 去重。

### 254. restLast 单候选分支把 pl.order[0] 直接按 Rest 写入，但未检查 pl.order 长度；planPaused 在 CapStop 返回空 out/all-capped 时安全，但 planFallbackGroup / planGroupAs 的任何 order 短缺都会 panic

- 位置：`internal/gateway/fallback.go:1655-1661`、`internal/gateway/fallback.go:1693`
- 严重度：低 · 置信度：low
- 现象与证据：`if len(out) == 1 { if r, ok := restingOf(out[0]); ok { pl.order[0].Rest = &r }; pl.order[0].CreditsLast = out[0].creditsLast(time.Now()); return out, pl }`。`planFallbackGroup` 调用 `planLevel` 返回的 `out` 来自 `cs` 的拼接，而 `pl.order` 是共享的 `pl` 中 `planLevel` 逐条追加的 Weighed 切片；`planFallbackGroup` 之后又执行 `out, pl.order = append(out, asides...), append(pl.order, wAsides...)` 与 `via(pl.order[at:])`。若 `asides` 和 `wAsides` 在任何嵌套或 ownRouting 分支出现长度差，或 `sinkOwn` 返回的 `order` 短于 `cs`，`restLast` 的 `pl.order[0]` 可能越界；`restLast` 的循环分支也做 `pl.order[i]`（1667-1692）假设等长，任何 `len(out)>len(pl.order)` 都会 panic
- 触发：将来任何新增候选来源（如新的 provider 形态或 nested group routing 分支）没有为每个 candidate 同步追加 weighed 行，`plan`/`planGroupAs` 会直接把整个请求处理 goroutine panic（net/http recover 后连接断开）。
- 影响：请求处理 goroutine panic，客户端连接被重置/网关异常；Routing 页预览也崩溃。
- 修复方向：在 `restLast` 入口补齐/校验 `len(pl.order)==len(out)`（不足时补 `Weighed{}` 并记录错误日志），并把 `pl.order[i]` 改为安全访问。

### 255. probeLeft 以 `r.Until` 而非 `r.asksAt(now)` 选 soonest，可能持续探活 Until 最早但 askAt 已过期/更晚的候选，与 quotaHeld/soonestBack 口径不一致

- 位置：`internal/gateway/fallback.go:1746-1774`
- 严重度：低 · 置信度：low
- 现象与证据：`if soonest < 0 \|\| r.Until.Before(until) { soonest, until = i, r.Until }` 比较 `r.Until`；而 `quotaHeld`、`soonestBack`、`briefLeftOf` 排序都用 `r.asksAt(now)`（配额休息的再次询问时间可早于 Until）。`probeLeft` 只保留 soonest 一个 resting 候选作为被探活者，其余 resting 被 `probeOne` 遗漏。若 A.Until=+10m 但 askAt=+1m，B.Until=+8m 但 askAt=+8m，`probeLeft` 选 B（Until 较早），A 直到 10m 才被探活，错过 1m askAt 的可恢复窗口。
- 触发：按 quota 休息且 `asksAt` 早于 `Until` 的候选与另一 Until 更早的候选同时 resting。
- 影响：rest 的探活对象与真正最早可恢复者不一致，增加等待（或延迟恢复）。
- 修复方向：比较 `r.asksAt(now)`（与 quotaHeld/soonestBack/briefLeftOf 一致）。

### 256. decodeJSON 大小写折叠重复字段取第一个，而 encoding/json 视为歧义忽略

- 位置：`internal/gateway/fastjson.go:437`、`internal/gateway/fastjson.go:404`
- 严重度：低 · 置信度：medium
- 现象与证据：jsonFieldsOf 只对完全同名的重复 tag 设 errFastFieldsUnfit；field() 的折叠匹配 `for i, n := range f.names { if bytes.EqualFold([]byte(n), key) { return i } }` 返回第一个。encoding/json 对多个字段仅大小写折叠匹配同一 key 时判歧义、两字段都不填。
- 触发：结构体在 Go 字段名上仅大小写不同（如 Foo/FOO 且无 json tag 区分），被 decodeJSON 解码且 JSON 传 "foo"。
- 影响：fastjson 填了第一个字段而 json.Unmarshal 两个都留零，违反“dst gets what json.Unmarshal gives it”。
- 修复方向：在 jsonFieldsOf 里检测仅大小写折叠重复的名字并置 errFastFieldsUnfit 回退 json.Unmarshal；或 field() 命中多个折叠候选时返回 -1 回退。

### 257. serve 错误路径 7812 行 routeUsage 用 call.Usage.Tier 而记录应使用 wentTier，最终 Usage 统计的 tier 不正确

- 位置：`internal/gateway/gateway.go:7808-7825`、`internal/gateway/gateway.go:7837-7838`
- 严重度：低 · 置信度：high
- 现象与证据：结束 trace.update 中 `t.Usage = append(t.Usage, routeUsage(call.Provider, model, providerKeyID, call.Usage, wentTier, call.Usage.Tier)...)`：routeUsage 的最后一个参数是 TierServed（实际服务 tier），而第二参数是 TierSent；但在 6214/6275 的 try 构造中，上报给 ledger 的 TierSent 是 wentTier（6208 wentTier=at.tier），route 在 7812 却用 call.Usage.Tier 作为 sent tier 而 call.Usage.Tier 在 7883 的 servedThere defer 中已被改写为实际 served tier；若上游返回的 tier 与发出的不同（如发送 priority 被降级），route 的 TierSent 记录成 served 值，路由页面与 usage 的 tier 列不一致。
- 触发：网关向 provider 发送与最终 served 不同的 service_tier（如 Codex fast/priority 被上游降为 standard），或供应商回传自定义 tier；届时 Route.Usage 中 tierSent 被记成 served tier。
- 影响：Routing/Usage 页面显示的 sent tier 与 ledger 的 TierSent 不一致，误导用户对 speed/tier 配置生效情况的判断。
- 修复方向：7812 行最后一个参数改为 wentTier（并将 to served 用 call.Usage.Tier），与 6208/6214 的 try.Tier 字段保持同一来源。

### 258. PlanGroup 的 weighted share 把已 Rest 的行和已 Held 的行份额算错，Out 中 standIn 行混入 Rows

- 位置：`internal/gateway/group_plan.go:116-132`、`internal/gateway/group_plan.go:92-97`、`internal/gateway/group_plan.go:67`
- 严重度：低 · 置信度：medium
- 现象与证据：`shareOut` 对 `rows` 去重条件为 `if r.Rest == nil && !seen[r.Member] { total += g.MemberWeight(r.Member) }`，但 `PlanGroup` 把 `live`（`PausedOut` 过滤后的成员）交给 `planGroupAs`，其中同 member 的其他 account/key 行可能 `r.Member` 相同而被只计一次权重（正确），但 resting 的行若 `r.Rest != nil` 被排除在 total 外却仍会在下方 `if seen[rows[i].Member]` 分支里拿到 Share（因为 seen 由 rested 行首次设置后又被 share 计算检查，rested 行的 Member 在第二个循环里若 `seen[Member]` 为 true 会被赋 Share 而不是 0）——读代码：第二个循环 `if seen[rows[i].Member]` 对 rested 行若其 Member 也在 awake 集合里就得到 Share；更直接的问题是 `PausedOut` 之后 `live` 为空但 `len(ms)>0` 时第 99-106 行把 paused 成员全塞进 `out.Out` 且 `Paused=true`，而 `Rows` 保持 `[]PlanRow{}`，编辑器在 no live members 时把 Out 当 Rows 渲染与 `Depends` 提示不一致。
- 触发：一个 By weight 组里有成员暂时被 pause rule 暂停（`PausedOut` 返回 live 为空或部分），或某成员两个 account 一 awake 一 resting 时预览。
- 影响：Share 百分比对 resting 行给出非零份额（分母不含 resting，分子却存在），或 Paused 成员在 `Rows` 空时被 GUI 当作活跃行显示为可路由。
- 修复方向：`shareOut` 第二个循环加条件 `!r.IsResting()`/`r.Rest == nil`，并在 `Rows` 时固定输出 `Paused` 行到 `Out` 而 `Rows` 按 `pl.order` 对应，或令 `PlanGroup` 在 `len(live)==0` 时 `Depends="paused"`。

### 259. tally 打开/Seek 失败时返回 counted{size:d.size}（n=0, starts 为空）并被 History 缓存，当日请求数将一直为 0 到文件增长

- 位置：`internal/gateway/history.go:545`、`internal/gateway/history.go:542`、`internal/gateway/history.go:496`
- 严重度：低 · 置信度：medium
- 现象与证据：When os.Open or f.Seek fails transiently, tally returns counted{size: d.size} (n=0, starts=nil) (lines 547, 551). History() stores that in history.counts[d.path] (line 496). On the next calls tally sees d.size == c.size (line 542) and returns c unchanged, so the day's Requests count/total stays 0 until the file grows.
- 触发：History() runs while the day's .jsonl is transiently unopenable or seek fails (Windows sharing/antivirus hold, permission race); once cached the zero entry sticks.
- 影响：That day's HistoryDay reports 0 requests or is omitted, distorting HistoryDay totals and the cut flag until the file changes size.
- 修复方向：On Open/Seek error return the previous c unchanged (keep its old size) so the next call retries, instead of caching a zero count.

### 260. tally 把尚未写完的末尾半行计入 c.n (tail++)，而 History 路由解析会丢弃半行，单日 Requests 数比返回路由多 1

- 位置：`internal/gateway/history.go:578`、`internal/gateway/history.go:461`、`internal/gateway/history.go:498`
- 严重度：低 · 置信度：medium
- 现象与证据：tally sets `c.size, c.n = d.size, len(c.starts); if tail { c.n++ }` (lines 577-580) for a trailing line without a newline. History() uses c.n for the day's Requests count and `cut \|\| total > historyMax`; the plain-file branch offsets parsing from c.starts only (line 466) and readDayFrom scans the partial line whose appendRoute json.Unmarshal fails and is dropped.
- 触发：A history day file is being appended or was cut mid-write so its last line lacks a newline when History(day) runs (any write window), or disk full left a truncated last line.
- 影响：HistoryDay.Requests and the cut flag report one more route than routes actually returned (off-by-one) until the next newline arrives.
- 修复方向：Do not count the tail in c.n: keep c.n=len(c.starts) and let the next tally pass include the completed line when its newline arrives.

### 261. readDayFrom 的 16 MiB bufio.Scanner 忽略 sc.Err()，超长路由行会静默截断当日剩余路由

- 位置：`internal/gateway/history.go:621`、`internal/gateway/history.go:643`
- 严重度：低 · 置信度：medium
- 现象与证据：readDayFrom wraps the file in bufio.Scanner with a 16 MiB max token (line 642) and never checks sc.Err() after the loop (lines 643-649). If any route line is longer than 16 MiB, Scan stops with bufio.ErrTooLong and readDayFrom returns normally; all subsequent routes in that day file are silently omitted. The same helper serves History() route reads and HistoryRoute(id) lookups, and gz files too.
- 触发：A stored Route JSON line exceeds 16 MiB (e.g. a very large Error/Fallback text or unusual Prompt/Tries data), or an older/malformed history file has one long line.
- 影响：Routing/Context day view and replay omit every route after the long line; HistoryRoute cannot find routes recorded after it, with no error logged.
- 修复方向：Use eachLine() (already implemented in this file for arbitrarily long lines) or bufio.Reader.ReadBytes as gzRoutes does, and report sc.Err().

### 262. hubWaitTimer 在 asking>0 时丢弃 progress pulse，且 again 重置为完整 wait 而不受 limit 约束，长调用可超出 hubProgressCap

- 位置：`internal/gateway/hub_ask.go:142`、`internal/gateway/hub_ask.go:170`、`internal/gateway/hub_ask.go:187`、`internal/gateway/hub_ask.go:193`、`internal/gateway/hub_ask.go:194`、`internal/gateway/hub_ask.go:201`、`internal/gateway/hub_ask.go:208`
- 严重度：低 · 置信度：medium
- 现象与证据：pulse（198-209）在 `w.stopped \|\| w.asking > 0 \|\| w.limit.IsZero()` 时直接 return，把用户提问期间服务器的 progress 心跳丢弃；again（187-195）在 asking 归零时无条件 `w.t.Reset(w.wait)`，不参考 w.limit。newHubWaitTimer 给 progress 场景设 limit=now+max(callWait, hubProgressCap)。由于 again 可反复把计时器重置为 w.wait（可长达调用方配置的 callWait，如 50s 或更长），每次 elicitation 回答后都会重新满 wait 一次；pulse 的 cap 只在非 asking 时生效，叠加起来总时长可超过注释声明的 hubProgressCap（10 分钟），直到用户不再回答时才受 limit 限制。
- 触发：MCP 调用声明 progress token（capWait=10min）且服务器多次发起 elicitation；用户每次在 wait 结束前作答，again 重置满 wait，总等待超过 10min。
- 影响：单次 hub 调用/连接可被保持远超 10 分钟的 cap，占用连接和请求上下文资源；与注释承诺的 cap 语义不符。
- 修复方向：again 中改为按 limit 计算剩余：`rem := time.Until(w.limit); if rem <= 0 { cancel; } else { w.t.Reset(min(w.wait, rem)) }`；pulse 在 asking>0 时记录 pending 以便 again 应用。

### 263. hubFind 的 find_tools 结果用 hubSpecOf(t, "") 与 where 空串输出，多个 router 并存时结果不带 [where] 前缀，与 tools/list 的命名不一致

- 位置：`internal/gateway/hub_ondemand.go:635`、`internal/gateway/hub_ondemand.go:641`、`internal/gateway/hub_ondemand.go:658`、`internal/gateway/hub_mcp.go:1104`、`internal/gateway/hub_mcp.go:1053`、`internal/gateway/hub_ondemand.go:266`
- 严重度：低 · 置信度：medium
- 现象与证据：hubFind（635-667）接收 where 参数（签名 `hubFind(ts, args, where)`），但函数体内 658 行使用 `spec := hubSpecOf(t, "")`——where 被丢弃不用。对多个 MCP router 并存（两台不同电脑/两 magpie，各自 hub 的 where 不同）的 agent，tools/list 的工具描述带 `[where]` 前缀（hubSpecOf(t, where)，hub_mcp.go:1063/1069），而 find_tools 返回的匹配工具描述没有该前缀（且 hubFind 的 where 参数完全未用，gopls 也会标 unused-like）。同一工具经 find_tools 与 tools/list 得到两种身份。
- 触发：agent 同时连接两个 hub（如两台不同 where 的 magpie router），调用 find_tools 查询某工具。
- 影响：find_tools 结果不带 router 归属前缀，模型无法区分两个 router 提供同名工具，可能调用错 router 的工具（OnDemand 场景尤为明显）。
- 修复方向：在 hubFind 里把调用方传入的 where 传给 hubSpecOf（`hubSpecOf(t, where)`），或至少在输出匹配列表头与每个 spec 的 description 加上 [where] 前缀，与 tools/list 保持一致。

### 264. imageCapWords 只硬编码三家供应商的拒绝措辞，其余厂商的数字上限学不到，多图会话永久被拒

- 位置：`internal/gateway/image_cap.go:58`、`internal/gateway/image_cap.go:76`
- 严重度：低 · 置信度：medium
- 现象与证据：imageCapWords lists exactly three patterns: Copilot's `too many images: maximum allowed for model \S+ is (\d+)`, `100milionseek: At most (\d+) images per request (MAX_IMAGES)`, and `Coarena: A request may carry at most (\d+) images\.` (lines 59-61). Any other vendor/relay that answers 400 with a numeric image cap in its own words never calls `learnedImageCap` → n==0 → `refitImageCap` returns the refusal unchanged and no auto-trim (lines 258-261,269), so the conversation stays permanently refused while the feature exists to trim the oldest images.
- 触发：A relay not in the three-name list refuses with "At most 5 images per request" or "maximum 4 images": the cap isn't learned, every turn resends all images and gets 400 forever, unlike Copilot/100milionseek/Coarena.
- 影响：The auto-trim feature silently doesn't work for most vendors; long image conversations remain broken until the user manually compacts.
- 修复方向：Add generic numeric-cap patterns (e.g. `(?i)at most (\d+) images`, `(\d+) images (?:at most\|max\|maximum)`, `maximum allowed .* is (\d+) images`) and scope the Copilot-only wording to copilotAccount; keep model-specific ones from falsely matching via a sanity range check.

### 265. refitImageCap 在无法裁剪时仍永久学习该 cap，且重学后忽略请求原本的 tier 设定

- 位置：`internal/gateway/image_cap.go:262`、`internal/gateway/image_cap.go:263`、`internal/gateway/image_cap.go:269`
- 严重度：低 · 置信度：medium
- 现象与证据：`was := s.imageCap(p, body); s.imageCaps.learn(imageCapKey(p, body), n)` (image_cap.go:262-263) runs before checking whether `withoutImagesOver(to, body, n)` can actually fit (`if _, left, ok := withoutImagesOver(to, body, n); !ok \|\| left == 0 { return res, nil }`, line 269). When the latest user message alone carries more images than n, the cap is stored anyway and applies to every later request to that model; also the retry hands `body` (the original, pre-tier-adjusted bytes) to forwardOnce after the cap was learned, so the learned cap silently governs all future drawing requests to the model.
- 触发：Vendor answers a refusal naming a cap (e.g. 3) for a request whose latest user message itself has 4 images (left==0): the original refusal is returned but the 3-cap is remembered for the process and silently trims every later request to that model.
- 影响：A single refusal (or a misparsed numeric match) permanently lowers the model's image cap for later requests even though the refit could not succeed; the model stays degraded until restart.
- 修复方向：Learn the cap only after withoutImagesOver confirms a refit applies (left>0 && ok); otherwise validate the parsed n against history image count before storing it.

### 266. withoutImageTool 只删 image_gen 命名空间工具，但其它工具仍在时把指向它的 tool_choice 留下，重试请求仍被厂商拒绝

- 位置：`internal/gateway/image_tool.go:54`、`internal/gateway/image_tool.go:58`、`internal/gateway/image_tool.go:82`
- 严重度：低 · 置信度：medium
- 现象与证据：withoutImageTool deletes `tools` and `tool_choice` only when NO tools remain (`if len(kept) == 0 { delete(m, "tools"); delete(m, "tool_choice") } else { m["tools"] = kept }`, 54-59); when other tools remain and the request's `tool_choice` is an object naming the removed image_gen tool (e.g. {"type":"function","name":"image_gen__imagegen"} or a namespace choice), the dangling tool_choice is kept, and the vendor rejects the body for referring to an unknown tool. Same pattern in withoutImageToolReq (82-84) only clears ToolChoice when kept is empty.
- 触发：A Codex turn sending tool_choice pinned to image_gen's function (or an allowed list containing it) alongside other tools, to a vendor that refuses the namespace tool: the dropped-tool retry removes the tool from `tools` but leaves tool_choice naming it → repeat 400.
- 影响：The retry 'without the image tool' fails again at the vendor and the plain chat breaks (#949 regression for pinned tool_choice).
- 修复方向：When the kept tools are non-empty, also drop/rewrite a tool_choice that names the removed namespace (set to "auto" or clear it if it references image_gen); for allowed_tools lists remove the image_gen entry.

### 267. revokeIssuedKey 把所有 access.RevokeIssued 错误都回 404，掩盖存储故障

- 位置：`internal/gateway/issue_keys.go:128`、`internal/gateway/issue_keys.go:129`
- 严重度：低 · 置信度：medium
- 现象与证据：if err := access.RevokeIssued(r.PathValue("id"), by); err != nil { writeError(w, 404, "no key issued here has the id ...") }：不区分“没有这个 id”与 keys 文件读/写失败，存储故障也报 404。
- 触发：gateway-keys 存储文件不可读或写失败时调用 DELETE /v1/magpie/keys/{id}。
- 影响：脚本以为 key 不存在（404）而不是存储故障，误判并可能重试其它 key。
- 修复方向：区分错误类型：仅不存在返回 404，其它返回 500。

### 268. loadNoticesLocked 在读取文件前就标记 loaded[path]=true，启动时一次读取失败便永不再加载已保存的限流提示

- 位置：`internal/gateway/limit_notice.go:217`、`internal/gateway/limit_notice.go:225`
- 严重度：低 · 置信度：medium
- 现象与证据：loadNoticesLocked sets `noticesSaving.loaded[path] = true` (line 224) before os.ReadFile(path) (line 225) and before the JSON parse. If the read fails transiently or the file is being replaced by another magpie, the function returns and all later calls (saveNotices calls loadNoticesLocked each time) see loaded[path]==true and skip loading, so the persisted notices of the previous process are never shown.
- 触发：Gateway starts while another magpie/process is rewriting limit-notices.json, or the file is momentarily unreadable (Windows sharing/AV); the first loadNotices()/saveNotices() during startup records loaded=true on the failed read.
- 影响：Limit notices saved before the restart (rate-limit/quota rows on account/key rows) are silently lost for this process, contradicting the "a restart keeps them too" behavior.
- 修复方向：Only set loaded[path]=true after os.ReadFile and json.Unmarshal succeed (or after a permanent parse error), not before reading.

### 269. mediaRetrieval.transcription 的 mediaUse 在 response_format 为 text/srt/vtt 时永远空，且 verbose_json 的 duration 与 usage.seconds 冲突时优先 usage 字段

- 位置：`internal/gateway/media_cost.go:58`、`internal/gateway/media_cost.go:73`、`internal/gateway/media_cost.go:77`
- 严重度：低 · 置信度：medium
- 现象与证据：The doc says 'An answer asked as text, srt or vtt says neither', so returning zeros there is intentional; but when the vendor returns BOTH `usage.seconds` and top-level `duration`, the switch picks Usage.Seconds first even if zero, ignoring the duration — e.g. `{"duration": 12.5, "usage": {"seconds": 0, "type":"duration"}}` reports 0 seconds and the call is priced at 0 as an 'unpriced' call (mediaCost returns ok with 0). Because *float64 != nil and >= 0, the zero seconds wins.
- 触发：A transcription vendor response containing `"usage":{"seconds":0}` beside a real `"duration":30`: the MediaUse sets audio input 0 seconds instead of 30.
- 影响：Own cost and usage media accounting records 0 seconds for such calls (underpricing / logging 0 duration).
- 修复方向：Prefer the non-zero positive value: check `*res.Usage.Seconds > 0` before choosing it over Duration.

### 270. native_compaction.checkpointFor 在同一秒内重写 compactions.json（modtime 不变）时不会重新读文件，可能漏记新写入的 checkpoint

- 位置：`internal/gateway/native_compaction.go:275`、`internal/gateway/native_compaction.go:263`、`internal/gateway/native_compaction.go:379`
- 严重度：低 · 置信度：low
- 现象与证据：checkpointFor 用 `path == checkpoints.from && fi.ModTime().Equal(checkpoints.mod)` 判断文件未变后直接返回 false（275-278）。saveCheckpoints 写文件是同进程的（会更新内存 map 并设 checkpoints.mod 为 fi.ModTime()），但若外部进程或另一实例在同一文件系统时间粒度内覆盖了 compactions.json（例如另一 magpie 实例或一次手动写入），modtime 相同、缓存不刷新，会漏读新 writer 记录；反之 379 行在 setup 后把 mod 设成刚写入的 fi.ModTime()，同一秒内的后续外部修改会被视为未变。
- 触发：多个 magpie 实例/进程共享同一 settings 目录（例如同时运行的两个网关或测试隔离失败），或文件系统 mtime 分辨率较粗时两次写发生在同一时间戳内。
- 影响：某个由其他进程写入的 checkpoint writer 记录读不到，后续带该密封 compaction 的请求可能被发往不能读取它的账号或错误拒绝。
- 修复方向：除 mtime 外比较文件大小/内容摘要，或对同一 modtime 读取一次；或改用文件锁/单写者约定并在 mtime 相等时也按需重读。

### 271. compactionWatch 只看 codex.rate_limits 外的 SSE 事件与 JSON body，但 SSE 跨行 data 或 trailers 形式的 output 可能漏记 writer

- 位置：`internal/gateway/native_compaction.go:607`、`internal/gateway/native_compaction.go:626`、`internal/gateway/native_compaction.go:632`、`internal/gateway/gateway.go:4868`
- 严重度：低 · 置信度：medium
- 现象与证据：compactionWatch.sealed 把整个缓冲按 `\n` 拆行，只检查以 `data:` 开头且 `bodyHas(data, "\"compaction")` 的行；没有把多行 SSE 的 data: 累积或解转义，也不处理 JSON 体里 envelope 为 response.compaction 但 output 中 encrypted_content 出现在嵌套字符串里带转义的形式。sealed() 每次写完后由 gateway.go:4868 defer 调一次，若 reply 超过 compactionWatchMax（64MiB）会设 over=true 并清空 buf（588-591），此后不再记录。
- 触发：Codex 的原生 compaction 回复以 SSE 分多行 data 或嵌套转义形式返回 encrypted_content，或响应超过 64MiB 时。
- 影响：该 compaction 的加密条目没有写入 wroteCheckpoint，后续请求无法找到它的 writer（checkpointReaders/checkpointOf 返回空），可能被发往无法读取它的账号或被拒。
- 修复方向：按 SSE 事件块（空行分隔）累积所有 data: 行再解析 JSON；对加密内容的转义形式也尝试用 json.Unmarshal 取值；超过 max 时改用流式 JSON 扫描而非整体丢弃。

### 272. opencode_models：OpenCodeModel 过滤依赖 keyListed 返回的 may 集合，但 list 已由 OpenCodeModels 按 agent 目录预生成，两者目录来源不一致（openCodeModels 用 agent 默认 "opencode" 或 a，而 provider.CatalogFor(agent) 与 OpenCodeModels 的 client/api 参数可能得到不同集合），导致过滤掉本应列出的模型

- 位置：`internal/gateway/opencode_models.go:45`、`internal/gateway/opencode_models.go:50`、`internal/gateway/opencode_models.go:54`、`internal/gateway/opencode_models.go:56`、`internal/gateway/opencode_models.go:60`、`internal/gateway/opencode_models.go:61`
- 严重度：低 · 置信度：low
- 现象与证据：openCodeModels（45-67）：若 OpenCodeModels 非 nil，调用 `a, list = OpenCodeModels(q.Get("client"), two, q.Get("api"))`，若 a!="" 则 agent=a，否则 agent="opencode"。随后 `shown, _ := provider.CatalogFor(agent)` 计算 may 集合（经 keyListed(r, shown, provider.ModelOff(agent))），再只保留 may[m.ID] 的条目。若 provider.OpenCodeModels 返回的 agent 字符串（如 "openchamber" 或某个 profile id）与 CatalogFor 识别的 agent 键（usage.AgentName/内部 id）不一致，或 list 是按 client/api 定制的子集而 CatalogFor(agent) 不含那些模型，may 过滤会丢掉本应显示的模型。
- 触发：OpenChamber 或带 api=anthropic 的 OpenCode 插件请求 /v1/models?format=opencode&client=openchamber&api=anthropic，OpenCodeModels 返回 agent="openchamber" 且模型 id 不在 CatalogFor("openchamber") 的条目中。
- 影响：OpenCode 插件的模型列表被错误过滤为空或缺少模型，用户在 OpenCode 中选不到 magpie 模型。
- 修复方向：让 OpenCodeModels 同时返回它用于生成 list 的 agent/目录信息，或对 list 不做 CatalogFor 二次过滤而直接用 OpenCodeModels 已按 key/agent 过滤后的结果（或规范化 agent 键一致）。

### 273. openrouterUpstream 用 gjson Exists() 判断 provider 字段，provider:null 被视为不存在并追加重复的 provider 成员

- 位置：`internal/gateway/openrouter_upstream.go:31`、`internal/gateway/cline_pin.go:34`
- 严重度：低 · 置信度：medium
- 现象与证据：gjson Result.Exists() returns true only when Type != Null or Raw != ""; for a JSON `"provider": null` obtained via topGet/GetBytes, Type is Null and Raw is empty (gjson.Exists: `t.Type != Null \|\| len(t.Raw) != 0`, which is false for null), so the guard passes. withLastField then appends `"provider":{"order":[...],"allow_fallbacks":false}` at the end of the object, producing a body with duplicate `provider` keys: `...,"provider":null,...,"provider":{...}`.
- 触发：User picked an Upstream for an OpenRouter model and the client (or an earlier rewrite) sent `"provider": null`.
- 影响：Duplicate JSON key in the upstreamed request; strict parsers reject duplicated members or take the first value (ignoring the upstream pin).
- 修复方向：Check presence rather than Exists: e.g. use topMember/topGet and treat a raw `null` member as present (`r := topGet(body,"provider"); if r.Type == gjson.Null && r.Raw != ""`), or test the raw body for the member name.

### 274. withoutPassthrough 整体删除路径用 json.Marshal 重编码整个 item，破坏其余字节

- 位置：`internal/gateway/passthrough_refused.go:100`、`internal/gateway/passthrough_refused.go:127`
- 严重度：低 · 置信度：medium
- 现象与证据：whole 分支把 item.Raw json.Unmarshal 成 map、delete 后再 json.Marshal(m)（第 95-104 行），未改动的字段也被排序 key、压紧空白并把 <、>、& 转成 \u003c 等 HTML 转义；注释说“every other byte as it was”，但只有 member 分支逐字节保留。
- 触发：上游曾拒绝整个 internal_chat_message_metadata_passthrough，而 Codex 请求的 input item 含 <、>、& 或带格式空白的 JSON。
- 影响：重试体与客户端原字节不一致：prompt cache 前缀被改写、含 < 的文本被转义（对端可能重新分词）。
- 修复方向：whole 分支也按字节切：定位 passthrough 成员 span 后只删这一段（复用 eachMemberAt/placedIn 偏移逻辑）。

### 275. peakBehind 的 `inPeak` 判定只看顶层成员（unit(i)==""），顶层全 off-peak 而子组内成员在 peak 时整个函数提前 return，嵌套子组内的峰值成员未被后移

- 位置：`internal/gateway/fallback.go:98-104`、`internal/gateway/fallback.go:122-125`、`internal/gateway/peak.go:82-104`
- 严重度：低 · 置信度：low
- 现象与证据：`for i, c := range out { until[i] = planPeakOf(c.p, c.model, now); inPeak = inPeak \|\| !until[i].IsZero() && unit(i) == "" }`，`unit(i)` 对 `len(order[i].Via) > depth` 返回 `Via[depth]`（子组 ID）而非空。`sinkOwn` 对子组再次调用 `peakBehind(cs, order, now, depth)` 时 `order` 是该子组自己的 `sub.order`，其中 `Weighed.Via` 在 `planLevel` 里被设为 `m.Groups()`——完整路径含外层组 id，因此 `len(Via) > depth` 仍为真，`unit(i)` 仍返回子组后续的组 id（不是空），子组的 `inPeak` 永远为 false，直接 `return out, order`，子组内处于峰值的成员不被后移。
- 触发：顶层 Smart 组 A（有嵌套子组 B，B 含 GLM Coding Plan 账户和同模型 off-peak 计划账户），A 在 GLM peak 时段收到请求且 A 本身无其他在峰值的直接成员。
- 影响：子组 B 内的峰值账户仍按普通顺序被优先选中（多倍计费），嵌套峰值重排失效；只有顶层组的 peak 才生效。
- 修复方向：在 `peakBehind` 中把 `unit(i)` 的基准改为相对 sub 的起点（如传 sub 自己的 Via 或比较 `Via[depth]` 是否为当前组的标识），并令 `inPeak` 包含当前组所有成员的 `until[i]`（在子组递归调用时应以 sub 的 `order` 视为 `Via[depth]` 为 sub.ID）。

### 276. withNoteResponses 未把 Responses input 数组中的纯字符串用户项当作 person 消息，开发者说明被插到用户消息之后而非之前

- 位置：`internal/gateway/placeholder_note.go:220`、`internal/gateway/placeholder_note.go:225`
- 严重度：低 · 置信度：high
- 现象与证据：Responses input arrays allow bare string items as user messages (input:["hello"]). The branch at line 220 checks `isSystemRole(items[i]) \|\| items[i].Get("role").String() == "user"`; a gjson string item has no role, so the branch is skipped and control falls to the "after outputs" path, which does `insertAt(body, last.Index+len(last.Raw), ","+string(dev))` (line 235). The developer note is inserted after the user text, contradicting the comment at line 217 ("a person's message is told right before it") and placing instructions after the user turn.
- 触发：Masking on (placeholder present), a Responses request uses an input array with a plain string user message holding the first placeholder, going to a non-Claude/Codex provider (notesPlaceholders true).
- 影响：The injected developer instruction follows the user message instead of preceding it; models that treat the latest message as user content may ignore or misread it.
- 修复方向：Treat a gjson String item as a user message: `if items[i].Type == gjson.String \|\| isSystemRole(items[i]) \|\| items[i].Get("role").String() == "user"` so dev is inserted before first.Index.

### 277. refLoopsBroken 的 10000 次循环上限到期后静默返回已部分修改的 schema（changed=true），剩余 $ref 环仍被 Vertex 拒绝

- 位置：`internal/gateway/ref_loops.go:416`、`internal/gateway/ref_loops.go:421`
- 严重度：低 · 置信度：medium
- 现象与证据：The fix loop is `for range 10000 { ... pick.fix() }` with no check after it. If the schema contains more than 10000 loops (each fix removes one step; refWorkMost only charges schemas/keys/steps and tiny self-ref properties cost only a few units), the loop ends normally and execution falls through to re-encode root and return (bytes, true), leaving the remaining loops in place while claiming success.
- 触发：A user-supplied tool schema with >10000 small $ref loops sent to a Gemini/Vertex route, or a schema whose loops need >10000 fixes.
- 影响：The returned schema is re-encoded (whitespace/escapes changed, changed=true) yet still violates Vertex's ref-loop rule, so the request is refused 400 after the work.
- 修复方向：When the iteration bound is exhausted return (schema, false) as the w.out() branch does, so the original schema goes through unchanged and refWork can account for the remaining loops.

### 278. relayStatus 在 req.Stream 且 head 为空或只含 KStart/KUsage 时返回 fail 并写错误；但 head 含 KError 时已 break 在 31-33 行返回 fail，而 fail 里 abort() 后 writeError 未返回 200 语义正确，真正缺陷是流式错误路径返回 200 且不再写 SSE 终止事件

- 位置：`internal/gateway/relay_status.go:39`、`internal/gateway/relay_status.go:42`、`internal/gateway/relay_status.go:50`、`internal/gateway/relay_status.go:60`、`internal/gateway/relay_status.go:61`、`internal/gateway/relay_status.go:62`
- 严重度：低 · 置信度：low
- 现象与证据：流式分支：see（45-55）对 ev.Kind==KError 调 enc.event(ev) 写错误事件后设 failed 并返回 false，relayEvents 停止。60 行之后 `if failed != "" { abort(); return 200, failed }`。对 KError 已写成 SSE error 事件后 abort（取消上下文）并返回 200；后续调用方是否再写终止帧（message_stop/[DONE]）取决于上层。若 enc.event(ev) 已写出错误事件但随后 abort 取消上游、没有任何 [DONE]/message_stop 终结，部分 SSE 客户端（严格要求终结事件者）会把流判为截断错误而非已完整接收的 error 事件。
- 触发：流式请求在输出阶段收到 backend 的 KError 事件（例如流中途上游 5xx/内容过滤错误）。
- 影响：客户端可能把本应作为完整错误事件处理的 SSE 流判为意外截断；部分 agent 重试逻辑会额外重发请求。
- 修复方向：在 see 收到 KError 后，先写终止帧（encoder 的 finish 或 [DONE]）再返回 200/failed；或在 failed!="" 分支调用 enc.finish() 后再 abort。

### 279. responsesDecoder 对 reasoning_summary_part.added 只在 d.thought 为真时发 "\n\n"；而 reasoning_text.delta（raw reasoning，不进 summary）也走 KThink 分支，导致 reasoning_text 的分隔符逻辑错位

- 位置：`internal/gateway/responses.go:2351`、`internal/gateway/responses.go:2360`、`internal/gateway/responses.go:2362`
- 严重度：低 · 置信度：low
- 现象与证据：注释说 reasoning_summary_part 是分段的（标题+正文），客户端以 KText 形式收时要在 part 间补 "\n\n"。代码：`case "response.reasoning_summary_text.delta", "response.reasoning_text.delta": d.endCall(emit); if ev.Delta != "" && ev.Type == "response.reasoning_summary_text.delta" { d.thought = true }; emit(KThink)`. 只对 summary 文本把 d.thought 置 true；而 `response.reasoning_summary_part.added` 在 d.thought 为真时置 false 并 emit "\n\n"。若上游只发 reasoning_text.delta（raw reasoning，如 DeepSeek/某些网关），d.thought 永不置 true，所以 part.added 不会插入分隔——raw reasoning 没有 part 概念，这没问题。真正问题：`response.output_item.added`（reasoning item）会把 d.thought=false，但如果一个 reasoning item 内既发 reasoning_summary_text 又发 reasoning_text.delta，或 reasoning_text 与 summary 混合，分隔逻辑会错。较为边缘。另一个确定点：thinking 的 KThink 事件是 d.thought=true 后 summary part.added 置 false，但当上游在同一 item 内直接连续发两次 reasoning_text.delta 而没有 part.added，没有分隔（期望如此）。结论弱，剔除。
- 触发：n/a
- 影响：n/a
- 修复方向：n/a

### 280. responsesDecoder 在 response.completed/incomplete 的 stop 推导里，只看自定义类型，忽略 encrypted reasoning-only 结束的 incomplete；更确切：对 incomplete 且有 function_call 时 stop 被设 length 覆盖

- 位置：`internal/gateway/responses.go:2489`、`internal/gateway/responses.go:2494`、`internal/gateway/responses.go:2499`
- 严重度：低 · 置信度：low
- 现象与证据：stop 推导：若 `ev.Response.Status == "incomplete"` 则 stop="length"（reason content_filter 时 filter）；否则若 d.called 则 stop="tool"；否则遍历 ev.Response.Output 找 function_call/custom_tool_call/tool_search_call。问题：当输出同时有函数调用且 status 为 incomplete（如达到 max tokens 时已经发出一个完整/部分 call）时 stop=length——客户端会据此判断“被截断”。但若候选是 custom_tool_call 而 d.called 只在 function_call 被 streamed added 时被置位（line 2332），custom tool 被 asFunctionCall 转换成 function_call 事件后仍走 2332 分支置 d.called=true——没问题。然而当 upstream 在 response.completed 的 output 里包含 function_call 但前面没流式发送 added（d.called=false），遍历 Output 时识别出 function_call 则 stop=tool，OK。真正缺陷：d.called 只表示“曾经流式收到 function_call 的 output_item.added”；如果该 function_call 后来被 `namelessEncoder` 丢弃（无名字）或根本没参数，stop 仍被标 tool，客户端可能误以为有 tool call；而 `ev.Response.Status == "incomplete"` 优先于 d.called，导致“流式发了 function_call 且 length 截止”时 stop=length，客户端（Codex）对 length 不运行调用——这其实是期望行为。剔除。
- 触发：n/a
- 影响：n/a
- 修复方向：n/a

### 281. responsesEncoder KError 在 heldMsg 非空时 send 会继续把 response.failed 放进 e.held，随后 release("") 才写出；但 failed 的 fields map 被 send 修改 type/sequence_number 后仍保留在 held，release 时被 write 再写一次（重复 type/sequence_number 正常，但 failed 事件在 response.failed 之后又被 release 顺序影响？）

- 位置：`internal/gateway/responses.go:2675`、`internal/gateway/responses.go:2998`、`internal/gateway/responses.go:3003`
- 严重度：低 · 置信度：low
- 现象与证据：send() 若 e.heldMsg != nil 就把事件 append 到 e.held 并返回（2676-2682）；`if len(e.held) > heldMost { e.release("") }`。KError 分支：先 closeItem()（会设置 heldMsg 为结束的 message map），release("")（2742-2754：phase="" 时不加 phase，把 held 全部 write，并清掉 heldMsg）。然后 `e.send("response.failed", ...)`——此时 heldMsg 已是 nil，所以直接写出，不会进 held。顺序没问题。剔除。
- 触发：n/a
- 影响：n/a
- 修复方向：n/a

### 282. responsesEncoder.finish 对 res.Usage.searches 的补发 web_search_call 只依据计数差，d.searches 在 KSearch 时 +1，但如果 KSearch 被 phase 或 textcall 等其他路径丢弃/合并，计数不匹配导致凭空生成无 query 的 web_search_call

- 位置：`internal/gateway/responses.go:3058`、`internal/gateway/responses.go:3093`、`internal/gateway/responses.go:2963`
- 严重度：低 · 置信度：medium
- 现象与证据：`for range res.Usage.searches - e.searches { e.item++; item := web_search_call ... }` 补发因上游 usage 报的搜索次数多于实际 KSearch 事件的搜索（例如聚合/缓存的搜索、或 KSearch 之后编码器因 error 被重置等）。补发的 item 没有 action（无 query/来源），与 KSearch 产生的 `responsesSearchItem(ev.Text, ev.Hits)` 不同。renderResponses 也是先补 `res.Usage.searches - already` 个无 action 的 web_search_call。对下游（Codex）而言，无 action 的 web_search_call 是合法但不含 query 的事件（真实 OpenAI 的可能 status=completed 带 action）；至少它会产生没有 `id` 的？不，有 `id:"ws_"+newID()`。影响主要是卡片显示空搜索。这条更像设计取舍，且注释里没明说。中低。保留为低。
- 触发：上游 usage 报的 searches 计数（如插件 magpie_searches）大于翻译流中实际 KSearch 事件数。
- 影响：客户端收到没有 query/sources 的空 web_search_call 项，搜索结果卡片失真或统计偏差。
- 修复方向：补发的 web_search_call 不带或带占位 action；或者不按计数差生成空项。

### 283. responses_ws.go turn() 在 previous_response_id 命中缓存时 `held, input = prior, append(prior[:len(prior):len(prior)], fresh...)`——这是对的，但 warmup（generate:false）分支 `rs.keep(id, held, fresh, nil)` 把 held（上一轮历史）与 fresh 又拼一次，造成同一对话在 keep 中被重复截断（socketKeep=2）后，warmup 占用一个 keep 槽把真正需要 continuation 的上一轮挤掉

- 位置：`internal/gateway/responses_ws.go:82`、`internal/gateway/responses_ws.go:447`、`internal/gateway/responses_ws.go:541`
- 严重度：低 · 置信度：low
- 现象与证据：socketKeep=2，注释说“Codex names only the last, and a warmup's before its first turn”。warmup 也会 keep(id, held, fresh, nil) 占一个 turn 槽。若 Codex 在收到某个 reply 后先发一个 warmup（带 previous_response_id=上一 reply id）再发正式下一轮，keep 顺序 [replyA, warmup]；正式轮 turn B 后为 [warmup, replyB]，仍保留 B，无碍。若连续两次 warmup 会挤掉 replyA。Codex 仅在会话开头 warmup（“a warmup's before its first turn”），此时 held 为 nil，占槽也无所谓，因为第一个正式轮后 warmup 就被挤掉了？keep 是 append 到 turns 末尾再截最后 2 个：warmup(id=w) → [w]；turn1 id=r1 → [w, r1]；turn2 需 previous=r1 存在，OK；turn2 → [r1, r2]。所以 warmup 不挤掉任何需要的。设计正确。剔除。
- 触发：n/a
- 影响：n/a
- 修复方向：n/a

### 284. responses_ws.go socketTurnWriter.finish 在非流式整包错误（status>=300 且 body 非 error 对象）时 sendHTTPError 把整段 body（可能含上游内网信息）塞进 error.message；且 when write 超过 socketErrMax 时截断 body 可能切在 UTF-8 中间导致替换字符

- 位置：`internal/gateway/responses_ws.go:781`、`internal/gateway/responses_ws.go:998`、`internal/gateway/responses_ws.go:1000`
- 严重度：低 · 置信度：low
- 现象与证据：非流式 2xx 错误路径（status>=300）走 sendHTTPError：若 body 的 top-level error 不是 object（例如上游返回纯文本/HTML 错误页，或 JSON 数组），`msg := string(body)`，不截断（body 已被 socketErrMax 1MB 限制在 w.buf：`if w.buf.Len() < socketErrMax \|\| w.status/100 == 2 { w.buf.Write(b) }`——注意该条件对 status>=300 时只在 buf.Len()<1MB 时写入，一旦超过就开始静默丢弃后续字节，可能截在 UTF-8 多字节中间；虽然 1000 行 `if !utf8.Valid(body)` 检查整段有效性——若截断在中间，utf8.Valid(body) 为 false → 用 status text 代替，所以截断未半字符时不崩。若恰好截在字符边界（utf8.Valid 为 true）则把截断的文本当作 message（内容被切掉一半，丢失真实错误）。这算可接受。唯一实际缺陷：`w.Write` 的 body 被截断时没有告知，错误消息被腰斩（截 1MB 之前没截，通常足够）。低，剔除。
- 触发：n/a
- 影响：n/a
- 修复方向：n/a

### 285. usageSniffer.dataWhole 在一行“括号闭合但非合法 JSON”的 data 行后置 bad=true，到空行前后续事件都不再解析

- 位置：`internal/gateway/sniff.go:176`、`internal/gateway/sniff.go:233`
- 严重度：低 · 置信度：low
- 现象与证据：For relays that write one JSON event per `data:` line without blank separators (comment at sniff.go:163), dataWhole() must recognize a complete value per line. When a data line becomes bracket-balanced but is not valid JSON (e.g. `[DONE]`, `{invalid}`, `null,`), `s.end.bad = true` (line 188) and may() returns false until flushEvent() (blank line). All following valid events accumulate in s.data and are never parsed (json.Valid of the concatenation is false).
- 触发：A relay streams events separated only by newlines (no blank-line separators) and emits a balanced non-JSON data line such as `data: [DONE]` or a malformed event mid-stream.
- 影响：Usage, Served model, Stop reason and error events after the bad line are not parsed for the rest of the stream (Usage stays empty/cut, failedNamed can be missed), causing wrong token accounting and rest decisions.
- 修复方向：On a bad line in first=false mode call flushEvent() (parse what was collected) and reset s.end instead of keeping a sticky bad flag, or treat the line as an event boundary.

### 286. speechUsage 只扫描尾部 16KB 且按行反向找第一个含 "usage" 的行：最后一行若是别的 JSON（如 chunk 事件）则漏判

- 位置：`internal/gateway/speech.go:112`、`internal/gateway/speech.go:147`、`internal/gateway/speech.go:152`
- 严重度：低 · 置信度：low
- 现象与证据：copyAnswer keeps only the last speechTail (16KB) bytes (lines 128-131). speechUsage splits on newline and walks backward for the first line containing `"usage"` and unmarshals it into {Usage:{input_tokens,output_tokens}}. For gpt-4o-mini-tts SSE the final `speech.audio.done` line holds usage; but if the vendor appends another event after it (or the last line is a `data: [DONE]` with trailing partial JSON larger than tail), the scan skips non-usage lines and still finds the usage line, so this works; the actual defect: trimming with `append(tail[:0], tail[len-tail:]...)` mutates the shared backing array while it may overlap (safe), but a single line > 16KB containing the usage JSON at its start gets its prefix cut mid-JSON and json.Unmarshal fails for that line, returning 0,0.
- 触发：A vendor SSE where the final speech.audio.done data line exceeds 16KB (e.g. includes base64 audio or large metadata) and usage sits at the beginning of the line: tail slicing cuts the JSON head, unmarshal fails, tokens reported 0.
- 影响：TTS usage tokens (and media price by audio tokens) lost for large final events.
- 修复方向：Track usage incrementally as lines complete in the stream, or parse the last complete line without relying on a byte-window prefix.

### 287. readSSEAlive 的 flush 在 lines==0 时丢弃事件，只有 event: 行没有 data 行的 SSE 事件不会回调 fn

- 位置：`internal/gateway/sse.go:38`、`internal/gateway/sse.go:53`
- 严重度：低 · 置信度：medium
- 现象与证据：flush() begins with `if lines == 0 { event = ""; return nil }` and lines is incremented only for `data:` lines (line 68). An event block with only `event: message_stop` (or any named event) before a blank line is silently dropped and fn never runs. Per SSE spec a block with only an event field still dispatches an event with empty data.
- 触发：An upstream sends `event: message_stop\n\n` (or `event: response.completed\n\n`, `event: ping\n\n`) without a data line, as some relays do for terminal/keepalive frames.
- 影响：The named event is lost; callers tracking event names (end-of-stream detection via fn's event argument) never see it.
- 修复方向：Treat a non-empty event as a field too: if event != "" call fn(event, "") on the blank line even when lines==0.

### 288. readSSEAlive 在 Scanner 因 ErrTooLong/读错误中止后仍调用 flush，把未以空行终结的半截事件当作完整事件交给 fn

- 位置：`internal/gateway/sse.go:74`、`internal/gateway/sse.go:33`
- 严重度：低 · 置信度：medium
- 现象与证据：The scan loop exits on any sc.Scan()==false (including bufio.ErrTooLong for a line >32 MiB or a transport read error) and then unconditionally runs `if err := flush(); err != nil { return err }` (line 71) before returning sc.Err(). If data lines were accumulated (lines>0) without the terminating blank line, fn(event, string(data)) is invoked once with truncated JSON as if it were a complete event.
- 触发：Upstream stream is cut mid-event by a network reset, or sends a line longer than the 32 MiB Scanner limit while earlier data: lines of that event were read.
- 影响：Callers receive a malformed/partial event through the normal callback (decoders may misparse or count partial usage); the scanner error is only returned afterwards.
- 修复方向：Check sc.Err() before flushing pending data: call flush() only for clean EOF, not when Scan stopped with an error.

### 289. stepsignals shellRetrieval 把未加引号的 '#' 一律当写入/重定向

- 位置：`internal/gateway/stepsignals.go:495`
- 严重度：低 · 置信度：medium
- 现象与证据：if quote != '\'' && (c == '$' \|\| c == '`') \|\| quote == 0 && strings.ContainsRune("<>(){}#", c) { bad = true }：POSIX shell 中 '#' 只在词首才是注释，URL 片段（https://x#a）、sed 表达式或 grep 模式里的 '#' 都触发 bad，使 retrieval 判定 false。
- 触发：agent 执行 `grep foo#bar file`、`git show HEAD#1`、`curl https://x/#a` 等。
- 影响：本是只读检索的调用被判为非检索，missingFile/retrieval 豁免失效，更易被误判为失败/停滞。
- 修复方向：按 shell 词法只在词首（前一字符是空白/分隔符）把 '#' 当注释，其余位置不置 bad。

### 290. stepsignals shellWords 只跳过 env 的 -x 选项本身，不跳过其取值，env -u/-C 后命令识别错位

- 位置：`internal/gateway/stepsignals.go:692-702`、`internal/gateway/stepsignals.go:704-711`
- 严重度：低 · 置信度：medium
- 现象与证据：shellWords 对 `env` 只做 for len(w) > 0 && strings.HasPrefix(w[0], "-") { w = w[1:] }，把 -u/-C/-S/-i 这类带值选项的值（如 -u HOME 的 HOME）当成程序名。effectOf/shellWrite/shellEdit/runsProgram 都用 shellWords 判定程序，于是 `env -u HOME node build.js` 的 w[0]="HOME"，runsProgram("node")、shellWrite/shellEdit 全部漏判；而 retrievalCommand 是另一套（wrapperArgs 有 takesValue），两处对同一个命令可能给出相矛盾的效果判定。
- 触发：agent 用 `env -u FOO node write.js`、`env -C dir python script.py`、`env -u X cp a b` 等形式执行读写命令。
- 影响：写入/编辑被归为 effectOther（不增加 Written、score 不降），或 runsProgram 漏检；stepsOf 的停滞/升级判断与 retrieval 豁免失真。
- 修复方向：shellWords 对 env 的带值选项（-u/--unset、-C/--chdir、-S/--split-string 等）一并跳过其值，或直接复用 wrapperArgs("env", ...)。

### 291. stepsignals 把任何含小写 i 的 perl 选项当作 -i 原地编辑

- 位置：`internal/gateway/stepsignals.go:751`
- 严重度：低 · 置信度：medium
- 现象与证据：for _, o := range args { if !strings.HasPrefix(o, "-") { break }; if strings.Contains(strings.TrimLeft(o, "-"), "i") { return true } }：`perl -Ilib -e '...'`、`perl -Mlib ...` 里的 -I/-M 参数 TrimLeft 后含小写 i，被判成 effectEdit。
- 触发：agent 执行只读的 `perl -Ilib -ne '...'` 或 `perl -Mlib -e '...'`。
- 影响：effectOf 误判 effectEdit 使 made++、Written>0 且 score 被拉低，settled()/stuck() 的升级判断被误导。
- 修复方向：正确解析短选项簇：仅 -i、-pi、-i.bak 等编辑形态（选项以 -i 开头）才算，而不是 Contains("i")。

### 292. firstToken.see 在任何单次写入超过 firstMost (8 MiB) 时在解析前直接 off，缓冲型中继的 TTFT/首字/流式速度全部丢失

- 位置：`internal/gateway/ttft.go:98`、`internal/gateway/ttft.go:113`
- 严重度：低 · 置信度：medium
- 现象与证据：see() does `if f.read += len(b); f.read > firstMost { f.off, f.pend = true, nil; return }` (ttft.go:112-114) before parsing any event in b. When a relay/upstream buffers a long reply and delivers more than 8 MiB in one Write (or the first write is a whole buffered stream), no event is ever parsed: f.first, f.text, f.think and flow marks stay zero, and flowMs() also returns 0 for f.read > firstMost (line 384).
- 触发：A relay buffers an entire streamed reply (or a large first chunk >8 MiB) and writes it in one go to the gateway's capture writer; firstToken.see receives that chunk before any event was timed.
- 影响：TTFT, FirstText, FirstReasoning, Flow and live speed estimation are all zero for that reply, so the Routing/Usage pages report no time-to-first-token and no decode speed although the stream was timed.
- 修复方向：Do not discard the whole write when crossing firstMost: stop parsing only after the current event/write is processed (parse events up to the limit or keep f.read as a soft stop for later writes), as Phase 2 already does with p = p[end:].

### 293. videoObject 对 cancelled/expired 的 failed 错误码在 Codex/Ark 等来源被空 code 覆盖，状态从 vendor 原值被改写

- 位置：`internal/gateway/video.go:949`、`internal/gateway/video.go:953`、`internal/gateway/video.go:958`
- 严重度：低 · 置信度：low
- 现象与证据：When status becomes failed, the code/msg are overwritten based on st.Status: `st.Status == "expired"` uses a canned message; `cancelled` uses canned; and for any failed task whose vendor Error.Code was empty, obj["error"] = {"code":"", "message": msg}. Meanwhile dashScopeVideoStatus sets `st.Status = "failed"` for FAILED/UNKNOWN and keeps vendor code/message, so fine; but MiniMax puts vendor error code in Task.Error.Code (a JSON number) which is trimmed of quotes fine. For OpenAI-shaped providers whose failed body includes only error.message, the code becomes "".
- 触发：A video from a custom/remote provider fails with an error message but no code: GET /v1/videos/{id} returns error.code "" instead of null/omitted, which SDK validators that expect a string code reject or display oddly.
- 影响：Minor contract inconsistency: empty error.code returned to OpenAI SDK clients.
- 修复方向：Omit the code field or default to "failed" when no code is known; only contribute st.Error.Code if non-empty.

### 294. videosGet 对 filmsOpenAI 的 videoHolds.answered 在报错/403 路径不调用，且对非 OpenAI 路径永不清理 hold，导致 403 后仍被 429 封锁

- 位置：`internal/gateway/video.go:1650`、`internal/gateway/video.go:1657`、`internal/gateway/video.go:1671`、`internal/gateway/video.go:1627`
- 严重度：低 · 置信度：low
- 现象与证据：videosGet checks `s.videoHolds.held(id, now)` at 1627 and returns 429 before even validating the key's model hold; for filmsOpenAI, `s.videoHolds.answered(id)` is called at 1657 only after a successful openAIVideo; on a videoModelHeld 403 the answered() was already called (fine). For the non-OpenAI path, answered(id) is called at 1671 after videoStatus success. On any error from videoStatus that is not videoBusy, the hold (if any) is not cleared; a momentary 403 from a model hold then leaves the id answerable when the hold expires. Minor.
- 触发：A gateway key whose model hold rejects a video (403) for a video id with an active busy hold: the key still receives 429 Retry-After until the hold expires rather than 403 (the held check precedes the model check at 1658).
- 影响：Wrong status/message ordering: key-model refusals are masked by busy 429s.
- 修复方向：Check videoModelHeld before returning the busy hold, or accept it as minor; clear hold on answered.

### 295. weekStore.add 假设样本按时间单调递增、用 `< since` 从头裁剪，时钟回拨或乱序写入时旧样本不被裁掉且 week() 返回乱序

- 位置：`internal/gateway/weekstore.go:86-97`、`internal/gateway/weekstore.go:131-143`
- 严重度：低 · 置信度：low
- 现象与证据：`since := now.Add(-storeWeek).Unix(); list := w.by[group]; i := 0; for i < len(list) && w.at(list[i]) < since { i++ }; list = append(list[i:], s); if n := len(list); n > storeKeep { list = list[n-storeKeep:] }`。裁剪依赖 `list` 按 `at` 升序：遇到第一个不早于 `since` 的元素即停止删除。若系统时钟向后跳变（`now` 减小）或调用方传入较早的 `now`，新样本 `s.At` 小于尾部，被追加到末尾破坏排序，此后 `for i < len && at(list[i]) < since` 在首个元素就停，旧过期样本永远清不掉（直到列表被 storeKeep 截尾）；`week()` 遍历 `w.by[group]` 原序返回，`GroupDeciding` 随后自己 sort，但 `corrections`/`moves` 等其它 weekStore 使用方若依赖 oldest-first 注释语义会拿到乱序。
- 触发：系统时间 NTP 回拨/休眠唤醒后时钟校正，或测试/调用方传入回退的 now；连续 add 后 week() 读取。
- 影响：旧样本不被按时淘汰、weekStore 文件膨胀到 storeKeep 上限；依赖 oldest-first 顺序的调用方得到错序数据。
- 修复方向：add 时按 `at` 有序插入（`slices.BinarySearchFunc`），或每次 add 先整体过滤 `at >= since && at <= now` 再排序截断；week 也按 at 排序返回。

### 296. anthropicWholeEvents 把 input 为 JSON null 的 tool_use 块当作字符串 "null" 放进 input_json_delta，客户端解析成 null 而非空对象

- 位置：`internal/gateway/whole_stream.go:331`、`internal/gateway/whole_stream.go:337`
- 严重度：低 · 置信度：medium
- 现象与证据：`input := block["input"]; if input == nil { input = raw(obj{}) }` checks only for a nil json.RawMessage; a literal `"input": null` unmarshals as json.RawMessage("null") (non-nil), so `raw(string(input))` marshals the text "null" as a JSON string (`"null"`). The generated input_json_delta then carries partial_json `"null"`, which Anthropic SDKs concatenate/parse into null instead of {}.
- 触发：A non-streaming Anthropic Messages response whose tool_use block has `"input": null` (some relays do this for argument-less/empty tools) is converted to a stream by wholeAsStream/streamedWhole.
- 影响：Clients that build tool_use.input by JSON-decoding partial_json get null rather than an object and may fail validation or panic.
- 修复方向：Treat null like missing: `if len(input)==0 \|\| bytes.Equal(bytes.TrimSpace(input), []byte("null")) { input = raw(obj{}) }`.

### 297. account_added.addedIDs 用 slices.Sorted(map keys) 排序与注释“in their keys' order”不符，导致模型列表顺序不确定/与用户设置顺序不一致

- 位置：`internal/provider/account_added.go:46`、`internal/provider/account_added.go:48`、`internal/provider/account_added.go:50`
- 严重度：低 · 置信度：medium
- 现象与证据：注释称 `addedIDs` 返回 “every id the accounts and keys added, in their keys' order, each once”，但实现 `for _, k := range slices.Sorted(maps.Keys(p.AccountAdded))` 按 key 的字典序迭代，而不是各 key 值列表追加的顺序；因此 withAdded 追加到模型列表的“added”模型顺序依 key 字母序而非用户添加/配置顺序（且 map 有序仅在 Sorted 下确定）。
- 触发：多个 key/account 各自添加了不同的模型 ID，查看 /v1/models 或模型列表。
- 影响：列出的自定义模型顺序与用户配置/添加顺序不一致（按 key 字典序，例如 sk-10 在 sk-2 前），文档/测试若依赖顺序会不稳定；属轻微契约/UX 问题。
- 修复方向：按 keys 的配置顺序（p.KeyList 或 p.AccountRefs 的顺序）遍历 p.AccountAdded，或在注释中改为字典序并排序确定。

### 298. withAccountNames 对 From!="" 的卡片跳过 own alias 但 withKeyNames 对 Key 卡修改，别名/Shown 组合不一致

- 位置：`internal/provider/account_names.go:239`、`internal/provider/account_names.go:241`、`internal/provider/account_names.go:257`
- 严重度：低 · 置信度：low
- 现象与证据：`if q.From == "" { own := AccountNameOf(...); q.Alias, q.Named = ... }`；而 `withKeyNames` 对 `q.Key != "" && q.From == ""` 把 `out[i].User = KeyShownOf(...)`（键名）覆盖到 User 字段。对带 Key 的卡（key plan/API key），AccountNameOf(labelProvider(q.Provider), q.User) 用已替换成 KeyShown 的 User 去查账号名；如果 key 名称与某个账户名巧合相同，key 卡会取到账户的 alias 并标 Named=true，覆盖 Seat 显示的 key 计划名。
- 触发：Key 卡的 KeyShown 文本恰好等于某 account 的用户名（如用户给 key 起名与账号 email 相同），withAccountNames 对 From=="" 执行 AccountNameOf 命中该账户别名。
- 影响：key 卡片显示成账户的别名/被标记为用户的 Named 名称，Seat/计划名被覆盖，卡片命名错误；区分账户与 key 卡的行为不一致。
- 修复方向：对 `q.Key != ""` 的卡跳过 AccountNameOf（只对真正账户卡 q.Key=="" 应用），或先用原始 User 查账户名再替换 key 名。

### 299. account_seats.seatMatch 在任一窗口 reset 不相等时立刻返回 -1，忽略其它匹配窗口（多重窗口部分相等误判）

- 位置：`internal/provider/account_seats.go:74`、`internal/provider/account_seats.go:80`、`internal/provider/account_seats.go:81`
- 严重度：低 · 置信度：medium
- 现象与证据：`for _, x := range a.Windows { for _, y := range b.Windows { ... if !x.ResetsAt.Equal(*y.ResetsAt) { return -1 }; matched = true } }`。当同一 plan 卡有多个窗口（如 key plan 与 account 卡各自有 5h/7d 两个窗口），不同 span 的窗口被跳过，只比较 span 相同的；只要有一对同 span 的 reset 不相等就立刻 -1，即便其它 span 对完全一致（可能因为读取时刻/一个窗口未开始）。本意“只有窗口不同意才 -1”，但“至少一个相同、另一个缺失/不同”应视为 unknown(0) 而非明确不同。
- 触发：key plan 的卡片有 5h 和 7d 两个窗口，而 ZCode account 卡片只回 5h（或 7d）窗口且其 5h reset 因读取延迟差几秒不同（例如读到旧值）。
- 影响：同一 seat 被判定为不同（-1），memo 被删，key plan 卡片重新显示为独立卡片，GLM seat 重复计入两张卡/允许量被重复计算（回归 #90/#953 的问题）。
- 修复方向：只有存在共同可比窗口且都不一致（或所有可比窗口都不一致）才返回 -1；部分可比窗口缺失/只匹配其一应返回 0（unknown）以推迟判定；比较时允许容差。

### 300. newAPIFieldsRead 在 readBalanceParts 失败时不回滚，编辑器/CLI 的字段提示显示一个从未成功读到的 path

- 位置：`internal/provider/balance.go:2040-2048`、`internal/provider/balance.go:239-247`
- 严重度：低 · 置信度：medium
- 现象与证据：For the new-api key query, after newAPIKeyField(b) succeeds the code does `newAPIFieldsRead.Store(newAPIFieldKey(p), path)` BEFORE `readBalanceParts(b, path)`; only the newAPIKeyField error branch calls Delete. If readBalanceParts then fails (e.g. unlimited_quota=true with user_quota.total_available as a non-numeric string), the stored field stays; balanceFieldRead then returns that field for the editor's 'Found by magpie' line and `magpie provider` output, telling the user a path that never yielded an amount.
- 触发：A relay answers /api/usage/token with unlimited_quota=true and user_quota.total_available as a string like 'N/A'; newAPIKeyField picks newAPIUserQuotaPath, Store writes it, readBalanceParts errors 'not an amount'; the editor/CLI still show `$data.user_quota.total_available / 500000` as the found field.
- 影响：The editor's 'Use' copies a field that errors on save; the CLI prints a balance field that fails.
- 修复方向：Move `newAPIFieldsRead.Store` after `readBalanceParts` succeeds and Delete it on read failure.

### 301. balanceReadLimits.clear 在旧 429 冷却未到期时直接返回，额度耗尽响应不会清除冷却并继续误报 429

- 位置：`internal/provider/balance_rate_limit.go:156-162`、`internal/provider/balance_rate_limit.go:185-195`
- 严重度：低 · 置信度：low
- 现象与证据：rateLimited 在 `balanceCreditsExhausted(body)` 为真时调用 `l.clear(raw)` 并 return nil（注释：Credit exhaustion is a different failure and must not be retried as a transient 429）。但 clear 的实现是 `if r := l.retries[id]; r.until.After(now) { l.mu.Unlock(); return }`：只要旧 429 冷却还在未来就什么都不做，也不会 close 该 origin 的 changed 通道唤醒在 take() 中排队的调用者。
- 触发：同一 Balance URL 先收到一次 429（设置 retries[id].until），冷却内再次探测时上游返回“insufficient balance/余额不足”正文；clear 因 until>now 提前返回，旧冷却保留；随后任意余额读取在 take() 第一行的 cooldownError(raw) 被拒绝。
- 影响：余额耗尽本应立即呈现为“余额不足”，却被当作 429 暂停读取最长 15 分钟（balanceRetryMax），刷新按钮也报 429，卡片保留旧读数。
- 修复方向：clear 应无条件 `delete(l.retries, id)` 并像 rateLimited 一样 close 该 origin 的 changed 通道后重建，让排队中的 take 立即重试。

### 302. codex_resets firstWhere 的 nil-expiry 比较优先级与注释/行为不一致：永不过期 credit 被选中当唯一

- 位置：`internal/provider/codex_resets.go:137`、`internal/provider/codex_resets.go:146`、`internal/provider/codex_resets.go:155`
- 严重度：低 · 置信度：medium
- 现象与证据：`if id == "" \|\| t != nil && (at == nil \|\| t.Before(*at))`：运算符优先级下 `t != nil && (...)`；`expires()` 在 `ExpiresAt==nil` 或解析失败返回 nil（“永不过期”与“无法解析”混为一谈）。若第一个 available credit 的 expiry 是无效字符串（parse 失败→nil），它被当作“永不过期”放在最后；若它恰好是唯一 credit，first() 返回它且 `at=nil`；spendCodexResetFor 里 `why==ResetUsedExpiring` 的 `resetInDays(w.expiresOf(credit), now)` 对 nil 返回 `most==0` 才允许，若用户设了 ResetDays 最上限则永不允许，即使 vendor 给了过期时间只是解析失败。
- 触发：vendor 的 `expires_at` 使用带时区偏移/非 RFC3339 格式或不含秒的变体导致 time.Parse 失败。
- 影响：可自动花的重置卡被当作永不过期而按 ResetDays 规则拒绝花费；卡片工具提示显示的到期时间也丢失（Until=最后 valid/nil）。
- 修复方向：把解析失败视为 untilUnread（未知）而不是“永不过期”；返回 `(t *time.Time, known bool)` 并在排序时把 unknown 与 nil 区分；调整 firstWhere 判空的优先级加括号。

### 303. googleDecisionID 先去 models/ 前缀再去空白、DecideModelSent 前缀大小写敏感，与 internal 判定不一致

- 位置：`internal/provider/decide.go:61-69`、`internal/provider/decide.go:185-188`
- 严重度：低 · 置信度：medium
- 现象与证据：googleDecisionID 用 `strings.CutPrefix(strings.ToLower(strings.TrimPrefix(strings.TrimSpace(model), "models/")), "gemini-decision-")`：TrimPrefix 在 TrimSpace 之前执行。若 model 有前导空白（" models/gemini-decision-2"），TrimPrefix 失败、TrimSpace 后仍是 "models/gemini-decision-2"，再 CutPrefix("gemini-decision-") 失败，返回 false。而 DecideModelSent 用大小写敏感的 `strings.CutPrefix(model, "models/")`，与 googleDecisionID 的小写判定不一致（"Models/gemini-decision-2" 被 googleDecisionID 认作决策模型，却不被剥成裸 id）。
- 触发：模型 id 含前导/尾随空白或前缀大小写不同（如从列表/设置里带来的 " models/gemini-decision-2" 或 "Models/gemini-decision-2"）。
- 影响：同一 id 在不同判断点被当成决策模型/普通模型两种，路由与列表行为不一致（例如被识别为决策模型却带着 models/ 前缀发送）。
- 修复方向：改为先 `strings.TrimSpace(model)` 再 TrimPrefix；两边统一使用大小写不敏感的前缀剥离（如先 strings.ToLower 再 CutPrefix，保留原大小写部分）。

### 304. decide.go DecideModelURL 在 ViaCloudflare 时对 Clef 的 URL 拼接与 DecideURL 的 /ai/run 路径依赖字符串判断

- 位置：`internal/provider/decide.go:990-998`、`internal/provider/decide.go:1062-1068`、`internal/provider/decide.go:758-759`、`internal/provider/decide.go:1076-1089`
- 严重度：低 · 置信度：medium
- 现象与证据：DecideURL 的 ViaCloudflare 返回 `api + "/accounts/" + acct + "/ai/run"`；DecideModelURL 对 `CloudflareClef(model)` 直接 `u += "/" + model`。而 DecideVia 的 Cloudflare 判定是 `strings.Contains(base+"/", "/client/v4/")`，`cloudflareBase` 用 `strings.Index(base, "/accounts")` 切第一处。若用户把 Decide 配上带尾路径的 base（如 `https://api.cloudflare.com/client/v4/accounts/<id>/ai/run`，注释 1074 说“/ai/run after it or not … is asked there as it is”），DecideURL 仍会拼出 `.../ai/run/accounts/<id>/ai/run`，DecideModelURL 再追加 `/@cf/cloudflare/clef`。
- 触发：用户按注释把 Cloudflare 的 Decide 地址填成已含 `/accounts/<id>/ai/run` 的完整端点（或 `/ai/run` 结尾的地址）。
- 影响：POST 到重复拼接的路径（…/ai/run/accounts/…/ai/run）返回 404，Cloudflare 决策模型不可用。
- 修复方向：DecideURL 的 ViaCloudflare 分支在发现 base 已以 `/ai/run` 结尾时原样返回（并仅把 `/accounts/<id>` 解析出来用于其它用途），DecideModelURL 再按需拼接 `/<model>`。

### 305. devin Declared 的 aliases/tiers 冲突覆盖：devinDeclared 先写 family 值和 tiers 再被 variants 覆盖，顺序受 map 迭代影响？实际按切片顺序

- 位置：`internal/provider/devin.go:305`、`internal/provider/devin.go:313`、`internal/provider/devin.go:299`
- 严重度：低 · 置信度：low
- 现象与证据：`for _, t := range f.tiers() { if _, ok := out[f.UID+"-"+t]; !ok { out[...] = ... } }` 只保护同 family 内的 tier 键；随后 `for _, m := range f.Models { ...; out[m.ID] = [2]int{w, o} }` 无条件覆盖。若某 family 的 variant ID 恰好等于另一个 family 的 `UID-tier` 或 UID/alias（跨 family 重名），后写入的 family 会覆盖先写入的窗口/输出，结果取决于 families 切片顺序。
- 触发：Devin 的 CLI 返回的两个 family 之间存在 ID 冲突（如一个 family 叫 `swe-2-fast` 而另一 family `swe-2` 的 fast tier 生成 `swe-2-fast`，或 alias 与其它 family 的 variant 同名）。
- 影响：withDevinContexts 会把错误的 context/output 写到模型上（例如把某模型的窗口套用到另一 model），影响归档/摘要门限与输出上限。
- 修复方向：保留优先顺序（variants 自身值 > family 生成 > 默认），只在 out 中缺失时写入，或按 owner family 显式隔离 key 空间。

### 306. devinCollapse 丢弃 `keep` 列表中已不存在于 variants 的 variant 时直接使用零值 Model（Name/Context 空）

- 位置：`internal/provider/devin.go:992`、`internal/provider/devin.go:994`、`internal/provider/devin.go:997`
- 严重度：低 · 置信度：medium
- 现象与证据：`m, known := variants[id]; if seen[id] \|\| !known && devinEffortOf(id) == "" { continue }`；如果 `!known && devinEffortOf(id) != ""`（keep 中记录了一个带 effort 后缀但已不在当前 family 列表的 id），则 m 是零值 `catalog.Model{}`，随后设置 m.ID/Provider/Name(id)/Efforts，但 Context/Output/ImageInput 为空；最终 withDevinContexts 会补 Context/Output（devinKnown 去后缀），但 ImageInput 仍 nil。
- 触发：用户之前选过一个 variant（keep），Devin 新列表不再包含它但 effort 后缀仍在，请求模型列表时 `devinCollapse(live, devinCached(), p.Models)`。
- 影响：保留的已下架 variant 出现在列表里但 Context/Output 可能仅靠 models.dev 猜测（或 0），image 能力 false，导致上下文门限/图片路由错误。
- 修复方向：保留时兜底填 Context/Output/ImageInput（从同 family 的 window()/reply()/images() 取或从未知标记），或对已不存在的 keep id 不列入列表。

### 307. grokShaped 未对 top-level `tool_choice` 为 string "none" + forPlugin=false 之外的 string/object 不同处理，且保留了 `tools` 中 name 为空/type 缺失项的 dirty

- 位置：`internal/provider/grok.go:210`、`internal/provider/grok.go:216`、`internal/provider/grok.go:232`
- 严重度：低 · 置信度：low
- 现象与证据：`ty, _ := tm["type"].(string); if !grokTools[ty] { dirty=true; continue }`：type 为空的 tool 条目被删除；但对 `type=="function"` 且 `name` 为空/缺省的条目保留；`m["tools"] = kept` 即使 `kept` 与输入等长也总会赋值。此外 `if tc, ok := m["tool_choice"].(map[string]any)` 只在 map 时处理，当 tool_choice 为 string "function"（无效）或 object 但 type 是非 function/custom 如 `allowed_tools` 时，非 forPlugin 删除，forPlugin 保留——注释说明 forPlugin 让 plugin 处理，但 forPlugin body 给 Grok plugin 之前 plugin 会自己处理 allowed_tools，可能。
- 触发：请求 tools 里含 name 为空的 function 工具（某些客户端在 compaction 中发出），或 tool_choice 为 object allowed_tools 但调用 grokBody（非 forPlugin 路径）。
- 影响：name 为空的 function 发到 Grok 后端报参数校验错；非 forPlugin 路径删 tool_choice 时不会删除其引用的 allowed_tools 名称，可能只是丢失约束。
- 修复方向：删除 name 为空的 function 工具（或跳过并 dirty）；对 tool_choice object 的 allowed_tools 内嵌 tool 名也走 grokFlat/校验。

### 308. grokShaped 对 tools 中 function 的 parameters 调用 objectRoot，但不把变更结果 dirty 于嵌套分支缺失，且 objectRoot 对 allOf/anyOf 的处理可返回 true 但丢失描述字段

- 位置：`internal/provider/grok.go:228`、`internal/provider/grok.go:373`、`internal/provider/grok.go:371`
- 严重度：低 · 置信度：low
- 现象与证据：`objectRoot` 只做 `ps, _ := fn["parameters"].(map[string]any); return ps != nil && ObjectRoot(ps)`。若 `parameters` 为 nil 或不是对象（例如 Codex 某些工具无参数/以 $ref 写在顶层或 `parameters` 是 null），直接返回 false，dirty 不置位，该工具原样发出；同时 `objectRootIn` 对已经是 `type:object` 但带 `anyOf` 的 schema 会继续删除 anyOf/oneOf 合并分支，却会删除原 `description`?（不删 description），但会丢弃非 props 的 branch 约束（如 `additionalProperties:false`、`patternProperties`），只保留 properties/required。
- 触发：工具 schema 的 parameters 为 null/缺省，或 schema 中含 anyOf/oneOf 且依赖 additionalProperties/描述性约束。
- 影响：缺 parameters 的 function 工具不会被修正（Grok 后端要求 object root 时报错）；anyOf/oneOf 合并后丢掉 additionalProperties/枚举约束，使模型可传参超出原 schema。
- 修复方向：对 parameters==nil 时合成 `{"type":"object","properties":{}}` 并 dirty；合并分支时保留其它关键字或在冲突时选择保守子集。

### 309. grokAgentMessage 在 content 为空数组/只有空文本时仍按原样返回，改为 message 时丢弃其它字段且未 clone parts

- 位置：`internal/provider/grok.go:323`、`internal/provider/grok.go:325`、`internal/provider/grok.go:327`
- 严重度：低 · 置信度：low
- 现象与证据：`content := parts` 然后若 header 非空 `content = append([]any{headerPart}, parts...)`，返回新 map 引用 `parts` 元素；当 `parts` 长度 >0 且没有 header 时 map 直接与输入共享切片内容（元素是 map 指针，后续 `grokShaped` 遍历 input 其它项时若修改会共享）。此外 output 的 `message` 会丢掉原 agent_message 上的 `author`/`recipient` 之外的字段，如 `id`/`status`（Responses 协议要求 item 有 id 吗，Grok 可能接受）。
- 触发：Codex 请求中的 agent_message 带有 `id` 字段或需要保留的其它字段，或同一 input 数组被复用。
- 影响：返回给 Grok 的 message 缺少 Codex 期望的 id，或共享切片被后续修改；若上游严格校验 item 字段可 422。
- 修复方向：构造新 map 时保留 id 等必要字段（或显式说明丢弃），content 显式 clones；对 header 为空的情况也可复用但先 `slices.Clone(parts)`。

### 310. ObjectRoot 对 anyOf/oneOf 的 common required 使用 `kept := common[:0]` 复用底层数组，且无分支时把非 object schema 强制变为 object

- 位置：`internal/provider/grok.go:470`、`internal/provider/grok.go:437`、`internal/provider/grok.go:497`
- 严重度：低 · 置信度：low
- 现象与证据：`kept := common[:0]` 在每个分支循环复用 common 底层数组（这里仅本地变量，风险小），更实质：`branches` 可能为空（所有分支被 `continue` 跳过，例如分支是 `{type:"string"}` 的 anyOf），随后仍执行 `ps["type"]="object"; ps["properties"]=props; delete anyOf/oneOf`，把一个纯字符串 union schema 变成了空 object schema，丢失原约束。
- 触发：工具参数 schema 的 anyOf/oneOf 所有分支都不是 object（如 `anyOf:[{type:"string"},{type:"number"}]`）或分支是 `$ref` 无法解析（grokRef 返回 nil）。
- 影响：松散化/错误化参数校验：原字符串 union 被改成 object，模型/后端校验行为改变；若全部分支 $ref 解析失败则 schema 退化为空 object，可能让模型输出错误 args。
- 修复方向：只有 branches 非空且确实合并了 object 分支时才改写；若分支均为非 object，保留原 `type`/union（或仅在 `type` 非 object 且无 union 时保守处理）。

### 311. importapps.go readCCSwitch / readAlma / CCSwitchSkillOrigin 的 rows.Next() 循环结束后不检查 rows.Err()，读取中途出错时静默返回截断条目

- 位置：`internal/provider/importapps.go:630-638`、`internal/provider/importapps.go:928-984`、`internal/provider/importapps.go:1038-1046`
- 严重度：低 · 置信度：medium
- 现象与证据：Both database readers loop `for rows.Next() { ... }` and return `out, nil` without checking `rows.Err()`; Scan errors are also `continue`d silently. A mid-stream sqlite error (busy/locked DB while the app writes, corrupt page, I/O error) truncates the import list and reports success, so the user believes the app has only N providers.
- 触发：Alma's chat_threads.db or CC Switch's cc-switch.db is being written by the app (busy) or has an I/O error partway through the providers query; the picker lists a truncated set with no error, and importing misses entries.
- 影响：Missing providers in the import picker with no error shown; users believe all were imported.
- 修复方向：After the loop check `if err := rows.Err(); err != nil { return nil, err }` and surface Scan errors instead of skipping.

### 312. RemoteMagpie/other 额度卡时区与 Settings Location 混用导致自定义月度重置窗口偏移

- 位置：`internal/provider/key_spend.go:127`、`internal/provider/key_spend.go:129`、`internal/provider/key_spend.go:139`
- 严重度：低 · 置信度：low
- 现象与证据：`monthlyWindow` 用 `local := now.In(loc)`，其中 `loc := settings.Shared().Location()`（或 Month.Zone），但结尾 `return start.In(home), reset.In(home)` 把结果转回 `home := now.Location()`。调用方 gateway/fallback.go 与 GUI 用 time.Now()（Local），所以返回的 time.Time 带 Local 位置；`local.Before(this)` 等以 loc 比较没问题，但返回的 start/reset 指向同一时刻，按 Location 显示会转回 home，等价于正确时刻。没有明显缺陷。
- 触发：用户为月度 spend cap 设置 zone 而本机时区不同。
- 影响：返回的绝对时间正确，但调用方用 home 时区展示；不算错误。
- 修复方向：无需。

### 313. withNewlyListed 对订阅账户：缺失 Released 的未选模型被判为 partial，阻断新增模型自动加入

- 位置：`internal/provider/models.go:2403-2450`
- 严重度：低 · 置信度：medium
- 现象与证据：订阅账户（Account != nil）且 PickedFrom == nil 时，用所选模型中最新的 `m.Released` 作 oldest 阈值：`isNew = func(m) { return m.Released > newest }`。对任一未被选中且 `Released == ""`（列表/目录未给发布日）的模型，`"" > newest` 为 false → 走 `if !isNew(m) { partial = true }`（line 2435-2436），于是 `if partial { added = groups }` 把本应加入的、发布日晚于 newest 的新模型全部丢掉（非远端 groups 为空）。同样若所选模型的 Released 全为空则 newest=="" 直接 return picks。
- 触发：订阅型 provider（Codex/Copilot 等）选中了部分模型（未存 PickedFrom），列表中有一个未选模型的 Released 为空，随后厂商新增了带 Released 的模型。
- 影响：厂商新发布的模型不会自动出现在该 provider 的 picks 中（与注释“a model released after it is the new one”相反），用户需手动勾选。
- 修复方向：把 `m.Released == ""` 的未选模型视作“已知即可”（不置 partial）或与 newest 比较时把空 Released 视为新；只有 `Released != "" && m.Released <= newest` 才算 partial。

### 314. listedAtZero / zeroPrice 忽略 CacheWrite1h 与阶梯价格，$0 但有 1h 缓存写价或分档价的模型被当成免费

- 位置：`internal/provider/models.go:2589-2594`、`internal/provider/models.go:2756-2767`、`internal/provider/models.go:2296-2301`、`internal/provider/models.go:2645-2664`
- 严重度：低 · 置信度：medium
- 现象与证据：listedAtZero 只查 `pr.Input == 0 && pr.Output == 0 && pr.CacheRead == 0 && pr.CacheWrite == 0`，完全不看 CacheWrite1h，也不看 Tiers；zeroPrice 顶层检查了 CacheWrite1h，但 Tiers 循环里只查 `t.Input/t.Output/t.CacheRead/t.CacheWrite`，漏掉 `t.CacheWrite1h`。因此基础价全 0 但 CacheWrite1h>0 或某一档价大于 0 的模型，会被 FreeModel/FreeModels（经 listedAtZero）与 PricedFree/ListsFree（经 zeroPrice）判为免费。
- 触发：某模型标价 Input/Output/CacheRead/CacheWrite 为 0，但 CacheWrite1h 非零或 Tiers 里高档非零（长上下文加价）。
- 影响：FreeExpiring/FreeCheapest 路由把它当作免费额度提前消耗（“免费优先”实际产生费用）；Pickers/编辑器打 FREE 标记误导用户。
- 修复方向：listedAtZero 复用 zeroPrice 的全字段判定（含 CacheWrite1h 与所有 Tiers）；zeroPrice 的 Tiers 循环补上 `t.CacheWrite1h != 0`。

### 315. plugin_accounts 的 PluginAccountUser 绕过 Logins() 的 account-discovery 判断与 held 缓存，读旧列表/在关闭发现时仍返回账号

- 位置：`internal/provider/plugin_accounts.go:442`、`internal/provider/plugin_accounts.go:443`、`internal/usage/plugin_outside.go:195`、`internal/usage/plugin_calls.go:21`
- 严重度：低 · 置信度：medium
- 现象与证据：`func PluginAccountUser(id, key string) string { for _, l := range readLogins() { if l.Agent == "plugin:"+id && l.Home == key { return l.User } } return "" }`。它直接走 readLogins（filememo 缓存），绕过 logins.go:1320 Logins() 中的 AccountDiscoveryOff 检查与 loginsNow 的插件账户标定；另一 magpie 进程（CLI）写入 logins.json 后，本进程缓存要等下次 filememo 检查才更新。
- 触发：usage/plugin_calls.go:21 与 plugin_outside.go:195 统计插件调用/外部记录时高频调用 PluginAccountUser，同时 CLI 或另一进程正在增删/重命名插件账号，或用户关闭了 Account Discovery。
- 影响：路由 trace 与请求日志的账号名显示为空或旧名（请求归属到错误账号/丢失归属），关闭账户发现时仍返回账号名。
- 修复方向：改用 `Logins("plugin:"+id)` 并按 `l.Home == key` 匹配，或加 loginsMu 读取并接受大小写差异。

### 316. withStreamedArgs 对 functionCallingConfig 含重复键的 JSON 计算 len(fc.Map()) 可能漏/多逗号，插入后 JSON 非法

- 位置：`internal/provider/plugins.go:922`、`internal/provider/plugins.go:926`、`internal/provider/plugins.go:930`
- 严重度：低 · 置信度：low
- 现象与证据：`field := "\"streamFunctionCallArguments\":true"; if len(fc.Map()) > 0 { field += "," }` 后插入到 `fc.Index+1`（`{` 之后）。`fc.Map()` 按 gjson 的解码规则统计键数而非原始成员数；对含重复键的对象（Go 侧/代理改写产生的如 `{"mode":"AUTO","mode":"ANY"}`）只计 1 个键仍>0（正常）；但对含仅重复空键、或 gjson 解码失败的嵌套值时 Map 可能返回空 map 却 fc.Raw 非空，导致漏写逗号把 `{"a":1"streamFunctionCallArguments":true}` 发出去。
- 触发：带 `toolConfig.functionCallingConfig` 的 Gemini 请求中该对象含有 gjson.Map() 不能正常解码的重复/异常键，且客户端开启了 streaming function call arguments。
- 影响：拼接出非法 JSON，上游返回 400 或请求被拒绝。
- 修复方向：不依赖 fc.Map() 是否为空：检查 `fc.Raw` 去空白后是否等于 `{}` 再决定是否加逗号。

### 317. pluginsOff 对 -plugin 后缀 ID 同时输出去后缀别名，可能误关插件内其它正常 provider 的模型刷新

- 位置：`internal/provider/plugins.go:1364`、`internal/provider/plugins.go:1365`、`internal/plugin/host.js:3262`
- 严重度：低 · 置信度：low
- 现象与证据：`for _, id := range []string{p.ID, strings.TrimSuffix(p.ID, "-plugin")} { if id != "" && PluginID(id) == p.ID && !slices.Contains(out, id) { out = append(out, id) } }`。host.js 的 quietOf 用 `off?.includes?.(id)` 按插件自己 provider id 精确匹配。当某插件自身有名为 `foo-plugin` 的 provider，用户只关掉 `foo-plugin` 时，若 `id="foo"` 满足 `PluginID("foo")=="foo-plugin"`（foo 是预设/accountIDs/自定义 id），out 会同时加入 `foo`，把同一插件里另一个叫 `foo` 的 provider 也静音（不再问其 models hook）。
- 触发：同一插件暴露 `foo` 与 `foo-plugin` 两个 provider，用户仅关闭 `foo-plugin`。
- 影响：未关闭的 `foo` provider 从此不再刷新模型列表，停留在旧模型集合，用户无法获取新模型/变更。
- 修复方向：只加入 `p.ID`，不要盲目加入去后缀别名；若需兼容内置 id 映射，用插件实际 provider 列表核对映射是否一一对应。

### 318. pluginsignin_paste.go readQueryPorts / openPastedCallback 只识别 http 回调地址，https loopback 的 redirect_uri（及用户粘贴的 https 地址）无法完成粘贴回调

- 位置：`internal/provider/pluginsignin_paste.go:70-91`、`internal/provider/pluginsignin_paste.go:109-120`
- 严重度：低 · 置信度：low
- 现象与证据：`if err == nil && r.Scheme == "http" && isLoopback(r.Hostname()) { ... add(p) }` — only http URLs count as callback targets, and openPastedCallback rejects any pasted address whose Scheme != "http" (`if err != nil \|\| u.Scheme != "http" \|\| u.Host == ""`). A plugin advertising an https loopback redirect_uri (or a user pasting the https form the browser ended on) gets 'this sign-in can't be finished from a pasted address' / 'paste the whole address ... starting with http://'.
- 触发：A plugin's sign-in page returns redirect_uri https://localhost:PORT/cb, or the user copies the https-bound callback; PluginPastesCallback returns false and PastePluginCallback errors.
- 影响：Paste-callback sign-in for remote/Docker users fails even though the plugin is listening on that loopback port.
- 修复方向：Accept https loopback addresses in readQueryPorts (collect the port) and in openPastedCallback (dial the loopback plugin on plain http for that port, or accept https if the plugin serves TLS).

### 319. Provider.order MirrorOrder/PutBackOrder 与 Provider 副本排序，顺序镜像时不校验 kept 与空 order 的边界

- 位置：`internal/provider/provider_order.go:111`、`internal/provider/provider_order.go:134`、`internal/provider/provider_order.go:147`
- 严重度：低 · 置信度：low
- 现象与证据：MirrorOrder 在遍历 f.Order 时对 kept 项 `slices.Insert(out, at, id)`，若 f.Order 只有一个 kept 项且 out 为空则 at=0 插入正确；但若 order（来自对端）包含该 kept 项，已 seen 跳过并把 at 更新到其后；若对端 order 项都不在 f.Order 则 at 留在 0，kept 项被插入 out[0]（符合 `or first`）。未发现明确 bug；但 kept 项未出现在 f.Order 时无法保留原位置，可能被放到 out[0] 之前（文档说 'after the one before it here, or first'，符合）。
- 触发：Sync 镜像 order，本机有 OnThisDevice provider 且对端列表未包含它。
- 影响：行为符合注释设计。
- 修复方向：无需。

### 320. UpdateRemotes 用 settings.LoadChecked 报错直接 return，不提示远程更新（符合设计），但 goroutine 捕获 p 循环变量在 Go 1.26 下安全

- 位置：`internal/provider/remote_update.go:160`、`internal/provider/remote_update.go:175`
- 严重度：低 · 置信度：medium
- 现象与证据：settings.LoadChecked 读取失败时静默 return，不记录日志；用户无法知道远端更新因 settings.json 不可读而被跳过。Go 1.26 的 per-loop 变量使 go func() { ... p ... } 安全。
- 触发：settings.json 不可读或损坏时 KeepRemotesUpdated 调用 UpdateRemotes。
- 影响：远程 magpie 长期不更新且本地无日志/提示说明原因，排障困难。
- 修复方向：err != nil 时 log 出 settings读取失败原因（非仅 return），或区分 NoAutoUpdate 与 read error。

### 321. heard 回读项写入 all 时未记入 c.seen，随后首次真实读数漏掉续期/eased/credits 通知

- 位置：`internal/provider/routing.go:1342-1355`、`internal/provider/routing.go:1325-1340`、`internal/provider/routing.go:1367-1380`
- 严重度：低 · 置信度：medium
- 现象与证据：对只剩 c.heard 记录（从未读到、由回复头得知）的账户，readAllowances 把 `all[h.user] = h.a` 直接加入结果图，但没有像正常读数那样在同一次/下一次读取时设置 `c.seen[key] = reading{a, now}`。下一次真正读到该账户时 `if was, ok := c.seen[key]; ok { … renewed/eased/restarts/credits … }` 找不到旧读数，于是这次转换（从 heard 到实读）不会触发 tellRenewed/tellEased/tellStarted/tellCredits：例如只从回复头得知的账户其实已经续期或买了 credits，钩子不被通知。
- 触发：Codex 等账户无可用读数（读取失败/被 held）只能从响应头 NoteCodexLimits 得到配额，随后一次 Allowances 成功读到该账户。
- 影响：下挂的 OnRenewed/OnEased/OnStarted 钩子漏通知一次（如等待续期的模型/请求不提前恢复、credits 购买事件漏报）。
- 修复方向：在 1353 写入 all 的同时 `c.seen[key] = reading{h.a, now}`（或在下一次读数发现来自 heard 时补一次比较），记录 heard 的来源与时间供 renewedFrom 判断。

### 322. dueSignIns 的 Usable 时间戳在 gone 时被清空，账号反复可用→gone 时永远不收敛到 settle，后续真实失效不再提示

- 位置：`internal/provider/signin_alert.go:279-292`
- 严重度：低 · 置信度：medium
- 现象与证据：`case s.Gone && m.Usable != nil: m.Usable = nil // gone again before it settled: the same sign-out`；`case !s.Gone && told && m.Usable == nil: m.Usable = &now`；`case !s.Gone && told && now.Sub(*m.Usable) >= signInSettles: delete(marks, gone)`。账号 gone 后出现一次 usable（设置 Usable=now），若在 30 分钟（signInSettles）内再次 gone，代码把 Usable 清空（281-282 行），下次 usable 又从 now 开始计时；只要 gone 间隔 < 30 分钟，标记永不清除，后续真实的 sign-out 不再 alert。
- 触发：账号每隔 <30 分钟出现一次 usable 读数（例如刷新偶尔成功/状态抖动），每次都被当作 settled 前的一次可用并重置 Usable，标记永不 delete。
- 影响：用户收不到后续真实的 sign-in 失效通知。
- 修复方向：gone 再次出现时保留 m.Usable 的原时间戳（不要置 nil），或在连续 usable 达到 signInSettles 时直接删除标记；不要在 gone 时清空 Usable。

### 323. chatgptUntil 在首个 token 解析失败或时间已过期时直接返回 nil，不再检查后续 token（access token 可能持有更新的有效期）

- 位置：`internal/provider/subscription_usage.go:1469-1482`、`internal/provider/chatgpt_api.go:125`
- 严重度：低 · 置信度：medium
- 现象与证据：`for _, tok := range tokens { s := claimString(...); if s == "" { continue }; t, err := time.Parse(time.RFC3339, s); if err != nil \|\| !t.After(now) { return nil }; return &t }`. Tokens are passed id_token then access_token (Codex: a.Tokens.IDToken; SIWC: c.IDToken, c.Access). If the first token's claim is malformed (err != nil) or names a time in the past, the function returns nil immediately instead of trying the next token. A stale id_token whose claim says the plan ended (or a bad date) hides a valid current claim in the refreshed access token.
- 触发：A Codex/ChatGPT API account whose id_token holds an old chatgpt_subscription_active_until (or a malformed date) while the access token holds a current one; the card loses its 'paid until' date until the next refresh writes a new id_token.
- 影响：The subscription card loses the paid-until date even though a valid claim exists in the other token.
- 修复方向：On parse error or past time, continue to the next token; return nil only when no token names a valid future time.

## 资源与泄漏

### 324. artifactUpload 在读完整个 20 MiB 请求体后才检查每分钟 60 次的上传限流，超限上传仍先消耗内存与带宽

- 位置：`internal/gateway/artifacts_assets.go:67`、`internal/gateway/artifacts_assets.go:69`、`internal/gateway/artifacts_assets.go:74`、`internal/gateway/artifacts_assets.go:83`、`internal/gateway/artifacts_assets.go:87`、`internal/artifact/assets.go:39`
- 严重度：中 · 置信度：high
- 现象与证据：artifactUpload（67-94）先在第 74 行 `body, err := io.ReadAll(io.LimitReader(r.Body, artifact.MaxAsset+1))` 把最大 20 MiB（artifact.MaxAsset = 20<<20，assets.go:39）的 body 全部读入并检查大小，直到第 83 行才 `if !artifactUploads.allow(a.ID)` 判断每分钟 60 次限流。超限的恶意/异常页面上传即使会被 429 拒绝，也已经先让网关读取/分配至多 20 MiB 内存并占用带宽；连续 60+ 次/分钟的上传攻击每次都能消耗 20 MiB 读取成本。同类顺序也见于 artifactDictation（读 8 MiB 后在 94 行限流）与 artifactSample（读 48 MiB body 并在 539 行校验 8 张图后在 583 行限流）。
- 触发：artifact 页面在 1 分钟内发起超过 60 次 POST <page>/_api/upload，每次约 20 MiB 的 body；或机器人持续重放。
- 影响：超限请求仍先被完整读入内存（最多 20 MiB/次），限流开始拒绝时资源已被消耗；大量超限上传可造成内存/带宽放大，削弱限流保护效果。
- 修复方向：把限流检查移到读取 body 之前（在 artifactAPIOpen 成功后、io.ReadAll 前先 artifactUploads.allow(a.ID)），并可先检查 Content-Length 上限；同法调整 dictation/sample 的限流顺序。

### 325. launch 失败时 run.timer 未停止、segment 未关闭，run 被 pin 住 30 分钟

- 位置：`internal/gateway/claude_subscription.go:1581`、`internal/gateway/claude_subscription.go:1583`、`internal/gateway/claude_subscription.go:1595`、`internal/gateway/claude_subscription.go:1598`、`internal/gateway/claude_subscription.go:1600`
- 严重度：中 · 置信度：medium
- 现象与证据：1581 先 `run.timer = time.AfterFunc(runTimeout, ...)` 并 attach() 了 segment；launch() 返回错误时 1598-1601 只关管道并 `b.removeRun(run)`，没有 run.timer.Stop()、也没有 run.finish()/closeSegment；run.closed 仍为 false，timer 会存活 30 分钟（runTimeout），到点才 abort→finish 关闭 segment。
- 触发：Claude Code 子进程启动失败（可执行文件/权限/参数问题，proc.StartTree 返回 err）时走到该错误分支。
- 影响：每次启动失败泄漏一个 30 分钟定时器和一条未关闭的 segment channel 及 run 结构；重复失败可大量累积；若后续有 emit 到该 segment 还会阻塞（无读者）。
- 修复方向：错误分支里 `run.timer.Stop()` 并调用 run.finish()（或 abort），确保 timer 停止、segment 关闭、run.closed 置位后再 removeRun。

### 326. mcpCall 对重复 ToolCallID 直接覆盖 pending waiter，旧的 HTTP 回调协程卡死且结果只给最后等待者

- 位置：`internal/gateway/claude_subscription.go:8174`、`internal/gateway/claude_subscription.go:8182`、`internal/gateway/claude_subscription.go:8186`、`internal/gateway/claude_subscription.go:8197`
- 严重度：中 · 置信度：medium
- 现象与证据：每个 tools/call 新建 buffered waiter 并 `run.pending[call.ToolCallID] = waiter`（8182），不以已有条目判断重复；若同一 tool_call_id 被 MCP helper 重发（如网络重试/客户端重放），旧 waiter 从 map 中被覆盖，旧 HTTP handler 永远阻塞在 `select { case result, ok := <-waiter ...`（8197），而在 b.calls 也覆盖后继续回答只会送到新 waiter。
- 触发：MCP helper 对同一 claudecode/toolUseId 的 tools/call 重试（或两个进程/两次请求共用同一 id）时。
- 影响：旧回调 handler 协程永久泄漏（直到客户端断开其请求上下文），占用连接与 goroutine；结果只回给其中一个 waiter，另一个调用方拿不到结果或超时。
- 修复方向：在加锁下检测 run.pending 已有同 id 时先应答/关闭旧 waiter（或返回错误/复用同一 waiter 一起广播），并在 b.calls 覆盖前后保持一致。

### 327. codexLists 缓存 key 含 Authorization 明文，map 无过期清理与容量上限，长期进程内存持续增长

- 位置：`internal/gateway/codex_backend.go:2747`、`internal/gateway/codex_backend.go:2767`、`internal/gateway/codex_backend.go:2782`、`internal/gateway/codex_backend.go:2824`、`internal/gateway/codex_backend.go:2854`
- 严重度：中 · 置信度：high
- 现象与证据：codexListKey 返回 `provider.CodexBase + "\x00" + (chatgpt-account-id 或 Authorization 原文) + "\x00" + RawQuery`（2767-2773）。codexBackendList 对任何新 key 无条件 `codexLists.at[key] = e`（2782-2787），map 没有 TTL、没有大小上限；askCodexList 成功时存入最多 16 MiB 的响应体（2854、2824）。令牌刷新、切账号或不同 client_version/raw query 会不断建出新条目，旧条目永不回收。
- 触发：网关长期运行，Codex 的 ChatGPT OAuth token 多次刷新，或存在不同 client_version/raw query 的请求。
- 影响：内存随登录/版本组合线性增长（每项最高 16 MiB + 明文 Bearer token 作 map key），长期进程内存泄漏并让凭证留在常驻内存。
- 修复方向：key 改为账号 ID 或 token 哈希与 query 的组合；给 codexLists.at 增加 TTL（按 codexListFor 的倍数）与最大条目数，过期时删除 body；不要把 Authorization 原文存进 map key。

### 328. fitAll 的 fitBudget 只按像素估算，triangleResize 额外分配 float32 中间图与 RGBA 目标，实际峰值约为预算 2-3 倍

- 位置：`internal/gateway/codex_images.go:197`、`internal/gateway/codex_images.go:357`、`internal/gateway/codex_images.go:582`、`internal/gateway/codex_images.go:599`
- 严重度：中 · 置信度：medium
- 现象与证据：fitBudget=512<<20 限制一批并发重编码的图片内存；fitHolds 用 imageHolds（pixels×bytesPerPixel + 编码长度）估算。codexImageRefit 实际同时持有：解码源图（RGBA64/NRGBA64 可达 8B/px）、triangleResize 的 `mid := make([]float32, w*sh*4)`（16B/px）与 `dst := image.NewRGBA`（4B/px），峰值远高于 imageHolds 的估算；fitBatch 默认并发 fitWorkers=4。
- 触发：请求包含多张接近 2048px/2500 patches（或 detail=original 6000px）的 16-bit/RGBA PNG 截图并触发 fitBatch 重采样。
- 影响：实际堆峰值可超过 1GB，多会话并发处理截图时系统可能 OOM-kill（与 fitBudget 的设计目的相反）。
- 修复方向：triangleResize 改为按行/分块降采样避免整幅 float32 mid 分配，或在 imageHolds 中计入 mid/dst 的 16B+/px 开销再与 fitBudget 比较（或降低 fitBudget）。

### 329. history.counts 从不删除已移除或已压缩改名日文件的条目，进程生命周期内以每日 starts 切片持续增长内存

- 位置：`internal/gateway/history.go:458`、`internal/gateway/history.go:446`、`internal/gateway/history.go:198`
- 严重度：中 · 置信度：high
- 现象与证据：History() stores each day file tally in the package map history.counts[d.path] (line 496), including the `starts []int64` offset table for plain .jsonl files (one int64 per route line, history.go:133). pruneHistory() removes old day files, and gzipFile() renames path to path+".gz", but no code ever deletes the old keys from history.counts (grep shows only reads/writes at 450/458/496 and one test reset).
- 触发：A busy magpie writing hundreds of MB / millions of route lines per day; after 30 days (historyDays), or after each day is gzipped/renamed, deleted paths and their starts slices stay in memory for the process lifetime.
- 影响：Unbounded heap growth over weeks (8 bytes per line per day ever written, e.g. 1-2M lines/day -> tens of MB/day accumulated), GC pressure, eventual OOM on a long-running gateway.
- 修复方向：Delete history.counts[path] when pruneHistory removes a file and when gzipFile renames path to .gz; also drop keys not present in historyFiles() during History().

### 330. hub_ask 的 hubMet 容量满时用 map 随机迭代删除任意会话，活跃会话的能力声明可被新 initialize 洪水逐出

- 位置：`internal/gateway/hub_ask.go:86`、`internal/gateway/hub_ask.go:91`、`internal/gateway/hub_ask.go:94`、`internal/gateway/hub_ask.go:96`、`internal/gateway/hub_ask.go:97`、`internal/gateway/hub_ask.go:102`
- 严重度：中 · 置信度：medium
- 现象与证据：hubMet 在 `_, had := hubAsks.m[k]; !had && len(hubAsks.m) >= hubLevelsMost` 时 `for old := range hubAsks.m { delete(hubAsks.m, old); break }`（96-100）。Go map 遍历顺序随机，逐出的是任意会话而非最旧。key 为 `agent\x00sid`（Mcp-Session-Id），每个新 initialize 会话写一条；一个会话若被逐出，hubDeclared 返回 false，hubAnswers 变 false，hubAsker 对 elicit 返回错误 “the agent didn't say at initialize that it answers it”。本机任意 agent 或持 gateway key 的远端反复 initialize（每会话新 Mcp-Session-Id）超过 4096 次即可把运行中会话的条目逐出。hub_notes.go 的 hubSetLevel 有同样模式（86-91）。
- 触发：某 agent 运行需要 elicitation 的 MCP 长任务期间，另一进程用不同 Mcp-Session-Id 连续 POST /mcp/magpie/hub 的 initialize 超过 4096 次。
- 影响：活跃会话的 elicitation 能力被静默逐出，MCP 服务器的 elicit 请求被拒或走错分支，长任务卡住/失败；日志级别映射同样可被逐出。
- 修复方向：为 hubAsks/hubLevels 使用带时间戳的 LRU（或 TTL），容量满时只淘汰最旧/已过期条目，并避免 Go map 随机删；被逐出的会话应能重新声明或默认保留其声明直到会话结束。

### 331. bareErrorReader 对以 { 开头但尚无换行的行无限期持有并按 2 倍扩容，bareLimit 对 b.in 不生效

- 位置：`internal/gateway/sse_bare.go:88`、`internal/gateway/sse_bare.go:178`、`internal/gateway/sse_bare.go:27`
- 严重度：中 · 置信度：medium
- 现象与证据：judge() holds any unterminated line whose first non-space byte is "{" or "[" (mayBeBare) in b.in until a newline or EOF arrives (`default: return // held until it ends`, line 185). Read() then grows b.buf with `make([]byte, max(2*len(b.buf), len(b.in)+bareRead))` each time the buffer fills. bareLimit (1 MiB) is only checked in settle() for b.bare after a line has ended and json.Valid failed, so it never bounds the in-progress line in b.in.
- 触发：An upstream or relay streams a single line starting with "{" that never gets a newline for a long time (e.g. a huge one-line JSON error/object of hundreds of MB) — every relayed SSE stream passes through bareErrors in readSSEAlive.
- 影响：Memory grows to twice the line length before EOF; a very large response line can OOM the gateway or cause heavy GC.
- 修复方向：Apply bareLimit to b.in too: when b.bare==nil and len(b.in) > bareLimit with no newline, pass it through (set b.mid=true / b.pass(b.in)) as judge already does for non-mayBeBare lines.

### 332. startCopilotSignIn 轮询没有总超时上限：authorization_pending/slow_down 分支不计数也不检查过期，goroutine 会跑到外部超时或更久

- 位置：`internal/provider/copilot_signin.go:89-166`
- 严重度：中 · 置信度：medium
- 现象与证据：misses 只在 err != nil（网络错误/非 200/JSON 失败）时递增（111-119 行）；authorization_pending 与 slow_down 直接 continue，不检查 dc.ExpiresIn 或任何总时长。轮询 goroutine 用 ctx（来自 s.via(context.Background())，只能由 s.stop() 取消），持续发送设备码轮询直到外部 signInTimeout（StartSignInWith 的 goroutine）触发；slow_down 每次还 interval += 5s 无上限增长。
- 触发：用户打开 Copilot 设备登录页后不输入 user_code；GitHub 在设备码过期前一直返回 authorization_pending（或连续 slow_down）。
- 影响：后台持续轮询 GitHub 数分钟（或若 flow 未由 StartSignInWith 包装超时则 goroutine 泄漏）；slow_down 可使 interval 增长到很大，之后的轮询迟到。
- 修复方向：按 dc.ExpiresIn 计算并检查总截止时间（或使用独立 ctx 超时）在所有分支统一退出；为 slow_down 的总等待设上限，并在超时时 finish failed。

### 333. readAllowances 对关闭账户发现/已停用的 agent 把 c.at 存成零时间，每次 Allowances 调用都会再起一个后台读 goroutine

- 位置：`internal/provider/routing.go:1257-1268`、`internal/provider/routing.go:1362`、`internal/provider/login_usage.go:240-244`、`internal/gateway/routing.go:3710-3715`
- 严重度：中 · 置信度：medium
- 现象与证据：readAllowances 用 `done == nil && time.Since(c.at[agent]) > time.Minute` 判断是否该后台读。而 loginUsageAt→loginUsageOf 在 `settings.AccountDiscoveryOff() \|\| leftAlone(agent)`（账户发现关闭，或 agent 对应 provider 被 Off/Hidden）时直接 `return nil, time.Time{}, nil`（login_usage.go:242-244）。readAllowances 把 `at := readAt`（零值）写进 `c.at[agent] = at`（routing.go:1362），于是 time.Since(zero) 恒大于一分钟；之后每次 Allowances(agent) 都重新起一个 goRead goroutine，读完仍是零时间。
- 触发：用户关闭账户发现（Settings › Privacy / `magpie accounts discovery off`），或把 Codex/Claude 等订阅 provider 设为 Off，但仍有路由组/网关请求在称重账户（gateway/routing.go:3713 每个请求调用 allowances(ag)）。
- 影响：每个请求新增一次后台 goroutine 与 usedCache 加锁/清理，形成无谓的 goroutine 与 CPU 抖动；ReadUsageNow 还会因 at 为零而重试 3 轮。
- 修复方向：early-return 路径也记录“刚尝试过”的时间（如 loginUsageOf 返回 asked 而非零值，或 readAllowances 在 `readAt.IsZero()` 时把 at 设为 time.Now() 并只在错误时保留 lastAllowances），使一分钟节流生效。

### 334. askClassifierIn 并发跑 intent 与 effort 两次分类；若意图调用失败而 effort 成功，仍整体返回错误并丢弃 effort，符合设计但 effort 调用被白花

- 位置：`internal/gateway/classify.go:833`、`internal/gateway/classify.go:855`、`internal/gateway/classify.go:858`
- 严重度：低 · 置信度：medium
- 现象与证据：Both goroutines run regardless; if ierr != nil it returns verdict{} and drops v.Effort even though eerr==nil (line 855-857). The effort call is billed and its result thrown away. It's arguably intentional ('intent failed → verdict none'), but the wasted call on every intent failure (e.g. a classifier that answers 0/fails intent) could be avoided; impact is cost. Also the two calls share `wait` each starting their own context.WithTimeout(wait) — both run concurrently so total wait is wait, ok.
- 触发：Classifier that fails the intent question (e.g. model answers non-number => answerError) but answers effort: the effort tokens are paid then discarded; the next turn asks again.
- 影响：Double classifier spend on intent failures; no functional loss.
- 修复方向：Ask intent first, then effort only when intent succeeded (or keep effort result and only suppress intent).

### 335. b.untrusted 只增不删：每个被拒信任的“账号目录+工作目录”组合常驻内存

- 位置：`internal/gateway/claude_subscription.go:107`、`internal/gateway/claude_subscription.go:137`、`internal/gateway/claude_subscription.go:1138`
- 严重度：低 · 置信度：medium
- 现象与证据：startTrusted 对每个 tuiUntrusted 做 `b.untrusted.Store(untrusted.key, time.Now())`（1138），key 是 configDir+"\x00"+work 的任意组合；passedOver 只读 `time.Since(at) < untrustedFor`（137-139），过期条目不删除，也无上限/清理。
- 触发：长期运行的网关被不同客户端/目录反复使用，用户未在 Claude Code 里信任这些目录（或交互模式反复报 untrusted）。
- 影响：sync.Map 条目随不同 (configDir, dir) 组合单调增长，永不释放（每条含目录字符串），长期运行内存泄漏。
- 修复方向：使用带上限的有序 LRU/带过期重建的 map（在 passedOver/写入时顺手清理过期项或超限淘汰最旧）。

### 336. nameCache.of 超 256 地址时 clear 整表，已学到的名字全丢并留下失去映射的旧 goroutine

- 位置：`internal/gateway/client_name.go:105-109`、`internal/gateway/client_name.go:117-125`
- 严重度：低 · 置信度：medium
- 现象与证据：if len(c.m) >= c.max { clear(c.m) } 然后插入新条目：第 257 个不同地址到来时整表清空（c.max=256），之前所有已学到的名字（以及正在解析中的 nameEntry 指针）全部丢失；旧 goroutine 完成后写回的是已不在 map 中的 e，随后新地址又触发新的全量 DNS/mDNS 解析（3s 超时）。
- 触发：局域网/集群中超过 256 个不同内网地址调用网关（或经代理带 X-Forwarded-For 的内网地址），或地址轮换。
- 影响：每次超限整表清空，所有已解析的名字失效并引发新一轮 DNS 查询风暴，每次 lookup 最长阻塞 3s。
- 修复方向：改为淘汰最旧/最少使用条目（LRU）而不是 clear 整表，并把 c.max 提高或与 RTT 结合；清表时先删除旧条目的外观。

### 337. mdnsName 收到不匹配的 UDP 应答后继续阻塞读直到 ctx 超时，无读次数上限

- 位置：`internal/gateway/client_name.go:186`、`internal/gateway/client_name.go:189`
- 严重度：低 · 置信度：medium
- 现象与证据：for { n, err := conn.Read(buf); if err != nil { return "" }; if name := ptrAnswer(buf[:n], id, q); name != "" { return name } }：对端先回一个不含目标 PTR 的包（或无关 mDNS 应答）就继续等，直到 3s ctx 超时；没有读取包数/字节上限。
- 触发：局域网主机在 3s 窗口内先返回一个不含该 PTR 的 UDP 包，或对端应答被分片。
- 影响：名称解析被拖到超时（最多 3s），miss 后 10 分钟才重试。
- 修复方向：限制读取包数与总字节，收到不含目标 PTR 的应答立即重发或返回，避免拖满超时。

### 338. codexDeltaIgnored 的记录只在有 new deltaIgnored 事件时才清理过期键，codexNoDelta 长期残留

- 位置：`internal/gateway/codex_socket.go:119`、`internal/gateway/codex_socket.go:124`、`internal/gateway/codex_socket.go:136`
- 严重度：低 · 置信度：medium
- 现象与证据：codexDeltaIgnored 在写入前扫描并删除过期的 codexNoDelta 键（119-123），但若之后没有任何 deltaIgnored 事件，这些过期键只有在 codexDeltaLapsed 被同 key 命中时才惰性删除（136-139）；键来自 codexKeepKeyOf 的 hash，随 host/signin/会话增长。codexTooBig、codexShun 的过期键同理只在对应函数命中时删除（150-159、175-184）。
- 触发：大量 relay 会话在 codexDeltaCool 内命中过 codexDeltaIgnored 后不再活跃，且此后没有新的 delta-ignored/shun 事件。
- 影响：codexNoDelta/codexTooBig/codexShun map 中残留过期条目，长期进程内存缓慢增长（直到下次事件或重启）。
- 修复方向：在 overSocket 入口或周期性维护里扫描清理三个 map 的过期项；或在 map 超过阈值时统一清理。

### 339. codexSocketBody.Close 在 done 之前关闭 socket 时没从 codexKeepPool 移除，若 k 已在池中可留下关闭的 socket

- 位置：`internal/gateway/codex_socket.go:1005`、`internal/gateway/codex_socket.go:957`、`internal/gateway/codex_socket.go:969`
- 严重度：低 · 置信度：medium
- 现象与证据：Close 只在 `!b.done` 时 `b.k.close()`；若 k 在并发中被放进 codexKeepPool（response.completed 的 codexKeepPut 是唯一 Put 路径），而 Close 在 done 前关掉 k，不会 codexKeepDrop(k)，池中留下指向已关闭 socket 的条目，下一轮 codexKeepTake 会拿到死 socket 并触发一次不必要的 fallback。
- 触发：客户端在 response.completed 之前断开而 Close 执行；或未来在完成之前就把 k 放入池中。
- 影响：当前由于仅 completed 路径 Put 风险较低；但 Codex 中途取消/重连后若同 key 仍有一段时间，下一次 turn 拿到已关闭 socket 而不是新开，造成一次失败重试( errCodexSocketAgain)。
- 修复方向：Close 里在 b.k != nil 时先 codexKeepDrop(b.k) 再 b.k.close()（幂等），确保任何关闭路径都先从池中移除。

### 340. copilotOpaqueTap 达 8MiB 后永久停读整段，丢失大回复的 reasoning_opaque 且无日志

- 位置：`internal/gateway/copilot_opaque.go:278`
- 严重度：低 · 置信度：medium
- 现象与证据：if len(t.buf) > opaqueWholeMost { t.done, t.buf = true, nil }：整包缓冲超 8MiB 就置 done，即使后续读到 EOF 也不再保存 reasoning_opaque；对所有 >8MiB 的 Copilot 非流式回复静默丢弃且无日志。
- 触发：Copilot Chat 非流式回复超过 8MiB（长工具调用/长上下文）。
- 影响：该次回复的 reasoning_opaque 不落盘，下一轮工具调用看不到此前推理。
- 修复方向：用流式 JSON 提取器边读边取 reasoning_opaque/tool_calls id，而不是到达阈值后整段放弃；至少记录降级日志。

### 341. restingUntil 的 `m`/`note` 只在少数路径删除，`restOf` 读过期不清理，长期运行下 map 随历史 restKey 无界增长

- 位置：`internal/gateway/fallback.go:2068-2091`、`internal/gateway/fallback.go:2106-2116`、`internal/gateway/fallback.go:2188-2200`
- 严重度：低 · 置信度：medium
- 现象与证据：`restingUntil = struct{ m, note, lifted, renewAsked, askedResting, slowAsks }`；`restOf(id)` 只 `if !time.Now().Before(until) { return Rest{}, false }` 而不 delete，`m`/`note` 的清理分散在 routing.go 多处（restReset/Unrest/askOnRenewal 等）并非常规过期触发。`rest_store.go` 会持久化，但对已删除 provider/重命名/移除模型留下的条目没有淘汰。`askOnRenewalLocked` 的 `renewAsked` 清理在每次调用时遍历，但若没有新 rest 发生也永不清理；`askedResting` 仅在 `noteAskedResting` 写入时按 `handOnEvery` 清理，`slowAsks` 只在 `letSlowAsk` 删除。
- 触发：长期运行、频繁增删/重命名 provider key 或模型（生成大量不同 `restID`/`restKey`），以及多模型 slow-start rest。
- 影响：`restingUntil.m/note` 与 `askedResting`/`renewAsked` 内存占用随历史 key 单调增长；`restOf` 每次加锁遍历无容量上限。属于长期内存泄漏（低危）。
- 修复方向：在 `restOf` 发现过期时（在锁内）顺手 `delete` 该 id（或周期性 prune），并给 `renewAsked`/`askedResting` 加容量上限 + 时间淘汰。

### 342. failedLog.last map 达到 256 时只清理过期的，若全未过期仍继续写入导致无界增长

- 位置：`internal/gateway/gateway.go:997-1009`
- 严重度：低 · 置信度：high
- 现象与证据：failedLog.last 在 `len(failedLog.last) >= 256` 时遍历删除 `now.Sub(v.at) >= v.every` 的条目；若 256 条全是 key 各自不同的失败且都在 1 分钟/1 小时内再次出现（例如大量用户/模型/错误文本组合），删除后可能仍无空位，随后 1009 行 `failedLog.last[key] = failedSeen{...}` 仍然新增。**没有在清理失败后拒绝新增或按最旧驱逐**，因此上限只是名义上的；任意模型/用户错误文本组合可把这个全局 map 顶到任意大（是 key 的 `Agent\|Provider\|Model\|Status\|said` 拼接，`said` 截断300字符）。
- 触发：网关被多个不同模型/错误文本的请求触发失败（攻击者可用不同 model 名制造无限不同 key），在一分钟内每条都超过 256 后每次都新增，map 无限增长。
- 影响：长时间运行内存持续增长；每个条目最多 ~300 字节错误串，可被滥用。
- 修复方向：清理后仍达到上限时按最旧驱逐一条（或直接不记/整表重置），用 LRU/固定容量的结构替代 map 遍历。

### 343. quotaCardsRefresh 的 remoteRefreshes map 无界且不清理，长跑进程下持续增长

- 位置：`internal/gateway/gateway.go:1788-1791`、`internal/gateway/gateway.go:1823-1829`
- 严重度：低 · 置信度：high
- 现象与证据：remoteRefreshes 是包级 `map[string]time.Time`，key 为 `id + "\|" + strings.ToLower(user)`（1823 行），由请求 query 的 ?provider=&user= 直接决定；本机或共享网关 key 调用 quotaCardsRefresh 即可插入任意 key，且只在 1825/1827 写、从无过期清理或容量上限（对比 lan_reach.go 有 256 clear 和 speed.go speedMost 4096）。
- 触发：有权限访问 /v1/magpie/quotas/refresh（本机或共享 key）的程序循环传入不同的 provider/user 组合，map 永久增长。
- 影响：内存持续增长（每条 ~几十字节+字符串），长跑服务器或恶意调用可造成泄漏。
- 修复方向：设置上限（如 512 条，满时清空过期或整表），在写前按 remoteRefreshGap 清理久未使用的条目。

### 344. countOn 循环内 defer res.Body.Close() 叠加在 for 中，多候选 token 计数时前序响应体直到函数返回才关闭

- 位置：`internal/gateway/gateway.go:3115-3160`
- 严重度：低 · 置信度：low
- 现象与证据：countOn 在 for i, c := range counts 循环里发送上游 count_tokens（3124 forward）；成功路径 3155 `defer res.Body.Close()` 后 3159 io.Copy 读完即 return。但若前面某轮 res.StatusCode>=400，代码 3140 `res.Body.Close()` 已显式关；仅成功轮有 defer 且在 return 前执行—单看正常。但注意 3128 err != nil 分支 continue 前若 res 非 nil（forward err==nil&&status>=400 由 3138 处理关；若 err!=nil 同时 res 非 nil 的 transport 返回值未关）。更关键：defer 写在 for 内不会立即执行，若未来出现 3155 之后不 return 的路径将累积；当前直接 return。实际泄漏点在 3208: forward 返回 res 且 err==nil 但 3141 unsupportedCount break 后再 3162 writeJSON(200, estimate) 返回，res.Body 已于 3140 关闭（是）。检查 3138 的 `if res.StatusCode >= 400 { b,...; res.Body.Close()` 有关闭。然而 err != nil 且 res != nil（Go http.Client 可在重定向失败等同时返回非 nil res + err）在 3128-3136 路径未 Close，属泄漏。
- 触发：provider 返回重定向错误等导致 forward 返回 res!=nil 且 err!=nil（如 CheckRedirect 拦截 KeepsCredentials 拒绝跨域跳转），countOn 3128 进入 err!=nil 分支直接 continue/写错返回，res.Body 未关闭。
- 影响：连接槽位与响应体未释放，重复 count_tokens 请求下连接池耗尽/goroutine 泄漏。
- 修复方向：在 forward 返回后立即对 res!=nil 统一 defer 或显式 Close（在 err!=nil 分支也关 res.Body），并把循环内 defer 改为立即 Close。

### 345. sigTidy native 的 8MB 缓冲上限判断放在 t.by 检查之外且只在非 SSE 生效；SSE 单行事件无上限，>8MB 的整包回复还会丢失签名归属记录

- 位置：`internal/gateway/gemini_signature.go:440`、`internal/gateway/gemini_signature.go:443`、`internal/gateway/gemini_signature.go:447`、`internal/gateway/gemini_signature.go:471`
- 严重度：低 · 置信度：medium
- 现象与证据：for native Gemini 客户端（sigTidy{native:true}），write() 中 `if !t.sse && len(t.buf)+len(b) > nativeNoteBytes { t.buf, t.by = nil, "" }` 的 8MB 上限只在 `!t.sse` 时生效；对 t.sse==true 的 native 流，t.buf 只在下一次出现 '\n' 时才裁剪并调用 noteGeminiSigners，若单个 SSE 事件行本身 >8MB 就整段追加、整段交给 noteGeminiSigners，上限形同虚设。此外该分支的判断在 `if t.by != ""` 之外：当整包（非 SSE）超过 8MB 时把 t.by 置空，此后 flush() 里 `noteGeminiSigners(b, t.by)` 因 noteSigner 对 by=="" 直接 return，整包内所有 thoughtSignature 的归属都不会被记录。
- 触发：native Gemini 流中一个 >8MB 的 SSE 行携带 thoughtSignature；或 Gemini 整包（stream:false）回复 >8MB 且含 thoughtSignature。
- 影响：SSE 路径内存上限失效；整包 >8MB 时签名归属丢失（后续 foreignSignature 判定退化，只能靠 400 重试兜底）。
- 修复方向：把长度检查同时覆盖 sse 与非 sse（超限时丢弃该行/该缓冲的签名扫描而非保留），并且仅在 t.by != "" 时才记录/清理 t.by。

### 346. lacks 记忆表清理只在 >=1024 且只删过期项，活跃条目可让 map 无限增长并每次全表扫

- 位置：`internal/gateway/lacks.go:42`、`internal/gateway/lacks.go:49`
- 严重度：低 · 置信度：medium
- 现象与证据：if len(lacking.m) >= 1024 { for k, at := range lacking.m { if now.Sub(at) >= lacksKeep { delete(lacking.m, k) } } } 然后无条件 lacking.m[c.restID()] = now。只有存在 24h 前的旧条目才会缩表；若条目都新鲜则一条不删，表超过 1024 后继续增长，且每次 noteLacks 都在全局锁内遍历整个 map。
- 触发：24 小时内出现超过 1024 个不同的 restID（多账号/多模型，或大量“不支持模型”404 路由）。
- 影响：lacking.m 无上界增长、锁内 O(n) 扫描随时间劣化且不会回落到 1024 以下。
- 修复方向：清理后若仍 >= 上限则淘汰最旧条目（LRU 或删最小时间戳），保证表大小有硬上界。

### 347. relayCheck 的 CheckRelay 合成请求以内部 CheckAgent 令牌经 Handler 全流程执行，不经过 gateway key 限制且污染 Usage 账本（11 条 CheckAgent 记录）

- 位置：`internal/gateway/relay_check.go:138`、`internal/gateway/relay_check.go:161`、`internal/gateway/relay_check.go:232`、`internal/gateway/relay_check.go:233`、`internal/gateway/relay_check.go:236`、`internal/gateway/relay_check.go:242`
- 严重度：低 · 置信度：low
- 现象与证据：relayCallRec（219-286）用 httptest.NewRequest 构造请求，Authorization: Bearer TokenFor(CheckAgent)，RemoteAddr 127.0.0.1，然后直接 `s.Handler().ServeHTTP(rec, req)`（242）。这绕过 lanGuard 与 gateway key 身份（内部 token），因此 11 次真实调用（count + 8 题 + 2 工具）不受任何 key 的并发/速率/预算限制，每次都会通过 appendUsage 写入全局 Usage 账本并显示为 CheckAgent 的调用；这些记录也计入每日用量/统计与可能的预算汇总。
- 触发：用户点击 Relay check（或 GUI 触发 CheckRelay）检查某模型；服务端并发执行 11 个合成请求以 CheckAgent 写入账本。
- 影响：Usage 页/统计出现非用户主动发起的 CheckAgent 请求与 token 消耗；若按账本汇总每日花费，会额外计入检查开销；这些请求也不受用户设置的并发限制约束。
- 修复方向：在 CheckRelay 的上下文中标记“探测/检查”类请求，使 appendUsage/计费跳过或将它们归到单独类别；或检查是否应受 key 并发限制（至少标注来源 CheckAgent 并在 Usage 过滤掉）。

### 348. speed.noteSpeed 在 map 满 4096 时只清理过期条目且清理后仍继续插入，无淘汰时 map 仍可超过上限

- 位置：`internal/gateway/speed.go:61-83`
- 严重度：低 · 置信度：high
- 现象与证据：75-81 行：当 `!had && len(speeds.m) >= speedMost` 时只删除 `now.Sub(o.at) > speedStale`（1小时）的条目；若 map 中 4096 条都很新（1 小时内被不同 restID 调过），循环删不掉任何条目，随后 82 行仍 `speeds.m[id] = r` 插入，len 持续超 4096，无强淘汰。restID 是 provider/account/model 组合；高基数场景（多账号+多模型或恶意制造）可无限超过 speedMost。
- 触发：短时间内处理 >4096 个不同 restID 的成功带 TTFT 响应（如多模型大池/群组），所有条目 at 均在 1 小时内，每次新增都无法删旧导致 map 越界增长。
- 影响：内存持续增长（每个记录 ~几十字节+key 字符串），与声明的 speedMost 上限不符。
- 修复方向：清理后仍 >= speedMost 时强制淘汰最旧 at 的条目（或整表清空/重置），保证 map 大小有硬上界。

### 349. videoHolds.held 对从未记录或已过期的 hold 不清 map，busy 只按 asked 过期且不重置 times，长时间运行内存缓慢增长

- 位置：`internal/gateway/video_busy.go:62`、`internal/gateway/video_busy.go:75`、`internal/gateway/video_busy.go:82`
- 严重度：低 · 置信度：medium
- 现象与证据：busy() prunes entries only when `now.Sub(v.asked) > videoHoldKept` (30m) inside busy() itself (lines 81-85); held() and answered() never prune, and entries are only created on a busy answer. `held()` returns 0 for expired entries but leaves them in h.m; if busy() is never called again (a video that got one 429 and was then abandoned), the entry stays forever. Also `v.times++` never resets after a successful answer unless answered(id) is called, which only happens on success paths of videosGet (video.go:1657,1671) — a busy 429 followed by a plain failed status leaves times elevated.
- 触发：Many videos each receive one 429 from WorkBuddy's status endpoint and are then abandoned; `h.m` grows without bound (though slowly), and a reused id after a transient 429 keeps an inflated backoff.
- 影响：Small unbounded memory growth keyed by caller-chosen video ids (each video id is attacker-controllable via /v1/videos creation) and unexpectedly long Retry-After after a single transient 429.
- 修复方向：Prune h.m in held()/answered() too (or bound map size), and reset times when a non-busy answer is seen.

### 350. copilot gitHubForm 用无超时的 http.DefaultClient，连接被中间代理挂起时设备轮询 goroutine 永久阻塞

- 位置：`internal/provider/copilot_signin.go:40-57`、`internal/provider/copilot_signin.go:106-107`
- 严重度：低 · 置信度：medium
- 现象与证据：`res, err := Keyed(http.DefaultClient).Do(req)`：http.DefaultClient 的 Timeout 为 0（无超时），ctx 是 s.via(context.Background())，不随单次轮询超时。若 github.com/login/oauth/access_token 的连接被代理/防火墙半开挂起，轮询 goroutine 停在 Do 上，既不超时也不增加 misses，只有用户取消或外部 timeout 才退出。
- 触发：Copilot 设备登录期间，代理或网络对访问 github.com 的请求不回包也不断开（半开连接）。
- 影响：设备登录轮询卡死不报错，用户一直看到等待中；后台 goroutine 悬挂。
- 修复方向：给 gitHubForm 的请求使用带 Timeout 的 client（或每次调用加 context.WithTimeout），使挂起连接计入 misses/超时。

### 351. cfAccounts 以 Decide+Key 明文为键无限缓存，轮换/删除 key 后旧密钥字符串永久留在内存

- 位置：`internal/provider/decide.go:1091-1095`、`internal/provider/decide.go:1102-1108`、`internal/provider/decide.go:1140-1144`
- 严重度：低 · 置信度：medium
- 现象与证据：包级 `cfAccounts` 是 `struct{ sync.Mutex; m map[string]string }`，只增不删：`cfAccounts.m[p.Decide+"\x00"+p.Key] = id`（decide.go:1142），读时同样用含明文 Key 的键。没有 TTL、上限或失效入口（切换 key、删除 account、更新 provider 都不会清除），每次 key 变更都留下一条含旧秘密串的键。
- 触发：用户多次轮换 Cloudflare API token（或修改 Decide/Key）并触发 Cloudflare 决策模型账号解析。
- 影响：进程生命周期内 cfAccounts 无界增长，并且已弃用的 API key 明文长期驻留内存（可被 heap dump/内存查看取得）。
- 修复方向：按 provider ID（而非 Key 明文）缓存并在 Key 变更/Settings 变化时失效，或给条目加 TTL/上限；键用哈希（如 sha256(Key)）而非明文。

### 352. mistral_signin.go 完成的 Vibe 登录流只在被轮询读取时才从 mistralFlows 删除；用户放弃轮询后明文 api_key 在进程内存中永久驻留

- 位置：`internal/provider/mistral_signin.go:169-182`、`internal/provider/mistral_signin.go:189-200`
- 严重度：低 · 置信度：low
- 现象与证据：The wait goroutine on completion writes `f.state, f.key = "done", key` and leaves the entry in `mistralFlows.m[id]`; the only deletions are MistralSignInState (when the page polls a finished id) and CancelMistralSignIn. If the user closes the browser/dialog, navigates away, or the GUI never polls the id to completion, the flow (including the plaintext workspace api_key) stays in the map forever — there is no TTL cleanup, and MistralSignInState's doc only promises the key 'is given once ... forgotten when it is read'.
- 触发：The user starts Mistral Vibe sign-in (GUI POST /api/mistral/signin), signs in on the page, then closes the dialog/browser without the page polling /api/mistral/signin/{id} to the 'done' state (or a crash leaves a pending flow).
- 影响：The plaintext Vibe API key remains in process memory for the life of the server; repeated abandoned sign-ins accumulate entries and keys.
- 修复方向：Delete finished flows after a short TTL (or when the goroutine finishes and no poll arrives within N seconds), and clear f.key on timeout; keep the once-read semantics.

### 353. signin.go 登录超时 goroutine 的 time.After 定时器在登录提前完成时不停止（10 分钟+installTimeout），每次登录泄漏一个定时器

- 位置：`internal/provider/signin.go:287-293`
- 严重度：低 · 置信度：high
- 现象与证据：`go func() { select { case <-s.done: case <-time.After(timeout): s.finish(...) } }()` creates a timer via time.After that is not stopped when s.done closes first; Go keeps the 10-minute (plus installTimeout when installing a CLI) timer in the runtime timer heap until it fires. claude_signin.go:293/311/334 also reassign `grace = time.After(...)` in a polling loop and claudePaste:553 uses `time.After(time.Minute)` without stopping.
- 触发：Repeated sign-ins (each completing in seconds) leave 10-minute timers; replacing an agent's sign-in in a loop piles them up.
- 影响：Small timer/memory retention; audit/resource leak.
- 修复方向：Use time.NewTimer(timeout) with defer timer.Stop() and select on timer.C; do the same for the grace/claudePaste timers.

### 354. signInFlow 已完成的登录流从不从全局 signIns.m 删除（只被同 agent 的新登录替换），map 随使用无限增长

- 位置：`internal/provider/signin.go:295-304`、`internal/provider/signin.go:488-496`
- 严重度：低 · 置信度：medium
- 现象与证据：Flows are stored with `signIns.m[s.st.ID] = s`; the only delete is in StartSignInWith's replacement loop for the same agent (`delete(signIns.m, id)`). Successful, failed, timed-out and canceled flows stay in the map forever with their SignInState (URL, user, error text). CancelSignIn(id) on a finished flow calls finish again (finished guard returns false) but never removes it.
- 触发：A long-running gateway or user who signs in to many accounts over days (including failed attempts, each kept until another sign-in of the same agent replaces it).
- 影响：Unbounded (small per-entry) memory growth and stale SignInStatus responses after completion.
- 修复方向：Delete the map entry in finish() after recording the state (or keep a bounded LRU of terminal states).

## 性能

### 355. hanakoSame 对 models 为空时 nil 与空数组 DeepEqual 判异，Sync 反复重写 OpenHanako 配置

- 位置：`internal/agent/hanako.go:316`、`internal/agent/hanako.go:323`、`internal/agent/hanako.go:325`、`internal/agent/hanako.go:330`
- 严重度：中 · 置信度：low
- 现象与证据：hanakoSame 把 want 序列化再反序列化到 map[string]any，`w["models"]` 为 `[]any`；cur 的 models 当来自 plugin 文件空列表时为 `[]any(nil)`（json.Unmarshal 到 `[]any` 的空数组得到非 nil 空切片？实际 json.Unmarshal(`[]`, &l) 对 []any 设为 len 0 非 nil）。代码只对 `k == "models" && len(l) == 0` 检查 `c.([]any)` len==0 后 continue；但 `c` 可能是 `nil` 接口（cur 没 models 键）——`len(nil)` 对 []any 的 type assertion 得到 nil 后 len 0，continue。真正判异在 `w["api_key"]`：当 sealed=false 时 w 包含 api_key 且 want.APIKey 来自 agentKey；而 cur 来自 hanakoCurrent 的 `o` map 解包后 cur["api_key"] 若为加密值或缺失，DeepEqual 不一致，每次 Sync 都重写插件/目录（每次写盘还会触发 mtime 变化）。
- 触发：OpenHanako 目录里的 magpie provider 由 OpenHanako 写入且没有 api_key 字段（或 key 被加密/替换），magpie 每次 Sync 比较都会判异并重写。
- 影响：轮询/Sync 反复触发文件重写、OpenHanako 重载模型，增加磁盘与 API 开销。
- 修复方向：按 sealed 状态与 key 是否可比较处理（sealed 已删除 api_key；对未 sealed 时若 cur 无 api_key 应写入一次后保持），并统一 models nil/空切片归一化（两方都用 len==0 比较）。

### 356. match 对任何未命中的工具结果请求都空等 20×25ms=500ms 才放弃

- 位置：`internal/gateway/claude_subscription.go:7386`、`internal/gateway/claude_subscription.go:7414`、`internal/gateway/claude_subscription.go:7415`
- 严重度：中 · 置信度：medium
- 现象与证据：for attempt := 0; attempt < 20; attempt++ { ... remap ...; time.Sleep(25 * time.Millisecond) } 无论是否存在任何可能稍后登记该 callID 的活跃 run，循环都固定跑满 20 次并睡眠 25ms（7409-7414），最后一次失败后也要再睡一次才返回。
- 触发：网关重启/换账号/并发分支后，一个带 tool_result 的请求找不到原 run（b.calls 无匹配、remap 也不匹配，如另外的账号或已结束的 run）。
- 影响：每个这类请求（工具结果在新式 Claude Code 会话里很常见）白白多 500ms 延迟；重试/并发高时拖慢整条链路。
- 修复方向：只有确有可能即将登记的候选 run（例如存在尚未 park/仍在等待的 run 且其 shown/tools 可能匹配）才延迟重试；否则第一轮失败即返回 why，或对等待设上限并提前退出。

### 357. saveRoute 持有全局 history.mu 时同步执行 pruneHistory/gzipFile，百 MB 级日文件压缩期间阻塞 Routing/Usage 历史读取

- 位置：`internal/gateway/history.go:168`、`internal/gateway/history.go:175`、`internal/gateway/history.go:198`、`internal/gateway/history.go:214`
- 严重度：中 · 置信度：medium
- 现象与证据：saveRoute holds history.mu via `defer history.mu.Unlock()` (history.go:175-176) and calls pruneHistory(dir, now) at line 189 while the lock is still held. pruneHistory calls gzipFile(d.path) for every non-today plain day file (line 214), and gzipFile reads, hashes and re-compresses the entire file (eachLine/gzRoutes/gzip.Writer). History() (Routing/Context views, replay) and DayTallies() (Usage page refresh) take the same history.mu and block for the duration.
- 触发：A busy day leaves a multi-hundred-MB plain .jsonl history file; the first saveRoute after an hour since the previous prune triggers gzipFile under history.mu while a user opens or refreshes the Routing/Usage pages.
- 影响：History(), DayTallies() and recent-requests replay stall for the whole gzip duration (seconds to tens of seconds on large days), appearing as hung pages and long trace polling stalls.
- 修复方向：Run pruneHistory outside history.mu (snapshot files under lock, release, gzip/prune, then re-lock to update cache state), or move pruning to a background loop.

### 358. classify 结果缓存键包含 prev.Thumb（整张缩略图 base64）~几万字符拼进 sha256 和 map key 计算，同一图片重复请求每轮重新 hash 大字符串

- 位置：`internal/gateway/classify.go:236`、`internal/gateway/classify.go:237`
- 严重度：低 · 置信度：low
- 现象与证据：The cache key hashes model, intents, prev.* and `prev.Thumb` (a JPEG data URL up to ~ tens of KB base64 from saidThumb). On every turn the whole thumb string is hashed again along with all other fields; also classified.m stores no eviction until >4096 entries (cleanup only on insert, only entries older than classifyKeep), bounded but the key hashing cost is per turn. Minor perf.
- 触发：Group with ClassifyImage on; each turn with an image computes sha256 over the ~50KB thumb data URL plus prompt fields.
- 影响：Small CPU cost per turn; low.
- 修复方向：Hash prev.Thumb (already a sha of bytes) once or use the thumb's source hash instead of the full data URL in the key.

### 359. codexAudio 按 bodyHas 后整份 Decode input，长对话含一个 input_audio 就全量解析重建，且 audio_url 形式的输入不被规范化

- 位置：`internal/gateway/codex_audio.go:32`、`internal/gateway/codex_audio.go:36`、`internal/gateway/codex_audio.go:51`
- 严重度：低 · 置信度：medium
- 现象与证据：codexAudio 在 `bodyHas(body, "input_audio")` 后把整个 body Decode 成 []any（36-43），即使长 Codex 对话（数十 MB）只有一个输入音频也全量解码并用 withFields 重建；其它改写（plainItemIDs/withoutOffsetlessCitations 等）都做了 in-place 快扫避免这点。另外 codexAudioPart 只换算 Chat 形状的 `input_audio` 对象，对已带 audio_url、但缺 format 的输入不做规范化。
- 触发：Codex 账号转发的长对话中包含 input_audio 片段，或客户端以 audio_url 形式提供非标准输入。
- 影响：每轮多一次全量 JSON 解析与重建（CPU/内存尖峰）；audio_url 形式输入可能被后端拒绝或静默忽略。
- 修复方向：采用与 callItemIDs 相同的 in-place 检测，只在确需改写时才 Decode；对已有 audio_url 但缺 format 的输入补全或明确保留。

### 360. codexImageRefit 对 GIF 不走尺寸已满足的早退，小 GIF 也会被解码并重编码为 PNG 占缓存

- 位置：`internal/gateway/codex_images.go:535`、`internal/gateway/codex_images.go:557`
- 严重度：低 · 置信度：medium
- 现象与证据：早退条件 `if w == cfg.Width && h == cfg.Height && format != "gif" { return fitEntry{} }` 排除了 GIF；任何 GIF 即使已在 limit 内也会被 gif.Decode（只取首帧）并 png.Encode 全量重写。PNG 编码通常比原 GIF 大，会进入 fitted 缓存占用 fittedBudget。
- 触发：请求包含一个尺寸很小的 GIF（如 64×64），每轮 fitAll 在缓存未命中/淘汰后都会重解码并编码成 PNG。
- 影响：无谓的 CPU/内存开销与小 GIF→大 PNG 的膨胀，挤占 fittedBudget 并使其他图片被淘汰。
- 修复方向：对 GIF 先判断 `l.fit(cfg.Width,cfg.Height)` 已满足时返回 fitEntry{} 保留原图，仅在超限时才转 PNG。

### 361. freeTidy.write 每次读入都把剩余缓冲整段复制到新切片，长 SSE 事件被分多次读取时退化为 O(n²)

- 位置：`internal/gateway/gemini_free_objects.go:402`、`internal/gateway/gemini_free_objects.go:420`
- 严重度：低 · 置信度：high
- 现象与证据：write() 结尾固定执行 `t.buf = append([]byte(nil), t.buf...)`。SSE 下一行的部分数据留在 t.buf，每次上游 Read 都会整段重新分配并拷贝；当一个大的 tool_call arguments 事件被 TCP 分成多次（4KB/次）抵达时，拷贝量按 1+2+…+k 累计为 O(n²)。同级 chatTidy 用 `t.buf = append(t.buf[:0], t.buf[i+1:]...)` 零拷贝前移，sigTidy 同样，只有 freeTidy 每次都新分配。它位于每个 Gemini 模型回复、且请求含自由对象工具的常驻路径上。
- 触发：Gemini 模型（Responses/Chat/Anthropic 协议）请求带自由对象工具，回复中一个大的 arguments 事件分多个小读到达。
- 影响：1MB 的参数事件按 1KB 分片约产生 500MB 的拷贝与分配，增加延迟和 GC 压力。
- 修复方向：像 chatTidy 那样保留已消费前缀偏移、只复制尾部：`t.buf = append(t.buf[:0], t.buf[i+1:]...)`；或仅在 cap 不够/尾部相对很小时才重分配。

### 362. heic/webp converted() 每次调用都新建 goroutine 并阻塞在 heicSlots=1 通道上；超时返回后转换仍占槽位 30s+，并发请求排队

- 位置：`internal/gateway/heic.go:184`、`internal/gateway/heic.go:185`、`internal/gateway/heic.go:199`
- 严重度：低 · 置信度：medium
- 现象与证据：converted() always spawns a goroutine per uncached image, which blocks on `heicSlots <- struct{}{}` (capacity 1), and the caller waits at most heicWait (30s) via timer. On timeout it returns "", nil (the image is sent unconverted), but the goroutine and its slot stay busy decoding a 48MP HEIC for possibly much longer; a repeated burst of the same or new uncached HEICs queues dozens of goroutines behind the single slot, all holding full raw byte slices.
- 触发：A conversation sending several large HEIC photos in one request (or concurrent turns): 8 images × ~5 MB raw are spawned at once; only one decodes, the rest wait in the channel, each request's caller times out at 30s and sends unconverted HEICs; the queued decodes keep CPU/memory busy for minutes and cache entries created later.
- 影响：CPU/memory spikes and slow requests; timed-out conversions still write to cache later (persisting work for a request that already gave up), and goroutines pile up under concurrency.
- 修复方向：Bound total in-flight conversions (return immediately when no slot is free, or share one future per hash via singleflight) and cancel queued work when the caller has timed out.

### 363. key 页面每次请求对 Today/Week/Month 各跑一遍完整 QueryPageContext

- 位置：`internal/gateway/key_page.go:83`、`internal/gateway/key_page.go:84`
- 严重度：低 · 置信度：medium
- 现象与证据：for _, p := range keyPageUsage { page, err := usage.QueryPageContext(r.Context(), p, usage.Filter{CallerKey: who.KeyID}, 0, 1) ... } 三次调用，每次 queryPageOf 都对全账本做完整聚合（Breakdown 各维度、Series、AgentModels、computers 等），实际只用 page.Sum 和 page.By["model"]。
- 触发：每次打开 /v1/magpie/me（key 页）或刷新页面。
- 影响：一次页面请求触发三份完整账本聚合（30 天那份最重），大账本下响应延迟明显。
- 修复方向：提供只返回 Sum 与 By["model"] 的轻量查询或合并为一次，跳过 Series/ChartBy/AgentModels 等计算。

### 364. listenOnceFreed 在持有 lnMu 的情况下同步 sleep 轮询 2 秒，阻塞所有配置重载与并发 Relisten

- 位置：`internal/gateway/lan.go:563-702`
- 严重度：低 · 置信度：medium
- 现象与证据：Relisten 全程持 `s.lnMu.Lock()`；当端口相同需要先关旧 socket 再 bind 时调用 listenOnceFreed，循环 `time.Sleep(wait)` 最长 deadline=closedSocketFor(2s)（691-701）。期间任何需要 lnMu 的路由（Addr()、serve loop 的 1313 行、followSaveAddr 的 81 行等）全部阻塞 2 秒；且 sleep 在运行时的 timer 唤醒下仍占锁。
- 触发：settings.json 的 LAN/端口变化触发 Relisten 且刚关闭的端口暂时被占用（Windows 上 TIME_WAIT 或子进程继承了 socket 描述符，注释已说明真实存在）：每次 Relisten 最多锁住 lnMu 2 秒。
- 影响：期间 / v1/info 等其他读取 lnMu 的调用、watch 循环、Addr() 全部被阻塞，可能造成请求延迟尖峰或并发设置修改被卡死。
- 修复方向：在 bind 重试前释放 lnMu（或改用重试 goroutine 异步执行），只在成功写入 s.ln 时短暂持锁；至少把 sleep 改为非阻塞定时重试并避免持锁等待。

### 365. snipsOf 对每个命中去 sent 里做全量 strings.Index，最坏 O(hits x SentMax)

- 位置：`internal/gateway/masked.go:210`
- 严重度：低 · 置信度：medium
- 现象与证据：for _, x := range hits { ... i := strings.Index(sent, x.Placeholder) ... }：sent 最长可达 maskrec.SentMax=4MiB（maskrec.go:51），hits 可多达上百条，每条都在整段 sent 上重新线性搜索。
- 触发：一个请求脱敏出大量不同值且请求体很大（几百 KB 到 4MiB）。
- 影响：masking 结束后额外 O(hits x len(sent)) CPU 开销。
- 修复方向：先一次扫描建立 placeholder 首次位置索引，或复用 snipWith 已有 snip 缓存。

### 366. maxoutput 系列查询每个 try 反复线性扫描 provider.Served() 目录

- 位置：`internal/gateway/maxoutput.go:22`、`internal/gateway/maxoutput.go:39`、`internal/gateway/maxoutput.go:57`、`internal/gateway/maxoutput.go:222`
- 严重度：低 · 置信度：medium
- 现象与证据：outputLimit、userOutput、askedOutput、contextOf 各自都对 provider.Served() 做 for i := range cat { e := &cat[i]; if e.Group == "" && e.Provider.ID == p.ID && (e.Model == model \|\| e.ID == model) ... } 线性扫描（目录数百条目、每条 ~1.3KB）；gateway.go:5577-5594 每个候选 try 会调用其中 2-3 个。
- 触发：每个路由组请求（走 outputLimit 分支）或默认思考的 Gemini/Tencent 模型请求，每次 try（含重试）。
- 影响：热路径上每 try 多次 O(目录大小) 线性查找，带来 CPU 与缓存抖动。
- 修复方向：按 Served() 快照构建一次 map[providerID/model]*Entry（或一次遍历同时算所需值），按目录代次复用。

### 367. RecentRequests 在 scope=all 时若最新一天已超过 replayMax，仍继续对剩余最多 6 天调用 History(day) 白解析并持锁

- 位置：`internal/gateway/replay.go:120`、`internal/gateway/replay.go:123`
- 严重度：低 · 置信度：high
- 现象与证据：The loop break condition (line 120) only stops when len(own) >= replayMax; `all` is filled only under `if len(all) < replayMax` (line 134). When the caller asks with no group (scope "all", own stays empty) and the newest day already yields more than replayMax (up to historyMax=2000 routes), all >= replayMax after day 1, but the loop still calls History(d.Day) for days 2..7 (each taking history.mu and parsing up to historyMax+historySlack routes), then discards them at the final truncation.
- 触发：User opens "Try on recent requests" for a group or replay without a group id on a machine with 7 days of history and >300 routes on the newest day.
- 影响：Each replay needlessly parses up to 6 extra days (~12k route JSON objects) while holding history.mu, slowing the replay endpoint and blocking history writes/reads.
- 修复方向：Include len(all) in the break condition (e.g. break when len(all) >= replayMax when group=="" or len(own) >= replayMax), not only around the append.

### 368. reviewedTurns 每次 noteReviewed 都持全局锁全表扫描

- 位置：`internal/gateway/review.go:152`、`internal/gateway/review.go:149`
- 严重度：低 · 置信度：medium
- 现象与证据：noteReviewed 在 reviewedTurns.Lock 下 for k, t := range reviewedTurns.m { if now.Sub(t.at) > reviewedLife { delete(reviewedTurns.m, k) } }，每个有评审结论的请求都 O(n) 扫整个 map；map 按 ruleKey/session 累积，活跃大网关上会积累成千上万条。
- 触发：开启路由组评审（Review）且大量会话被评审时，每个 approve/redo/stall 结论都触发一次全表清扫。
- 影响：全局互斥锁被 O(n) 操作长时间持有，并发评审时抬高尾延迟。
- 修复方向：改为 ticker 定时清扫，或按时间有序/分桶清理，避免每次调用全表遍历。

### 369. titleReplyDigest 把整段回复 body 先转 string 再读，多一次全量拷贝

- 位置：`internal/gateway/title_link.go:678`
- 严重度：低 · 置信度：medium
- 现象与证据：非 JSON 分支 readSSE(strings.NewReader(string(body)), ...)：body 已是调用方给的独立拷贝（call.ResponseBody），string(body) 再做一次全量拷贝并构造 strings.Reader。
- 触发：Codex thread_title 请求的流式回复较大时（含长思考等）。
- 影响：每次标题归属判定多一次 O(len) 拷贝与分配。
- 修复方向：用 []byte 版 readSSE（或 bytes.NewReader + 行切割），避免 string 转换。

### 370. grokShaped 的 tools=[] 且 tool_choice 为 null 时仍 dirty 删除 tool_choice，导致整包重新序列化

- 位置：`internal/provider/grok.go:247`、`internal/provider/grok.go:249`、`internal/provider/grok.go:272`
- 严重度：低 · 置信度：medium
- 现象与证据：`if tools, _ := m["tools"].([]any); len(tools) == 0 && !(forPlugin && m["tool_choice"] == "none") { if _, ok := m["tool_choice"]; ok { delete(m, "tool_choice"); dirty = true } }`。当 `tool_choice` 为 JSON null 或本来无 tools 字段时也会 dirty=true，走到 `json.Marshal(m)` 重新编码整个请求 body（Codex 的 body 含图片可数百 MB，见 codex_names.go:116 的注释），且 map 重新编码会丢失原始字段顺序、用 HTML 转义（json.Marshal 默认 escapeHTML 会把 `<>&` 变为 \u003c 等）。
- 触发：Codex/客户端发来无 tools（或空 tools）且 `tool_choice: null` 的请求（例如 compact 或普通响应请求）。
- 影响：对大请求增加一次整包 JSON 反序列化+重新序列化（数百 MB 图片场景下内存与耗时显著）；并且 json.Marshal 默认 EscapeHTML 会把文本内容中的 `<`, `>`, `&` 改写为 \uXXXX，改变用户内容字节。
- 修复方向：仅在 tool_choice 存在且不为 null/非空 string 时删除；重编码使用 `enc.SetEscapeHTML(false)`（如 codex_names.go:86），或在未实际修改时返回原 body。

### 371. models.go resolveRef 对 group/<id> 未命中组条目时再调用 Catalog() 无意义地复制整张目录，条目仍不可能命中

- 位置：`internal/provider/models.go:4913-4939`、`internal/provider/models.go:4864-4878`
- 严重度：低 · 置信度：medium
- 现象与证据：resolveRef 在 IsGroupRef(id) 分支里：先查 groupEntries(entries)（缓存共享），未命中则 `if e, ok := entryIn(Catalog(), id); ok { … }`。Catalog() = catalogKeeping(nil) 会复制全部 provider/group 条目，而 id 是 group/… 或 auto/… 形式，条目 ID 只有 `group/<id>`（组）或 `provider/model`；groupEntries 已包含所有未隐藏/禁用的组，因此该调用几乎不会命中，却每次对未知 group id（例如拼写错误、禁用/隐藏组的引用，Agent 设置里的旧 group 引用）都重建整张目录。
- 触发：请求或 Agent 配置里带有不存在/被禁用/隐藏的 `group/<id>` 或 `auto/<model>` 引用，且反复到达 resolveRef（例如每 15s 窗口的 drift 轮询）。
- 影响：每次未命中都构造一份完整 Catalog()，造成不必要的内存分配与 CPU（注释本身提到“drift poll 每 15s 一次”）。
- 修复方向：删除该 Catalog() 回退（groupEntries 已覆盖可见组），或改为在 groupEntries + 已缓存的 providerEntries 中查找，不复制整张目录。

### 372. AnyPluginPassesThrough 忽略插件的启用/登录状态，装过 Passthrough 插件后每个请求都整 body 克隆一份

- 位置：`internal/provider/plugins.go:213`、`internal/provider/plugins.go:212`、`internal/gateway/plugin_as_sent.go:54`
- 严重度：低 · 置信度：medium
- 现象与证据：`for _, pp := range heldPlugins() { if pp.Passthrough { return true } }` 只看缓存插件的静态字段，不看该 provider 是否 Off、是否还有登录账号、或当前请求目标是否为该插件。gateway/plugin_as_sent.go:54 的 keepAsSent 在入口对每个 agent 请求执行 `bytes.Clone(body)`，于是只要安装过任意一个 passthrough 插件，即使它被关掉或未签到，每个请求（含数十 MB 截图 base64 的 Codex 请求）都被额外复制一次。
- 触发：用户安装过至少一个声明 Passthrough 的插件（之后关闭/删除/未登录），同时大量大请求流经网关。
- 影响：每个请求多一次整 body 堆分配与拷贝，内存峰值与 GC 压力增加（大请求场景可达数十 MB/请求）。
- 修复方向：AnyPluginPassesThrough 按当前实际生效的 provider 过滤（排除 Off 与无登录账号），或把克隆延迟到确认目标插件 Passthrough 后再克隆。

### 373. remote_key_limits.RemoteKeyFull 逐 key 串行请求且不缓存/不复用，多 key remote 每次调用放大请求；且未校验 remote 是否 trivially 返回 full

- 位置：`internal/provider/remote_key_limits.go:317`、`internal/provider/remote_key_limits.go:325`
- 严重度：低 · 置信度：medium
- 现象与证据：`RemoteKeyFull` 对每个 `keys` 串行调用 `askRemoteKeyLimit(ctx, p, k)`（每次新 HTTP 请求、无缓存复用 remoteKeyCache，超时 p.Via + 8s）；对有几十个 key 的 Remote magpie，每次 library.AddedRemote/刷新都可能串行等 N*8s。同文件 remoteKeyCardOf 已有缓存与并发槽 (keySlots)，此处未用。
- 触发：Remote magpie 有多个 key（例如共享给多台电脑的 gateway keys），library 调用 RemoteKeyFull 决定是否接受 remote hub。
- 影响：首次添加 remote 时串行请求所有 key，延迟线性增长；远端不可达时每 key 8s 超时串行拖延，用户界面卡住或超时。
- 修复方向：与 remoteKeyCards 一样并发/走缓存/一次聚合；或只请求第一个 key 判断 full 后在后续按缓存刷新。

### 374. signInStates 对每个 claude 的 provider 账户重复遍历全部 sharedLogins 解析凭据，多个 claude provider 时 O(n²) 重复

- 位置：`internal/provider/signin_alert.go:194-233`
- 严重度：低 · 置信度：medium
- 现象与证据：`if agent == "claude" && len(ls) > 0 { for _, l := range sharedLogins() { if l.Agent == "claude" { if at, ok := claudeSignInEnds(l.Auth); ok { ends[strings.ToLower(l.User)] = at } } } }` 位于 `for _, p := range Accounts()` 循环内。Accounts() 可能包含多个 agent==claude 的 Provider（built-in 与 plugin-served 并存），每次都会重新遍历、重新解析全部 Claude 凭据（claudeSignInEnds→parseClaudeCredentials 对每个 JWT/JSON 解密），同一数据重复。
- 触发：Accounts() 返回多个 agent==claude 的 Provider（built-in 和 plugin-served 并存），每次 WatchSignIns 或 SignInAlertsAt 调用都会为每个 claude provider 重扫全部 sharedLogins。
- 影响：每 2 分钟一次检查中重复解析凭据，账户多时有额外开销（注释已提到一次 look 很贵）。
- 修复方向：把 ends 的构造移到 Accounts 循环外并只做一次（用 sync.Once 或在循环前构建 map）。

## 跨平台与兼容

### 375. OpenRouter 上游列表请求不走 Provider.Via，代理与证书设置失效

- 位置：`internal/provider/openrouter_upstream.go:176`
- 严重度：高 · 置信度：high
- 现象与证据：`OpenRouterEndpoints` 创建 `http.NewRequestWithContext(ctx, ...)` 后直接 `res, err := Keyed(http.DefaultClient).Do(req)`；此 ctx 只是调用方的（可能来自 GUI 或 CLI），没有 `p.Via(ctx)` 注入的代理/TLS/证书 context。同函数还硬编码 `https://openrouter.ai` 目标，完全不使用 provider 可能配置的 Proxy、InsecureTLS、ServerCA。
- 触发：用户为 OpenRouter provider 配置了代理、自定义 CA、InsecureTLS 或 HTTP1，随后在模型编辑器打开 Upstream 菜单触发 OpenRouterEndpoints。
- 影响：请求走系统直连（或全局默认）而不是该 provider 的代理/证书设置，Upstream 列表加载失败/超时，用户无法为 OpenRouter 模型选择上游。
- 修复方向：在构造请求前 `ctx = p.Via(ctx)`。

### 376. StepFun 与智谱团队配额请求绕过 Provider.Via，代理/自定义证书配置不生效

- 位置：`internal/provider/stepfun_plan.go:413`、`internal/provider/stepfun_plan.go:878`、`internal/provider/zhipu_team_found.go:185`、`internal/provider/planquota.go:1307`
- 严重度：高 · 置信度：high
- 现象与证据：stepfunCall 与 stepPlanKeyQuota 直接 `res, err := Keyed(http.DefaultClient).Do(req)`；zhipuKeyTeamsAt 与 zhipuKeyTeamAt 同样用 `Keyed(http.DefaultClient).Do(req)`，均未先 `ctx = p.Via(ctx)`。同包 volcengine_usage.go:152、tencent_usage.go:192 以及 balancetQ 都先 Via(ctx)，netproxy 通过 context value 读取代理、InsecureTLS、客户端证书、HTTP1 与 Resolve 配置。
- 触发：用户为 Provider（StepFun 或智谱）配置了 Proxy、InsecureTLS、ClientCert/ServerCA 或 HTTP1，然后打开/刷新 Step Plan 额度卡、Key 测试读 Step Plan，或智谱团队 GLM Coding Plan 额度读。
- 影响：额度请求不经企业代理、TLS 校验失败或连接被拒，额度卡一直报网络/证书错误或超时，而同一 provider 的普通聊天请求经代理正常；内网/代理环境额度永远读不到。
- 修复方向：在这些入口最初令 `ctx = p.Via(ctx)`（stepfunCall 需要由带 p 的调用方传入；zhipuKeyTeamsAt/zhipuKeyTeamAt 由带 p 的调用链传入），之后用该 ctx 发请求。

### 377. codex takeTables/putThreadTables 未按 at.spell 保护，Sync 在 WSL 的 Codex home 上通过 \\wsl.localhost 打开 sqlite state 库

- 位置：`internal/agent/codex.go:1137`、`internal/agent/codex.go:1188`、`internal/agent/codex.go:1192`、`internal/agent/codex.go:1076`、`internal/agent/codex.go:1096`、`internal/agent/codex.go:1702`、`internal/sessions/codex_provider.go:140`
- 严重度：中 · 置信度：medium
- 现象与证据：bringBack (866) 与 bringOver (977) 都以 at.spell != nil 早退，注释 855-856 明确指出 distro 的 state database 不是 magpie 该打开的。但 Sync 2449 行在 wired() && routed() 时无条件调用 takeTables()（1426）-> putThreadTables()（1333）-> sessions.CodexThreadProviders(dir)（1347）与 tidyTables()/noteTables()。对于 Windows 上 at.spell != nil 的 codex@wsl:<distro>，dir=at.codexHome() 是 \\wsl.localhost\<distro>\home\me\.codex，sessions.CodexThreadProviders 会 filepath.Glob(state_*.sqlite) 并用 Windows sqlite driver 打开该 UNC 路径的 sqlite 文件（codex_provider.go:530-558），经 9P 读/锁 WSL 的 state 数据库；同样 ccSwitchTables (1239) 也调 sessions.CodexThreadProviders(dir)。此外 takeTables 还调用 edit.SetTOMLKey 写 \\wsl.localhost 的 config.toml。
- 触发：Windows 主机检测到 WSL 里的 Codex（codex@wsl:Ubuntu，at.spell=d.native、at.codexHome= \\wsl.localhost\Ubuntu\home\me\.codex）且 viaBase()/routed() 为真；SyncCatalog 每轮调用 codexIn.Sync -> 2449 行 takeTables -> putThreadTables -> sessions.CodexThreadProviders 打开 WSL 的 state_*.sqlite。
- 影响：Windows sqlite driver 经 9P 网络文件系统访问/锁 WSL 中 Codex 的 WAL state 数据库，查询失败、busy 超时或可能损坏 WSL 的 Codex 线程状态；WSL 内的 Codex 会话列表/线程 retag 受影响，日志刷错误。
- 修复方向：takeTables/putThreadTables/ccSwitchTables/tidyTables 入口都加 `if at.spell != nil { return nil }`（与 bringBack/bringOver 一致），跳过 WSL distro 的 sqlite 与 config 操作；对 WSL 的 config.toml 只走已有的 wslCodex 路径。

### 378. callbackBaseURL 对 IPv6 通配监听地址 [::]:port 解析错误，callback URL 仍是 [::] 而非 127.0.0.1

- 位置：`internal/gateway/claude_subscription.go:1072`、`internal/gateway/claude_subscription.go:1074`、`internal/gateway/claude_subscription.go:1078`、`internal/gateway/claude_subscription.go:1081`
- 严重度：中 · 置信度：medium
- 现象与证据：`host, port, ok := strings.Cut(a, ":")` 对 `[::]:3425` 得到 host="["、port=":]:3425；随后的 `host == "" \|\| host == "0.0.0.0" \|\| host == "::" \|\| host == "[::]"`（1078）永远匹配不到这种带方括号+端口的写法，于是返回 `http://[::]:3425`，没有按意图改写成 127.0.0.1。
- 触发：用户通过 MAGPIE_ADDR=[::]:3425（仓库在 follow_listen.go / listen 测试中明确支持 [::] 监听形式）启动网关，再使用 Claude 订阅；startRun 把 callbackBaseURL()+路径写入 callback 文件交给 MCP helper。
- 影响：MCP helper 的直连 HTTP 客户端（tuitools/mcp.go 使用直连 Transport）向 `[::]` 未指定地址 POST；在未指定 IPv6 地址不可连接的系统/网络栈上每次工具调用失败（工具结果回不来），Claude 订阅的 MCP 完全不可用。
- 修复方向：改用 net.SplitHostPort 解析（保留方括号语义），用 netip 判断 ip.IsUnspecified() 后替换为 127.0.0.1；或直接判断 strings.HasPrefix(a, "[::]:") 并拼 http://127.0.0.1:+port。

### 379. codex_daemon 的 isManagedDaemon/isCodexClient 对含空格的 codex 可执行路径处理与 splitExe 不一致

- 位置：`internal/provider/codex_daemon.go:75`、`internal/provider/codex_daemon.go:77`、`internal/provider/codex_daemon.go:570`
- 严重度：中 · 置信度：medium
- 现象与证据：`isManagedDaemon(args)` 用 `f := strings.Fields(args)` 后检查 `f[:i]` 中是否有 basename 为 codex/codex.exe 的字段，注释与 `splitExe`（codex_daemon.go:593）明确 ps 在 macOS 不引用带空格路径（`…/Codex Computer Use.app/Contents/MacOS/codex` 会拆成多段）；若路径含空格如 `/Users/x/My Codex/codex app-server --managed-daemon`，字段 `My`、`Codex/codex`（basename 为 `Codex/codex` 吗？最后一段是 `.../codex` basename codex 匹配；但若目录名为 `codex tools`，段为 `tools` 后 `...`）会错判。更明显：`f[:i]` 中 `slices.Index(f, "app-server")` 在参数值含 app-server 时先命中（如 `-c model_instructions="... app-server ..."`），Index 取最早匹配导致 i 指向参数而非子命令。
- 触发：macOS 用户把 codex 安装在含空格的目录，或命令行参数（-c 配置）里含 "app-server" 字样、或运行 `codex app-server daemon pid-update-loop` 等 helper 时。
- 影响：`isManagedDaemon` 可能漏判真实 managed daemon（findCodexDaemon/daemonPIDs/CodexPIDs/leftDaemon 都依赖），导致切换账号后不提示 stale daemon、CodexPIDs 漏列进程（退出时 relay 提前结束）；或误判其它进程为 daemon 导致错误重启/停止。
- 修复方向：先调用 splitExe(args) 取 exe/rest 再对 rest 做 strings.Fields，并对子命令按位置匹配（args[0]=="app-server" 在 exe 之后），且 `--managed-daemon` 只检查子命令后的 flag 而非全串 Contains。

### 380. TakesVolcAccessKey 与 volcPlanOf 只认 volces.com，BytePlus Ark 的 bytepluses.com 被漏掉

- 位置：`internal/provider/volcengine_usage.go:51`、`internal/provider/volcengine_usage.go:67`、`internal/provider/ark_flex.go:48`、`internal/provider/key_access_key.go:36`、`internal/provider/key_allowance.go:101`
- 严重度：中 · 置信度：high
- 现象与证据：`TakesVolcAccessKey` 检查 `strings.HasSuffix(h, ".volces.com")`，`volcPlanOf` 再检查 `strings.HasSuffix(strings.ToLower(u.Host), ".volces.com")`；但 ark_flex.go:46-49 的 `arkHost` 明确支持 `ark.<region>.bytepluses.com`（含测试）。因此 BytePlus ModelArk 的 `/api/coding`、`/api/plan` 永远无法被 volcPlanOf 识别。
- 触发：用户添加 BytePlus ModelArk provider（如 Chat=https://ark.ap-southeast.bytepluses.com/api/coding 或 /api/plan）并填写 AccessKeyID/SecretAccessKey。
- 影响：Volcengine Coding/Agent Plan 额度卡不出现、key 自带 access key 无法配置/不生效、routing 不按额度窗口限制该 provider；与 arkHost 支持 BytePlus 不一致。
- 修复方向：让 TakesVolcAccessKey 和 volcPlanOf 复用 arkHost 的 host 判定（同时接受 `.volces.com` 与 `.bytepluses.com`）；volcRegion 仍按 labels[1] 取区域。

### 381. codexDrawsWhereSet 的 native 分支与非 native 分支对带 provider 前缀的模型名处理不一致，且 native 绕过图片体量适配

- 位置：`internal/gateway/codex_images_route.go:54`、`internal/gateway/codex_images_route.go:63`、`internal/gateway/codex_images.go:43`
- 严重度：低 · 置信度：low
- 现象与证据：nativeKeyed(p) && !nativeHeld(...) 成立时走 s.native（codex_images_route.go:54-60），body 是 `withModel(body, model)`（model 来自 codexImagesTarget 的解析结果）；非 native 分支则 `withModel(body, p.ID+"/"+model)` 交给 s.images（63-66）。两条路径对「模型名是否需去/加 provider 前缀」的处理不同；若 codexImagesTarget 返回的 model 含 '/'（例如来自 drawingModel 的 alias），native 路径会把带前缀的名字发给原生 API。
- 触发：settings.CodexImages 指向一个 key 型 provider（nativeKeyed）且 codexImagesTarget 返回的 model 含 '/'。
- 影响：原生 API 收到带前缀的模型名而 404/模型无效；同一设置下 native 与非 native 两条路径行为不一致，且 native 路径绕过 codex 的请求体图片适配与账户池调度。
- 修复方向：两条分支统一使用去前缀后的模型名，并在 s.native 前确认 drawingModel 已解析；native 路径对图片请求体也套用与 s.images 相同的体量/缩放处理，补单测。

### 382. imageMCPDrawn 对 vendor 返回的图片 URL 用 PublicClient（仅公网）下载，本地/内网 vendor 的图片恒失败

- 位置：`internal/gateway/image_mcp.go:416`、`internal/gateway/image_mcp.go:418`、`internal/gateway/draw.go:959`
- 严重度：低 · 置信度：medium
- 现象与证据：draw.go's images handler, when the caller asked for b64 and the vendor gave a URL, fetches with `FetchImage(..., vendorClient(p), im.URL)` (draw.go:959), which allows the provider's own hosts. imageMCPDrawn instead fetches d.URL with `FetchImage(ctx, PublicClient(), d.URL)` (image_mcp.go:418) — PublicClient is guardedClient() with no vendor hosts, so URLs on localhost/LAN vendor hosts are refused as private and the MCP result reports "was drawn but couldn't be downloaded ... download it from there".
- 触发：A provider configured on a local or private address (local inference server or LAN relay) returns an image URL; generate_image over the Image MCP with response_format url (the MCP default) gets the URL, imageMCPDrawn tries PublicClient → private address refused, so the MCP returns no image bytes and tells the agent to download from a URL it may also not reach.
- 影响：Image MCP cannot return inline images for local/private providers' URL answers, unlike /v1/images/generations which fetches them via vendorClient; the tool returns an error hint instead of the image.
- 修复方向：Pass the provider's vendorClient (or p) into imageMCPDrawn and use FetchImage(..., vendorClient(p), d.URL) as draw.go does, keeping the public-only guard only for URLs not from the vendor.

### 383. trimOldest 比较器把 int64 秒差强转 int，32 位平台/大差值下溢出破坏排序

- 位置：`internal/gateway/reasoning_included.go:139`、`internal/gateway/reasoning_included.go:143`、`internal/gateway/reasoning_included.go:144`、`internal/gateway/reasoning_included.go:145`
- 严重度：低 · 置信度：medium
- 现象与证据：`slices.SortFunc(keys, func(a, b string) int { return int(at(m[a]) - at(m[b])) })`（144）：at 是 Unix 秒；在 32 位目标（GOARCH=386/arm）int 只有 32 位，或 map 中出现负值/极大值（跨入 2038 或异常测试值）时差值截断，比较器失去严格弱序，可能把本应保留的最新条目删掉。
- 触发：32 位构建或条目 At 跨度超过 2^31 秒/存在异常时间戳时，reasonedHeard 写入第 513 个模型/会话触发 trimOldest。
- 影响：reasoning-included.json 保留/淘汰错条目（把最近的 model/thread 状态丢掉），重启后首个 Codex 回合的 X-Reasoning-Included 判断错误、上下文被重复计数。
- 修复方向：改用 `cmp.Compare(at(m[a]), at(m[b]))`（或按“旧在前”比较），不做减法/不转 int。

### 384. selfSecret 只靠 os.Link 原子落盘，不支持硬链接的文件系统上永远拿不到 secret

- 位置：`internal/gateway/selfproof.go:76`、`internal/gateway/selfproof.go:79`
- 严重度：低 · 置信度：medium
- 现象与证据：唯一安装路径是 os.Link(tmp.Name(), p)（失败即假定别人抢先），随后 read() 读不到就 return nil。在不支持硬链接/拒绝硬链接的文件系统（FAT/exFAT、部分网络盘、受限沙箱）上 os.Link 失败但与“别人已建”无关，read() 永远 nil，SelfProof 一直为空串。
- 触发：magpie 数据目录放在不支持硬链接的文件系统或沙箱；另一 magpie 询问 GET /?self=<nonce>。
- 影响：self proof 始终为空，跨进程“这是本机 magpie 吗”的探测一直失败。
- 修复方向：os.Link 返回不支持/权限错误（非 EEXIST）时回退到 O_EXCL 创建或 rename 落盘。

### 385. codexDaemonEnv 对代理变量大小写敏感去重，可能同时保留两套代理/PATH 重复

- 位置：`internal/provider/codex_daemon.go:427`、`internal/provider/codex_daemon.go:441`、`internal/provider/codex_daemon.go:446`
- 严重度：低 · 置信度：medium
- 现象与证据：`if (len(login) > 0 && slices.Contains(daemonProxyVars, k)) \|\| (path != "" && k == "PATH") { continue }`：daemonProxyVars 同时列了大小写两种变量名，但 `slices.Contains(daemonProxyVars, k)` 是大小写精确匹配；若 env 有 `Https_proxy` 或 `HTTPS_PROXY` 而 login 只有 `https_proxy` / `Path`，不会被去重，最终环境里出现重复代理变量；`k == "PATH"` 只匹配全大写，`Path=` 不被移除。
- 触发：Linux/macOS 用户在 login shell 中设置小写代理变量而 magpie 进程环境中有大写版本，或环境中 PATH 采用非全大写写法。
- 影响：传给 codex daemon 的环境含相互冲突的代理/NO_PROXY 与重复 PATH，不同库按不同大小写优先级选择而导致代理走错或不走；PATH 重复可能命中错误二进制。
- 修复方向：按 `strings.ToUpper(k)` 统一判断 daemonProxyVars 和 PATH；去重后按规范顺序输出单个变量。

### 386. grokCandidates 对 Windows PATH 项未去引号/清理，带引号路径项被跳过或形成无效候选

- 位置：`internal/provider/grok.go:77`、`internal/provider/grok.go:80`、`internal/provider/grok.go:97`
- 严重度：低 · 置信度：medium
- 现象与证据：`add(dir string, own bool)` 仅 `if dir == "" \|\| !filepath.IsAbs(dir) { return }`；调用方 `add(strings.TrimSpace(d), false)` 没有去掉 Windows PATH 中的双引号（`"C:\Program Files\Grok\bin"`），`filepath.IsAbs` 对以引号开头的字符串返回 false → 该 PATH 项被跳过；而带引号的 `GROK_BIN_DIR` 同样被跳过。
- 触发：Windows 用户 PATH 中 grok 安装目录带空格且以引号包裹（常见于 installers 写入 PATH 的方式），或 GROK_BIN_DIR 带引号。
- 影响：GrokExecutable 找不到已安装的 CLI（返回 ""），导致 `devin/grok` 安装/登录/模型列表相关功能失败。
- 修复方向：在 add 里先 `dir = strings.Trim(strings.TrimSpace(dir), "\"")`，再用 filepath.Clean/IsAbs；对 Windows 也接受 `filepath.VolumeName(dir) != ""`。

### 387. kiroLimits.plan() 用 w[:1] 取首字节大写，多字节 UTF-8 订阅标题会被切坏

- 位置：`internal/provider/kiro.go:664`、`internal/provider/kiro.go:663`
- 严重度：低 · 置信度：medium
- 现象与证据：`for i, w := range words { if w == "kiro" { words[i] = "Kiro" } else if w != "" { words[i] = strings.ToUpper(w[:1]) + w[1:] } }`。`w[:1]` 是首字节而非 rune；Kiro 返回的 subscriptionTitle 若以非 ASCII 开头（中文/日文/带重音拉丁字母/emoji），会截断多字节字符（带重音拉丁字母大写映射时产生乱码）。
- 触发：Kiro Get-Usage-Limits 返回的 subscriptionTitle 以非 ASCII 字母开头（本地化套餐名）。
- 影响：plan 字段显示乱码，并且作为 plan 字符串参与 plan 比较/记录时不一致。
- 修复方向：按 rune 处理：`r, size := utf8.DecodeRuneInString(w); words[i] = strings.ToUpper(string(r)) + w[size:]`。

### 388. kiroAdoptLegacy 用 os.Rename 跨卷迁移旧 token，EXDEV 失败后静默放弃并每 5 分钟重试

- 位置：`internal/provider/kiro_accounts.go:89`、`internal/provider/kiro_accounts.go:90`、`internal/provider/kiro_accounts.go:96`
- 严重度：低 · 置信度：medium
- 现象与证据：`if err := os.Rename(old, file); err != nil { removeKiroHome(home); return }`。当 `kiroAccountsDir()` 与旧 `kiroLegacyPath()` 不在同一文件系统（Windows 跨盘、配置目录被移到别的挂载点），os.Rename 返回 EXDEV；函数直接删掉新建 home 并 return，且 `kiroAdopt.tried` 已记录，5 分钟内不再尝试。
- 触发：旧 kiro-auth-token.json 与 `filepath.Dir(Path())/kiro` 位于不同卷（用户把 XDG_CONFIG_HOME/数据目录设在另一盘，或 Windows 上配置目录跨盘）。
- 影响：旧 Kiro 账号永远无法被采纳进 kiroLogins，账号列表与用量里消失且无提示；每 5 分钟重复失败一次。
- 修复方向：用读旧文件→写新 home→删旧文件（复制+删除）处理 EXDEV，或先试 Rename 失败时回退 copy；失败时保留旧文件不变。

### 389. readMiniMaxPlan 对非 ASCII model_name 用 name[:1] 取首字节并 ToUpper，产生非法 UTF-8 窗口名

- 位置：`internal/provider/planquota.go:590-633`
- 严重度：低 · 置信度：high
- 现象与证据：`w.Name = strings.ToUpper(name[:1]) + name[1:] + " · " + w.Name`，name 来自 `strings.TrimSpace(k.Model)`（MiniMax 的 JSON model_name）。name[:1] 取第一个字节而非 rune；当 model_name 以非 ASCII（如中文“视频”）开头时，截出的是 UTF-8 多字节序列的首字节，strings.ToUpper 对该非法字节返回 U+FFFD，窗口名变成乱码，并丢原字符。
- 触发：MiniMax /v1/token_plan/remains 返回 model_name 为中文或其他非 ASCII 名称（非 general 的 bucket）。
- 影响：卡片上的窗口名显示为乱码（破坏 UTF-8 字节），用户无法识别是哪个 bucket。
- 修复方向：按 rune 取首字符：`r := []rune(name); r[0] = unicode.ToUpper(r[0]); label := string(r)`，再拼接 label + " · " + w.Name。

## 接口与契约

### 390. 原生视频/语音/转写/检索请求体未按 provider.UpstreamName 改写模型名，ModelWires 上游名在这些路由（及 WorkBuddy 绘图）被忽略

- 位置：`internal/gateway/video.go:1488`、`internal/gateway/video.go:1490`、`internal/gateway/video.go:1496`、`internal/gateway/video.go:1502`、`internal/gateway/video.go:1511`、`internal/gateway/video_minimax.go:135`、`internal/gateway/video_dashscope.go:121`、`internal/gateway/video_workbuddy.go:309`、`internal/gateway/draw_muse.go:38`、`internal/gateway/draw_workbuddy.go:233`、`internal/gateway/speech_dashscope.go:114`、`internal/gateway/speech_xiaomi.go:104`、`internal/gateway/speech_gemini.go:166`、`internal/gateway/speech.go:89`、`internal/gateway/transcribe.go:155`、`internal/gateway/embeddings.go:316`
- 严重度：高 · 置信度：high
- 现象与证据：Most draw paths rewrite the model sent upstream with provider.UpstreamName(p, model) (draw.go:1855,2029,2310,2415; draw_dashscope.go:117; draw_minimax.go:250,262; draw_modelscope.go:41; draw_muse.go:38; draw_volcengine.go:172), but draw_workbuddy (`wbImageBody(target, d)` at draw_workbuddy.go:263, `"model": target` at 233) does not. startVideo builds native bodies with the raw magpie model id: grokVideoBody(model, f) at 1511, volcengineVideoBody at 1490, minimaxVideoBody at 1493, dashScopeVideoBody at 1499, remoteVideoBody at 1488; dashScopeVideoBody/minimaxVideoBody/wbVideoBody put `"model": model` verbatim (video_dashscope.go:121, video_minimax.go:135, video_workbuddy.go:309). Likewise speechRequest.forModel (speech.go:89-93), audioForm.forModel (transcribe.go:155-199), dashScope/xiaomi/gemini speech bodies (speech_dashscope.go:114, speech_xiaomi.go:104, speech_gemini.go:166), and embeddings.jsonRetrieval.forModel called with c.model (embeddings.go:316) never call provider.UpstreamName, though provider.SetUpstreamName (modelprefs.go:1804) accepts any model the provider serves and docs/subsystems/providers-accounts.md (line 909) says 'every place a ModelWires name goes out sends it'.
- 触发：Set an upstream wire name for a video/speech/transcription/embedding model (SetUpstreamName / ModelWires, e.g. a relay needing `relay/wan-3.0` for magpie id `wan-3.0`, or a WorkBuddy image model renamed), then POST /v1/videos, /v1/audio/speech, /v1/audio/transcriptions, /v1/embeddings or a WorkBuddy image draw. The body still carries the magpie model id so the provider rejects it, while the same model through /v1/images/generations or chat works because those paths apply UpstreamName.
- 影响：Users' configured upstream model names are silently ignored for videos, speech, transcription, retrieval and WorkBuddy image drawing, causing model-not-found failures on providers whose real model ids differ from magpie's listed id; behaviour is inconsistent across media routes.
- 修复方向：Apply provider.UpstreamName(p, model) where these native bodies set the model field (pass `sent` into minimaxVideoBody/dashScopeVideoBody/wbVideoBody/grokVideoBody/wbImageBody/etc.), and rewrite the model in speech/transcription/retrieval forModel outputs as rewriteModel does for draw/chat.

### 391. mcpReconnectAsked 在 Reconnect 失败时仍返回 HTTP 200 且 reconnected:true，调用方需额外解析 error 字段才知失败

- 位置：`internal/gateway/hub_reconnect.go:62`、`internal/gateway/hub_reconnect.go:67`、`internal/gateway/hub_reconnect.go:68`、`internal/gateway/hub_reconnect.go:71`、`internal/gateway/hub_reconnect.go:99`、`internal/gateway/hub_reconnect.go:103`
- 严重度：中 · 置信度：high
- 现象与证据：mcpReconnectAsked（46-72）在 `h.Reconnect(r.Context(), in.Name)` 返回 err 时执行 `writeJSON(w, http.StatusOK, map[string]any{"reconnected": true, "error": err.Error()})`（67-69）。HTTP 层报告成功（200）且 reconnected=true，失败信息藏在 body.error。OwnerReconnect（78-122）会读 body.Error 并转成 error，但任何其他调用 POST /v1/magpie/mcp/reconnect 的程序（如 `magpie mcp reconnect`、脚本、测试或其他集成）若只看 HTTP 状态或 JSON 的 reconnected 字段，会误以为服务器已重连；且 68 行把 `reconnected:true` 写成常量，与 err 的存在自相矛盾。
- 触发：库内某 MCP server 重连后 tools/list 失败（进程退出/超时，如 library/mcp_reconnect.go 的 b.tools(ctx) 返回错误），POST /v1/magpie/mcp/reconnect {"name":"x"}。
- 影响：HTTP 200 + reconnected:true 让只检查状态码的调用者以为重连成功；错误只在 body.error 中，契约含糊，可能被静默忽略。
- 修复方向：Reconnect 失败时返回非 2xx（如 502/500）并附带 error 对象，或把 reconnected 设为 false；同时让 OwnerReconnect 的 200 解析保持兼容。

### 392. decisions_wire 对 null/非对象 state 处理遗漏并将空 text 作为 input_text 发送

- 位置：`internal/provider/decisions_wire.go:38`、`internal/provider/decisions_wire.go:45`、`internal/provider/decisions_wire.go:58`
- 严重度：中 · 置信度：medium
- 现象与证据：`case json.Unmarshal(req["state"], &text) == nil:` 对 JSON 字面量 `null` 也成功（text 保持空串），于是 `parts` 得到 `{type:input_text,text:""}`，不报错；`if len(req["state"]) == 0` 只拦缺字段/空 raw，不拦 `null`。此外当 state 是 JSON 数组（非对象列表）时 default 分支得到 text=""，line 58 `text != ""` 为 false，input 被设为 `[{role:user, content:[{type:input_text,text:"[...]"}]}]` 而不是字符串，行为与纯文本 state 不一致。
- 触发：System One 请求的 state 为 `null` 或为非对象数组的 JSON（如 `[1,2]`）。
- 影响：null state 被发送为空 input_text 给模型，模型基于空输入作答而不是拒绝；非对象数组 state 被作为复杂 content 列表发送，可能被 OpenAI Decisions 拒绝或行为错误。
- 修复方向：在 state 为 null 时返回明确错误；对数组/标量处理时明确设置 text 或统一构造 content；为 null/数组/标量补测试。

### 393. MemberAccount 把含 '/' 的 account 段判为无效，导致 Remote magpie 账号（ID 形如 remote/provider/id）无法作为路由组成员账号

- 位置：`internal/provider/groupaccount.go:43`、`internal/provider/remote_accounts.go:178`、`internal/provider/remote_accounts.go:199`
- 严重度：中 · 置信度：medium
- 现象与证据：MemberAccount 截取最后一个 `#` 后 `acct := strings.TrimSpace(id[i+1:]); if acct == "" \|\| strings.Contains(acct, "/") { return id, "" }`。而 ResolveRemoteAccount 对 Remote magpie 的账号返回 `p.ID + "/" + a.Provider + "/" + a.ID`（remote_accounts.go:178），ResolveAccount 进而返回含 `/` 的稳定 ID，AccountRefs/AccountIDs 也用同样的键。WithMemberAccount 拼出 `model#remote/provider/id` 后再次解析即因 `contains(acct, "/")` 全部退回 member 本身。
- 触发：用户把 Remote magpie 的一个账号配置为 routing group 成员账号（`codex/gpt-5.5#<remote>/<provider>/<id>`），或在 GUI 的 group 编辑器里选择 Remote 账号固定成员。
- 影响：该成员永远匹配不到账号/被 checkMemberAccounts 拒绝或整个 `#...` 被当模型 ID（模型名错误，路由失败），用户设置的账号固定对 Remote 账号完全失效。
- 修复方向：MemberAccount 不应因 acct 含 `/` 就判无效；按 `#` 后整段作为 account（只排除空与纯空白），或在 ResolveAccount 对 Remote 账号返回不含 `/` 的编码并在解析处对称解码。

### 394. SignInState.Again 从不被设置：以已存在账号重新登录 / 粘贴回调完成时总是报告 added 而非 updated

- 位置：`internal/provider/signin.go:86-88`、`internal/provider/signin_pasted.go:108-112`、`internal/cli/accounts_cli.go:761`
- 严重度：中 · 置信度：high
- 现象与证据：SignInState 有 Again bool（注释：an account listed already: its sign-in was renewed rather than a new account added），finishPastedSignIn 也 `if st.Again { out.Status = "updated" }`，CLI accounts_cli.go:761 也据此打印 is already listed — its sign-in was renewed。但全仓库没有任何地方给 SignInState 的 Again 赋 true：signin.go:772、googleDone:802、chatgpt_api.go:293、claude_signin.go:273、codex_device_signin.go:161、copilot_signin.go:164、grok.go:672、pluginsignin.go:247 构造 done 状态时都没带 Again；addLoginNamed/addImportedLogin 也不返回该信息。
- 触发：对一个已列出的账号执行 sign in again（例如 ChatGPT API 的 siwcDone、插件 sign-in、或 Codex 重新登录）并经由粘贴回调（PastedSignIns）完成时，finishPastedSignIn 永远看到 st.Again=false，返回 Status=added。
- 影响：重复登录已有账号在粘贴导入和 CLI 输出里被错误显示为 added/新增，而非 renewed/updated；CLI 中 st.Again 分支永远走不到。
- 修复方向：在 addLogin/addSideLoginNamed 或各 signInFlow 的 finish 处检测是否已存在该账号并设置 s.st.Again = true（或在 addLoginAs 返回 existed 标志传递到 SignInState.Again）。

## 界面与交互

### 395. Deciders() 的条目 Name 对自建/设为 decide 的模型为空，产生“ · Provider”式空名

- 位置：`internal/provider/decide.go:1233-1234`、`internal/provider/decide.go:374-387`、`internal/provider/modelprefs.go:559-571`、`internal/provider/modelprefs.go:1047-1058`、`internal/tui/routing.go:283-287`
- 严重度：低 · 置信度：medium
- 现象与证据：deciders() 构造非远端 Entry 时直接 `Name: m.Name`，而 DecideOnly provider 的 ownDecideModels 用 `catalog.Model{ID: m}`（decide.go:379，无 Name），decideSetModels 也用 `catalog.Model{ID: m}`（modelprefs.go:566，无 Name）。这些 m.Name 为空，被 TUI 渲染为 `Note: e.Name + " · " + tr("decision model")` 得到 “ · 决策模型”，或经 Entry.Label() 得 “ · ProviderName”。对照 /v1/models 的 deciders 分支（gateway.go:2743）专门 `cmp.Or(deciders[i].Name, deciders[i].Model)` 补救，说明空名会漏出。
- 触发：用户添加一个仅决策（decide=…, models=my-decision-model）的自定义 provider，或用 SetModelAPI(..., "decide") 把一个聊天模型设为决策模型，然后在 TUI/选择器查看决策模型。
- 影响：决策模型列表项名称留空（只显示 “· 决策模型” / “· 供应商”），难以辨认；与 sharedEntry 用 `cmp.Or(m.Name, m.ID)` 的行为不一致。
- 修复方向：在 deciders() 里改为 `Name: cmp.Or(m.Name, m.ID)`（与 sharedEntry 一致）；或在 ownDecideModels/decideSetModels 构造 catalog.Model 时填 Name: m。


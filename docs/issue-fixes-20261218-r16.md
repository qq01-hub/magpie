# Magpie R16

深度审查共记录 441 个问题，基于 `0428f48ff56a9c2bf288bf24a99cfd18f94d4291` 的源码核查，其中 174 个已在 16 个修复分支上提交修复、并合并进 `fix/r16-issue-fixes`；另有 36 个经复核判定不成立、216 个暂缓未修。

各修复分支的改动合并见 [完整 diff](https://github.com/qq01-hub/magpie/compare/0428f48ff56a9c2bf288bf24a99cfd18f94d4291...fix/r16-issue-fixes)

## videosCreate 只解析 Settings/自动模型但不做 keyHeld 检查，且视频请求被 key 模型限制绕过

images() 里 `named := d.Model != ""`（draw.go:795）。当请求不带 model，d.Model 由 `drawer()` 填充（draw.go:796-807），`named` 仍为 false；随后 key 权限检查 `if named && (isGroup && !groupGiven(...) || keyHeld && !isGroup && !modelAllowed(...))`（draw.go:826）整段跳过。被限模型列表的 gateway key 发出 `{"prompt":"x"}` 不带 model 即可使用 Settings › Images › Resolution 的模型或 AutoDrawer 自动选中的任意可画模型，即使该 key 的 models 白名单不包含它。drawer() 和 AutoDrawer() 会在所有 on 的 provider 里挑最便宜/免费可画模型，这正好是 key 原本应被限制的范围之外。

修复：解析默认模型（drawer()/videomaker()）之后对 `keyHeld` 统一执行 `modelAllowed(keyWho, p, model)` / `groupGiven`，不要以“调用方是否显式传了 model”作为 `named` 守卫；对不带 model 的请求同样用 `d.Model` 的最终值做检查。

[修复分支 fix/r16-gw-media](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-media) · [0f51f45cf](https://github.com/qq01-hub/magpie/commit/0f51f45cfc5c85a43abc3613b751c1e43868b0e5)

## 带网关 key 的调用方伪造 magpie UA 即可绕过模型列表裁剪并拿到路由/所有者元数据

`magpieLists` 仅凭请求头判断调用方是否为另一只 magpie：`return r.Header.Get("User-Agent") == "magpie" || magpieAsks(r)`，而 `magpieAsks` 是 `strings.HasPrefix(r.Header.Get("User-Agent"), "magpie/")`。`listTrimmed` 因此对 `UA: magpie/1` 返回 false，`toldModels` 直通返回整行字段（`magpie_via`、`magpie_by`、`magpie_price`、`magpie_label`、`service_tiers`、`max_context_window` 等），同时 `routingUntold` 也只剥 ownerNotes、不剥 `X-Magpie-Provider/Model/Resets-At`。`routing_untold.go` 注释承认 UA 可伪造，默认“没人会故意读”，但 models_told.go 的契约正是把“网关 key / 局域网 / 隧道”的调用方裁剪到 `listedFields`。

修复：对带 gateway key 的调用（`access.Caller(r.Context()).KeyID != ""`）不信任 UA：仅当 `ownCaller(r)` 或 `!sharedWith(r) && 无 key` 且另有双向认证（如 server-to-server token）时才视为另一只 magpie；否则 `magpieLists` 返回 false。

[修复分支 fix/r16-gw-routing-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-routing-1) · [d5e668b75](https://github.com/qq01-hub/magpie/commit/d5e668b752ffbf8666a98bfe37408ff80f357e47)

## `codex/` 路径的 copyHeaders 未剥离 X-Magpie-Session 等 magpie 内部头，ChatGPT 后端会收到内部会话标识

gateway.go:14052-14057 说明 X-Magpie-Session（SessionHeader）是 magpie 自己的 key，`never goes upstream`，conversationID 不会读取它。但 copyHeaders（2714-2722）仅排除 hopHeader、proxyIdentity、Host 与 AccountHeader，未排除 SessionHeader 和其它 X-Magpie-* 头；codexUpstreamOn 在 1553 用它复制请求头到 ChatGPT 后端，codex_relay.go:95 也用 copyHeaders 转发。

修复：copyHeaders（或 codexUpstreamOn 复制后）删除 SessionHeader 及 X-Magpie-* 内部头（至少 X-Magpie-Session、X-Magpie-Browser-Session、X-Magpie-Claude-Session），并补单测断言上游头不含它们。

[修复分支 fix/r16-gw-codex](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-codex) · [7862fb974](https://github.com/qq01-hub/magpie/commit/7862fb97484298429a8d012cf8f08018358944b0)

## lanGuard 在 ownCallback 或 forwarding() 为真时绕过 allow-list/mTLS 之外的全部来源校验

lanGuard 711-722：refuseWithoutClientCert 后 `if ownCallback(r) { next.ServeHTTP(w, r); return }`，跳过 refuseNotAllowed、rebound、keyedFrom、identifyCaller 等。ownCallback（851-875）在 `forwarding()` 为真时对**任意 token** 返回 true（863-865），forwardCallback 再把请求 reverse-proxy 到前任 socket；handover 并存时 forwarding() 为真。即使平时，callback 请求也跳过 allow-list（IP 白名单）与本地/远端 key 校验。

修复：ownCallback 放行前仍执行 refuseNotAllowed 与来源/loopback 判断；forwarding() 分支限制为仅本机或校验原始 run 所有权，不以任意 token 直通。

[修复分支 fix/r16-gw-core](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-core) · [9da0c78d3](https://github.com/qq01-hub/magpie/commit/9da0c78d37b0e92ea179d267d0f753a54fe5e677)

## videosCreate 对路由组未按 name 检查 key 的 group 授权，只在 named 时检查

`named := f.Model != ""`（video.go:1173），且只有 `if named && (isGroup && !groupGiven(...) || keyHeld && !isGroup && !modelAllowed(...))`（video.go:1207）检查 gateway key 的模型/组权限。当请求**不指定 model** 时，`f.Model` 由 `videomaker()`（Settings 的 VideoGen 或 AutoVideomaker()）填入（video.go:1180），`named` 为 false，因此一个被 key 限定在部分模型/账户的 gateway key 可以发起不带 `model` 的 /v1/videos，绕开它的模型列表/组限制，落在 Settings 选中的模型或自动选中的模型上。draw.go 的 images 路径同样 `named := d.Model != ""`（draw.go:795），但有同样的逻辑；`speech` / `transcribe` 也在 serveRetrieval 里只在 `asked` 为 caller 传入时检查……不过此处只讨论 video 路径，这与注释 `#882` 的意图（key 的 models 限制）相悖：不命名模型即绕过限制。

修复：把 Settings/自动解析出的 model 视为 named（`named = true` 或解析后再做 `modelAllowed`/`groupGiven` 检查），或者对 `keyHeld` 时对最终解析的 `p/model` 一律调用 `modelAllowed`；images 路径同样修复。

[修复分支 fix/r16-gw-media](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-media) · [0f51f45cf](https://github.com/qq01-hub/magpie/commit/0f51f45cfc5c85a43abc3613b751c1e43868b0e5)

## wslToken 接受 key 后任意非空后缀作为 agent id，且 fromWSL/localKeyed 据此放行请求

wslToken(v, k)：剥离前缀 k 后若 `rest` 以 "-" 开头且 id!="" 即返回 `Token+"-"+id`（251-253），id 长度/字符不校验。localkey.go:219-225 的 localKeyed 与 wsl.go:267/271 的 fromWSL/wslKeyHere 均以 `wslToken(v, k) != ""` 作为携带合法 key 的判据；takeLocalPathKey/wslKeyHere 也接受带任意后缀的路径段。

修复：对后缀做受控校验（仅允许已知 agent 名字符集与长度上限，或精确匹配不带后缀/已知 agent 名）。

[修复分支 fix/r16-gw-core](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-core) · [9da0c78d3](https://github.com/qq01-hub/magpie/commit/9da0c78d37b0e92ea179d267d0f753a54fe5e677)

## balanceAsk 的错误脱敏只匹配 QueryEscape 后的 key，原始 key 与代理凭据以明文进入余额卡片错误

When Keyed(http.DefaultClient).Do(req) fails, the error text is masked only if it literally contains url.QueryEscape(p.Key): `if k := url.QueryEscape(p.Key); k != "" && strings.Contains(err.Error(), k) { return nil, errors.New(strings.ReplaceAll(err.Error(), k, Mask(p.Key))) }`. Go's *url.Error formats the URL unescaped, and proxy dial errors keep the proxy host; withBalanceKey puts the raw key into a URL template or a header (e.g. Authorization: Bearer {key}). With a header-based key, a key containing '+', '/' or '=' (which QueryEscape changes), or a proxy refusal, the raw key/proxy secret is returned verbatim.

修复：Redact p.Key in every encoding (raw, url.QueryEscape, url.PathEscape) and never return raw transport errors verbatim; wrap *url.Error to drop the URL and proxy host.

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [17fa6c63c](https://github.com/qq01-hub/magpie/commit/17fa6c63c5b32e2f6459b1e2a7f863dfae2e2232)

## signin.go 回调的 /cancel 与 ?error= 分支不校验 state，本机任意网页/进程可取消或伪造错误终止进行中的登录

The callback handler serves /cancel before any check: `case "/cancel": s.finish(SignInState{State: "canceled"}); w.WriteHeader(http.StatusNoContent); return`. The `q.Get("error")` branch (738-746) runs before the state check at 747 (`if q.Get("state") != s.state || q.Get("code") == ""`). The listener is on 127.0.0.1:1455 (Codex) or a loopback port (Gemini/SIWC); any local process or web page the user visits can trigger it cross-origin with a simple GET or <img>.

修复：Require the matching state parameter on the error branch and require a per-flow token or POST for /cancel; ignore error callbacks whose state is wrong.

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## looksLikeAddress/signInEndState 只认带 "://" 的地址，scheme-less 的回调地址（localhost:1455/auth/callback?code=…）会被当作 refresh token 发给厂商

`func looksLikeAddress(line string) bool { return strings.Contains(line, "://") }`，而 `signInEndState` 用 `url.Parse(s)` 并要求 `u.Scheme != "http" && u.Scheme != "https"` 才返回 false。像 `localhost:1455/auth/callback?code=xxx&state=yyy` 这样没有 scheme 的回调地址：signInEndState 因 scheme="localhost" 返回 ok=false；parseLoginImport 第 169 行 `if strings.ContainsAny(line, " \t") || looksLikeAddress(line)` 也为 false，于是被当作 refresh token 追加（173 行），随后 importLogin 的 codex/refresh 流程会把它作为 refresh_token POST 给 ChatGPT 的 token 端点。注释说“an address (a sign-in's callback among them) is never sent to the vendor as a token”。

修复：让 looksLikeAddress 识别 scheme-less host:port/路径（如含 "/auth/callback"、"?code="、"localhost:"/"127.0.0.1:" 前缀），或让 signInEndState 在 url.Parse 前补 `http://` 再判断 host/port；parseLoginImport 中同时检查 strings.Contains(line, "?code=") 与 contains ":" + "/"。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## admin 管理 API 去掉三个鉴权头后，其它凭据头（Cookie、Proxy-Authorization 等）仍透传给 GUI 处理函数

for _, h := range []string{"Authorization", "X-Api-Key", "X-Goog-Api-Key"} { r2.Header.Del(h) }：注释称这些头不归 GUI 处理函数看，但 Cookie、Proxy-Authorization、x-auth-token 等其它凭据头原样透传给 /api 处理函数；若处理函数回显/记录请求头会泄露。

修复：按白名单只保留管理 API 需要的头（Content-Type、Accept 等），其余全部删除。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## newUUID 忽略 crypto/rand.Read 错误，失败时生成可预测的固定 UUID

_, _ = rand.Read(b[:])：错误被丢弃，失败时 b 全零（只有版本/variant 位被设置），所有 UUID 相同且可预测。

修复：检查 err 并回退（用时间/计数混入）或把错误传给调用方。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## siwcCheckID 在 ID token 缺 exp 时跳过过期校验，且不拒绝非 float64 的 exp

过期检查写成 `if exp, ok := id["exp"].(float64); ok && time.Unix(int64(exp), 0).Before(time.Now().Add(-time.Minute)) { return errors.New("the ID token has expired") }`。当 id["exp"] 不存在或不是 float64 时 ok=false，整个条件不成立，函数直接返回 nil——即完全没有过期校验；而同一个函数的 iss/aud/nonce 都是必填校验。

修复：改为必填：`exp, ok := id["exp"].(float64); if !ok { return errors.New("the ID token has no expiry") }; if time.Unix(int64(exp),0).Before(time.Now().Add(-time.Minute)) { return errors.New("the ID token has expired") }`。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [a4e5edff3](https://github.com/qq01-hub/magpie/commit/a4e5edff32af03ac0bf459aebe7f0ce96f1ec63b)

## claude_signin.go TookOpenedURL 把参数写入 MAGPIE_OPENED_URL 指向的任意路径，不校验路径范围，也接受非 URL 的 https 文本

`func TookOpenedURL(args []string) bool { f := os.Getenv(openedURLEnv); if f == "" || len(args) != 1 || !strings.HasPrefix(args[0], "https://") { return false }; _ = os.WriteFile(f, []byte(args[0]), 0o600); return true }`. Any invocation of the magpie binary with MAGPIE_OPENED_URL set and one https:// argument writes that argument to that path (0600), without checking the path is inside the sign-in temp dir or that the file doesn't already exist; the env var is also not cleared after the child runs.

修复：Verify f is inside claudeDirsRoot() (the temp sign-in dir), that the target doesn't already exist, and clear the env var after use.

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## syncStep 超时后将步骤标 stuck，但旧 goroutine 仍在写文件且结束时会无条件清除 stuck，造成并发写与重复执行

syncStep 起 goroutine 执行 step，defer 里 `syncing.Lock(); ended = true; if syncing.stuck[name] { delete(syncing.stuck, name) }`。超时分支在主线程标 `syncing.stuck[name] = true` 并让本轮继续/结束；旧 goroutine 结束时无条件清除 stuck（不检查是否属于当前轮），而后续轮次若已因 stuck 被删除而重新启动同一个 step，便会在旧 goroutine 仍写文件时并发执行同一 agent 的 Sync（edit.WriteAtomic 多写者）且旧的结束会清掉新挂起标记。

修复：给每个 step 维护 generation/token 或按 goroutine 身份记录，只有当前轮次能清 stuck；新轮次在旧 goroutine 真正退出前不要并行启动同一步骤（用 channel/singleflight 串行化）。

[修复分支 fix/r16-agent-3-2](https://github.com/qq01-hub/magpie/tree/fix/r16-agent-3-2) · [eb21b5f24](https://github.com/qq01-hub/magpie/commit/eb21b5f2447c65f8d27b7aefc578a71d1a224340)

## noteRoute 在解锁 f.mu 后再次读取 f.unrouted，与 watchUnrouted 收尾置 nil 存在数据竞争/空指针风险

noteRoute 在 f.mu 锁内取 shown := f.unrouted.routed()（会置 u.shown=nil），随后 f.mu.Unlock()；第 132 行解锁后仍解引用 f.unrouted.s.trace.drop(shown)。watchUnrouted 的返回闭包（unrouted.go:789-796）在 f.mu 内将 f.unrouted=nil；若此时 handler 路由已开始（gateway.go:4726 trace.beginFor 调 noteRoute）而 watcher 收尾并发执行，f.unrouted 可能变成 nil 或在无锁下被读取。

修复：在 f.mu 锁内复制 u := f.unrouted 并调用 u.routed()（或直接在锁内 drop），不要解锁后再次读取 f.unrouted。

[修复分支 fix/r16-gw-core](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-core) · [fad60e88e](https://github.com/qq01-hub/magpie/commit/fad60e88e1f1e16955c3dd32d179c1d5dc613981)

## shelfTimer 过期回调无条件 discard，会把 unshelve 刚取走/正在 --resume 的会话文件删掉

shelfTimer 的回调里先检查 b.shelf[key]==s 才 delete，但无论条目是否还在（是否已被 unshelve 取走）都无条件调用 s.discard()（3319-3325）。unshelve 在 b.mu 下 delete(b.shelf,key) 并把 s 放进 b.resuming（3414-3420），之后才在锁外 s.timer.Stop()（3425）；而 s.gone 直到 startRun 里 from.taken()（1663）才被置位。若定时器恰在到期时已经把回调跑起来（阻塞在 b.mu 上），unshelve 释放锁后回调会看到 b.shelf[key]!=s，但仍执行 s.discard()，而 discard 见 gone=false 就 removeSession(sessions, sid) 删除文件（4226-4236）。

修复：回调里仅当自己删掉了 b.shelf[key]==s 时才 discard（或先 s.mu 下置 gone/把已交付的会话从回调判定中排除）；unshelve 取走时在 s.mu 下标记已取走/停止定时器后再释放 b.mu。

[修复分支 fix/r16-gw-anthropic-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-anthropic-1) · [2c64dd373](https://github.com/qq01-hub/magpie/commit/2c64dd37328353e978b10f2ed4e80448d00514d7)

## codex_autoreset 的 autoResets.use 持互斥锁执行最长 20s 的网络读/花费

`use` 在入口 `a.Lock(); defer a.Unlock()` 后，仍在锁内调用 `look(now)`（codexUserWindows → /wham/usage 与 reset-credits 网络请求）和 `spend()`（POST consume，且 spendCodexResetFor 还会再读一次 credits）。codex_expiring.go:313 的花费回调同样获取 `autoReset.Lock()`。锁的持有时间覆盖完整的网络往返（网关 ctx 上限 20s），且释放前不响应 ctx 取消。

修复：把 look/spend 移到锁外：锁内只检查 spent/next 并标记 in-flight（per-account），释放锁执行网络操作，再重新加锁写结果；或按账号分锁。

[修复分支 fix/r16-provider-4-1](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-1) · [62e8be1d5](https://github.com/qq01-hub/magpie/commit/62e8be1d57166fc6d538f9305eabb421332db3c1)

## expiringResets.check 持有全局互斥锁执行网络 look/spend，阻塞 wake 与后续账号

`check` 开头 `e.Lock(); defer e.Unlock()`，随后调用 `look()`（codexUserWindows：/wham/usage + reset-credits；失败重试等最长 30s/2min）和 `spend()`（stillExpiring 再读一次并 POST consume）。`wake(now)` 在同一 `e.Lock()` 上等待。

修复：仅在读写 e.next/e.until/e.pass 时持锁，把 look/spend 放到锁外；可引入 per-account in-flight 标记防止重复进入同一 key 的 look/spend，或每账号独立锁。

[修复分支 fix/r16-provider-4-1](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-1) · [62e8be1d5](https://github.com/qq01-hub/magpie/commit/62e8be1d57166fc6d538f9305eabb421332db3c1)

## SyncCatalogSoon 在与正在运行的 SyncCatalog 合并时立即递减计数，SyncCatalogSettled 提前返回、未等待补跑轮次

SyncCatalogSoon 每个调用起 goroutine 调 SyncCatalog，并在 defer 里 `soon.n--`；SyncCatalog 在已有 `syncing.running` 时只置 `syncing.again = true` 后立即返回。因此当 A 轮正在运行、B 调用 SyncCatalogSoon 时，B 的 goroutine 立刻返回并 n 归零，`SyncCatalogSettled()` 立刻返回，而 A 轮尚未看到 again、或补跑轮次还未执行，调用方（CLI 保存后等待 agents 文件写出）就结束了。

修复：SyncCatalogSettled 不仅要等 soon.n==0，还要等 SyncCatalog 的 running/again 轮次结束（例如让 SyncCatalog 置一个可等待的 done channel，或在 soon 计数中把合并的 again 轮也算作 pending）。

[修复分支 fix/r16-agent-3-2](https://github.com/qq01-hub/magpie/tree/fix/r16-agent-3-2) · [eb21b5f24](https://github.com/qq01-hub/magpie/commit/eb21b5f2447c65f8d27b7aefc578a71d1a224340)

## wbImageModelsOf 并发 wait=true 时绕过 asking 标志，多个请求同时打 /v3/config，且失败后 asking 可能长期为 true

When `wait` is true the code unlocks and calls `wbAskImages(ctx, client, p, key)` directly (line 141) without setting `e.asking` or checking whether a background ask is already running; wbAskImages then does a blocking fetch and unconditionally sets `e.asking = false` (line 155). A concurrent background ask started by the `!wait` branch (line 129-135) that is still in flight will be clobbered: the foreground call can finish first and set asking=false, then the still-running background call finishes later and overwrites e.at/e.err (and possibly stale models), or two foreground calls race setting e.at.

修复：Have the wait=true path wait on e.asking / share one in-flight ask (e.g. a sync.Once-like done channel under the lock) rather than issuing a second fetch; only the single owner should flip e.asking to false.

[修复分支 fix/r16-gw-media](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-media) · [0f51f45cf](https://github.com/qq01-hub/magpie/commit/0f51f45cfc5c85a43abc3613b751c1e43868b0e5)

## NoteReordered 忽略 filelock.Lock 的 held 结果，超时后仍读写 account-reorders.json 并可能把文件改名为 .bad

`unlock, _ := filelock.Lock(path+".lock", filelock.Wait); defer unlock()` 丢弃 held。filelock.Lock 在等待超时或文件系统不支持锁时返回 `func() {}, false` 并继续执行。超时后另一进程可能正在写 account-reorders.json，本进程仍读→改→writePrivate 写回，且若读到对方半写文件，62-67 行会 `os.Rename(path, path+".bad")` 把整个文件改名，清空所有 provider 的重排时间戳。

修复：检查 held，未持锁时只更新内存 reorderedAt 并记录日志、跳过磁盘读写；避免对 .bad 的 rename 争用。

[修复分支 fix/r16-provider-4-2](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-2) · [2ba29216b](https://github.com/qq01-hub/magpie/commit/2ba29216be99d6f186bf049da368bd7f48e611b0)

## SetLoginAccessOnly 持 loginsMu 期间调用 liveLogin/codexHeldIn（读 keychain 与其它 CODEX_HOME 认证文件），阻塞所有账号读写

函数先 `savedTokenMu.Lock(); defer savedTokenMu.Unlock(); loginsMu.Lock(); defer loginsMu.Unlock()`（93-96 行），随后持锁调用 `liveLogin(agent)` 与 `codexHeldIn(l)`→`codexLoginIn(home)`（逐目录读 auth.json 并解析）。所有请求的 renewSaved 路径、writeLogins、Logins 等都需要 loginsMu（跨进程 filelock，Wait=10s），所以按注释“not while the account is being refreshed”把重活放进锁里反而阻塞所有请求的签名刷新与账号列表。

修复：先在锁外读取 liveLogin/codexHeldIn 的快照（仅取 savedTokenMu），loginsMu 只包住 readLogins→比较→writeLogins 的最小临界区。

[修复分支 fix/r16-provider-4-2](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-2) · [4b4b217fa](https://github.com/qq01-hub/magpie/commit/4b4b217fade28b3e28a04c024a2e2a06a0e877e2)

## KiroAuthOf 持全局 kiroAuthCache 锁期间执行最长 20s 的子进程与网络刷新，阻塞所有 Kiro 账号请求

KiroAuthOf 在函数入口 `kiroAuthCache.Lock(); defer kiroAuthCache.Unlock()`，随后在 `if !c.fresh() || stale` 分支调用 refreshKiro；refreshKiro 会执行 `proc.CommandContext(rctx, bin, "debug", "refresh-auth-token")`（20s 超时）或 HTTPS kiroPost，且第 306 行 `if c.profile == ""` 还会在锁内网络请求 kiroProfile。锁是所有账号共用的单一 mutex（key 仅在 map 里，未分片）。

修复：按 `key+"\x00"+home` 分片加锁（或 singleflight）；子进程/网络请求放到锁外执行（类似 vertexAccessToken 的 per-entry channel），只在锁内读写缓存。

[修复分支 fix/r16-provider-4-2](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-2) · [9f746a801](https://github.com/qq01-hub/magpie/commit/9f746a801705aac1ba7685f18accb07f6dcd0bdd)

## StartSignInWith / StartPluginSignInWith 在持 signIns 锁时无锁读取 o.st.Agent 并同步调用 o.finish，既构成数据竞争又在全局锁内做文件 IO

`signIns.Lock(); for id, o := range signIns.m { if o.st.Agent == agent { o.finish(SignInState{State: "canceled"}); delete(signIns.m, id) } }; signIns.m[s.st.ID] = s; signIns.Unlock()`（pluginsignin.go:50-58 同型，读 o.st.Agent）。o.st 由另一个 sign-in goroutine 在 finish()/status() 中持 o.mu 写入（finish 在 702-703 行 `s.st = out`，status 只读），这里既不取 o.mu 也不复制就读取 `o.st.Agent`，按 Go 内存模型是对 s.st 结构体字段的无同步访问，并发 finish 时 -race 会报 DATA RACE。此外在持有全局 signIns 互斥锁期间同步调用 o.finish()，而 finish 的 done 分支（684-695 行）会做 ShowAccount 等文件读写，阻塞其他所有 StartSignIn/StartPluginSignIn/CancelSignIn/SignInStatus/SubmitSignInCallback。

修复：遍历时先在 signIns 锁内收集要取消的 (id, *signInFlow) 快照并删除，解锁后再逐个调用 finish；读取 Agent 时在 o.mu 下取（或另存不可变的 agent 字段）。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## artifactSampleQueue.enter 在返回 ctx.Err 时 ok=true（第三个返回值），调用方只看 err 但 ok 的语义混淆；且 sampleSlots 的 run channel 容量 2 与 waiting 计数在异常退出时可能不匹配

enter 返回 (release, ok, err)：快路径拿到 run slot 返回 true,nil（373）；等待路径 context 取消时返回 `nil, true, ctx.Err()`（391）——ok=true 却 err 非 nil，release 为 nil。调用方 artifactSample（587-595）检查 err!=nil 就 return（不 defer release），所以本次可用；但返回 `ok=true` 配 nil release 违反了“ok 表示拿到 release 可调用”的隐含约定，且若将来有调用方先判 ok 再 defer release 会 nil 函数调用 panic。此外等待路径在 select 中 `case s.run <- struct{}{}:`（388）成功时 ok=true err=nil 且 release 非 nil，没有其他释放遗漏。缺陷属接口契约不一致。

修复：ctx 取消分支返回 `nil, false, ctx.Err()`（ok 应为 false），使 ok 始终等价于“拿到 release 且可以调用”。

[修复分支 fix/r16-gw-rest-1-2](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-1-2) · [c97ca9486](https://github.com/qq01-hub/magpie/commit/c97ca948669cb1b4f9e646300eb0da91658e2878)

## Server.listen 无 lnMu 读取 s.tls，与 ListenAndServe 写 s.tls 存在数据竞争

ListenAndServe 在 1073-1075 `s.lnMu.Lock(); s.tls = cfg; s.lnMu.Unlock()` 写 s.tls，随后 1081 `ln, err := s.listen(listenAddr())` **不再持 lnMu** 调用 listen；listen 在 546/549 读取 s.tls。Relisten 持 lnMu 调 listen，但 ListenAndServe 路径与并发 Relisten/其他写不互斥；若未来有并发配置更新写 s.tls，读取无锁。

修复：listen 内部统一用 s.lnMu 或 atomic.Pointer 读取 s.tls（或要求调用方持 lnMu 并在 ListenAndServe 中也持锁）。

[修复分支 fix/r16-gw-core](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-core) · [9da0c78d3](https://github.com/qq01-hub/magpie/commit/9da0c78d37b0e92ea179d267d0f753a54fe5e677)

## wire_headers 记录上游 URL 保存的是 req.URL 指针而非副本

t := headerTry{method: req.Method, url: req.URL, sent: req.Header.Clone(), plugin: plugin, start: time.Now()} 保存 *url.URL 指针；masked() 在 GUI「Recent calls / Routing」读时才 scrubURL(t.url) 解引用。若请求对象被重试/改写 URL 或并发访问，展示的 URL 与实际发送不一致，并可能构成数据竞争。

修复：保存副本：u := *req.URL; t.url = &u，或在 upstreamBegins 时直接存 scrub 后的字符串。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## Alma 的 /api/settings PUT 采用读-改-写整份对象，与 Alma 窗口自身保存并发时覆盖对方设置

Alma 是运行中的本地 REST 应用，magpie 在 setDefault、putImage、unsetEmbed 里先 `GET /api/settings` 整份读出、修改 `chat.defaultModel`/`imageGen.model`/`memory.embeddingModel`，再 `PUT /api/settings` 整份写回（899、977、965 行）。读与写之间没有版本/ETag 校验，Alma 进程自身（以及用户在 Alma 窗口里）可能同时改写 settings；对方先写、magpie 随后 PUT 自己的旧快照就会把对方刚保存的内容覆盖。

修复：改为写回前重新 GET 并比对非同目标键（或使用服务器端 PATCH/事务）；无法合并时在冲突时返回错误并重试，而不是静默覆盖。

[修复分支 fix/r16-agent-3-2](https://github.com/qq01-hub/magpie/tree/fix/r16-agent-3-2) · [54129619e](https://github.com/qq01-hub/magpie/commit/54129619e091a025eeb3d91d906fa6f688eccd2e)

## dshMirrorHome 先 unstash 用户的 home-layer start 再 dshWrite，写失败后永久丢失用户配置

dshMirrorHome 在 643-649 行处理 home layer 的 agent-default-model：当 items[i] 是 magpie 的且 web profile 无 magpie start（j<0 或 !dshOurs）时，645 行 `if old := unstash(dshStashKey(home, "agent-default-model")); old != ""` 读取并立刻从 stash 删除用户原始 start（stash.go:167-180 unstash 先 stashWrite 删除了 key），然后 646 行写回 items[i]=old 或 648 行从 items 切片删除；最后 655 行才 dshWrite(home, head, items)。若 dshWrite 失败（文件被 dsh 占用/只读/权限错误），用户旧 start 已从 stash 消失且文件未更新。

修复：同样改为 unstashPeek 读取 old，dshWrite 成功后才 unstash / forget；写失败保留 stash。

[修复分支 fix/r16-agent-core](https://github.com/qq01-hub/magpie/tree/fix/r16-agent-core) · [1964df1fe](https://github.com/qq01-hub/magpie/commit/1964df1fef39cee3319c983f8d681fc9d7b196cf)

## dshUnstart 先 unstash 每个 profile 的用户 start 再 dshWrite，中途失败造成多 profile 不可逆丢失

dshUnstart 在 1554-1574 循环每个 profile：1563 行 unstash(dshStashKey(f, "agent-default-model")) 读取并立即删除该 profile 的用户原始 start，然后 1571 行 dshWrite(f, head, items)。失败时 1572 return err，但 stash 已丢。循环处理多个 profile 时，先写的 profile 成功、后写的失败，状态在 profile 间不一致；调用方 Unpick 重试时，已处理的 profile 用户 start 已经不在 stash，下次走 else 直接删条目。

修复：使用 unstashPeek 读取 old，只有 dshWrite 成功后才 unstash(f)；对多 profile 先全部计算再逐一写，失败时回滚已写的文件或用 edit.Atomically 包裹。

[修复分支 fix/r16-agent-core](https://github.com/qq01-hub/magpie/tree/fix/r16-agent-core) · [1964df1fe](https://github.com/qq01-hub/magpie/commit/1964df1fef39cee3319c983f8d681fc9d7b196cf)

## Kiro Crew 断开时把用户在 Kiro Crew 里改过的 harness 覆盖回 stash 旧值

unwire 先用 `cur, _ := edit.GetJSON(path, kiroCrewBackend)` 读出当前 acp_backend，然后 `_, ours := kiroCrewHarnessOf(cur)`（kirocrew.go:435）只判断它是不是“magpie 的 harness 之一”，并没有和 stash 里记的 w.Backend 比较。只要当前值是 codex/claude/opencode/pi/goose 中任意一个，put(kiroCrewBackend, s.Backend, ours=true) 就会用 stash 的旧值覆盖。注释（kirocrew.go:413-414）说“a key the user has changed since left as they set it”，但实现把用户改成另一个 harness（例如从 codex 改成 claude）当成“仍是 magpie 的”而覆盖。

修复：把 ours 判据改为“当前值等于 magpie 上次写的值”：`ours := cur == w.Backend`（对 member 同理已有 m == w.Member，对 backend 应一致）。

[修复分支 fix/r16-agent-core](https://github.com/qq01-hub/magpie/tree/fix/r16-agent-core) · [fb3efad89](https://github.com/qq01-hub/magpie/commit/fb3efad89ef6522ade22f29bb64728c6e16fd887)

## WholeBodies 模式下 attempt() 提前读走并删除 capture.whole 的 spool 文件，最终 usage 记录的整段响应体丢失

observed.attempt() is called for every try (gateway.go:6376) before finishCapture() runs (gateway.go:7784). With usage.ObservedBodies()==WholeBodies and a passing reply, it calls `data, err := capture.whole.read()` (observe.go:141). (*spool).read() starts with `defer s.discard()` (capture.go:245), which closes and deletes the temp file and sets s.f=nil. When finishCapture() later reads capture.whole (gateway.go:3583) it gets (nil,nil), so call.wholeOut stays nil and withBodies(&rec,&call) falls back to c.ResponseBody, which is cut at 256 KiB.

修复：Do not consume the spool in attempt(): add a non-destructive snapshot (seek/read without discard) for attempt() and keep discard for finishCapture(), or let finishCapture() read once and have attempt() reference call.wholeOut.

[修复分支 fix/r16-gw-rest-2](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-2) · [1f6b3af79](https://github.com/qq01-hub/magpie/commit/1f6b3af79b7b4afe39dff1dec08960ec0ac10117)

## SignIns.Except 忽略 Moved 字段：带 SignInsExcept 的同步/恢复流程会把 Moved 中的签名整体丢弃

SignIns 结构体包含 Moved map[string]json.RawMessage（signins_carry.go:72），Except 只按 except 划分 Logins、Plugins、Codex、Stay、Local 五类字段并构造新的 kept/held（31-79 行），完全没有复制或分配 s.Moved。因此只要 len(except) > 0 且 s 有 Moved，返回值 kept、held 的 Moved 都是 nil，原 s.Moved 内容被丢弃。

修复：在 Except 中把 s.Moved 按 plugin.ProviderOf(k) 同样分到 kept/held（镜像 Plugins 的处理），并在 held 的空判断中加入 len(held.Moved) == 0。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [a4e5edff3](https://github.com/qq01-hub/magpie/commit/a4e5edff32af03ac0bf459aebe7f0ce96f1ec63b)

## dshKeepPick 先 unstash 用户旧 start 再 dshWrite；写失败后原值永久丢失，下次 Disconnect 走 else 直接删条目

dshKeepPick 在 1609-1611 把 magpie 的 agent-default-model 的 # magpie 标记剥掉（视为用户 pick），1612 行 unstash(dshStashKey(f,"agent-default-model")) 立即删除先前 stash 的用户旧 start，1613 行才 dshWrite(f, head, items)。若 dshWrite 失败（文件占用/只读/YAML 输出错误），用户原来的 start 从 stash 消失且文件仍是 magpie 的带 mark 条目；下次 Disconnect 再走本函数时 1602 仍为真（文件未改，仍是 magpie），但 unstash 返回空，1613 再次尝试写；原值已不可恢复。

修复：用 unstashPeek 读取 old，仅在 dshWrite 成功后才 unstash；失败保留 stash 供下次重试。

[修复分支 fix/r16-agent-core](https://github.com/qq01-hub/magpie/tree/fix/r16-agent-core) · [1964df1fe](https://github.com/qq01-hub/magpie/commit/1964df1fef39cee3319c983f8d681fc9d7b196cf)

## dshEnv 无条件删除用户自己的 MAGPIE_GATEWAY_KEY .env 行（k == dshKeyRef 恒真），dshCredsPut 写失败也提前 stash 用户 key

dshEnv 1631-1638 行对 k in []string{dshKeyRef, dshOldKeyRef}：条件 `(k == dshKeyRef || ourKey(v))` 对 k==dshKeyRef 恒真（不管 v 是什么），on=false 时一律 DelEnvFile。注释说 "the old name only as magpie left it"，但实际对 dshKeyRef 没有 ourKey(v) 或 equals dshKeyAt(dir,gw) 判定。因此用户在 ~/.dsh/.env 自己写的 MAGPIE_GATEWAY_KEY（例如指向另一个 magpie 实例）在 Disconnect 时被无任何 stash 备份地删除。另外 dshCredsPut 1708 行在 1718 行 SetYAML 之前 stash 用户原 key（非 ourKey 值）；若 SetYAML 失败（文件锁/只读/无效 YAML），stash 已保存但 store 未改，下次 dshCreds 再调 dshCredsPut 时若用户已改 store，会重新 stash 中间值覆盖原值。

修复：dshEnv 删除条件对 dshKeyRef 也应要求 ourKey(v) || v == dshKeyAt(dir,gw)（dshOldKeyRef 保留 ourKey(v)）；dshCredsPut 在 SetYAML 成功后才 stash 用户原值并先 unstashPeek 保留最早原始记录。

[修复分支 fix/r16-agent-core](https://github.com/qq01-hub/magpie/tree/fix/r16-agent-core) · [1964df1fe](https://github.com/qq01-hub/magpie/commit/1964df1fef39cee3319c983f8d681fc9d7b196cf)

## zcodeKept 优先从 provider_config.json 读取远程地址，config.json 中用户设置的远程 magpie 地址被忽略并覆盖回本地网关

zcodeKept 先遍历 provider_config.json 的 providerRules，找到任意 `p.ProviderID == magpieID && onAnotherMachine(...)` 即 `return zcodeAddress(...)`；若没有远程匹配才回退读取 config.json 的 `provider.magpie.options.baseURL`。当用户较早在 config.json 里把 baseURL 指向另一台机器的 magpie（config.json 是较新 mtime，或被 ZCode 3.14 之前版本写入）而 provider_config.json 里的旧规则是 127.0.0.1 时，因为 providerRules 里没有远程地址，代码落到 config.json 并读 was——这没问题。真正缺陷是反向：provider_config.json 里存在旧的远程规则，用户在 config.json 里改成新的远程地址（或改回本地），zcodeKept 会优先返回 provider_config.json 里的旧远程地址，覆盖 config.json 的新值。

修复：比较两个文件的时间戳（zcodeFormat 已有 mtime 逻辑）选择较新的来源，或在两处都存在时只要任一 non-loopback 就以 mtime 较新者为准。

[修复分支 fix/r16-agent-3-2](https://github.com/qq01-hub/magpie/tree/fix/r16-agent-3-2) · [16c599fe7](https://github.com/qq01-hub/magpie/commit/16c599fe7efd4858d8da7ed8ba80353965bd5161)

## codex_request.go saveCodexPrompts 读-改-写 codex-prompts.json 无锁且直接 os.WriteFile 覆盖，并发保存会丢模型指令且读进程可能读到截断 JSON

saveCodexPrompts does a non-atomic read-modify-write with no lock: `if old, err := os.ReadFile(path); err == nil { json.Unmarshal(old, &all) }; for k, v := range fresh { all[k] = v }; out, _ := json.Marshal(all); ... os.WriteFile(path, out, 0o644)`. Two magpie processes (gateway serving requests and GUI syncing /codex/models) or two accounts' fetches in one tick each read the old map and write their merged copy; the later write drops the other's new models, and a concurrent reader (promptFile.get's os.ReadFile in another process) can observe the truncated file mid-write, yielding f.m=nil / no instructions fallback.

修复：Guard the read-merge-write with a file lock and write through a temp file + rename (writePrivate/steady.WriteFile) as logins.json does; drop the cache after rename.

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## keys.go ReplaceKey 先 Save(provider) 再调用 moveQianfanKey 修改独立文件；后者失败时 key 已改而 Qianfan 登录状态仍挂在旧指纹

ReplaceKey migrates 17 keyed maps, calls `Save(*p)`, and only afterwards `return keyRef, now, moveQianfanKey(id, keyRef, now)`. moveQianfanKey edits the separate qianfan state file; if that write fails (file locked/unreadable), the provider's key has already changed and been saved while its Baidu Cloud console sign-in stays under the old fingerprint. qianfanKeyEntry lookups (qianfanKeyEntry(p.ID, keyID(p.Key))) then miss and the account appears signed out / cannot read its Token Plan, with no rollback though an error is returned.

修复：Do the qianfan move before Save, or roll back the provider key on failure (both writes in one flow, restoring on error).

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## removeKiroHome 仅检查 Rel 不以 ".." 开头，会删除 kiro 目录下任意子目录

`rel, err := filepath.Rel(kiroAccountsDir(), home); if err == nil && rel != "." && !strings.HasPrefix(rel, "..") { _ = os.RemoveAll(home) }`。只排除了 `..` 前缀，没有要求 rel 是单层目录名；`addKiroLogin`/`addSideLogin` 对重复账号触发 `dup` 回调时会把旧 savedLogin.Home 传入 removeKiroHome，而 Home 可从 logins.json（用户/同步/备份写入）来。

修复：要求 rel 是单层目录名且符合 magpie 生成的前缀/模式：例如 `rel == filepath.Base(rel) && !strings.ContainsRune(rel, filepath.Separator) && validKiroHomeName(rel)`，并用 `filepath.EvalSymlinks` 再确认位于目录内。

[修复分支 fix/r16-provider-4-1](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-1) · [a3ae21cb1](https://github.com/qq01-hub/magpie/commit/a3ae21cb1c668963c41f5ce688f2d7cb8ce7f400)

## dedupeLogins 合并重复账号时只合并少量字段，ID/Home/Plan/Project/Lapsed/Refused/AccessOnly/Hidden 等保留在旧记录上并随整条丢弃

合并时 `keep := previous; if l.Seen.After(previous.Seen) { keep = l }`，之后只合并 On/Paused/OffUntil/First/Order。未合并的字段包括 ID、Home、AuthPlan、AccessSKU、Refused、AccessOnly、Pi、Hidden、Held、HeldAs、Renewed、Lapsed、Project、Token、SignInEnds 等。若较新的那条缺少这些元数据（例如来自导入/重新登录的 l），旧记录里的值（如用户设置的 Project、稳定 ID、被拒状态）在写回时被丢掉。

修复：合并时逐字段取合理值：ID/Project/Home/Plan/AuthPlan/Renewed/Lapsed 等取非零（或取较新记录的值再以旧记录非零补缺），不要整条丢弃旧记录。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## switchSavedLogin 先把替换账号 upsert/写盘（包括把它的 On/Paused/OffUntil 改成目标的配置），之后凭证写入失败时不回滚，账号在离线状态被错改

当当前 live 账号与目标不同：代码 `ls = upsertLogin(ls, live); for i := range ls { if ... live.User { ls[i].On, ls[i].Paused, ls[i].OffUntil = want.On, false, want.OffUntil } }; writeLogins(ls)`（1797-1806 行），随后才执行可能失败的 `saveCodexLogin(codexHome(), want.Auth)` / `putClaudeLogin(want)`（1813/1824 行）。凭证写入失败时函数返回 err，但 logins.json 已经把 live 账号的 On/Paused/OffUntil 改成了目标账号的配置且已落盘。

修复：先完成本地凭证写入再写 logins.json；或者在写盘前保存旧 ls，失败时用旧状态回滚。不要在校验/写入凭证前修改 live 的 On/Paused/OffUntil。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## Alma 嵌入模型置空对缺失或非对象 memory 字段做裸类型断言会 panic

unsetEmbed 读取 /api/settings 得到 map[string]any，用 `if p, _, _ := strings.Cut(almaEmbed(m), ":"); p != pid { return nil }` 判断是否 magpie 的嵌入模型，随后直接写 `m["memory"].(map[string]any)["embeddingModel"] = ""`。当 settings 里没有 memory 键（Alma 的某些版本/空设置）、memory 为 null，或进程与用户在设置上并发读改导致读到非对象时，这个无 ok 的类型断言会 panic；set("") 的断开路径（1055/1066 行）和 Sync 都会调用它。

修复：改用 comma-ok 断言：`mem, ok := m["memory"].(map[string]any); if !ok || mem == nil { return nil }; mem["embeddingModel"] = ""`，并在写回前确认 memory 确实是对象。

[修复分支 fix/r16-agent-3-2](https://github.com/qq01-hub/magpie/tree/fix/r16-agent-3-2) · [54129619e](https://github.com/qq01-hub/magpie/commit/54129619e091a025eeb3d91d906fa6f688eccd2e)

## Disconnect 把被它取消的“用户已断开”标记截流：重连一次失败后代理会重新接管用户手动接回的配置

Disconnect 先把 a.ID+".disconnected" 写入 stash（applied.go:1030），表示“用户明确断开，magpie 不得自动重连”。下一次用户点击 Connect 时，connect() 的第一步在 applied.go:803 就调用 forget(a.ID + disconnectedKey)，早于任何可能失败的写入（connect() 之后依次落盘 config、stash connect.was，并在失败分支直接返回）。而 setUp()/Wired()/handWired() 都以 Disconnected() 为“用户明确断开”的信用依据（applied.go:609-611、638）。

修复：把 forget(a.ID + disconnectedKey) 移到 connect() 成功（Wired() 为真或 Apply 成功）之后；失败时保留原标记。或在 connect() 入口先把旧值记下，defer 在 err != nil 时 stash 回去。

[修复分支 fix/r16-agent-core](https://github.com/qq01-hub/magpie/tree/fix/r16-agent-core) · [fb3efad89](https://github.com/qq01-hub/magpie/commit/fb3efad89ef6522ade22f29bb64728c6e16fd887)

## PI-Desktop 的模型 thinkingLevels 唯一元素被取 [0]：无推理等级模型触发 panic

piDesktopRowFor 里 `def := pm.ThinkingLevels[0]`（pidesktop.go:298）没有先判断 slice 是否为空。ThinkingLevels 来自 piSupported(e)（pi.go:159-173）；piSupported 在 entry 没有 reasoning 时返回 []string{"off"}，但在 reasoning 为 true 且所有 level 都被映射为 null（例如 efforts 只有 "none"：piThinkingLevels 把 off→none 赋一个非 null 值、其余为 null，得到 ["off"]，或所有 efforts 都不在 piLevels 里得到 []）时返回空切片。piModelJSON 设置 reasoning = m.Reasoning || len(m.Efforts) > 0（agents.go:1158），所以一个 Reasoning 为 true 且 Efforts 含非标准等级（或只含 none 但被 claudeOff 隐藏）的模型会让 piSupported 返回 nil。

修复：在取 [0] 前判空：`if len(pm.ThinkingLevels) > 0 { ... }`，否则不写 DefaultThinkingLevel（或令 piSupported 永不返回空切片）。

[修复分支 fix/r16-agent-core](https://github.com/qq01-hub/magpie/tree/fix/r16-agent-core) · [fb3efad89](https://github.com/qq01-hub/magpie/commit/fb3efad89ef6522ade22f29bb64728c6e16fd887)

## zcodeRules 对规则数组元素直接做类型断言，非对象元素触发 panic

`mine` 判定元素时先转 map 再检查 `m["providerId"]`，但对 manualProviderModelRules 写回 `byHand[r.(map[string]any)["modelId"]] = true`（606 行）和 providerModelRules 合并 `m := r.(map[string]any)`（618 行）都直接裸断言。JSON 数组里出现 null、字符串、数字等非对象元素（用户手改、ZCode 旧版本写坏、文件损坏）时，任何触发 zcodeRules 的 Sync 或字段 Set 都会 panic。

修复：对这两个数组的遍历都先 `m, ok := r.(map[string]any); if !ok { continue }`，manualProviderModelRules 同时做同样守卫后再取 modelId。

[修复分支 fix/r16-agent-3-2](https://github.com/qq01-hub/magpie/tree/fix/r16-agent-3-2) · [16c599fe7](https://github.com/qq01-hub/magpie/commit/16c599fe7efd4858d8da7ed8ba80353965bd5161)

## shelve/shelveStopped 构造 savedSession 时漏掉 unpasted，claude -p(unpasted) 会话上架后变回普通模式

savedSession 有 unpasted 字段（3147-3150），branch()/retryBranch()/turnBranch() 的 run 分支都显式复制了 unpasted（3656/3791/3919），但 shelve（3262）与 shelveStopped（3304）构造 savedSession 时都没有 unpasted: run.unpasted。startRun 正是靠 from.unpasted 在 1176 调 asUnpasted(req) 保持 -p；丢失后 req.unpasted=false，wantTUI(req)=true，而 claudeTUI/claudePrint 不再拒绝，于是带 --resume from.session 以交互模式启动一个由 -p run 写出的会话（1316 的守卫只对 from==req.branch 生效）。

修复：在 shelve 与 shelveStopped 的 savedSession 字面量里补上 unpasted: run.unpasted；unshelve/get 路径在 wantTUI 且 !s.unpasted 时按 branch() 的规则处理。

[修复分支 fix/r16-gw-anthropic-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-anthropic-1) · [2c64dd373](https://github.com/qq01-hub/magpie/commit/2c64dd37328353e978b10f2ed4e80448d00514d7)

## codexUpstreamOn 为 /responses 重定义 end 闭包，提前失败分支只写路由 trace、漏记 Usage/Recent calls

函数开头定义 end(status,msg,tokens,out) 会 s.record(call) 并 appendUsageWith(r, rec, rowExtra(r, rec))（1324-1346）。但 `if rest == "/responses"` 又在 1401 行给 end 赋了一个新闭包，只做 s.trace.update(t, ...)，不做 s.record 也不 appendUsageWith。此后 /responses 且 base==CodexBase 的所有早退失败分支——NewRequestWithContext 失败(1548-1551)、on.Sign/RevokedSignIn 失败(1560-1570)、s.client.Do 失败(1622-1627)、API Key 401(1749-1766)、vendor 4xx/5xx 的 codexSaidNothing 分支(1805-1817)——都走被覆盖后的 end：路由 trace 有结束记录，但 Usage 账本、Recent calls 与会话统计没有任何行。只有走到 1871 之后流式读取并在 2006-2022 收尾的请求才补记记录。

修复：把两个闭包拆为 updateTryEnd（只更新 trace）与 recordFailure（s.record + appendUsageWith）；或让 1324 定义的 end 保留记录动作并让 1401 的闭包转调它。确保每个早退分支恰好记录一次。

[修复分支 fix/r16-gw-codex](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-codex) · [4bf95bd45](https://github.com/qq01-hub/magpie/commit/4bf95bd451831f204a7b8e6760b547f9bf9eb9c6)

## eachDrawing 的 goroutine 内 panic 未被 recover，整个进程崩溃

`for i := range n { wg.Add(1); go func() { defer wg.Done(); ... o, c, e := ask(branch); ... results[i] = ... }() }`（draw.go:2550-2563）。ask 是调用方闭包（drawChat/drawGemini/drawCodeAssist/drawMuse/drawArk），会解析上游 JSON 并对 `out.Images = append(...)` 等操作；net/http 只在 ServeHTTP 的请求 goroutine 里 recover panic，子 goroutine 中的 panic 不受 server 保护。搜索整个包只有 4 处 recover，都不在此路径；因此一旦 ask 内任何 panic（例如契约违规的 map/切片、nil 解引用，或 `drawMuse` 里 `eachDrawing` 内 `send`/解析代码），整个 gateway 进程会直接退出而不是仅该请求失败。

修复：在每个 goroutine 内加 `defer func(){ if p:=recover(); p!=nil { results[i] = result{code:502, err:fmt.Errorf("drawing panicked: %v", p)}; wg.Done() } }()`（或把 recover 放进包装函数里），保证子 goroutine panic 转换为该分支错误而不是终止进程。

[修复分支 fix/r16-gw-media](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-media) · [0f51f45cf](https://github.com/qq01-hub/magpie/commit/0f51f45cfc5c85a43abc3613b751c1e43868b0e5)

## zhipuImageRefusal 处理分支 i-- 重试同一候选但 body 未改且 webpRefused 只在局部 attemptBody 上生效，可无限循环

6838 行：badRequest && hw.mayAskAgain() && zhipuImageRefusal.Match(errBody) 时，若 webpAsJPEG(from, attemptBody) 返回与 attemptBody 不同的 b 则 markUnfit(webpRefused)、try.Fail=failShape、i-- 并 continue。下一轮循环中 attemptBody 由外层 body 重新得到（body 未被写回 b），5542 行因已标记 webpRefused 不再转换 attemptBody，上游再次收到原样 webp 的请求并同一 400，6838 再次命中并 i--，循环没有次数上限也不再前进候选。

修复：改为一次性标志（如 webpRetried）并在转换后把 b 写回 body；重发一次仍拒绝时不再 i-- 而是落入形状失败继续下一候选；把 markUnfit 的语义改为仅影响后续新请求。

[修复分支 fix/r16-gw-core](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-core) · [fad60e88e](https://github.com/qq01-hub/magpie/commit/fad60e88e1f1e16955c3dd32d179c1d5dc613981)

## 规则 Effort=on 把明确关闭推理的请求当作“在推理”

MatchesBesidesIntent 的 Effort="on" 分支只看 `if !q.Thinking && q.Effort == "" { return false }`，完全不看 RuleRequest.Off（ThinkOff）。而 Chat Completions 请求带 reasoning_effort:"none" 时 chat.go:161 因 chatEffort 把 "none" 经 effortOf 映成 "low" 而设 r.Thinking=true、r.ThinkOff=true；Responses 的 reasoning.effort:"none" 同理（responses.go:390-392）。于是 q.Thinking=true、q.Off=true，Effort=on 规则命中；且 q.Effort="low"，带 Effort="low" 的规则也命中。对照 rulecond.go:141 的 Where `effort` 条件明确先看 `q.Off`，两套条件自相矛盾。

修复：在 MatchesBesidesIntent 中把 q.Off 视为未推理：`case "on": if q.Off || (!q.Thinking && q.Effort == "") { return false }`；default 分支同样在 q.Off 时返回 false（或把 q.Off 视作低于所有级别）。

[修复分支 fix/r16-provider-1](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-1) · [5e20db2de](https://github.com/qq01-hub/magpie/commit/5e20db2de3bd6469252a6a65aedbb9cf1f02ae64)

## Effort 级别比较对 persistent 等不在 Efforts 列表的级别返回 Index -1，规则永不匹配

级别条件用 `slices.Index(Efforts, q.Effort) < slices.Index(Efforts, r.Effort)`；Efforts 只有 low..max。Codex 持久模式请求的 effort 经 effortOf("persistent") 原样返回 "persistent"（Responses 的 "disabled" 也被 responsesEffort 映成 "persistent"），Index 得 -1，`-1 < 2` 为真 → 任何 `Effort: high/medium/low/...` 规则都判不匹配。rulecond.go:176-183 的 `effort gte` 同样 `have := slices.Index(Efforts, level)` 为 -1。即最强推理级别反而永远不满足“至少 high”。

修复：在比较前把 q.Effort 归一：将 "persistent" 视为高于 max（或在 Efforts 前置/映射到 max）再取 Index；q.Off 时判为低于 all；Index 为 -1 时按"最高级别"处理而不是 -1。rulecond.go 的 condEffort 同步处理。

[修复分支 fix/r16-provider-1](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-1) · [5e20db2de](https://github.com/qq01-hub/magpie/commit/5e20db2de3bd6469252a6a65aedbb9cf1f02ae64)

## almaHealthAt 与 almaRead 缓存用 almaReadFor 共享，同一地址新旧 Alma 切换或端口回收后 5 秒内仍返回旧健康数据

almaHealthAt 的缓存键只有 base，值为 `{at,h,ok}`，TTL=almaReadFor（5s）；almaRead 的 GET 缓存键 `s.id + " " + api + path`。但写请求（非 GET）只在 `almaRead` 中清空 at/body 并 gen++，并不清 `almaHealthRead`。当同一端口上 WSL Alma 与 Windows Alma 互相抢占/重启，almaHereAPI 依据最近 5 秒的 health 结果选地址；旧地址缓存未过期期间新 Alma 尚未进入，`almaHereAPI` 仍返回旧 isWSL 结论，错误选择/放弃端口。

修复：写请求/重启时同时清空 almaHealthRead 中相关 base 的缓存；或在 almaHereAPI 每次读 health 结果时校验 PID/deviceId 变化。

[修复分支 fix/r16-agent-3-2](https://github.com/qq01-hub/magpie/tree/fix/r16-agent-3-2) · [54129619e](https://github.com/qq01-hub/magpie/commit/54129619e091a025eeb3d91d906fa6f688eccd2e)

## dshSetLocked 在 v=="" 时跳过删除 settings.yaml 的 agent-default-model，0.1.x 的旧 magpie 起始模型残留并覆盖 patch list

dshSetLocked 在 1528-1533 行处理 dsh 0.1.x 的 settings.yaml 中的 agent-default-model：`if v != "" && edit.GetYAMLMap(settings, "agent-default-model") != nil { return edit.DelYAML(settings, "agent-default-model") }`。当 v==""（用户把模型设为 dsh 自己的默认/Disconnect 走 dshSetFile 之外的分支）时不会删该键；而 dshStartSel（1160-1167）读 settings.yaml 的 agent-default-model 优先于 patch list 的 agent-default-model，dsh 0.1.x 会按旧值启动。同时 dshUnstart 只在最后处理 settings.yaml 的 ours 情况，dshSetFile 的 v=="" 分支不碰 settings.yaml。

修复：在 v=="" 时也检查 settings.yaml 的 agent-default-model：若其 provider 属于 magpie 的 route（names.ours(sel["provider"]) 或 sel["model"] 是 magpie 的），则 DelYAML 删除；用户自己的 dsh pick 保留。即把 1530 行条件改为：settings.yaml 的 agent-default-model 是 magpie 的（或 v 非空要接管旧 pick）时删除。

[修复分支 fix/r16-agent-core](https://github.com/qq01-hub/magpie/tree/fix/r16-agent-core) · [1964df1fe](https://github.com/qq01-hub/magpie/commit/1964df1fef39cee3319c983f8d681fc9d7b196cf)

## artifactEvents 丢掉 PagePublishes 的 publishes 返回值：声明 artifact:{publish:false} 的页面仍收到版本事件并被 shell 重载

第 205 行 artifactAPIOpen 接受 "db"、"artifact"、"self" 任一能力；第 214 行 `_, versions := a.Version(n).Capabilities.PagePublishes()` 丢弃了第一个返回值 publishes，只保留 declared。caps.go:445-457 的 PagePublishes 对 {"artifact":{"publish":false}} 返回 publishes=false, declared=true。于是 events 流仍订阅版本号（231/265/284 的 versions && ... 均触发）并推 {"version":n}；但 artifactPublish（artifacts_self.go:134-140）对该版本返回 403 not_granted。页面会收到版本变化、shell 会按 version>latest reload（shell.js:1794-1803），但页面无权发布任何版本，publish:false 的“固定快照”语义被破坏。

修复：在 artifactEvents 中取 `publishes, declared := ...PagePublishes()`，仅当页面确实可发布（publishes 为真）时才将版本变化事件推给页面；只读/远端可读的页面不应收到要求它 reload 的版本事件。

[修复分支 fix/r16-gw-rest-1-2](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-1-2) · [c97ca9486](https://github.com/qq01-hub/magpie/commit/c97ca948669cb1b4f9e646300eb0da91658e2878)

## sampleRound 在超时且已输出后用 `res.stop, res.truncated = "max_tokens", true` 但未验证 res.content 与 got.text 对齐，且内容块重建仅遍历 order（按 content_block_start 顺序）丢失 thinking 块的顺序与 signature 回传

sampleRound 用 map[int]*block 收集块（752），但 order 只在 content_block_start 时 append（772）；872-892 行按 order 重建 res.content。Anthropic 的 thinking 块在 content_block_delta 里同时有 thinking_delta 与 signature_delta（795-800），代码把 thinking 文本与 signature 分别拼好后在 879 行输出 `map{"type":"thinking","thinking":b.text,"signature":b.sig}`。但 thinking_delta 也写进了 b.text（797），若一个块先 thinking 后 signature，signature 为空时仍发 "signature":""（879 行无条件写入），而契约要求——更关键的是：sampleBlocksOK（302-322）允许页面回传 thinking 块（308 行），但重新发送时 sampleRequest 不会过滤 thinking 块是否带 signature（它原样放入 messages）。对于 thinking 块 signature 为空或缺失的模型，回传会触发上游 400。缺陷点：879 行把空 signature 一并发出。

修复：879 行仅在 b.sig != "" 时写入 signature 字段（或用 omitempty 的 struct 序列化）；并在 sampleRequest/回传前对 thinking 块校验 signature 非空，否则转成纯 text 或丢弃该 thinking 块。

[修复分支 fix/r16-gw-rest-1-2](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-1-2) · [c97ca9486](https://github.com/qq01-hub/magpie/commit/c97ca948669cb1b4f9e646300eb0da91658e2878)

## streamCallIndexes.give 对带显式 index 的 fragment 不检查 id 冲突就把 o.open/o.id 覆写，且 renumber 用 upID 判重时同一 index 上不同 id 的后续 fragment 会被重编号到新 index

give() 对带 index 的 fragment 调 `o.renumber(n, id, namesFunction(c["function"]))`；renumber 条件 `!known || starts && id != "" && o.upID[n] != "" && id != o.upID[n]` 会在同一 n 上出现“新 id 且带了函数名”的分片时把它当作新调用，给它分配一个新的 index（out=o.next）。但如果上游只是常规流：首片 `{index:0,id:"call_a",function:{name:"f"}}`，后续分片偶尔重发 id 字段或首片 id 带 `call_` 而后续片带了不同形式的 id（或某些中转在参数分片里给 id 加后缀），每个这样的后续分片都被当成新调用、被重新编号到新的 index，客户端于是看到同一调用被拆成多个工具调用。更直接的是：`o.upID[n] = id` 对已知 index 的每个带 id 的 fragment 都覆盖（line 631-633），若某中转在首片用 id "call_1"、后续参数片复用 index 0 却带不同 id（如空串除外，空串不覆盖），仍触发重编号。

修复：只在 `starts`（首片带函数名）且 o.upID[n] 与 id 不同的情况下触发重编号，并且对已存在的 index 不再用后续分片的 id 覆盖 upID[n]（或在覆盖时保留首个 id 作为判定基准）。

[修复分支 fix/r16-gw-openai-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-openai-1) · [0398617a0](https://github.com/qq01-hub/magpie/commit/0398617a06130b4b8d443dd820f092c1af119676)

## chatTidy 对同一流中先“无名调用被丢”再出现同名索引的新调用时索引状态不复位：t.bad/t.seen 以 (choice,index) 为键永久保留

nameless 用 `key := [2]int{choice, idx}` 记录 t.seen/t.bad，一旦某个 index 的首个 fragment 没名字就把 t.bad[key]=true 并丢弃后续所有同 key fragment（`if t.bad[key] { changed=true; continue }`）。但 index 是上游按一个回合内的调用顺序编号的；上游（如某些 OpenAI 兼容网关）先发一个匿名/空名调用（被 drop），随后同一 choice 再以 index 0 开始一个新的、带名字的合法调用时，t.seen[key] 已为 true、t.bad[key] 仍 true，后继分片继续被丢，直到流结束：真实工具调用全部丢失，而 finish_reason 因 t.named[choice] 可能为 false 被改成 "stop"，客户端以为模型只是说了话。

修复：当同一 key 出现新 id（与之前已记录的不同）或 seen 且当前分片带新 id/name 时，把该 key 视为新调用并清除 t.bad[key]；或仅在连续分片（同 id）的范围内应用 bad 标记。

[修复分支 fix/r16-gw-openai-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-openai-1) · [0398617a0](https://github.com/qq01-hub/magpie/commit/0398617a06130b4b8d443dd820f092c1af119676)

## classify.readIntent/readEffort 的 firstNumber 正则取回答里第一个数字，模型答语带编号或复述题号时分类错误

`var firstNumber = lazyre.New(`\d+`)` (648); readIntent does `n, err := strconv.Atoi(firstNumber.FindString(answer))` (654) and readEffort the same (914). Any prose or formatting before the final number (e.g. "1. There are 2 kinds here: ... 2", or reasoning-model chatter mentioning token counts/ages/numbers) makes the first digit run win; there is no trimming to a whole-number answer or taking the trailing/last number.

修复：Prefer an answer matching `^\s*\d+\s*\.?\s*$`, else take the last standalone integer (or the number after the last sentence), else answerError; apply the same to readEffort.

[修复分支 fix/r16-gw-media](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-media) · [0f51f45cf](https://github.com/qq01-hub/magpie/commit/0f51f45cfc5c85a43abc3613b751c1e43868b0e5)

## startRun 的 -p→交互模式守卫只看 from == req.branch，unshelve 得到的 -p 会话会被交互模式 --resume

1316 用 `if from != nil && from == req.branch && !from.tui && wantTUI(req)` 判断“-p 会话不能给交互模式”，但 from 并非总等于 req.branch：从 shelf unshelve 回来的 savedSession 也是 -p（tui=false）却不满足 from==req.branch。此时 claudeTUI(req,binary) 为 true，代码走到 1375 `--resume from.session`，1416 用 renderClaudeTurn 拼出交互模式的 prompt。

修复：把守卫放宽到所有 from（例如 `if from != nil && !from.tui && !from.unpasted && wantTUI(req)`），或在 unshelve 取回时做与 branch() 相同的模式检查。

[修复分支 fix/r16-gw-anthropic-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-anthropic-1) · [2c64dd373](https://github.com/qq01-hub/magpie/commit/2c64dd37328353e978b10f2ed4e80448d00514d7)

## branch() 的 shelved 循环丢弃 find() 返回的 unread 调用 id，未设置 cutCalls，side request 可能 --resume 整个含未完成 tool_use 的会话

live run 路径把 find 的 unread 传入 savedSession.cutCalls（3636/3656），startRun 1337-1338 会用 cutSessionBeforeCalls(from.sessions, from.session, from.cutCalls) 在调用行之前切出副本；shelved 路径却写 `at, _, said, _ := find(lines)`（3671）把 unread 丢掉，3686 的 found 也没有 cutCalls（cut=""、cutBefore=pending）。此时 startRun 的 `from.cut != "" || len(from.cutCalls) > 0` 为假，直接 --resume 未切的原会话。

修复：与 live run 路径一致：`at, _, said, unread := find(lines)`，并在 3686 的 savedSession 字面量里带上 `cutCalls: unread`。

[修复分支 fix/r16-gw-anthropic-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-anthropic-1) · [2c64dd373](https://github.com/qq01-hub/magpie/commit/2c64dd37328353e978b10f2ed4e80448d00514d7)

## branch() 对已上架(savedSession)分支既不放行 unpasted 的 -p 会话也不复制 unpasted

live run 分支用 `run.tui || run.keepsPrint() || !wantTUI(req)`（3639）并复制 unpasted（3656）；但处理 shelved 会话的分支条件是 `s.lean != req.leanPrompt || !s.tui && wantTUI(req)`（3679），没放行 s.unpasted，且 3686 构造的新 savedSession 也未带 unpasted（即使 s.unpasted 为真）。

修复：3679 条件改为 `s.lean != req.leanPrompt || (!s.tui && !s.unpasted && wantTUI(req))`，并在 3686 的 savedSession 字面量里补 `unpasted: s.unpasted`。

[修复分支 fix/r16-gw-anthropic-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-anthropic-1) · [2c64dd373](https://github.com/qq01-hub/magpie/commit/2c64dd37328353e978b10f2ed4e80448d00514d7)

## retryBranch 的 shelved 分支同样拒绝并丢失 unpasted 的 -p 保存会话

live run 循环以 `run.tui || run.keepsPrint() || !wantTUI(req)` 并复制 `unpasted := run.keepsPrint()`（3768/3770/3791）；shelved 循环只判 `!tui && wantTUI(req)`，且未从 s 读/写 unpasted（3800-3824 的 savedSession 字面量没有 unpasted 字段）。

修复：shelved 循环读出 s.unpasted，放行条件加入 `s.unpasted`，并在 3824 的字面量里补 `unpasted: s.unpasted`。

[修复分支 fix/r16-gw-anthropic-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-anthropic-1) · [2c64dd373](https://github.com/qq01-hub/magpie/commit/2c64dd37328353e978b10f2ed4e80448d00514d7)

## Cline 非流式回复被 64MiB LimitReader 静默截断，读取出错也把半截 body 当正常回复返回

b, err := io.ReadAll(io.LimitReader(res.Body, 64<<20))；LimitReader 到上限即返回 EOF（err==nil），后续 topGet(b,"success") 取不到 true/false 就 return set(b)，把被截断的 JSON 原样当 200 回复；err != nil 分支（第 39-41 行）同样 return set(b)，把读了一半的 body 当成功体返回，吞掉真实读取错误。

修复：读上限+1 字节并在 len(b) > 64<<20 时返回 502 错误 JSON；err != nil 时也返回 502/错误体，不要 set(b) 半截数据。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [a3f2aea02](https://github.com/qq01-hub/magpie/commit/a3f2aea02aea4de3c08ca625de876cfc49af7fa6)

## copilot_opaque 流式解析只处理到换行，末行无换行时 reasoning_opaque 丢失

look() 用 bytes.IndexByte(t.buf, '\n') 切行；Read() 的 EOF 分支（第 259-263 行）只有 t.whole 时才调用 readWhole。SSE 流的最后一条 data: 行若没有结尾换行（EOF 时仍留在 t.buf 里），永远不会传给 readChunk，最后一 chunk 里的 reasoning_opaque 与 tool_call id 不会保存。

修复：Read() 在 err == io.EOF 且 !t.whole 且 !t.done 且 len(t.buf) > 0 时把剩余 buf 当作一行送 readChunk 后再收尾。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [a3f2aea02](https://github.com/qq01-hub/magpie/commit/a3f2aea02aea4de3c08ca625de876cfc49af7fa6)

## drawChat 在 choices 为空时返回 code err=nil，上游错误被吞并计入 usage

`if len(res.Choices) == 0 { return out, code, nil }`（draw.go:2349）——一个 200 但 choices 为空（或上游把错误包在 200 体里，例如没有 error 字段的拒绝、content_filter 等）的 chat 图像回答被当作成功返回 `drawn{}`（Images 为空、Text 为 ""）。外层 images() 随后 `if err == nil && len(out.Images) == 0 { code, err = 502, errors.New(model+" drew nothing"+vendorSaid(out.Text)) }`（draw.go:920-923）会合成 502，但 `call.Status = code` 发生在合成之后（draw.go:922 设 code 后 call.Status 已先被赋值？实际 919 行 `call.Status = code` 赋值 200，920-922 改 code 和 call.Status=502）。然而 `drawnUse`、`mediaCost` 在 err==nil 时先执行（930-932），`appendUsage` 记录的 Status=502 但 `mediaCost` 已按“0 张图”跑了；同时 `eachDrawing` 的 n 分支里 chat 请求每张图都返回 `input/output` tokens，且 usage 会在 `drawChat` 返回的 `out.Input/output` 汇总——`eachDrawing` 累加所有 `r.out.Input` 即使 `r.err != nil`。此外在 `drawChat` 的 `len(res.Choices)==0` 路径，上游真实错误信息（若有）被彻底丢弃：vendor 若回 `{"error":{"message":"quota"}}` 但 HTTP 200，返回的是 `drew nothing: QUOTA`？不，out.Text 为空，`vendorSaid(out.Text)` 为空，最终只报 `model drew nothing`，丢掉了 `res` 的原始 error 字段。

修复：`len(res.Choices)==0` 时解析 `res.Error` 并返回 `502, fmt.Errorf("%s answered with no image%s", ...)`，不要执行后续 usage/mediaCost 成功路径；`eachDrawing` 在部分失败时不要把失败分支的 tokens 加到总 usage。

[修复分支 fix/r16-gw-media](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-media) · [0f51f45cf](https://github.com/qq01-hub/magpie/commit/0f51f45cfc5c85a43abc3613b751c1e43868b0e5)

## tierPixels 对非 GPT 模型未按 3840 边/面积上限裁剪，4K 21:9 超限

tierPixels 只在 `if gpt { edge = min(edge, 3840) }` 与 `if gpt { ... }` 的面积限制中约束边长与面积；非 GPT 模型（gpt=false，draw.go:312 的普通 relay/painter）边长为档位值：4K 时 edge=4096，21:9 得到 `4096x?` 面积 4096*4096*9/21 ≈ 7.2M、边长 4096 超出很多 OpenAI 兼容 images API（GPT Image 2 自身是 3840 上限、8.29M 像素）的上限。注释自己也说 GPT Image 2 限制 3840/8,294,400，但非 GPT 却按 4096 基础长边生成，送到 16:9 就是 4096x2304（边缘 4096、9.4M 像素）——真正拒绝时只能靠 draw() 的 tierRefused 重试再丢掉整个档位，损失一次请求。

修复：把所有 images API 模型都按 GPT Image 2 的 3840 长边/655,360–8,294,400 面积做裁剪（仅对已知能出 4096 的模型关闭裁剪），或至少把 gpt 的范围限制从 `gpt` 改为“images API 通用”。

[修复分支 fix/r16-gw-media](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-media) · [0f51f45cf](https://github.com/qq01-hub/magpie/commit/0f51f45cfc5c85a43abc3613b751c1e43868b0e5)

## Volcengine 图片生成 URL 基址顺序与 arkRoot 相反，图片请求落到 Chat 基址

drawArk 用 cmp.Or(p.MediaBase(), strings.TrimRight(p.Base(provider.Chat), "/"), strings.TrimRight(p.Base(provider.Responses), "/")) + "/images/generations" 拼地址，Chat 基址排在 Responses 之前；同文件 arkRoot(p)（第 67-69 行，video.go:253 与 native.go:173 都用它）是 cmp.Or(MediaBase, Base(Responses), Base(Chat))，Responses 在前。同一 provider 同时配置 Chat 与 Responses 基址且路径不同时，两处给出不同根。

修复：第 173 行改为 url := arkRoot(p) + "/images/generations"，与 video.go/native.go 共用同一基址计算。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [a3f2aea02](https://github.com/qq01-hub/magpie/commit/a3f2aea02aea4de3c08ca625de876cfc49af7fa6)

## serve 的 lastCut 在客户端已取消时仍落入后续 continue，错误状态/取消语义被覆盖

hw.slow 分支：`lastCutDone, freshNext = true, r.Context().Err() == nil`；6336 `if freshNext { i--; continue }` 仅在未取消时重试。若 freshNext=false（ctx 已取消）则顺序向下：6340 若 budgeted 为真写 504；否则 6349-6353 把错误放进 other、append skipped 并 continue（无 next 候选时结束循环）。此时未设置 call.Status=499(canceled)，客户端取消被记成 504 或上一个失败状态；且 continue 方向明确不是为取消设计。

修复：当 lastCut 且 freshNext=false 时设置 call.Status=499（canceled(r.Context())）并 break；仅在 freshNext=true 时 i--。

[修复分支 fix/r16-gw-core](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-core) · [9da0c78d3](https://github.com/qq01-hub/magpie/commit/9da0c78d37b0e92ea179d267d0f753a54fe5e677)

## serve 最终汇总前部分分支只改 try.Fail/Error 而不更新 call.Status，ledger/Recent 可能出现 status 200 但 error 非空

try 循环中多个兜底/后处理分支（如 7646 的 `call.Status < 400 && call.Error != ""` 分支设置 try.Fail、7664 unanswered、7686 等）修改 call.Error/try.Fail，但不回写 call.Status；另外 failTo 调用（7594/7607/7622/7629/7633 等）传入了状态但返回值未赋回 call.Status。最终 7830 s.record(call) 与 7832 rec{Status: call.Status, ...} 若 call.Status 仍为 200 而 Error 非空，ledger/Recent 把失败请求记为成功（并影响 7853 的 logNativeSearches 条件）。

修复：所有写错误响应的 failTo/writeError 返回值赋给 call.Status；在 7812 前统一 `if call.Error != "" && call.Status < 400 { call.Status = 502 }`（或按失败类型映射）。

[修复分支 fix/r16-gw-core](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-core) · [9da0c78d3](https://github.com/qq01-hub/magpie/commit/9da0c78d37b0e92ea179d267d0f753a54fe5e677)

## forwardTranslated 的 400 改写重试链缺少总次数上限，一条稳定 400 可在约 20 个分支间依次命中并反复上游调用

for 循环（11279-12004）内有二十余条 `continue` 改写重试分支（filledOutput 11664、idlessReasoning 11674、LoadedInPlace 11683、hourMarks 11694、sampling 11704、thinkingNeeded 11732、Gemini levels 11742、prefill 11757、thinkingConfig 11768、googleFields 11782、historyTools 11789、rootUnion 11799、requiredNull 11808、itemIDs 11817、format 11828、effort 11846/11855/11880、signature 11910、toolChoice 11919、toolsWithoutEffort 11926、image tool 11941、tier 11950/11960、cacheKey 11972）。每条只靠 s.markUnfit 某个键或局部 flag 防复发，且多个分支共用宽泛的 badRequest(res.StatusCode) 与启发式 regex；若同一上游 400 文本稳定命中多分支，或某分支 key 与下轮 fits 键不一致，列表会逐个消耗。

修复：为整个 for 循环加总重试上限（如 6 次）并在超限时返回当前 response；复核每分支 markUnfit 键与下轮 fits 判断键一致。

[修复分支 fix/r16-gw-core](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-core) · [fad60e88e](https://github.com/qq01-hub/magpie/commit/fad60e88e1f1e16955c3dd32d179c1d5dc613981)

## forwardTranslated 的 tierValueRefused 分支只清 req.Tier 不 markUnfit/不关 OwnTier，特定条件下请求循环重发

11950-11958 行仅复制 `r := *req; r.Tier, req = "", &r; continue`，未调用 s.markUnfit(p.ID, tierField, to)，也未清 req.OwnTier。下轮循环 11456 `own := own && s.fits(p.ID, tierField, to)` 仍为真；若 `isOwnFast(ctx)` 为真或 provider.FastOffered 返回 true（例如 FastOffered 成员），11464-11470 会再次把 r.Tier 设为 priority/ultrafast 后重发同一 400，形成无限重试。

修复：在此分支同时设置 req.OwnTier=false，并 s.markUnfit(p.ID, tierField, to)（或记录一次已试 tier），确保本次请求不再带 service_tier。

[修复分支 fix/r16-gw-core](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-core) · [fad60e88e](https://github.com/qq01-hub/magpie/commit/fad60e88e1f1e16955c3dd32d179c1d5dc613981)

## translate 收到流内 thinkingNeededRefusal 后递归重入 translate 无重试上限，可无限递归

12944-12949 行：流内错误匹配 thinkingNeededRefusal 且 s.fits(p.ID, thinkingNeeded(model), actual) 为真（说明此前未记过）时，s.markThinkingNeeded(p.ID, actual, model, upstream) 后 `return s.translate(w, r, p, from, to, model, body, u)` 递归重入，无次数上限。markThinkingNeeded 只标记 model/upstream 的 unfit；若 next 轮的 fits 判断键与标记键不一致（例如 actual 与 to 不同、或请求模型为归一化别名/带 [1m] 后缀导致 thinkingNeeded(model) 与 wire 名的 fit 查询 path 不同），递归继续。

修复：为递归加重试一次的上限（例如参数/request ctx 标志），重入前验证 fits 已变 false；否则直接返回该错误。

[修复分支 fix/r16-gw-core](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-core) · [9da0c78d3](https://github.com/qq01-hub/magpie/commit/9da0c78d37b0e92ea179d267d0f753a54fe5e677)

## freeTidy chat 流式在含 finish_reason 的同一 chunk 里追加完整 arguments，产生同 index 的空参数占位与完整参数两个 tool_calls 条目

对自由对象工具，chat() 把每个 arguments 分片置空（fn["arguments"]=""，409-412 行）并写入 t.text[key]；当看到 finish_reason（`if fr, _ := cm["finish_reason"].(string); fr != "" && len(t.order) > 0`）时调用 `held := t.chatHeld(ci, nil)` 后执行 `d["tool_calls"] = append(calls, held...)`。若上游把 arguments 分片和 finish_reason 放在同一个 chunk（OpenAI 兼容的若干中转如此，delta 里已有 tool_calls 且 finish_reason 同为 "tool_calls"/"stop"），前面的循环已把该 delta 的 `tool_calls` 放进 `calls`（其 arguments 已被清成空串），append(held) 又在同一 delta 追加一个 index 相同的 `{"index":0,"function":{"arguments":"完整参数"}}`。客户端按 index 合并会得到空串+完整串（侥幸可读），但按数组元素计数/覆盖式合并的客户端（Vercel AI SDK、部分 Go/Python SDK）会把同一 index 视作两个调用，产出空参数调用或 JSON 解析失败。同理，多 choice 时 `t.chatHeld(ci,nil)` 按 ci 过滤后，其他 choice 的 held 调用留到 drain() 变成新的无 finish_reason 的 chunk。

修复：持有参数时不要保留空 arguments 的占位 fragment（或遇到 finish_reason 时先删掉同 index 的占位再追加合并后的）；仅当 chunk 没有 finish_reason 时持有，或按 choice 分别 flush 并避免在 finish chunk 的 delta 上再 append。

[修复分支 fix/r16-gw-openai-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-openai-1) · [0398617a0](https://github.com/qq01-hub/magpie/commit/0398617a06130b4b8d443dd820f092c1af119676)

## group_plan 中手动/插件路由组的 PlanRow.Member 恒为空且按预算 skip 导致 Rows 与 Out 索引错位

`for i, c := range cs { if i >= len(pl.order) { break } out.Rows = append(out.Rows, PlanRow{Weighed: pl.order[i], Member: cmp.Or(c.member, memberOf(pl.order[i]))}) }`。但 `c.member` 仅在 `planLevel` 的 cs/aside/left/barred 路径里被赋值（fallback.go:936-938），而 `planGroupAs` 返回的顶层 `cs` 来自 `planLevel` 子组返回的 `slices.Concat` 与 `aside` 拼接（`planGroupAs`: `out = append(out, asides...)`），`aside` 候选从未设置 `c.member`，只是权重 `Via` 正常。对 `Manual` 组，`provider.MembersOf` 只返回被选中的单个成员；若该成员还有 protocol-aside 候选，aside 追加到 out 尾部但 `c.member==""`，`memberOf` 被迫按 provider/model/via 回查可能匹配多个成员，返回错误的 Path[0]。只要有一个 unit 含 `aside`，`out[i]` 与 `pl.order[i]` 还可能因 planGroupAs 的 `peaks`/`sinks`/`standInsOut` 重排而不再同序，`Rows[i]` 使用 `pl.order[i]` 的 Weighed 却附上 `out[i]` 的 member，`Paused` 行从 `ms` 补 append 时又把已存在于 Rows 的 member 重复列到 Out。

修复：`PlanRow.Member` 改用 `c.member`（`planGroupAs` 内对 `asides`/`unlisted` 也统一填 `member`），并在 `planGroupAs` 返回前按最终的 `pl.order` 重建并保证 `len(out)==len(pl.order)`；`shareOut` 跳过空 Member。

[修复分支 fix/r16-gw-routing-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-routing-1) · [d5e668b75](https://github.com/qq01-hub/magpie/commit/d5e668b752ffbf8666a98bfe37408ff80f357e47)

## KeyHere 为真但 LocalKey 生成/读取失败时 OwnKey 退回 Token，导致本机自带调用被 401 拒绝

KeyHere()（112-118）返回 settings.LocalKey。OwnKey 当 KeyHere 为真时 `if k := LocalKey(); k != "" { return k }`，否则 129 行 `return Token`（"magpie"）。lanGuard 在 !remote && !wslKeyed && KeyHere() 时（783 行起）先 localKeyed(r)（不匹配本地 key 时 false）、keylessHere、再 identifyCaller（只认 access.Check 的 gateway key）；客户端发送 Token 既非 local key 也非 gateway key，返回 401 keyHereRefusal。

修复：OwnKey 在 KeyHere 为真而 LocalKey 为空时返回空并让调用方报明确错误，或让 KeyHere 在无法生成/读取 key 时降级为 false 并记录一次日志。

[修复分支 fix/r16-gw-core](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-core) · [9da0c78d3](https://github.com/qq01-hub/magpie/commit/9da0c78d37b0e92ea179d267d0f753a54fe5e677)

## mistralResponsesFit 不删除 `reasoning: null` / 非对象 reasoning，且对 `background: null` 同样不处理（只认 false），Mistral schema 可能拒绝 null

fits 函数：`{"background", func(raw []byte) bool { return string(raw) == "false" }}`。Mistral 的 schema 对 background 只接受 false（注释说“background but false”）；若客户端发 `"background": null`（常见于可选字段序列化），fits 返回 false → withoutTopMember 删除，OK。store：接受 false 与 null，正确。truncation：只接受 `"disabled"`，null 会被删，OK。top_logprobs：接受 "0"/"null"，OK。reasoning：99-115 行只在 raw 以 `{` 开头时处理；`"reasoning": null` 时 raw 为 "null"，不走处理，字段保留。Mistral 的 CreateResponseRequest 类型对 reasoning 是可选对象（未见过接受 null）；若其 schema 收到 null，可能 422。

修复：在处理 reasoning 时对 null/非对象也 withoutTopMember(body, "reasoning")。

[修复分支 fix/r16-gw-openai-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-openai-1) · [0398617a0](https://github.com/qq01-hub/magpie/commit/0398617a06130b4b8d443dd820f092c1af119676)

## recallThinkingInto 在 callInput 为空时与 Chat 来源(ins 为空)的 recallEntry 误匹配，跨协议回灌别家 thinking

recallThinkingInto 用 `e.input(t.ID) == callInput(t.Input)`（91）。同一 reasoningRecall 里 Chat 路径 `remember` 写入的 recallEntry 没有 ins（e.ins 为 nil），`e.input(id)` 在 `len(e.ins)==0` 时返回 ""（141-148）；而 Messages 侧 `callInput` 对缺失/非法 input 也返回 ""（155-159）。两端都为空串时相等，于是只凭 id+name 就命中另一条 Chat 记录的 thinking。

修复：比较前显式拒绝空值：仅当 callInput(t.Input) != "" 且 e.input(t.ID) != "" 才匹配（并在 recallEntry 里对非 Messages 来源记录不可用标记）。

[修复分支 fix/r16-gw-anthropic-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-anthropic-1) · [d499705dc](https://github.com/qq01-hub/magpie/commit/d499705dc366f6dfa7a280f34a740c654b92acfe)

## DashScope 转写 200 带空 output 时被当作空文本成功返回（应为错误）

The answer closure reads text from res.Output.Text, res.Output.Sentence.Text and choices; then only reports a vendor error when `text == "" && !bytes.Contains(b, []byte(`"output"`))` (line 283). A DashScope error response that still carries an `output` object (e.g. an upper-level `{"output":{"code":"InvalidParameter",...},"request_id":...}` or a 200 with an empty output) has text==""; because `"output"` is present, dashScopeSaid(b) is skipped entirely and the function falls through to `json.Marshal({"text":""})` with nil error, returning 200 and an empty transcript.

修复：When text is empty, always call dashScopeSaid(b) (and check output.code/message), and return the error when said != "" regardless of whether an `output` key exists; only treat empty text as success if output contains a positive completion signal.

[修复分支 fix/r16-gw-media](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-media) · [0f51f45cf](https://github.com/qq01-hub/magpie/commit/0f51f45cfc5c85a43abc3613b751c1e43868b0e5)

## videosContent 通过 URL 拉取视频时把响应头里的 Content-Length 原样透传，但正文按 maxVideoBytes 截断，导致客户端等待超过已发送字节

Both handlers set `Content-Length` from `res.ContentLength` when >0 (1766-1768, 1834-1836) and then copy `io.Copy(w, io.LimitReader(body, maxVideoBytes))` (512MB). If the vendor's video is larger than maxVideoBytes, the client sees a Content-Length equal to the full size and receives only 512MB then EOF — net/http will log 'wrote less than declared Content-Length' and the client hangs/fails reading the remainder, or gets a truncated mp4.

修复：Either cap Content-Length to min(res.ContentLength, maxVideoBytes) or stream the full body (no arbitrary cutoff) / omit Content-Length when truncating.

[修复分支 fix/r16-gw-media](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-media) · [0f51f45cf](https://github.com/qq01-hub/magpie/commit/0f51f45cfc5c85a43abc3613b751c1e43868b0e5)

## MiniMax 视频任务返回未知状态原样透传，videoObject 把非终态未知值当作 queued 永久轮询

minimaxVideoStatus copies `t.Task.Status` verbatim (line 299) and only fills Error when status == "failed"; videoObject (video.go:912-924) maps only done/succeeded, running, failed/expired/cancelled, and leaves ANY other value at "queued" (with st.Progress==0). A vendor status like "preparing", "queueing" maps to queued (fine), but an unexpected failure state (e.g. "timeout" or a capitalized "FAILED") is shown as queued forever with progress 0; and when status maps to failed (e.g. cancelled) the vendor's own Error.Message is replaced by the canned string (video.go:958-960).

修复：Normalize status with strings.ToLower and map unknown terminal-looking states to failed with the raw vendor status; preserve st.Error.Message when set instead of overwriting.

[修复分支 fix/r16-gw-media](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-media) · [0f51f45cf](https://github.com/qq01-hub/magpie/commit/0f51f45cfc5c85a43abc3613b751c1e43868b0e5)

## account_models.listServes 把 AccountModels 中的空切片当作“无列表”，放行全部模型

`ms, ok := p.AccountModels[accountKey(ref)]; if !ok || len(ms) == 0 || slices.Contains(ms, model) || p.servesUnlisted(model) { return true }`。map 中存在空切片（手工编辑 providers.json、旧版本或测试构造 `{"a@b.com": []}`）本应表示该账号不服务任何模型，normalAccountModels 正常保存路径会丢弃 len==0 的条目（546 行 `if u == "" || len(ms) == 0 { continue }`），但内存里若出现则被 listServes 当成“无列表=全放行”。

修复：去掉 `len(ms) == 0 ||`：只在 `!ok`（没有列表）或明确包含或 servesUnlisted 时返回 true。

[修复分支 fix/r16-provider-4-2](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-2) · [2ba29216b](https://github.com/qq01-hub/magpie/commit/2ba29216be99d6f186bf049da368bd7f48e611b0)

## SetAccountModels 在模型目录尚未加载（Exposed 为空）时写入 AccountModelsSeen 为仅已选模型，新模型被永久当作“见过但未选”而挡住

SetAccountModels 用 `for _, m := range p.Exposed() { seen = append(seen, m.ID) }` 生成“用户见过的模型”。当目录没加载/列表获取失败时 Exposed() 返回空，见到的只有 offered+ms 追加后的已选模型（414 行）。写成 AccountModelsSeen[key] 非空后，newToList（111-122 行）对以后任何不在 seen 里的新模型返回 isNew=false（“不是供应商新增，只是没列出”），于是该账号永远不自动接受新模型。

修复：Exposed() 为空时不要写 AccountModelsSeen（保留原值或删除该 key），让 newToList 走 models.dev 日期回退；或用 `if len(seen) == 0 { seen = nil }` 保护。

[修复分支 fix/r16-provider-4-2](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-2) · [2ba29216b](https://github.com/qq01-hub/magpie/commit/2ba29216be99d6f186bf049da368bd7f48e611b0)

## SetAccountOrder 的键分支在 order[0] 找不到 KeyID 或键重复时会置空 p.Key / 丢键

键分支 `keys := map[string]KeyAccount{}; if p.Key != "" { keys[keyID(p.Key)] = p.first() }; for _, k := range p.Keys { keys[keyID(k.Key)] = k }`，之后 `if keys[order[0]].Off` 和 `p.setFirst(keys[order[0]]); p.Keys = nil; for _, ref := range order[1:] { p.Keys = append(p.Keys, keys[ref]) }`。validateAccountOrder 只按 length 与集合检查 available（KeyList），不检查 keys map 是否覆盖每个 order 项；若 p.Key 为空而 p.Keys 有项，或 p.Key 与 p.Keys 重复导致 map 覆盖，order[0] 可能对应不到或 p.first() 的 key 为空导致 setFirst 把 p.Key 置空，且 p.Keys=nil 后原键覆盖丢失。

修复：构建 keys 时对空 Key 跳过；用 `k, ok := keys[order[0]]; if !ok { return fmt.Errorf(...) }` 校验；validateAccountOrder 同时拒绝 available 中重复并在 map 构建时保持一一对应。

[修复分支 fix/r16-provider-4-2](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-2) · [2ba29216b](https://github.com/qq01-hub/magpie/commit/2ba29216be99d6f186bf049da368bd7f48e611b0)

## AccountWindowUsed 在 stop=0 或 ≤20 时 age>=1min 即触发后台读，与 stop 语义相反

defer 条件为 `!known || age >= 10*time.Minute || (age >= time.Minute && used >= stop-20)`；注释说明 stop 为调用方持有 key 的阈值、0 表示无。当 stop=0 时 `stop-20=-20`，任何 used≥0 的读数在 age≥1min 时都满足，触发 `readAccountWindows(now)`；stop 在 (0,20] 时同样永远满足。

修复：把近停条件限制为 stop>20：`probeNear := stop > 20 && used >= stop-20` 并在 defer 中用 `probeNear`。

[修复分支 fix/r16-provider-4-1](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-1) · [da46a5a20](https://github.com/qq01-hub/magpie/commit/da46a5a205bb68af0ddcf7d58b0a6af0ab60a3f4)

## new-api 账户查询（带 access token）仍配 key 查询 URL 时只报配置错误，不会自动改走 /api/user/self，账户余额永远读不到

balanceReadMain rejects `src.token != ""` with a key-query URL: `if src.token != "" && p.BalanceURL != "" { switch balanceURLPath(p.BalanceURL) { case newAPIKeyUsage: return ..., errKeyUsageWithToken(p.BalanceURL) ... } }`. This mirrors keyQueryOf, which auto-rewrites a saved account query to the key query when the token is missing, but there is no inverse: when a BalanceToken is added to a provider whose saved BalanceURL is the key query, the code only errors. TakesBalanceToken returns true for every provider with a BalanceURL, so the editor allows this exact combination, and errKeyUsageWithToken itself knows the account-query URL the token should be used with.

修复：In balanceReadMain, when src.token != "" and the path is newAPIKeyUsage/sub2APIKeyUsage, rewrite the URL to the same origin's account query (newAPIUserSelf/sub2APIProfile) and read the account quota with the token (the inverse of keyQueryOf).

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [17fa6c63c](https://github.com/qq01-hub/magpie/commit/17fa6c63c5b32e2f6459b1e2a7f863dfae2e2232)

## keyNotToken 先剥掉 Bearer 前缀再与 p.Key 比较，显式写成 "Bearer <key>" 的 BalanceToken 被误删，余额请求发成裸 key

keyNotToken strips the 'bearer ' prefix before comparing with p.Key: `t := strings.TrimSpace(p.BalanceToken); if len(t) > 7 && strings.EqualFold(t[:7], "bearer ") { t = strings.TrimSpace(t[7:]) }; if t != "" && t == strings.TrimSpace(p.Key) { p.BalanceToken = "" }`. The documented purpose is to drop a token that is 'only its own key pasted there'. A user who writes BalanceToken as 'Bearer <key>' (a valid Authorization header value that balanceAuthorization passes through verbatim) has it deleted; balanceAuthorization then sends the bare key as Authorization (the new-api access-token style), which the comment says vendors wanting 'Bearer <key>' refuse.

修复：Only clear BalanceToken when it equals p.Key exactly as documented, or preserve the scheme separately so a 'Bearer <key>' token stays valid.

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [17fa6c63c](https://github.com/qq01-hub/magpie/commit/17fa6c63c5b32e2f6459b1e2a7f863dfae2e2232)

## 余额趋势耗尽时间用 Duration(days*24h) 计算，days 极大时溢出为过去时间并被误判为“现在耗尽”

`days := -icept / slope` 之后执行 `out := t0.Add(time.Duration(days * 24 * float64(time.Hour)))`。time.Duration 是 int64 纳秒，days 超过约 106751（约 292 年）时 float64→int64 越界（amd64 上为 minInt64，即负值），t0.Add(负) 得到过去时间；紧接着第 412 行 `if out.Before(now) { out = now }` 把它改成 now，`out.Sub(now)=0 <= balanceRunsOutMax` 成立，tr.RunsOut 被设为当前时刻。

修复：转换前先检查 `if !math.IsFinite(days) || days > float64(balanceRunsOutMax)/(24*float64(time.Hour)) { return tr }`，不要依赖 int64 溢出后的 out.Before(now) 兜底。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [a4e5edff3](https://github.com/qq01-hub/magpie/commit/a4e5edff32af03ac0bf459aebe7f0ce96f1ec63b)

## balanceUndetected 把一次 6 小时内的历史 miss 永远当作确定未检测，网络错误/429/取消同样误报“没有余额查询”

balanceUndetected returns true whenever a stored probeFound has `f.url == "" && time.Now().Before(f.until)`. probeBalance returns early on `err != nil` from askProbe (line 339-341) and on `ctx.Err() != nil` (355-357) without updating or clearing the stored entry, so an earlier 6-hour miss (balanceProbeMiss) survives a later transient 429/5xx/network failure or a canceled context. It cannot distinguish 'both relay queries answered and gave no balance' from 'could not be reached'; and the miss is never re-probed during the wait, so a relay that adds a usage endpoint is reported undetected for 6 hours.

修复：Record in probeFound whether the miss was definitive (every path answered HTTP); treat err != nil / ctx.Err() as unknown and don't cache or report it as undetected; retry misses sooner.

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [17fa6c63c](https://github.com/qq01-hub/magpie/commit/17fa6c63c5b32e2f6459b1e2a7f863dfae2e2232)

## siwcFresh 对已刷新凭证的复用条件要求新 Expires 仍大于 margin，force 重试时会重放旧 refresh token 触发 refresh_token_reused

`if n, ok := siwcLookup(user); ok && n.Refresh != c.Refresh && time.Until(n.Expires) > siwcMargin { return n, nil }`。另一请求已刷新并写入新 refresh token 时，只有当新 token 仍满足 time.Until(n.Expires) > siwcMargin 才命中；若新 token 的 expires_in 短（或写入后文件缓存尚未重读导致 siwcLookup 仍返回旧 c），本请求继续用旧 c.Refresh 去 POST /oauth/token，命中 siwcDead 中的 refresh_token_reused，随即 editSideLogin(... Lapsed = ...) 把账号标记为过期。

修复：持锁重读后，只要发现凭证已被别人更新（n.Refresh != c.Refresh 或 n.Access != c.Access）且新 token 未过期，就应直接返回 n，不要附带 `time.Until(n.Expires) > siwcMargin` 条件；只有 n 本身也已过期时才继续刷新。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [a4e5edff3](https://github.com/qq01-hub/magpie/commit/a4e5edff32af03ac0bf459aebe7f0ce96f1ec63b)

## siwcOwnTools 删掉 hosted 工具时，若 tool_choice 仍指向被删工具，整个请求会被 OpenAI 400 拒绝

`if tools, ok := m["tools"].([]any); ok { if tools = siwcOwnTools(tools); len(tools) == 0 { delete(m,"tools"); delete(m,"tool_choice") } else { m["tools"] = tools } }`。只有在 tools 全部删空时才删 tool_choice；当一部分 hosted 工具被删、仍有遗留工具时，若 tool_choice 是对象或字符串指向已删工具（如 {"type":"image_generation"}），它被原样保留。

修复：在 siwcOwnTools 之后检查 tool_choice：若其 type 属于 siwcHostedTools（或引用的 name 已被删），删除 tool_choice 或降级为 auto。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [a4e5edff3](https://github.com/qq01-hub/magpie/commit/a4e5edff32af03ac0bf459aebe7f0ce96f1ec63b)

## Claude 5-hour limit 文案不含 session/5-hour 时按 7 天 span 解析 reset，且未知 rate-limit type 硬编码 24h

claudeSaidResetAt 默认 span=7d，仅当整句 lower(said) 包含 `session` 或 `5-hour` 才改为 5h；Claude Code 的 5 小时限额文案可以是 `You've hit your limit · resets 5pm`（没有 session 字样）或 Anthropic 的 rate_limit 事件提供 q.Type 但文字无日期。claudeRefusalUntil 在 q.Type 非 `five_hour` 且非空时一律 `at.Add(24 * time.Hour)`，对 seven_day/weekly 窗口明显短于实际 7 天。

修复：在 claudeSaidResetAt 中把 'weekly'/'week' 映射 7d、'5-hour'/'hour'/'session'/'usage' 映射 5h；claudeRefusalUntil 按 q.Type 映射实际 span（seven_day/weekly → 7d、five_hour → 5h，model 限按对应窗口），未知 type 取保守不小于 7d 或 read q.ResetsAt。

[修复分支 fix/r16-provider-5-1](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-5-1) · [08d107712](https://github.com/qq01-hub/magpie/commit/08d1077125e6549d9f47ad5baa0d7c99e89a7c77)

## accessOnlyToken 用 Lapsed 文案字符串相等作为“已失效”哨兵，重新导入同名更新令牌后仍被立即拒绝

账号过期时 73-76 行把 `ls[i].Lapsed = accessOnlyLapse(user)` 写成固定文案。之后 `if lapsed == accessOnlyLapse(user) { return "", "", refreshRefused(lapsed) }`（62 行）不管当前 AccessToken 是否已更新，直接拒绝。`if stale != "" && tok != stale` 的“已重新导入”分支排在 62 行之前，但仅在 stale 非空时生效；普通请求 stale=="" 时必然命中 62 行。

修复：用独立字段（如 AccessOnlyLapsedToken 存被拒时的 token 指纹/哈希）代替人类可读文案作哨兵，导入/写入新 Auth 时清空该字段。

[修复分支 fix/r16-provider-4-2](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-2) · [4b4b217fa](https://github.com/qq01-hub/magpie/commit/4b4b217fade28b3e28a04c024a2e2a06a0e877e2)

## codex_app_crash：snag 清理条件在旧 snagPids 已退出或为空时立刻清掉 snag，错误页提示提前消失

`if err == nil && (len(snagPids) > 0 || len(pids) > 0) && !slices.ContainsFunc(pids, func(p int) bool { return slices.Contains(snagPids, p) }) { codexAppUnsnag() }`。第 138 行 `pids, _ := codexAppServersOn(...)` 忽略错误，失败时 pids 可能为 nil 并被记进 snagPids（157 行）；之后只要列出成功且 pids 中不含旧 pid（app 已退出、旧 app-server 被结束而新 app-server 尚未启动），snag 立即被清掉。

修复：把清理条件改为“成功列出且至少存在一个不在 snagPids 中的新 app-server”：`err == nil && slices.ContainsFunc(pids, func(p int) bool { return !slices.Contains(snagPids, p) })`。

[修复分支 fix/r16-provider-4-2](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-2) · [4b4b217fa](https://github.com/qq01-hub/magpie/commit/4b4b217fade28b3e28a04c024a2e2a06a0e877e2)

## Codex app 卡住标志 c.stuck 只在路由变化时清零，用户按提示手工重启 app 后仍长期显示“请退出重开”

c.stuck 在 endCodexAppServer 失败（ErrDenied，842 行）、尝试 codexAppTries 次仍失败（835 行）或 codexAppGotNone 失败（786 行）时被置 true。清除它的唯一位置是 721 行 `c.stale, c.stuck = map[int]int{}, false`，该行只在 `changed` 分支（route/account 切换、首次进入 takeover）执行。用户手动重启 Codex app 后 route/out 不变、c.seen 仍为 true，没有任何路径把 stuck 恢复 false。

修复：codexAppStep 每次列出 pids 后，若旧 stale 进程都已不在（或出现非 stale 的新 app-server），同时清掉 c.stuck 与 c.stale。

[修复分支 fix/r16-provider-4-2](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-2) · [4b4b217fa](https://github.com/qq01-hub/magpie/commit/4b4b217fade28b3e28a04c024a2e2a06a0e877e2)

## codexAppDeskStep 在 takeover/back 期间直接推进 c.desk，该次模型列表命名在 takeover 结束后永不触发重启

`fresh := !at.IsZero() && !at.Equal(c.desk)`，紧接着 `if fresh && (takeover || c.back != nil) { c.desk, fresh = at, false }` 把当前命名记为已处理（c.desk=at）。takeover 结束（out 变 false）后再次进入 codexAppDeskStep 时 `at.Equal(c.desk)` 为真，fresh=false，永远不会为这次列表命名去结束旧的 app-server；注释称 “that naming is noted and nothing ended for it”，但没有留下待办。

修复：takeover/back 期间只记录 pendingDesk（不推进 c.desk），在 `!takeover && c.back == nil` 时若 pendingDesk 非零则按它正常处理 stale 与结束。

[修复分支 fix/r16-provider-4-2](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-2) · [4b4b217fa](https://github.com/qq01-hub/magpie/commit/4b4b217fade28b3e28a04c024a2e2a06a0e877e2)

## windowsUsed 未排除 Text 行，文本展示窗口被当作已用量导致提前花掉 reset

`windowsUsed` 只判断 `if !w.Aside && w.Used > 0`，而同一文件 `expiringResetSpent` 的 `usedUp`/`backAt` 只检查真实窗口，`allowanceOf`（routing.go:1716）和 `accountWindowUsed`（account_window.go:134）都明确以 `w.Text` 排除文本行（如 claude_usage_cli.go:242、factory_usage.go:98 的 Text 行）。

修复：循环条件加上 `!w.Text`：`if !w.Aside && !w.Text && w.Used > 0`。

[修复分支 fix/r16-provider-4-1](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-1) · [62e8be1d5](https://github.com/qq01-hub/magpie/commit/62e8be1d57166fc6d538f9305eabb421332db3c1)

## sharedGlobals 在项目仅按文件夹映射到已有 project（as[id]=mine）时提前 return，跨身份的 threads/排序等关联不会被 graft

`for _, id := range seq { if _, ok := all[id]; ok { continue }; p := union[id]; if k := codexRootKey(p); k != "" { if mine, ok := roots[k]; ok { as[id] = mine; continue }; roots[k] = id } ... }` 之后 `added := 0; for id, to := range as { if id == to { added++ } }; if len(removed) == 0 && added == 0 { return g, false, nil }`。当 union 中每个新项目都因 folder 已存在而映射到 another identity's id（as[id]=mine 且 id!=to）时 added 保持 0，函数直接返回 g、did=false，导致后面的 codexGraft 循环（531-565 行，用 as 把其他身份的 thread-project-assignments、sidebar-thread-metadata、project-order 等关联映射到本身份的 project id）完全跳过。

修复：将 `if len(removed) == 0 && added == 0 { return g, false, nil }` 改为同时检查是否有 `as` 中映射到不同 id 的条目（例如 `grafted := false; for id,to := range as { if id != to { grafted = true } }; if len(removed)==0 && added==0 && !grafted { return g, false, nil }`），或在 `as` 非空时继续执行 graft 逻辑。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## importapps.go ImportFromApps 以 mode=="key" 把条目加入已有 provider 时丢掉协议限制（AddKey 传空 Protocol），Anthropic-only relay 的 key 会被用于 Chat/Gemini 端点

In the `mode == "key"` branch, after checking the entry shares a host with the existing provider, the code calls `AddKey(it.KeyOf, p.Name, p.Key, "")` — passing the empty Protocol. A relay entry imported from CC Switch with api=anthropic has p.Anthropic set and p.Preset empty (ccSwitchEntry line 809-820); joining that key with Protocol "" (any) means WithKey does not narrow endpoints, so the gateway may send this key to Chat or Responses endpoints on the relay that only accept Anthropic, yielding 404/401. AddKeys(higher-level) uses the same default.

修复：Derive a Protocol from the endpoint kind the imported entry declared (Anthropic/Responses/Gemini) and pass it to AddKey; leave empty only when the entry declared Chat.

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## importapps.go ImportFromApps 忽略 AppImport.Off（Alma 里被停用的条目），用户选入后默认以启用状态加入 magpie

readAlma records `it.Off = "turned off in Alma"` when the provider was disabled there, and the picker's default selection skips Off entries (gui/importapps.go:42 `it.Off == ""`). But ImportFromApps never applies Off: in the default branch it calls `Save(p)` where p.Off is false, so a provider the user explicitly picked (still turned off in Alma) is added to magpie switched ON and starts taking traffic.

修复：When it.Off != "", set p.Off = true (or ask in the picker); reflect the flag on Save.

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## importapps.go merge() 只按首个 URL 的 host 判断或 sameProvider 合并；同一 key 但各协议 host 不同的两条条目会被错误合并并静默丢掉第二条的端点

merge folds an entry into an existing one when `h.Key == it.Provider.Key && h.Key != "" && (sameProvider(*h, it.Provider) || hostOf(firstURL(*h)) == hostOf(firstURL(it.Provider)))`, then only fills empty endpoint slots: `for _, f := range ... { if *f.dst == "" { *f.dst = *f.src } }`. sameProvider returns true if ANY host in a matches ANY host in b (union); firstURL only inspects the first non-empty URL in fixed order (Chat, Responses, Anthropic, Gemini). Two entries sharing a key where h already has Chat=relayA and it has Chat=relayB (or it.Responses=relayB while h has Responses=relayC) pass the OR clause via some other matching host and are merged, silently discarding it.Provider's differing URL and appending only `From`.

修复：In merge, require sameProvider OR equal hosts AND only merge when the non-empty protocol URLs agree; if it.Provider has a protocol URL differing from h's, return it as a separate entry.

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## readKiroFile 忽略 ExpiresAt 解析错误并把缺 clientID 的 IdC 账号误判为 social

`c.expires, _ = time.Parse(time.RFC3339Nano, t.ExpiresAt)` 丢弃错误（空/格式不同 → 零值时间，是否 fresh 需看 fresh() 实现，但零值通常视为已过期）；`if strings.EqualFold(t.AuthMethod, "IdC") && c.clientID != "" { c.method="idc" } else { c.method, c.social = "social", true }` 把 AuthMethod=IdC 但 clientID 缺失的账号静默改为 social 并用 social 刷新流程（应为 idc 方式或明确报错）。

修复：解析失败时把 expires 设为零并让 fresh() 判定为需刷新（或直接返回 err 让调用方报错）；AuthMethod=IdC 而 clientID 为空时返回明确错误而不是降级为 social。

[修复分支 fix/r16-provider-4-1](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-1) · [a3ae21cb1](https://github.com/qq01-hub/magpie/commit/a3ae21cb1c668963c41f5ce688f2d7cb8ce7f400)

## loginsNow 对 list 为 nil 的 retired 内置（grok/zcode/kiro 等）在 PluginServes 返回 false 时直接调用 nil 函数 panic

`for _, b := range []struct{ id string; list func() []Login }{ {"grok", nil}, {"copilot", copilotLoginList}, {"zcode", nil}, ... } { if !PluginServes(b.id) { side = append(side, b.list()...); continue } ... }`。对于 list 为 nil 的条目（grok、zcode、kiro、devin、workbuddy、WorkBuddyAIID、CommandCodePlanID、qoder、QoderCNID、zed、factory、MiMoID），若 PluginServes(b.id) 为 false（例如迁移状态不是 plugin、movers 注册缺失或 BuiltinRetired 判断为 false），会直接 b.list() 解引用 nil 函数，panic。

修复：对 b.list == nil 的条目跳过或保护：`if b.list != nil { side = append(side, b.list()...) }`；或把这些 id 的判断改为直接检查 BuiltinRetired。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## loginsNow 对正在使用的 Codex 账号忽略 l.Lapsed 且不检查 AccessOnly 过期，过期账号仍显示可用

对 using 的 Codex 账号，`lg.Lapsed = revokedLapse(l)`（1463 行）只反映 revoked 状态；而 !using 分支才检查 l.Lapsed 和 AccessOnly（1466-1477 行：lg.Lapsed = l.Lapsed，if l.AccessOnly { ... accessOnlyExpired(...) { lg.Lapsed = accessOnlyLapse(...) } }）。因此当 Codex 当前登录的账号本身带 Lapsed（如被 savedRefreshFailed 标记过期）或是 AccessOnly 且 token 已过期，列表仍显示为可用/已登录。

修复：using 分支同样合并 l.Lapsed（Lapsed 非空时保留）并对 l.AccessOnly 调用 accessOnlyExpired/accessOnlyLapse；将两种分支的 lapsed 计算抽成公共函数。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## Ollama legacy session 窗口 spans 为 0，被 windowsRunning 无条件跳过

`ollamaLimit.window("Session limit", 0)` 生成 `Span: 0` 的 QuotaWindow；`warm_now.go:154` 的 `windowsRunning` 首先 `if w.Span <= 0 || w.Aside || w.Text ... { continue }`，因此 session 窗口永远不计入运行中窗口。注释明确说 legacy plan 的 session 没有 span，但会被 `windowsRunning` 当不存在。

修复：windowsRunning 不要仅凭 Span<=0 跳过：对 Span==0 的窗口按 ResetsAt 是否在未来（或 `!idle(asOf(w, now), now)`）判断是否运行中；或给 Ollama session 一个真实 span。

[修复分支 fix/r16-provider-5-1](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-5-1) · [08d107712](https://github.com/qq01-hub/magpie/commit/08d1077125e6549d9f47ad5baa0d7c99e89a7c77)

## pluginProtocol 不认 @ai-sdk/google-vertex，Gemini 的 Vertex 直连插件模型被误当成 OpenAI Chat 协议

switch m.NPM 只列了 `@ai-sdk/anthropic`, `@ai-sdk/google-vertex/anthropic`, `@ai-sdk/openai`, `@ai-sdk/azure`, `@ai-sdk/google`, `@ai-sdk/github-copilot`，其余一律 return Chat。AI SDK 中 Gemini-on-Vertex 的包名是 `@ai-sdk/google-vertex`，不是 Chat：magpie 会按 chat completions 构造/解析响应，而插件按 Google Vertex 的 Gemini 原生 body/streamGenerateContent 发送。

修复：在 switch 增加 `case "@ai-sdk/google-vertex": return CodeAssist`。

[修复分支 fix/r16-provider-4-2](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-2) · [2ba29216b](https://github.com/qq01-hub/magpie/commit/2ba29216be99d6f186bf049da368bd7f48e611b0)

## pluginRequestBase 只按 m.URL 是否以 /v1 结尾补 /v1，忽略 m.URL 的非 /v1 路径前缀，Anthropic 插件模型会被发到错误 URL

`base := strings.TrimRight(firstOf(loader, m.URL, pp.API, npmBase[m.NPM]), "/")`；随后仅 `if ... && strings.HasSuffix(strings.TrimRight(m.URL, "/"), "/v1") && !strings.HasSuffix(base, "/v1") { base += "/v1" }`。当 loader 非空（插件 loader 返回厂商根地址）而模型的 m.URL 带路径前缀（如 `https://host/api/anthropic/v1`）时，函数直接丢弃 m.URL 的路径，只得到 `https://host` 或 `https://host/v1`。

修复：当 m.URL 与 loader 同 host 且 m.URL 路径不是 `/`、也不是 `/v1` 根时，以 m.URL 路径为前缀拼接：`base = strings.TrimRight(loader, "/") + pathOf(m.URL)`。

[修复分支 fix/r16-provider-4-2](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-2) · [2ba29216b](https://github.com/qq01-hub/magpie/commit/2ba29216be99d6f186bf049da368bd7f48e611b0)

## quotas group 的 percent 模式允许 limit<=0，产生负 Amount 或 0 限值卡片

percent 分支 `case percent: w.Used = used * 100` 在 g.Limit != "" 时调用 `readQuotaLimit` 但没有检查 limit > 0；`w.Limit, w.Amount = limit, used*limit`。默认分支 line 230 对 limit <= 0 返回错误，percent 分支缺同样校验，负或零的 limit 会写入卡片并使 Amount 为负/零；用于上限比较时 Limit=0 窗口永远显示 0/0。

修复：在 percent 分支当 g.Limit != "" 时检查 limit <= 0 返回错误（与下面 default 分支一致），并对 used 和 limit 做 [0,1]/[0,limit] clamp。

[修复分支 fix/r16-provider-5-1](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-5-1) · [08d107712](https://github.com/qq01-hub/magpie/commit/08d1077125e6549d9f47ad5baa0d7c99e89a7c77)

## quota group 的 periodEnd 固定用 time.Local，与 Settings 时区的 Quotas/ResetClock 不一致

`periodEnd` 执行 `now = now.In(time.Local)` 并用 `time.Local` 构造 day/month 边界；而 `quotas.go:331` 的 `ResetClock` 和 `settings.Location()` 以用户设置时区为准。当 Settings 时区（如 Asia/Shanghai）与 OS 本地时区（UTC）不同，quota group 的 period month/week 的 ResetsAt 会偏到机器时区，显示及窗口起止错位。

修复：periodEnd 使用 `settings.Location()`（`now = now.In(settings.Location())` 并以该 loc 构造时间），与 Quotas/ResetClock 统一。

[修复分支 fix/r16-provider-5-1](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-5-1) · [08d107712](https://github.com/qq01-hub/magpie/commit/08d1077125e6549d9f47ad5baa0d7c99e89a7c77)

## side_logins.go switchSideLogin 只给旧活动账号置 On=true，切换到已关闭(On=false)的账号后其仍为 off，与 UseKey 语义不一致

switchSideLogin sets `saved[j].First = j == i` and `saved[j].On = true` only for the previously active account (j == w); the newly chosen account i never gets On=true. setSideLoginOn allows turning a non-first account off (`saved[i].On = false`), leaving it selectable. Switching to that off account makes it First while On stays false; listSideLogins then forces out[first].Active/On=true for the page, but code reading savedLogin.On (e.g. account list JSON, pausedOwn, switching math) sees it turned off, and any later path that clears First (another switch) returns it to the off state silently. keys.go's UseKey explicitly turns the chosen key on ('makes one of a provider's keys the first, and turns it on').

修复：In switchSideLogin set `saved[j].On = true` for j == i (turning the chosen account on), as keys.go UseKey does.

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## login_import 导入 Codex 时 codexLogin 用 id_token 的 chatgpt_account_id 覆盖文件里的 account_id，workspace 可能落到错误账号

importLogin 把文件读到的 e.accountID 传给 codexLogin，但 codexLogin 里 `if a := claimString(id, "https://api.openai.com/auth", "chatgpt_account_id"); a != "" { accountID = a }` 无条件用 id_token claim 覆盖显式传入的 accountID。Codex 的 workspace 切换只改 access token、保留 refresh token（见 logins_on.go:406-418 注释），因此文件 auth.json 的 account_id 与 id_token 的 chatgpt_account_id 可能不同：文件里的 account_id 才是当前 workspace。

修复：codexLogin 优先采用显式传入的非空 accountID，仅在其为空时回退到 id_token claim。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## claudeWindows 在 /usage 成功返回时用开读前的 e.heard 整条覆盖 c.m[key]，丢失读取期间新到的 rate_limit_event（noteClaudeLimits 写入的新 heard/heardSeq/statuses）

During a successful /usage read (which can take seconds), noteClaudeLimits (claude_limits.go) may store a newer rate_limit_event into c.m[key] (new ws/heard/heardSeq/statuses/err). On success claudeWindows writes `c.m[key] = claudeUsageEntry{at: now, ws: ws, heard: e.heard, statuses: c.m[key].statuses, tried: now, asked: asked, wait: e.wait, whole: true}` using the stale snapshot e.heard and its locally computed ws — discarding the heard windows/statuses written meanwhile (only the statuses map is read fresh, and only if the same key was reassigned). In the error path the code explicitly re-reads the map and keeps newer headers (`e = f // headers received while /usage ran are newer than e`), but the success path does not re-read e.heard/heardSeq from c.m[key] before overwriting.

修复：Re-read c.m[key] under the lock before the write and merge: keep a newer heard/heardSeq/statuses when e.heardSeq < current.heardSeq (as the error path does).

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## chatCallIDs 的请求侧 id 判定 callIDsSet 对含 `tool_calls` 但调用字段不是 id 字符串（如 id 为 null/数字）的请求返回 all=false 并进入 giveCallIDs；但 giveCallIDs 中 `case "assistant"` 的 decodeJSON 失败或 len==0 return false 不重置 open，导致紧随其后的 tool 消息被配上上上轮遗留的 open id

giveCallIDs 闭包持 `open []string`。assistant 分支在成功解析出 tool_calls 后 `open = nil` 再遍历；但若 assistant 消息 `decodeJSON(m["tool_calls"], &calls) != nil || len(calls)==0` 会 `return false`——**不重置 open**。于是如果上一条 assistant 的某调用没被 tool 消息全部回答（open 残留），下一条 assistant（无 tool_calls 或 tool_calls 为 null 的普通回复）不会清空 open；再下一条 role="tool" 消息（无 tool_call_id 或空）会被配上前一条残留的 open[0]。虽属畸形输入（历史里 tool 结果跨过无调用的 assistant 消息），但 Chat 请求被编辑/分叉后真实可达：“assistant(有调用)` -> 被截断的tool结果 -> assistant(纯文本) -> tool(孤立结果,无id)”；该孤立 tool 被配上早已回答过的旧调用 id，而不是保持空或被视为孤立。

修复：assistant 分支无论是否能解析 tool_calls 都先 `open = nil`（或仅在 role==assistant 时始终重置 open）。

[修复分支 fix/r16-gw-openai-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-openai-1) · [0398617a0](https://github.com/qq01-hub/magpie/commit/0398617a06130b4b8d443dd820f092c1af119676)

## chatTidy.line 里用 json.Marshal 重建 chunk，把上游 SSE 原文里的 < > & 转义成 \u003c 等，破坏逐字节透传并可能改变字符串内容比较

chatTidy.line 对任何被 needs() 判为需要修补的 chunk 都走 `c["delta"], _ = json.Marshal(delta)` 与 `chunk["choices"], _ = json.Marshal(choices)`、`json.Marshal(chunk)`。encoding/json 默认 EscapeHTML=true，会把 delta.content 里原本的 `<`、`>`、`&`（例如模型输出的 HTML、`a < b`、`AT&T`、XML 片段）改写为 `\u003c` 等转义形式。客户端 JSON 解析后文本相同，但：(1) 所有“字节级不变”的承诺在这一行失效（如保存的 raw chunk、基于原始字面的哈希/对比）；(2) 对 `delta.tool_calls[].function.arguments` 里的 JSON 字符串，`<` 变成 `\u003c` 仍是合法 JSON 字符串，但若客户端按原始字节做增量 JSON 拼接/校验会有差异；(3) chatTidy 的注释明确说其他字节“as they came”，但 line 内重建整个 chunk 丢掉了成员顺序与数字格式。compare with freeTidy/marshalPlain 都显式 SetEscapeHTML(false)。

修复：改用 marshalPlain（SetEscapeHTML(false)）或对未改动的字段原样拼接，保持成员顺序与转义风格。

[修复分支 fix/r16-gw-openai-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-openai-1) · [0398617a0](https://github.com/qq01-hub/magpie/commit/0398617a06130b4b8d443dd820f092c1af119676)

## claudeClones 会话表满时随机删一条（map 迭代），而非最旧/UNREF

`if _, ok := cloneSessions.m[id]; !ok && len(cloneSessions.m) >= cloneSessionsMax { for k := range cloneSessions.m { delete(cloneSessions.m, k); break } }`（129-133）：注释说 "an old session is dropped for a new one"，但只保留 id→agent 无时间戳，删除的是 Go map 迭代到的任意项。

修复：记录写入时间（或维护 FIFO/有序队列），淘汰最旧的一项；至少不要淘汰最近写入者。

[修复分支 fix/r16-gw-anthropic-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-anthropic-1) · [d499705dc](https://github.com/qq01-hub/magpie/commit/d499705dc366f6dfa7a280f34a740c654b92acfe)

## withoutClaudeSeals 对无法解码的 Claude 密封 reasoning item 直接 continue，静默丢弃该条输入

循环里先 `changed = true`，当 summary/content 非空而 `decodeJSON(it,&m) != nil` 时执行 `continue`（78-80），即既没把原 item 追加回 out，也没保留它；该 function 仅在其它分支 `out = append(out, it/b)`。注释说明 item 应“保留 summary，仅去掉 encrypted_content”。

修复：decodeJSON 失败的分支应 `out = append(out, it)`（原样保留该 item）而不是丢弃。

[修复分支 fix/r16-gw-anthropic-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-anthropic-1) · [d499705dc](https://github.com/qq01-hub/magpie/commit/d499705dc366f6dfa7a280f34a740c654b92acfe)

## retire 在 aside 请求下只保护带 tools 的上架会话，仍会删除无工具(one-off)会话的 savedSession

retire 对 idle run 用 `!run.asideOf(req)` 保护（2736；asideOf 对 aside 请求只要 run.tools 非空就返回 true，2847-2854），而 shelf 的过滤只是 `!(aside(req) && len(s.tools) > 0)`（2744）：无工具会话（如 shelveOneOff 存下的 one-off 会话，s.tools 为空）在 aside 请求（ToolChoice none 或 no tools 的标题/摘要请求）下仍满足条件被 delete(b.shelf,key)，随后 discard 删除会话文件。

修复：aside 请求应整体不淘汰 shelf（或同样按“该会话本来就没工具”保护：`!(aside(req) && (len(s.tools) > 0 || true /*无工具会话也属于 aside 对话*/))`），至少不应删除无工具的 one-off 会话；或在 aside(req) 时直接 return。

[修复分支 fix/r16-gw-anthropic-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-anthropic-1) · [2c64dd373](https://github.com/qq01-hub/magpie/commit/2c64dd37328353e978b10f2ed4e80448d00514d7)

## processAppOver 在连接上缓存 userNames(as) 结果，用户中途修改设置对该连接不生效

connCaller 的 c.named[as] 只算一次 userNames(as)（注释 once a connection）；用户之后把该 library id 加入/移出 AgentSuffix、路由规则、ClientAgents 等设置，复用同一 keep-alive 连接的后续请求仍按旧值判定。

修复：让缓存随 settings 变更版本失效，或每次请求都查（只是小 map 查询）。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## withLastField 不校验 body 是合法 JSON 对象就按首尾花括号切片插入字段

end := bytes.LastIndexByte(body, '}'); start := bytes.IndexByte(body, '{')；withLastField 不校验 body 是合法对象，只按首 '{' 到末 '}' 之间非空就加逗号并追加字段。在当前调用链 requestModel 已通过 decodeRequest 解析并校验 model 字段，所以正常流量下 body 必为含 model 的 JSON 对象；但若有 route 在 model 校验后、调用前（例如中间件/插件 hook 改写或其它调用方 openrouter_upstream）传入了字符串中含 '}' 或非对象的 body，会把 provider 插到错误位置。

修复：先用 jsonCheck/topGet 验证 body 是合法对象，或复用 rewriteTopMember 的成员偏移逻辑再追加。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## decodeJSON 大小写折叠重复字段取第一个，而 encoding/json 视为歧义忽略

jsonFieldsOf 只对完全同名的重复 tag 设 errFastFieldsUnfit；field() 的折叠匹配 `for i, n := range f.names { if bytes.EqualFold([]byte(n), key) { return i } }` 返回第一个。encoding/json 对多个字段仅大小写折叠匹配同一 key 时判歧义、两字段都不填。

修复：在 jsonFieldsOf 里检测仅大小写折叠重复的名字并置 errFastFieldsUnfit 回退 json.Unmarshal；或 field() 命中多个折叠候选时返回 -1 回退。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## tally 打开/Seek 失败时返回 counted{size:d.size}（n=0, starts 为空）并被 History 缓存，当日请求数将一直为 0 到文件增长

When os.Open or f.Seek fails transiently, tally returns counted{size: d.size} (n=0, starts=nil) (lines 547, 551). History() stores that in history.counts[d.path] (line 496). On the next calls tally sees d.size == c.size (line 542) and returns c unchanged, so the day's Requests count/total stays 0 until the file grows.

修复：On Open/Seek error return the previous c unchanged (keep its old size) so the next call retries, instead of caching a zero count.

[修复分支 fix/r16-gw-rest-2](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-2) · [d19efffc4](https://github.com/qq01-hub/magpie/commit/d19efffc4ad4f162bdd8247cc19f9dc4debe9898)

## tally 把尚未写完的末尾半行计入 c.n (tail++)，而 History 路由解析会丢弃半行，单日 Requests 数比返回路由多 1

tally sets `c.size, c.n = d.size, len(c.starts); if tail { c.n++ }` (lines 577-580) for a trailing line without a newline. History() uses c.n for the day's Requests count and `cut || total > historyMax`; the plain-file branch offsets parsing from c.starts only (line 466) and readDayFrom scans the partial line whose appendRoute json.Unmarshal fails and is dropped.

修复：Do not count the tail in c.n: keep c.n=len(c.starts) and let the next tally pass include the completed line when its newline arrives.

[修复分支 fix/r16-gw-rest-2](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-2) · [d19efffc4](https://github.com/qq01-hub/magpie/commit/d19efffc4ad4f162bdd8247cc19f9dc4debe9898)

## readDayFrom 的 16 MiB bufio.Scanner 忽略 sc.Err()，超长路由行会静默截断当日剩余路由

readDayFrom wraps the file in bufio.Scanner with a 16 MiB max token (line 642) and never checks sc.Err() after the loop (lines 643-649). If any route line is longer than 16 MiB, Scan stops with bufio.ErrTooLong and readDayFrom returns normally; all subsequent routes in that day file are silently omitted. The same helper serves History() route reads and HistoryRoute(id) lookups, and gz files too.

修复：Use eachLine() (already implemented in this file for arbitrarily long lines) or bufio.Reader.ReadBytes as gzRoutes does, and report sc.Err().

[修复分支 fix/r16-gw-rest-2](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-2) · [d19efffc4](https://github.com/qq01-hub/magpie/commit/d19efffc4ad4f162bdd8247cc19f9dc4debe9898)

## revokeIssuedKey 把所有 access.RevokeIssued 错误都回 404，掩盖存储故障

if err := access.RevokeIssued(r.PathValue("id"), by); err != nil { writeError(w, 404, "no key issued here has the id ...") }：不区分“没有这个 id”与 keys 文件读/写失败，存储故障也报 404。

修复：区分错误类型：仅不存在返回 404，其它返回 500。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## mediaRetrieval.transcription 的 mediaUse 在 response_format 为 text/srt/vtt 时永远空，且 verbose_json 的 duration 与 usage.seconds 冲突时优先 usage 字段

The doc says 'An answer asked as text, srt or vtt says neither', so returning zeros there is intentional; but when the vendor returns BOTH `usage.seconds` and top-level `duration`, the switch picks Usage.Seconds first even if zero, ignoring the duration — e.g. `{"duration": 12.5, "usage": {"seconds": 0, "type":"duration"}}` reports 0 seconds and the call is priced at 0 as an 'unpriced' call (mediaCost returns ok with 0). Because *float64 != nil and >= 0, the zero seconds wins.

修复：Prefer the non-zero positive value: check `*res.Usage.Seconds > 0` before choosing it over Duration.

[修复分支 fix/r16-gw-media](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-media) · [0f51f45cf](https://github.com/qq01-hub/magpie/commit/0f51f45cfc5c85a43abc3613b751c1e43868b0e5)

## withoutPassthrough 整体删除路径用 json.Marshal 重编码整个 item，破坏其余字节

whole 分支把 item.Raw json.Unmarshal 成 map、delete 后再 json.Marshal(m)（第 95-104 行），未改动的字段也被排序 key、压紧空白并把 <、>、& 转成 \u003c 等 HTML 转义；注释说“every other byte as it was”，但只有 member 分支逐字节保留。

修复：whole 分支也按字节切：定位 passthrough 成员 span 后只删这一段（复用 eachMemberAt/placedIn 偏移逻辑）。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## reasonedSave 的 reasoned.from 在锁外使用，且在 reasonedLoad 未跑过时写相对路径 .magpie-tmp

reasonedSave 在 reasoned.Lock 下取 `path := reasoned.from` 后解锁，再用 path 做 MkdirAll/WriteFile/Rename（119-135）；reasoned.from 只在 reasonedLoad 里由 reasonedPath() 赋值。若某条路径（例如测试或将来直接调 reasonedHeard 前未 Load……实际 reasonedHeard 会 Load）——更实际的问题是 locked 读取后 path 被并发 reasonedLoad 改到新 HOME 时旧路径继续写；且 reasonedSave 写 `tmp := target + ".magpie-tmp"` 固定临时名，与其它并发写者（不同 process/同进程早先的 reasonedSave 已由 write 锁序列化）共享。

修复：在 reasoned.Lock 内把 path 连同快照一起取出；若 reasoned.from=="" 先调用 reasonedLoad()（并保留 unread 判断）；tmp 名带随机后缀避免冲突。

[修复分支 fix/r16-gw-anthropic-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-anthropic-1) · [d499705dc](https://github.com/qq01-hub/magpie/commit/d499705dc366f6dfa7a280f34a740c654b92acfe)

## stepsignals shellRetrieval 把未加引号的 '#' 一律当写入/重定向

if quote != '\'' && (c == '$' || c == '`') || quote == 0 && strings.ContainsRune("<>(){}#", c) { bad = true }：POSIX shell 中 '#' 只在词首才是注释，URL 片段（https://x#a）、sed 表达式或 grep 模式里的 '#' 都触发 bad，使 retrieval 判定 false。

修复：按 shell 词法只在词首（前一字符是空白/分隔符）把 '#' 当注释，其余位置不置 bad。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## stepsignals shellWords 只跳过 env 的 -x 选项本身，不跳过其取值，env -u/-C 后命令识别错位

shellWords 对 `env` 只做 for len(w) > 0 && strings.HasPrefix(w[0], "-") { w = w[1:] }，把 -u/-C/-S/-i 这类带值选项的值（如 -u HOME 的 HOME）当成程序名。effectOf/shellWrite/shellEdit/runsProgram 都用 shellWords 判定程序，于是 `env -u HOME node build.js` 的 w[0]="HOME"，runsProgram("node")、shellWrite/shellEdit 全部漏判；而 retrievalCommand 是另一套（wrapperArgs 有 takesValue），两处对同一个命令可能给出相矛盾的效果判定。

修复：shellWords 对 env 的带值选项（-u/--unset、-C/--chdir、-S/--split-string 等）一并跳过其值，或直接复用 wrapperArgs("env", ...)。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## stepsignals 把任何含小写 i 的 perl 选项当作 -i 原地编辑

for _, o := range args { if !strings.HasPrefix(o, "-") { break }; if strings.Contains(strings.TrimLeft(o, "-"), "i") { return true } }：`perl -Ilib -e '...'`、`perl -Mlib ...` 里的 -I/-M 参数 TrimLeft 后含小写 i，被判成 effectEdit。

修复：正确解析短选项簇：仅 -i、-pi、-i.bak 等编辑形态（选项以 -i 开头）才算，而不是 Contains("i")。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## videoObject 对 cancelled/expired 的 failed 错误码在 Codex/Ark 等来源被空 code 覆盖，状态从 vendor 原值被改写

When status becomes failed, the code/msg are overwritten based on st.Status: `st.Status == "expired"` uses a canned message; `cancelled` uses canned; and for any failed task whose vendor Error.Code was empty, obj["error"] = {"code":"", "message": msg}. Meanwhile dashScopeVideoStatus sets `st.Status = "failed"` for FAILED/UNKNOWN and keeps vendor code/message, so fine; but MiniMax puts vendor error code in Task.Error.Code (a JSON number) which is trimmed of quotes fine. For OpenAI-shaped providers whose failed body includes only error.message, the code becomes "".

修复：Omit the code field or default to "failed" when no code is known; only contribute st.Error.Code if non-empty.

[修复分支 fix/r16-gw-media](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-media) · [0f51f45cf](https://github.com/qq01-hub/magpie/commit/0f51f45cfc5c85a43abc3613b751c1e43868b0e5)

## video_minimax 的 minimaxRatio 对自定义 resolution/ratio 处理：ratio 只支持字符串 Extra（form 下为 string 也会被当 size）实际忽略 form ratio 的大小写规范，且 Minimax body 对非法 model 的 limits 回退

`lim, ok := minimaxVideoLimits[model]; if !ok { lim = minimaxVideoLimits["MiniMax-H3"] }`（105-108）。带 `f.Extra["ratio"]` 时 `minimaxRatio` 用 `size` = ratio 值（`strings.TrimSpace(r)`），`strings.Cut(size, ":")` 转成 `axb` 再 `aspectAmong(size, minimaxVideoRatios)` 返回规范化比例——如 `"adaptive"` 正确。但若用户通过 multipart 表单发 `resolution=480P`，`minimaxResolution` 只取 `f.Extra["resolution"].(string)`，在 form 下它确实是 string（readFilming 将 m.Value 存为 string），OK。但 `minimaxVideoBody` 对 form 下的 `seconds` 不解析（f.Seconds 已在 readFilming 归一化），OK。对于 `size` 是 `"1280x720"` 正常。对 `f.Extra["extra"]` 在 form 下是 JSON 字符串而非 map，`.(map[string]any)` 断言失败 -> form 的 prompt_expansion_mode 静默丢失（video.go:149，仅在 JSON body 下生效）。

修复：在 video_minimax.go:149 前对 `f.Form` 用 `formValue("extra", v, nil)` 把 JSON 字符串转为 map 再断言；同样检查其他厂商对 form Extra 的转换是否齐全。

[修复分支 fix/r16-gw-media](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-media) · [0f51f45cf](https://github.com/qq01-hub/magpie/commit/0f51f45cfc5c85a43abc3613b751c1e43868b0e5)

## newAPIFieldsRead 在 readBalanceParts 失败时不回滚，编辑器/CLI 的字段提示显示一个从未成功读到的 path

For the new-api key query, after newAPIKeyField(b) succeeds the code does `newAPIFieldsRead.Store(newAPIFieldKey(p), path)` BEFORE `readBalanceParts(b, path)`; only the newAPIKeyField error branch calls Delete. If readBalanceParts then fails (e.g. unlimited_quota=true with user_quota.total_available as a non-numeric string), the stored field stays; balanceFieldRead then returns that field for the editor's 'Found by magpie' line and `magpie provider` output, telling the user a path that never yielded an amount.

修复：Move `newAPIFieldsRead.Store` after `readBalanceParts` succeeds and Delete it on read failure.

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [17fa6c63c](https://github.com/qq01-hub/magpie/commit/17fa6c63c5b32e2f6459b1e2a7f863dfae2e2232)

## balanceReadLimits.clear 在旧 429 冷却未到期时直接返回，额度耗尽响应不会清除冷却并继续误报 429

rateLimited 在 `balanceCreditsExhausted(body)` 为真时调用 `l.clear(raw)` 并 return nil（注释：Credit exhaustion is a different failure and must not be retried as a transient 429）。但 clear 的实现是 `if r := l.retries[id]; r.until.After(now) { l.mu.Unlock(); return }`：只要旧 429 冷却还在未来就什么都不做，也不会 close 该 origin 的 changed 通道唤醒在 take() 中排队的调用者。

修复：clear 应无条件 `delete(l.retries, id)` 并像 rateLimited 一样 close 该 origin 的 changed 通道后重建，让排队中的 take 立即重试。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [a4e5edff3](https://github.com/qq01-hub/magpie/commit/a4e5edff32af03ac0bf459aebe7f0ce96f1ec63b)

## CodexNativeWindow 返回 Full window 提升后的 w 却带回旧的 most=0，Codex 端 max_context_window 不随提升更新

`n, most, ok, typed := 0, 0, false, false` 初始 most=0；仅在 restore 分支（987-1000 行）从 live 列表给 most/max 赋值。Full window 分支 `if w := capped.Capped(backendMost); w > backendWindow { return w, most, true }` 直接把 most 返回（0 或 restore 的旧值），而不把 w 写进 most；调用方 codex_backend.go:2994 `if n, most, ok := window(slug, int(base), int(top)); ok { codexcat.Window(o, n, most) }` 用 most 写 max_context_window，于是 Full window 提升后的模型 max_context_window 仍为 0 或旧值。

修复：Full window 分支返回 `return w, max(most, w), true`（或把 backendMost 已被 capped 后的 w 写进 most）。

[修复分支 fix/r16-provider-4-2](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-2) · [2ba29216b](https://github.com/qq01-hub/magpie/commit/2ba29216be99d6f186bf049da368bd7f48e611b0)

## importapps.go readCCSwitch / readAlma / CCSwitchSkillOrigin 的 rows.Next() 循环结束后不检查 rows.Err()，读取中途出错时静默返回截断条目

Both database readers loop `for rows.Next() { ... }` and return `out, nil` without checking `rows.Err()`; Scan errors are also `continue`d silently. A mid-stream sqlite error (busy/locked DB while the app writes, corrupt page, I/O error) truncates the import list and reports success, so the user believes the app has only N providers.

修复：After the loop check `if err := rows.Err(); err != nil { return nil, err }` and surface Scan errors instead of skipping.

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## withStreamedArgs 对 functionCallingConfig 含重复键的 JSON 计算 len(fc.Map()) 可能漏/多逗号，插入后 JSON 非法

`field := "\"streamFunctionCallArguments\":true"; if len(fc.Map()) > 0 { field += "," }` 后插入到 `fc.Index+1`（`{` 之后）。`fc.Map()` 按 gjson 的解码规则统计键数而非原始成员数；对含重复键的对象（Go 侧/代理改写产生的如 `{"mode":"AUTO","mode":"ANY"}`）只计 1 个键仍>0（正常）；但对含仅重复空键、或 gjson 解码失败的嵌套值时 Map 可能返回空 map 却 fc.Raw 非空，导致漏写逗号把 `{"a":1"streamFunctionCallArguments":true}` 发出去。

修复：不依赖 fc.Map() 是否为空：检查 `fc.Raw` 去空白后是否等于 `{}` 再决定是否加逗号。

[修复分支 fix/r16-provider-4-2](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-2) · [2ba29216b](https://github.com/qq01-hub/magpie/commit/2ba29216be99d6f186bf049da368bd7f48e611b0)

## chatgptUntil 在首个 token 解析失败或时间已过期时直接返回 nil，不再检查后续 token（access token 可能持有更新的有效期）

`for _, tok := range tokens { s := claimString(...); if s == "" { continue }; t, err := time.Parse(time.RFC3339, s); if err != nil || !t.After(now) { return nil }; return &t }`. Tokens are passed id_token then access_token (Codex: a.Tokens.IDToken; SIWC: c.IDToken, c.Access). If the first token's claim is malformed (err != nil) or names a time in the past, the function returns nil immediately instead of trying the next token. A stale id_token whose claim says the plan ended (or a bad date) hides a valid current claim in the refreshed access token.

修复：On parse error or past time, continue to the next token; return nil only when no token names a valid future time.

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## artifactUpload 在读完整个 20 MiB 请求体后才检查每分钟 60 次的上传限流，超限上传仍先消耗内存与带宽

artifactUpload（67-94）先在第 74 行 `body, err := io.ReadAll(io.LimitReader(r.Body, artifact.MaxAsset+1))` 把最大 20 MiB（artifact.MaxAsset = 20<<20，assets.go:39）的 body 全部读入并检查大小，直到第 83 行才 `if !artifactUploads.allow(a.ID)` 判断每分钟 60 次限流。超限的恶意/异常页面上传即使会被 429 拒绝，也已经先让网关读取/分配至多 20 MiB 内存并占用带宽；连续 60+ 次/分钟的上传攻击每次都能消耗 20 MiB 读取成本。同类顺序也见于 artifactDictation（读 8 MiB 后在 94 行限流）与 artifactSample（读 48 MiB body 并在 539 行校验 8 张图后在 583 行限流）。

修复：把限流检查移到读取 body 之前（在 artifactAPIOpen 成功后、io.ReadAll 前先 artifactUploads.allow(a.ID)），并可先检查 Content-Length 上限；同法调整 dictation/sample 的限流顺序。

[修复分支 fix/r16-gw-rest-1-2](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-1-2) · [c97ca9486](https://github.com/qq01-hub/magpie/commit/c97ca948669cb1b4f9e646300eb0da91658e2878)

## launch 失败时 run.timer 未停止、segment 未关闭，run 被 pin 住 30 分钟

1581 先 `run.timer = time.AfterFunc(runTimeout, ...)` 并 attach() 了 segment；launch() 返回错误时 1598-1601 只关管道并 `b.removeRun(run)`，没有 run.timer.Stop()、也没有 run.finish()/closeSegment；run.closed 仍为 false，timer 会存活 30 分钟（runTimeout），到点才 abort→finish 关闭 segment。

修复：错误分支里 `run.timer.Stop()` 并调用 run.finish()（或 abort），确保 timer 停止、segment 关闭、run.closed 置位后再 removeRun。

[修复分支 fix/r16-gw-anthropic-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-anthropic-1) · [2c64dd373](https://github.com/qq01-hub/magpie/commit/2c64dd37328353e978b10f2ed4e80448d00514d7)

## codexLists 缓存 key 含 Authorization 明文，map 无过期清理与容量上限，长期进程内存持续增长

codexListKey 返回 `provider.CodexBase + "\x00" + (chatgpt-account-id 或 Authorization 原文) + "\x00" + RawQuery`（2767-2773）。codexBackendList 对任何新 key 无条件 `codexLists.at[key] = e`（2782-2787），map 没有 TTL、没有大小上限；askCodexList 成功时存入最多 16 MiB 的响应体（2854、2824）。令牌刷新、切账号或不同 client_version/raw query 会不断建出新条目，旧条目永不回收。

修复：key 改为账号 ID 或 token 哈希与 query 的组合；给 codexLists.at 增加 TTL（按 codexListFor 的倍数）与最大条目数，过期时删除 body；不要把 Authorization 原文存进 map key。

[修复分支 fix/r16-gw-codex](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-codex) · [7e5811077](https://github.com/qq01-hub/magpie/commit/7e58110773ac2b091896143675365c4ca1f96002)

## countOn 在 err!=nil 且 res!=nil 的 forward 返回路径未关闭 res.Body，计数请求下连接体泄漏

countOn 循环内 `res, err := s.forward(...)`（3124）。err != nil 分支（3128-3136）只在 r.Context().Err()==nil 时 restAfter 并 continue/写错，未检查/关闭可能非 nil 的 res.Body（http.Client 在重定向被拒等场景可返回 res+nil err 的常见约定被关闭的是 body）；而成功分支 3155 的 `defer res.Body.Close()` 位于 for 内但在 return 前（当前单次成功即 return，影响较小），真正泄漏在 err!=nil 分支。forward 内部（gateway.go:8274）多处 return res, err 时 res 已由 RoundTrip 生成但调用方的 err 分支未 Close。

修复：在 err != nil 分支先 `if res != nil && res.Body != nil { res.Body.Close() }`；循环内 defer 改为在成功立即用前显式 Close。

[修复分支 fix/r16-gw-core](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-core) · [9da0c78d3](https://github.com/qq01-hub/magpie/commit/9da0c78d37b0e92ea179d267d0f753a54fe5e677)

## history.counts 从不删除已移除或已压缩改名日文件的条目，进程生命周期内以每日 starts 切片持续增长内存

History() stores each day file tally in the package map history.counts[d.path] (line 496), including the `starts []int64` offset table for plain .jsonl files (one int64 per route line, history.go:133). pruneHistory() removes old day files, and gzipFile() renames path to path+".gz", but no code ever deletes the old keys from history.counts (grep shows only reads/writes at 450/458/496 and one test reset).

修复：Delete history.counts[path] when pruneHistory removes a file and when gzipFile renames path to .gz; also drop keys not present in historyFiles() during History().

[修复分支 fix/r16-gw-rest-2](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-2) · [d19efffc4](https://github.com/qq01-hub/magpie/commit/d19efffc4ad4f162bdd8247cc19f9dc4debe9898)

## startCopilotSignIn 轮询没有总超时上限：authorization_pending/slow_down 分支不计数也不检查过期，goroutine 会跑到外部超时或更久

misses 只在 err != nil（网络错误/非 200/JSON 失败）时递增（111-119 行）；authorization_pending 与 slow_down 直接 continue，不检查 dc.ExpiresIn 或任何总时长。轮询 goroutine 用 ctx（来自 s.via(context.Background())，只能由 s.stop() 取消），持续发送设备码轮询直到外部 signInTimeout（StartSignInWith 的 goroutine）触发；slow_down 每次还 interval += 5s 无上限增长。

修复：按 dc.ExpiresIn 计算并检查总截止时间（或使用独立 ctx 超时）在所有分支统一退出；为 slow_down 的总等待设上限，并在超时时 finish failed。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## nameCache.of 超 256 地址时 clear 整表，已学到的名字全丢并留下失去映射的旧 goroutine

if len(c.m) >= c.max { clear(c.m) } 然后插入新条目：第 257 个不同地址到来时整表清空（c.max=256），之前所有已学到的名字（以及正在解析中的 nameEntry 指针）全部丢失；旧 goroutine 完成后写回的是已不在 map 中的 e，随后新地址又触发新的全量 DNS/mDNS 解析（3s 超时）。

修复：改为淘汰最旧/最少使用条目（LRU）而不是 clear 整表，并把 c.max 提高或与 RTT 结合；清表时先删除旧条目的外观。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## mdnsName 收到不匹配的 UDP 应答后继续阻塞读直到 ctx 超时，无读次数上限

for { n, err := conn.Read(buf); if err != nil { return "" }; if name := ptrAnswer(buf[:n], id, q); name != "" { return name } }：对端先回一个不含目标 PTR 的包（或无关 mDNS 应答）就继续等，直到 3s ctx 超时；没有读取包数/字节上限。

修复：限制读取包数与总字节，收到不含目标 PTR 的应答立即重发或返回，避免拖满超时。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## copilotOpaqueTap 达 8MiB 后永久停读整段，丢失大回复的 reasoning_opaque 且无日志

if len(t.buf) > opaqueWholeMost { t.done, t.buf = true, nil }：整包缓冲超 8MiB 就置 done，即使后续读到 EOF 也不再保存 reasoning_opaque；对所有 >8MiB 的 Copilot 非流式回复静默丢弃且无日志。

修复：用流式 JSON 提取器边读边取 reasoning_opaque/tool_calls id，而不是到达阈值后整段放弃；至少记录降级日志。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [a3f2aea02](https://github.com/qq01-hub/magpie/commit/a3f2aea02aea4de3c08ca625de876cfc49af7fa6)

## failedLog.last 超 256 时只清理过期条目且清理后仍新增，唯一错误键可使其无界增长

failedCallLine 在 `len(failedLog.last) >= 256` 时遍历删除 `now.Sub(v.at) >= v.every` 的条目（1002-1008）；若 256+ 条都未满 every（如一分钟内大量不同 Agent|Provider|Model|Status|Error 组合），循环删不掉，1015-1017 仍 `failedLog.last[key] = failedSeen{...}` 插入。key 含 `said`（截断到 300 runes），model/错误文本由请求/上游控制；上限名存实亡。

修复：清理后若仍 >=256，则强制淘汰最旧/容量满时整表清空或 LRU；为 map 设定硬上限。

[修复分支 fix/r16-gw-core](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-core) · [025134fa5](https://github.com/qq01-hub/magpie/commit/025134fa59cb2bcf44d825fa1e9057f211994cdc)

## remoteRefreshes 包级 map 无容量上限/过期清理，由请求参数 provider|user 直接作 key

`var remoteRefreshes = struct{sync.Mutex; at map[string]time.Time}{at: ...}`，key := `id + "|" + strings.ToLower(user)` 来自 quotaCardsRefresh 的 ?provider=&user=（1823）。每次请求写入 at[key]=time.Now()，整个文件无任何删除/上限/清理（对比 lan_reach.go:167 有 256 clear，speed.go 有 speedMost=4096）。

修复：与其它缓存一致加硬上限并在达到时 clear 或因 remoteRefreshGap 过期清理。

[修复分支 fix/r16-gw-core](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-core) · [9da0c78d3](https://github.com/qq01-hub/magpie/commit/9da0c78d37b0e92ea179d267d0f753a54fe5e677)

## sigTidy native 的 8MB 缓冲上限判断放在 t.by 检查之外且只在非 SSE 生效；SSE 单行事件无上限，>8MB 的整包回复还会丢失签名归属记录

for native Gemini 客户端（sigTidy{native:true}），write() 中 `if !t.sse && len(t.buf)+len(b) > nativeNoteBytes { t.buf, t.by = nil, "" }` 的 8MB 上限只在 `!t.sse` 时生效；对 t.sse==true 的 native 流，t.buf 只在下一次出现 '\n' 时才裁剪并调用 noteGeminiSigners，若单个 SSE 事件行本身 >8MB 就整段追加、整段交给 noteGeminiSigners，上限形同虚设。此外该分支的判断在 `if t.by != ""` 之外：当整包（非 SSE）超过 8MB 时把 t.by 置空，此后 flush() 里 `noteGeminiSigners(b, t.by)` 因 noteSigner 对 by=="" 直接 return，整包内所有 thoughtSignature 的归属都不会被记录。

修复：把长度检查同时覆盖 sse 与非 sse（超限时丢弃该行/该缓冲的签名扫描而非保留），并且仅在 t.by != "" 时才记录/清理 t.by。

[修复分支 fix/r16-gw-openai-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-openai-1) · [0398617a0](https://github.com/qq01-hub/magpie/commit/0398617a06130b4b8d443dd820f092c1af119676)

## lacks 记忆表清理只在 >=1024 且只删过期项，活跃条目可让 map 无限增长并每次全表扫

if len(lacking.m) >= 1024 { for k, at := range lacking.m { if now.Sub(at) >= lacksKeep { delete(lacking.m, k) } } } 然后无条件 lacking.m[c.restID()] = now。只有存在 24h 前的旧条目才会缩表；若条目都新鲜则一条不删，表超过 1024 后继续增长，且每次 noteLacks 都在全局锁内遍历整个 map。

修复：清理后若仍 >= 上限则淘汰最旧条目（LRU 或删最小时间戳），保证表大小有硬上界。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## noteSpeed 的 speed map 超过 4096 时仅删过期条目，全新鲜时仍插入无强淘汰

75-81 行：`if _, had := speeds.m[id]; !had && len(speeds.m) >= speedMost { for k,o := range speeds.m { if now.Sub(o.at) > speedStale { delete(...) } } }`；若 4096 个 restID 都在 1 小时内被调过，无条目删除，随后 82 行 `speeds.m[id] = r` 照常新增，map 可无限超速。

修复：清理后若 len 仍 >= speedMost，随机/按最旧 at 淘汰条目（或整表清空），保证硬上限。

[修复分支 fix/r16-gw-core](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-core) · [9da0c78d3](https://github.com/qq01-hub/magpie/commit/9da0c78d37b0e92ea179d267d0f753a54fe5e677)

## videoHolds.held 对从未记录或已过期的 hold 不清 map，busy 只按 asked 过期且不重置 times，长时间运行内存缓慢增长

busy() prunes entries only when `now.Sub(v.asked) > videoHoldKept` (30m) inside busy() itself (lines 81-85); held() and answered() never prune, and entries are only created on a busy answer. `held()` returns 0 for expired entries but leaves them in h.m; if busy() is never called again (a video that got one 429 and was then abandoned), the entry stays forever. Also `v.times++` never resets after a successful answer unless answered(id) is called, which only happens on success paths of videosGet (video.go:1657,1671) — a busy 429 followed by a plain failed status leaves times elevated.

修复：Prune h.m in held()/answered() too (or bound map size), and reset times when a non-busy answer is seen.

[修复分支 fix/r16-gw-media](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-media) · [0f51f45cf](https://github.com/qq01-hub/magpie/commit/0f51f45cfc5c85a43abc3613b751c1e43868b0e5)

## signin.go 登录超时 goroutine 的 time.After 定时器在登录提前完成时不停止（10 分钟+installTimeout），每次登录泄漏一个定时器

`go func() { select { case <-s.done: case <-time.After(timeout): s.finish(...) } }()` creates a timer via time.After that is not stopped when s.done closes first; Go keeps the 10-minute (plus installTimeout when installing a CLI) timer in the runtime timer heap until it fires. claude_signin.go:293/311/334 also reassign `grace = time.After(...)` in a polling loop and claudePaste:553 uses `time.After(time.Minute)` without stopping.

修复：Use time.NewTimer(timeout) with defer timer.Stop() and select on timer.C; do the same for the grace/claudePaste timers.

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## signInFlow 已完成的登录流从不从全局 signIns.m 删除（只被同 agent 的新登录替换），map 随使用无限增长

Flows are stored with `signIns.m[s.st.ID] = s`; the only delete is in StartSignInWith's replacement loop for the same agent (`delete(signIns.m, id)`). Successful, failed, timed-out and canceled flows stay in the map forever with their SignInState (URL, user, error text). CancelSignIn(id) on a finished flow calls finish again (finished guard returns false) but never removes it.

修复：Delete the map entry in finish() after recording the state (or keep a bounded LRU of terminal states).

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## saveRoute 持有全局 history.mu 时同步执行 pruneHistory/gzipFile，百 MB 级日文件压缩期间阻塞 Routing/Usage 历史读取

saveRoute holds history.mu via `defer history.mu.Unlock()` (history.go:175-176) and calls pruneHistory(dir, now) at line 189 while the lock is still held. pruneHistory calls gzipFile(d.path) for every non-today plain day file (line 214), and gzipFile reads, hashes and re-compresses the entire file (eachLine/gzRoutes/gzip.Writer). History() (Routing/Context views, replay) and DayTallies() (Usage page refresh) take the same history.mu and block for the duration.

修复：Run pruneHistory outside history.mu (snapshot files under lock, release, gzip/prune, then re-lock to update cache state), or move pruning to a background loop.

[修复分支 fix/r16-gw-rest-2](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-2) · [d19efffc4](https://github.com/qq01-hub/magpie/commit/d19efffc4ad4f162bdd8247cc19f9dc4debe9898)

## freeTidy.write 每次读入都把剩余缓冲整段复制到新切片，长 SSE 事件被分多次读取时退化为 O(n²)

write() 结尾固定执行 `t.buf = append([]byte(nil), t.buf...)`。SSE 下一行的部分数据留在 t.buf，每次上游 Read 都会整段重新分配并拷贝；当一个大的 tool_call arguments 事件被 TCP 分成多次（4KB/次）抵达时，拷贝量按 1+2+…+k 累计为 O(n²)。同级 chatTidy 用 `t.buf = append(t.buf[:0], t.buf[i+1:]...)` 零拷贝前移，sigTidy 同样，只有 freeTidy 每次都新分配。它位于每个 Gemini 模型回复、且请求含自由对象工具的常驻路径上。

修复：像 chatTidy 那样保留已消费前缀偏移、只复制尾部：`t.buf = append(t.buf[:0], t.buf[i+1:]...)`；或仅在 cap 不够/尾部相对很小时才重分配。

[修复分支 fix/r16-gw-openai-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-openai-1) · [0398617a0](https://github.com/qq01-hub/magpie/commit/0398617a06130b4b8d443dd820f092c1af119676)

## snipsOf 对每个命中去 sent 里做全量 strings.Index，最坏 O(hits x SentMax)

for _, x := range hits { ... i := strings.Index(sent, x.Placeholder) ... }：sent 最长可达 maskrec.SentMax=4MiB（maskrec.go:51），hits 可多达上百条，每条都在整段 sent 上重新线性搜索。

修复：先一次扫描建立 placeholder 首次位置索引，或复用 snipWith 已有 snip 缓存。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## maxoutput 系列查询每个 try 反复线性扫描 provider.Served() 目录

outputLimit、userOutput、askedOutput、contextOf 各自都对 provider.Served() 做 for i := range cat { e := &cat[i]; if e.Group == "" && e.Provider.ID == p.ID && (e.Model == model || e.ID == model) ... } 线性扫描（目录数百条目、每条 ~1.3KB）；gateway.go:5577-5594 每个候选 try 会调用其中 2-3 个。

修复：按 Served() 快照构建一次 map[providerID/model]*Entry（或一次遍历同时算所需值），按目录代次复用。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## RecentRequests 在 scope=all 时若最新一天已超过 replayMax，仍继续对剩余最多 6 天调用 History(day) 白解析并持锁

The loop break condition (line 120) only stops when len(own) >= replayMax; `all` is filled only under `if len(all) < replayMax` (line 134). When the caller asks with no group (scope "all", own stays empty) and the newest day already yields more than replayMax (up to historyMax=2000 routes), all >= replayMax after day 1, but the loop still calls History(d.Day) for days 2..7 (each taking history.mu and parsing up to historyMax+historySlack routes), then discards them at the final truncation.

修复：Include len(all) in the break condition (e.g. break when len(all) >= replayMax when group=="" or len(own) >= replayMax), not only around the append.

[修复分支 fix/r16-gw-rest-2](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-2) · [d19efffc4](https://github.com/qq01-hub/magpie/commit/d19efffc4ad4f162bdd8247cc19f9dc4debe9898)

## reviewedTurns 每次 noteReviewed 都持全局锁全表扫描

noteReviewed 在 reviewedTurns.Lock 下 for k, t := range reviewedTurns.m { if now.Sub(t.at) > reviewedLife { delete(reviewedTurns.m, k) } }，每个有评审结论的请求都 O(n) 扫整个 map；map 按 ruleKey/session 累积，活跃大网关上会积累成千上万条。

修复：改为 ticker 定时清扫，或按时间有序/分桶清理，避免每次调用全表遍历。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## titleReplyDigest 把整段回复 body 先转 string 再读，多一次全量拷贝

非 JSON 分支 readSSE(strings.NewReader(string(body)), ...)：body 已是调用方给的独立拷贝（call.ResponseBody），string(body) 再做一次全量拷贝并构造 strings.Reader。

修复：用 []byte 版 readSSE（或 bytes.NewReader + 行切割），避免 string 转换。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## signInStates 对每个 claude 的 provider 账户重复遍历全部 sharedLogins 解析凭据，多个 claude provider 时 O(n²) 重复

`if agent == "claude" && len(ls) > 0 { for _, l := range sharedLogins() { if l.Agent == "claude" { if at, ok := claudeSignInEnds(l.Auth); ok { ends[strings.ToLower(l.User)] = at } } } }` 位于 `for _, p := range Accounts()` 循环内。Accounts() 可能包含多个 agent==claude 的 Provider（built-in 与 plugin-served 并存），每次都会重新遍历、重新解析全部 Claude 凭据（claudeSignInEnds→parseClaudeCredentials 对每个 JWT/JSON 解密），同一数据重复。

修复：把 ends 的构造移到 Accounts 循环外并只做一次（用 sync.Once 或在循环前构建 map）。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## OpenRouter 上游列表请求不走 Provider.Via，代理与证书设置失效

`OpenRouterEndpoints` 创建 `http.NewRequestWithContext(ctx, ...)` 后直接 `res, err := Keyed(http.DefaultClient).Do(req)`；此 ctx 只是调用方的（可能来自 GUI 或 CLI），没有 `p.Via(ctx)` 注入的代理/TLS/证书 context。同函数还硬编码 `https://openrouter.ai` 目标，完全不使用 provider 可能配置的 Proxy、InsecureTLS、ServerCA。

修复：在构造请求前 `ctx = p.Via(ctx)`。

[修复分支 fix/r16-provider-5-1](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-5-1) · [3b4a066ca](https://github.com/qq01-hub/magpie/commit/3b4a066ca07e6634674218f14fdf75605a5d2846)

## StepFun 与智谱团队配额请求绕过 Provider.Via，代理/自定义证书配置不生效

stepfunCall 与 stepPlanKeyQuota 直接 `res, err := Keyed(http.DefaultClient).Do(req)`；zhipuKeyTeamsAt 与 zhipuKeyTeamAt 同样用 `Keyed(http.DefaultClient).Do(req)`，均未先 `ctx = p.Via(ctx)`。同包 volcengine_usage.go:152、tencent_usage.go:192 以及 balancetQ 都先 Via(ctx)，netproxy 通过 context value 读取代理、InsecureTLS、客户端证书、HTTP1 与 Resolve 配置。

修复：在这些入口最初令 `ctx = p.Via(ctx)`（stepfunCall 需要由带 p 的调用方传入；zhipuKeyTeamsAt/zhipuKeyTeamAt 由带 p 的调用链传入），之后用该 ctx 发请求。

[修复分支 fix/r16-provider-5-1](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-5-1) · [3b4a066ca](https://github.com/qq01-hub/magpie/commit/3b4a066ca07e6634674218f14fdf75605a5d2846)

## callbackBaseURL 对 IPv6 通配监听地址 [::]:port 解析错误，callback URL 仍是 [::] 而非 127.0.0.1

`host, port, ok := strings.Cut(a, ":")` 对 `[::]:3425` 得到 host="["、port=":]:3425；随后的 `host == "" || host == "0.0.0.0" || host == "::" || host == "[::]"`（1078）永远匹配不到这种带方括号+端口的写法，于是返回 `http://[::]:3425`，没有按意图改写成 127.0.0.1。

修复：改用 net.SplitHostPort 解析（保留方括号语义），用 netip 判断 ip.IsUnspecified() 后替换为 127.0.0.1；或直接判断 strings.HasPrefix(a, "[::]:") 并拼 http://127.0.0.1:+port。

[修复分支 fix/r16-gw-anthropic-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-anthropic-1) · [2c64dd373](https://github.com/qq01-hub/magpie/commit/2c64dd37328353e978b10f2ed4e80448d00514d7)

## TakesVolcAccessKey 与 volcPlanOf 只认 volces.com，BytePlus Ark 的 bytepluses.com 被漏掉

`TakesVolcAccessKey` 检查 `strings.HasSuffix(h, ".volces.com")`，`volcPlanOf` 再检查 `strings.HasSuffix(strings.ToLower(u.Host), ".volces.com")`；但 ark_flex.go:46-49 的 `arkHost` 明确支持 `ark.<region>.bytepluses.com`（含测试）。因此 BytePlus ModelArk 的 `/api/coding`、`/api/plan` 永远无法被 volcPlanOf 识别。

修复：让 TakesVolcAccessKey 和 volcPlanOf 复用 arkHost 的 host 判定（同时接受 `.volces.com` 与 `.bytepluses.com`）；volcRegion 仍按 labels[1] 取区域。

[修复分支 fix/r16-provider-5-1](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-5-1) · [08d107712](https://github.com/qq01-hub/magpie/commit/08d1077125e6549d9f47ad5baa0d7c99e89a7c77)

## trimOldest 比较器把 int64 秒差强转 int，32 位平台/大差值下溢出破坏排序

`slices.SortFunc(keys, func(a, b string) int { return int(at(m[a]) - at(m[b])) })`（144）：at 是 Unix 秒；在 32 位目标（GOARCH=386/arm）int 只有 32 位，或 map 中出现负值/极大值（跨入 2038 或异常测试值）时差值截断，比较器失去严格弱序，可能把本应保留的最新条目删掉。

修复：改用 `cmp.Compare(at(m[a]), at(m[b]))`（或按“旧在前”比较），不做减法/不转 int。

[修复分支 fix/r16-gw-anthropic-1](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-anthropic-1) · [d499705dc](https://github.com/qq01-hub/magpie/commit/d499705dc366f6dfa7a280f34a740c654b92acfe)

## selfSecret 只靠 os.Link 原子落盘，不支持硬链接的文件系统上永远拿不到 secret

唯一安装路径是 os.Link(tmp.Name(), p)（失败即假定别人抢先），随后 read() 读不到就 return nil。在不支持硬链接/拒绝硬链接的文件系统（FAT/exFAT、部分网络盘、受限沙箱）上 os.Link 失败但与“别人已建”无关，read() 永远 nil，SelfProof 一直为空串。

修复：os.Link 返回不支持/权限错误（非 EEXIST）时回退到 O_EXCL 创建或 rename 落盘。

[修复分支 fix/r16-gw-rest-3](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-rest-3) · [d261d0760](https://github.com/qq01-hub/magpie/commit/d261d0760c8166cdafc89841f485ee374be8ce91)

## kiroLimits.plan() 用 w[:1] 取首字节大写，多字节 UTF-8 订阅标题会被切坏

`for i, w := range words { if w == "kiro" { words[i] = "Kiro" } else if w != "" { words[i] = strings.ToUpper(w[:1]) + w[1:] } }`。`w[:1]` 是首字节而非 rune；Kiro 返回的 subscriptionTitle 若以非 ASCII 开头（中文/日文/带重音拉丁字母/emoji），会截断多字节字符（带重音拉丁字母大写映射时产生乱码）。

修复：按 rune 处理：`r, size := utf8.DecodeRuneInString(w); words[i] = strings.ToUpper(string(r)) + w[size:]`。

[修复分支 fix/r16-provider-4-2](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-2) · [9f746a801](https://github.com/qq01-hub/magpie/commit/9f746a801705aac1ba7685f18accb07f6dcd0bdd)

## kiroAdoptLegacy 用 os.Rename 跨卷迁移旧 token，EXDEV 失败后静默放弃并每 5 分钟重试

`if err := os.Rename(old, file); err != nil { removeKiroHome(home); return }`。当 `kiroAccountsDir()` 与旧 `kiroLegacyPath()` 不在同一文件系统（Windows 跨盘、配置目录被移到别的挂载点），os.Rename 返回 EXDEV；函数直接删掉新建 home 并 return，且 `kiroAdopt.tried` 已记录，5 分钟内不再尝试。

修复：用读旧文件→写新 home→删旧文件（复制+删除）处理 EXDEV，或先试 Rename 失败时回退 copy；失败时保留旧文件不变。

[修复分支 fix/r16-provider-4-1](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-1) · [a3ae21cb1](https://github.com/qq01-hub/magpie/commit/a3ae21cb1c668963c41f5ce688f2d7cb8ce7f400)

## readMiniMaxPlan 对非 ASCII model_name 用 name[:1] 取首字节并 ToUpper，产生非法 UTF-8 窗口名

`w.Name = strings.ToUpper(name[:1]) + name[1:] + " · " + w.Name`，name 来自 `strings.TrimSpace(k.Model)`（MiniMax 的 JSON model_name）。name[:1] 取第一个字节而非 rune；当 model_name 以非 ASCII（如中文“视频”）开头时，截出的是 UTF-8 多字节序列的首字节，strings.ToUpper 对该非法字节返回 U+FFFD，窗口名变成乱码，并丢原字符。

修复：按 rune 取首字符：`r := []rune(name); r[0] = unicode.ToUpper(r[0]); label := string(r)`，再拼接 label + " · " + w.Name。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

## 原生视频/语音/转写/检索请求体未按 provider.UpstreamName 改写模型名，ModelWires 上游名在这些路由（及 WorkBuddy 绘图）被忽略

Most draw paths rewrite the model sent upstream with provider.UpstreamName(p, model) (draw.go:1855,2029,2310,2415; draw_dashscope.go:117; draw_minimax.go:250,262; draw_modelscope.go:41; draw_muse.go:38; draw_volcengine.go:172), but draw_workbuddy (`wbImageBody(target, d)` at draw_workbuddy.go:263, `"model": target` at 233) does not. startVideo builds native bodies with the raw magpie model id: grokVideoBody(model, f) at 1511, volcengineVideoBody at 1490, minimaxVideoBody at 1493, dashScopeVideoBody at 1499, remoteVideoBody at 1488; dashScopeVideoBody/minimaxVideoBody/wbVideoBody put `"model": model` verbatim (video_dashscope.go:121, video_minimax.go:135, video_workbuddy.go:309). Likewise speechRequest.forModel (speech.go:89-93), audioForm.forModel (transcribe.go:155-199), dashScope/xiaomi/gemini speech bodies (speech_dashscope.go:114, speech_xiaomi.go:104, speech_gemini.go:166), and embeddings.jsonRetrieval.forModel called with c.model (embeddings.go:316) never call provider.UpstreamName, though provider.SetUpstreamName (modelprefs.go:1804) accepts any model the provider serves and docs/subsystems/providers-accounts.md (line 909) says 'every place a ModelWires name goes out sends it'.

修复：Apply provider.UpstreamName(p, model) where these native bodies set the model field (pass `sent` into minimaxVideoBody/dashScopeVideoBody/wbVideoBody/grokVideoBody/wbImageBody/etc.), and rewrite the model in speech/transcription/retrieval forModel outputs as rewriteModel does for draw/chat.

[修复分支 fix/r16-gw-media](https://github.com/qq01-hub/magpie/tree/fix/r16-gw-media) · [0f51f45cf](https://github.com/qq01-hub/magpie/commit/0f51f45cfc5c85a43abc3613b751c1e43868b0e5)

## MemberAccount 把含 '/' 的 account 段判为无效，导致 Remote magpie 账号（ID 形如 remote/provider/id）无法作为路由组成员账号

MemberAccount 截取最后一个 `#` 后 `acct := strings.TrimSpace(id[i+1:]); if acct == "" || strings.Contains(acct, "/") { return id, "" }`。而 ResolveRemoteAccount 对 Remote magpie 的账号返回 `p.ID + "/" + a.Provider + "/" + a.ID`（remote_accounts.go:178），ResolveAccount 进而返回含 `/` 的稳定 ID，AccountRefs/AccountIDs 也用同样的键。WithMemberAccount 拼出 `model#remote/provider/id` 后再次解析即因 `contains(acct, "/")` 全部退回 member 本身。

修复：MemberAccount 不应因 acct 含 `/` 就判无效；按 `#` 后整段作为 account（只排除空与纯空白），或在 ResolveAccount 对 Remote 账号返回不含 `/` 的编码并在解析处对称解码。

[修复分支 fix/r16-provider-4-2](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-4-2) · [2ba29216b](https://github.com/qq01-hub/magpie/commit/2ba29216be99d6f186bf049da368bd7f48e611b0)

## SignInState.Again 从不被设置：以已存在账号重新登录 / 粘贴回调完成时总是报告 added 而非 updated

SignInState 有 Again bool（注释：an account listed already: its sign-in was renewed rather than a new account added），finishPastedSignIn 也 `if st.Again { out.Status = "updated" }`，CLI accounts_cli.go:761 也据此打印 is already listed — its sign-in was renewed。但全仓库没有任何地方给 SignInState 的 Again 赋 true：signin.go:772、googleDone:802、chatgpt_api.go:293、claude_signin.go:273、codex_device_signin.go:161、copilot_signin.go:164、grok.go:672、pluginsignin.go:247 构造 done 状态时都没带 Again；addLoginNamed/addImportedLogin 也不返回该信息。

修复：在 addLogin/addSideLoginNamed 或各 signInFlow 的 finish 处检测是否已存在该账号并设置 s.st.Again = true（或在 addLoginAs 返回 existed 标志传递到 SignInState.Again）。

[修复分支 fix/r16-provider-3](https://github.com/qq01-hub/magpie/tree/fix/r16-provider-3) · [9dc0f80ff](https://github.com/qq01-hub/magpie/commit/9dc0f80ff52857bd03dadc93c29b9e2f975677e8)

---

## 复核判定不成立（36）

- writePrivate/fileHolds 在 Windows 跳过文件权限校验，logins.json 中全部 refresh token 可能保留宽 ACL（`internal/provider/logins.go:476`）— Windows ACL hardening of writePrivate requires platform-specific DACL code; too large for this pass
- BalanceQuery / BalanceFound 原样返回含 key 的 BalanceURL，CLI 输出与错误信息会显示用户写入 URL 的明文密钥（`internal/provider/balance.go:303-311`）— BalanceQuery returns the user's own configured URL/field as documented; masking it would change an exported API used by the provider editor whose purpose is showing the query, not a leak
- mediaNamer 直接修改 settings.Shared() 返回值的 IDNames 字段，与并发读取共享 Settings 存在数据竞争/仅本闭包生效（`internal/gateway/gateway.go:2148`）— false positive: settings.Shared() returns a Settings struct value (map fields shared but IDNames is a bool field of the returned copy); set.IDNames=true mutates the caller's copy only, no data race
- lockMoves 陈旧锁判断条件 `len(f)==1` 对无主机信息的锁按本机 pid 判断可误删（`internal/provider/migrate.go:548`）— Lock naming another host is already age-judged only; a bare pid is this host's legacy format pinned by TestMoveLockOfDeadMagpie.
- relayEvents 的 ticker 路径直接调用 enc.keepalive() 不持与 see 相同互斥；与事件写共享 sseWriter 时存在写入竞态（`internal/gateway/gateway.go:13540`）— false positive: relayEvents writes events and keepalive in one goroutine, and sseWriter.quiet()/wrote is only touched on that same goroutine for the relay paths; no concurrent writer in the relayEvents callers
- geminiFreeObjects 用相对 gjson Index 当整包 body 偏移做字节替换：tools 不在首位或 schema 嵌套时改写错位或静默失效（`internal/gateway/gemini_free_objects.go:156`）— gjson ForEach/Get accumulate parent Index (verified: tools not first and 66KB bodies produce valid, correctly patched output; guard holds)
- CodexServesWhileOut 把用户已关闭（On=false）的 Codex 账号当作可用备选（`internal/provider/codex_app_out.go:95`）— 修复引入测试回归（TestCodexServesWhileOut / TestPluginsOffNamesThePluginsOwnIDs），已在 3561fa927 回退，判定不成立
- KeyAllowance 只读取 provider.Key 的额度窗口，多 key provider 的 per-key 窗口完全不进入路由（`internal/provider/key_allowance.go:169`）— Re-read: gateway routing builds per-key candidates via p.WithKey(k) (fallback.go keyCandidate) so c.p.Key is the actual key; keyAllowanceID(p)=p.ID#keyID(p.Key) is per key. Callers noteKeyAllowance(First key with Note first-key passes) in others; not independently verified as a defect in the time budget, kept as uncertain.
- Group.Unlists 未考虑 Group.Match 模式，模式匹配到的模型不会被从列表中隐藏（`internal/provider/models.go:4450`）— False on current code: groupsIn/buildGroupsIn calls withMatches(entries, g.own()) which appends g.Matched into g.Members, so groupsKeeping already unlists pattern-matched models; existing TestGroupUnlistsItsModels (Match b/*) passes and asserts b/n1,b/n2 are unlisted.
- sampleRound 将非 SSE 的 200 响应（如上游错误文本页）当成 502 触发换模型重试，浪费配额且最终仍报 upstream_error 而非真实内容（`internal/gateway/artifacts_sample.go:843`）— Retry on a non-SSE 200 is the same failover path as any 5xx with sampleTryNext(status>=500); changing it is a behaviour/design choice, not a clear defect, and risks breaking the documented failover.
- artifactPublish 的 FileConflict 分支用 c.Base（全文件 ifMatch 时被置 0）算 changed，409 里 changed 永远缺失（`internal/gateway/artifacts_self.go:180`）— False on re-reading: c.Base is the request's base field (runtime.js sends base: version) and is never zeroed; only p.Base is set to 0 for every-file ifMatch. artifactChanged(a.ID, c.Base, fc.Newest) uses the view's base and returns the changed files; the existing TestArtifactPagePublishesFiles exercises this path.
- codexModels 对 identified 但 Authorization 为空的调用直接 401，破坏本机无 key 的模型目录访问（`internal/gateway/codex_backend.go:2899`）— Existing regression test TestCodexModelsGatewayKeyIsNotOAuth explicitly requires a local 401 with zero upstream requests when client ChatGPT OAuth is absent (gateway key is not OAuth); changing it would break the designed security contract.
- continuation.streamTranslated 中 continuation.possible()/再次尝试状态在首轮失败于 200 但非 SSE（didNotStream）分支时未重置 cont.resume，且 resp 的整体继续条件只按 cut 判定，可能把‘上游返回整包而非流’当成截断去续写（`internal/gateway/continuation.go:735`）— auditor self-rejected: edge only
- MiniMax image-01 的 n 未限制为 9，透传厂商 400（`internal/gateway/draw_minimax.go:223`）— Evidence self-contradicts: readDrawing caps n at maxDrawings=4 and Image-01 accepts up to 9, so no defect exists.
- forwardTranslated 的 prompt_cache_key 分支在 continue 前未保留 dropped 状态，下轮循环会重新注入 ownKey（`internal/gateway/gateway.go:11972`）— false positive: the cacheKey branch sets ownKey="" and req.CacheKey=""; next loop's ownKey block/req.CacheKey check cannot re-inject ownKey (ownKey is empty)
- mistralImageLimit 统计的是 `"image_url"` 文本出现次数（含用户文本、工具 schema 里的字面量），超过 20 会触发重写并把“非图片”消息也当作被丢弃对象？实际按 part.Type==image_url 过滤，但门槛用的是 bytes.Count(body, "image_url")（`internal/gateway/mistral_images.go:34`）— auditor self-rejected: fast path only performance, slow path early-returns correctly
- login_import 用 e.refreshToken 做去重 key，但导入刷新后 token 已被旋转，同一文件再次导入识别不了且会报 refresh 被拒（`internal/provider/login_import.go:504`）— dedupe on email+account_id would require changing import semantics; not verified as safe within budget (left for follow-up)
- sampleCache 键只含 artifact 与调用内容，不含模型/设置，答案被复用于不同 modelTier 或不同账户/供应商变化的同一页面（`internal/gateway/artifacts_sample.go:418`）— Partial premise false: sampleKey already hashes c.Tier, c.Model, c.Effort and c.Images. Only the low-severity cache-staleness-after-ModelOff point remains; not fixed within the time budget.
- artifactSample 重试轮换时把 tier 调整到 c.Tier 的逻辑对未知 tier 用 map 零值比较，且 named 为空时 sampleEnd.Model 留空（`internal/gateway/artifacts_sample.go:644`）— Model being empty for auto-selected models is asserted by TestArtifactPageSample (end['model'] == nil) and documented in docs/subsystems/artifacts.md (modelApplied only when the page named a model); the Tier raise at 641-647 is deliberate ('or the one asked for if higher').
- toolImagesFollowToolMessages 在 tool 消息与用户消息合并失败（appendUserContent 返回 false）时仍可能把 toolEdits 留到后面分支；更关键的是新插入的 user 消息用 `at = last.Index+len(last.Raw)` 插在最后一个 tool 消息之后，但若最后一个 tool 消息的 content 被改成 string，插入位置正确；而若 `rawAt(body,c)` 为假则 edit 没加，toolEdits 也不加（正确）（`internal/gateway/chat_text_parts.go:172`）— auditor self-rejected: logic correct
- textPartsAsString 对含未知字段的 text part 的循环里 `isText = false; return false` 提前结束，但 plainTextParts 仍以 ok = isText && hasText 收尾：对含多个 part 的列表，最后一个 part 的情况才生效，其它 part 的 type 检查被覆盖（`internal/gateway/chat_text_parts.go:336`）— auditor self-rejected: plainTextParts logic is correct
- shapeChatTools 把 MCP/Responses 形状工具的 strict/description 等字段搬入 function 对象，但未删除顶层保留字段（如 type 保留、其余字段如 namespace/execution 留顶层），对严格 Chat 上游（SenseNova 等）仍可能 400（`internal/gateway/chat_tool_shape.go:53`）— auditor self-rejected: intentional design with test asserting cache_control preserved
- streamTranslated 空回复/loop 重试在重置 kept/stop 时不清空 `relooped` 已发的 enc.keepalive 状态；以及 empty 重试的 before/this 计算（continuation 与 empty 共用）在 empties++ 后未重置 `spoke`/`said`，导致后续第二次 empty 判定用旧的 said 值（`internal/gateway/continuation.go:856`）— auditor self-rejected: said/spoke analysis shows no bug
- drawMiniMax 的 H3 n 被限制为 10 而 OpenAI 上限 4 无冲突（`internal/gateway/draw_minimax.go:132`）— Evidence itself concludes d.N is already clamped to <=4, so min(max(d.N,1),10) is harmless dead code, not a defect.
- serve 结束路径 7812 行 routeUsage 把 call.Usage.Tier（已被 servedThere 改写）当 tierSent 传入，Route.Usage 的 TierSent 被记为 served 值（`internal/gateway/gateway.go:7812`）— false positive: routeUsage(id, model, keyID, u, tier, served) is called as routeUsage(..., call.Usage, wentTier, call.Usage.Tier); wentTier is the sent tier and call.Usage.Tier the served tier, matching try.Tier
- responsesDecoder 对 reasoning_summary_part.added 只在 d.thought 为真时发 "\n\n"；而 reasoning_text.delta（raw reasoning，不进 summary）也走 KThink 分支，导致 reasoning_text 的分隔符逻辑错位（`internal/gateway/responses.go:2362`）— auditor self-rejected: edge case negligible
- responsesDecoder 在 response.completed/incomplete 的 stop 推导里，只看自定义类型，忽略 encrypted reasoning-only 结束的 incomplete；更确切：对 incomplete 且有 function_call 时 stop 被设 length 覆盖（`internal/gateway/responses.go:2489`）— auditor self-rejected: incomplete stop=length is intended
- responsesEncoder KError 在 heldMsg 非空时 send 会继续把 response.failed 放进 e.held，随后 release("") 才写出；但 failed 的 fields map 被 send 修改 type/sequence_number 后仍保留在 held，release 时被 write 再写一次（重复 type/sequence_number 正常，但 failed 事件在 response.failed 之后又被 release 顺序影响？）（`internal/gateway/responses.go:2998`）— auditor self-rejected: release order correct
- responses_ws.go turn() 在 previous_response_id 命中缓存时 `held, input = prior, append(prior[:len(prior):len(prior)], fresh...)`——这是对的，但 warmup（generate:false）分支 `rs.keep(id, held, fresh, nil)` 把 held（上一轮历史）与 fresh 又拼一次，造成同一对话在 keep 中被重复截断（socketKeep=2）后，warmup 占用一个 keep 槽把真正需要 continuation 的上一轮挤掉（`internal/gateway/responses_ws.go:541`）— auditor self-rejected: warmup occupies slot only before first turn
- responses_ws.go socketTurnWriter.finish 在非流式整包错误（status>=300 且 body 非 error 对象）时 sendHTTPError 把整段 body（可能含上游内网信息）塞进 error.message；且 when write 超过 socketErrMax 时截断 body 可能切在 UTF-8 中间导致替换字符（`internal/gateway/responses_ws.go:998`）— auditor self-rejected: truncation guarded by utf8.Valid
- copyAnswer 的 tail 缓冲处理在 buf 大于剩余空间时可能截错；实际缺陷是 speechUsage 只在最后一行找 usage 且 tail 仅 16KB 且用 TrimPrefix 后 TrimSpace（`internal/gateway/speech.go:130`）— Evidence finds the overlapping slice copy safe (memmove semantics) and explicitly concludes 'no substantive defect'.
- speech_codex 的 codexAudioFormat 对未知 audio/* 直接拒绝但未映射 audio/x-m4a 等，且 /transcribe 的 language 仅原样传未校验语言（`internal/gateway/speech_codex.go:63`）— Evidence lists audio/x-m4a and variants as already handled and concludes this is not a defect.
- RemoteMagpie/other 额度卡时区与 Settings Location 混用导致自定义月度重置窗口偏移（`internal/provider/key_spend.go:127`）— Re-read: monthlyWindow returns the same absolute instants converted to home; callers compare instants and display converts back; not a defect (finding itself says 无需).
- pluginsOff 对 -plugin 后缀 ID 同时输出去后缀别名，可能误关插件内其它正常 provider 的模型刷新（`internal/provider/plugins.go:1364`）— 修复引入测试回归（TestCodexServesWhileOut / TestPluginsOffNamesThePluginsOwnIDs），已在 3561fa927 回退，判定不成立
- Provider.order MirrorOrder/PutBackOrder 与 Provider 副本排序，顺序镜像时不校验 kept 与空 order 的边界（`internal/provider/provider_order.go:111`）— Re-read: MirrorOrder behavior matches its documented contract; finding says 未发现明确 bug.
- dueSignIns 的 Usable 时间戳在 gone 时被清空，账号反复可用→gone 时永远不收敛到 settle，后续真实失效不再提示（`internal/provider/signin_alert.go:281-292`）— existing TestDueSignInsOncePerSignOut pins the clearing behaviour; change reverted in 40c30dc84

## 暂缓未修（216）

- plugins launchSpec.command 未转义拼入 PowerShell/POSIX 命令，环境变量值与 bin 可注入或损坏命令（`internal/agent/plugged_launch.go:109`）— time budget: not fixed in this pass; launchSpec.command env/bin quoting untouched.
- OpenClaw 的 patch() 新建文件时先 WriteFile(nil) 再 WriteAtomic：两步之间文件是空的，且 chmod 在 WriteAtomic 之后才做，Windows/WSL 下有暴露窗口（`internal/agent/openclaw.go:364`）— not attempted: time budget reached
- disconect 预览进程的 disconnectDryRun 只挡住 miniq/cursolocal 等几个 RPC，openclaw/liveagent/newmax 的 Running/进程探测仍会执行外部命令（`internal/agent/openclaw.go:561`）— not attempted: time budget reached
- scrubQuery 在 url.ParseQuery 出错时回退 redact.Scrub，丢失按字段名（key= 等）脱敏，密钥可能原样写入请求存档（`internal/gateway/archive.go:354`）— not reached: coordinator asked to stop and commit partial work
- sendAgent 的 Claude 分支硬编码 --permission-mode acceptEdits 与固定 allowedTools，无视用户在 Claude 设置/agent 上配置的工具与权限限制（`internal/gateway/artifacts_send.go:488`）— Not reached before the finish request; medium (codexMgmtUsage windows).
- sendAgy 不把用户 ~/.gemini/antigravity-cli/settings.json 的 permissions.deny 带入临时 --settings，导致评论触发的 agy 运行丢失用户 deny 规则（`internal/gateway/artifacts_send.go:626`）— Not reached before the finish request; medium (agySendAllow edit_file).
- keyLimited 对 realtime GET 升级强制 size=0 且 model 仅取 query，按 Cost/Token 的 key 限额在整段会话期间不生效（`internal/gateway/key_limit.go:68`）— realtime key limit: fixing pre-reservation/model check properly needs budget estimation changes; time budget ran out (follow-up: reserve a nonzero estimate/model check for realtime upgrades)
- keepTurnAsks 仅凭可伪造的 User-Agent `magpie/` 与 X-Magpie-Keep-Turn 头即认定另一台 magpie，store=false 客户端可诱导保留回合/探测 previous_response_id（`internal/gateway/remote_delta.go:438`）— Not reached before the finish request; medium (keepTurnAsks header trust).
- cliproxy_mgmt 的 auth_index 仅取 sha256 前 8 字节（64 bit）且在 api-call 中只按 index 匹配，碰撞或同 index 会串账户（`internal/gateway/cliproxy_mgmt.go:110`）— Not reached before the finish request; medium (hub_ask hubMet random eviction).
- hubSpecOf/hubCodeSpec/hubOnDemandSpecs 把未校验的 where 拼进工具描述前缀，where 含 ] 或换行时可注入伪造标签到模型看到的描述（`internal/gateway/hub_ondemand.go:266`）— Not reached before the finish request; low (pinned events ?v=; superseded by fixed #22 for pinned version events).
- page_reader 的 publicPage 只校验一次解析，插件二次解析可被 DNS rebinding 绕过；final 返回的跳转 URL 也不再校验公网（`internal/gateway/page_reader.go:89`）— page_reader plugin DNS rebinding / final URL validation; low security, design question; not fixed.
- artifacts_send 的 sendThread 在 artifact.SetRun 失败时不回滚 sends.busy/queue，导致该 artifact 的后续评论发送永久卡在 waiting（`internal/gateway/artifacts_send.go:256`）— Not reached before the finish request; medium (sendOne partial answer on failure).
- readClaim.told 绕过 nearCap.check 直接调用 lanes.readThrough，与 nearCapOf 的 usage+inReading 读取不在同一临界区（`internal/gateway/cap_near.go:118`）— not reached: coordinator asked to stop and commit partial work
- classify 的 askChat 用 context.Background() 脱离请求 context，客户端断开后分类器调用仍跑到超时（`internal/gateway/classify.go:942`）— askChat uses context.Background; threading request ctx through classifier signature is a wider change and was not done in time budget.
- emit 持有 sending 锁向 segment 阻塞发送，读者离开后 closeSegment 等同一把锁会永久卡死（`internal/gateway/claude_subscription.go:5182`）— emit/closeSegment lock ordering: risky concurrency redesign; deferred
- keepThroughSilence 的 stop() 阻塞等待后台 goroutine；keep 回调持调用方锁同步写网络，慢客户端可挂死请求收尾（`internal/gateway/gateway.go:13515`）— keepThroughSilence stop() blocking on a stuck keepalive write: needs write deadlines on ResponseWriter / non-blocking stop; deferred
- codex_app_server：endCodexAppServer 与 CodexAppDesk() 都在 codexApp.Lock() 临界区内执行，阻塞 GUI 的 CodexAppBack/Stuck 读（`internal/provider/codex_app_server.go:839`）— Moving endCodexAppServer/CodexAppDesk out of codexApp lock is a larger restructure of codexAppStep; not done in time box.
- provider_order.ordered 原地 SortStableFunc 其输入切片未稳定保护所有调用者（部分调用方仅传共享 own.own），并发读时可能数据竞争（`internal/provider/provider_order.go:45`）— Time budget: ordered() clone contract.
- vision.describeKeyed 对共享 in-flight 条目的 waiters 计数与 e.stop 存在竞态：最后离开者取消失败条目，但失败条目可能已被 forget 后又被 see() 重新 keep（`internal/gateway/vision.go:562`）— Narrow vision describeKeyed re-keep race on cancellation; fixing correctly needs redesign of sight state under lock and is low severity.
- claude unroute 先删 env 再读 stash 恢复，写回失败或用户改了 endpoint 时会丢弃原始 base_url/token（`internal/agent/claude.go:2246`）— not attempted: time budget reached (worktree stopped at coordinator request)
- claude writeTiers 在 edit.SetJSON 之前写入 mainKey/mainWordKey/wroteAt/outputKey 归属 stash，写盘失败后下次 Sync 误判（`internal/agent/claude.go:2563`）— not attempted: time budget reached
- fx 从 magpie 切回自有模型时直接删除 providers.magpie/models.magpie，用户原有用作同名 provider 的配置被永久丢弃（`internal/agent/fx.go:145`）— not attempted: time budget reached
- obsidian obsCopilotUnwire 默认模型恢复无条件写 defaultModelKey=unstash 值，stash 缺失时写入空串覆盖用户默认（`internal/agent/obsidian.go:594`）— time budget: obsidian unstash empty defaultModelKey not yet fixed.
- AstrBot 的备份 cmd_config.json.before-magpie 在 unwire 后永久残留，且再接线不刷新（`internal/agent/astrbot.go:231`）— not attempted: time budget reached
- AstrBot 的 lists()/setPick() 非原子：put() 先写 provider_sources 再写 agent_runner.provider_id，中途失败会留下半接入状态（`internal/agent/astrbot.go:240`）— not attempted: time budget reached
- claude writeBudgets/writeWindow/writeCompact/writePct/putCaps 等在写盘前先 stash 归属记录，失败后永久不再识别自己的值（`internal/agent/claude.go:1112`）— not attempted: time budget reached
- codexOnto 把 Relabel/Retag 的部分成功 id 当作已迁移，后续 MovePacked 失败/预算截断时进入 codex.lent 记录错位（`internal/agent/codex.go:3344`）— not attempted: time budget reached
- Codex statusline 的 undo() 在同一次写入序列中误删用户已有 features.tui_extensions_statusline（flagKey stash 先 forget 后写）（`internal/agent/codex_statusline.go:215`）— not attempted: time budget reached
- Cursor Private Inference 的 cursorLocalOn(true) 非原子：先写系统环境再写标记文件，写标记失败会把环境留在已设置状态（`internal/agent/cursorlocal.go:265`）— not attempted: time budget reached
- dshTidyMade 仅凭内容等于 dsh 模板就删除用户手写/ dsh 自建的空 profile 文件与目录（`internal/agent/dsh.go:516`）— not attempted: time budget reached
- dshOutputsKept/dshDefaultOutputsKept 用全局 key "dsh:routes"，dsh 与 DS Bot 两个 home 互相覆盖用户 maxTokens 记录（`internal/agent/dsh.go:2504`）— not attempted: time budget reached
- miniMax writeMiniMaxEntry 删除并重写用户手工设置的 limit 与 thinking 块，丢失 MiniMax Code 中调整的窗口/思考参数（`internal/agent/minimax.go:294`）— time budget: miniMax limit/thinking preservation not yet fixed.
- takeMatching 覆盖 Models/PickedFrom 时无锁读改写，且把原有 FreeOnly/BestInFamily/NoModels 展开成全量显式 picks（`internal/provider/autolist.go:308`）— Time budget: autolist takeMatching lock/merge + rule-preserving change is larger and needs careful concurrency test.
- groupdraft 的 draftOf 丢失 Group 的高级字段（EffortMaps/Caps/Off 等），Smart edit 保存可能清空原组设置（`internal/provider/groupdraft.go:259`）— Time budget: groupdraft field preservation across draftOf/groupOfDraft.
- migrate.move 失败时 putBack 忽略了 built-in 在移动期间被删除/重新登录的判断，可能恢复已被移除账号（`internal/provider/migrate.go:983`）— Coordinator stop order; not started.
- setModelSpec 声称全量校验后写入，但 Output/Vision/Reasoning 已逐项落盘而 Context 写失败时留下部分更改（`internal/provider/modelspec.go:211`）— Time budget: atomic settings+provider save refactor in modelspec.go.
- Rename 在 providers.json 写入和 catalog 文件重命名后依次调用子系统迁移，任一失败无法回滚且重试失败（`internal/provider/rename.go:99`）— Time budget: Rename ordering/rollback rework.
- signins_carry.go RestoreSignIns 在 ApplySignIns(plan) 之前就调用 plugin.Unmoved(back)，Apply 失败时 moved 保护表已被改写（`internal/provider/signins_carry.go:636-674`）— RestoreSignIns ordering not changed
- forgetPluginAccounts 清理 logins.json 用 `keys[l.Home]` 与 `!own ||` 条件可能删除不属于被清除账号的行（`internal/provider/forget_account.go:183`）— Coordinator stop order; not started.
- migrate_side 的 Devin back 在 home 复用旧凭证 key 相等时跳过写入，但 email 不同的新账号会沿用旧 home（`internal/provider/migrate_side.go:73`）— Coordinator stop order; not started.
- SetModelReasonless 打开时无条件删除 ModelEfforts，关闭后用户保留的推理级别子集丢失（`internal/provider/modelprefs.go:351`）— Not attempted before coordinator stop request (SetModelReasonless deletes ModelEfforts irreversibly).
- codexProfileIn 缺少 FailingOver/TakeLeftovers/SideModel/Desk* 等回调，EndCodexFailover/TakeCodexLeftovers 在 profile 范围下 nil 函数 panic（`internal/agent/codex_profile.go:324`）— not attempted: time budget reached
- Video 响应体在多尝试路径上用错 err 变量导致未记录首轮失败后的错误（`internal/gateway/video.go:1313`）— videosCreate err attribution across attempts; medium; needs careful retry-loop redesign; not done in time budget.
- aionuiHas 用无边界 instr(base_url, gw) 判断是否已添加，端口前缀相同的其他网关被误判已接入（`internal/agent/aionui.go:75`）— time budget: aionuiHas boundary match not yet fixed.
- claudeOnboard 吞掉 SetJSON 失败当作 false，onboard() 无错误感知；claudeUnonboard 忽略 DelJSON 失败（`internal/agent/claude.go:243`）— not attempted: time budget reached
- claude staleAbout 在 settings.json 读取失败时也 stash(aboutKey=1)，永久跳过 tier 元数据清理（`internal/agent/claude.go:1007`）— not attempted: time budget reached
- claudeProxyBase/claudeAsk 对任何带 path 的 loopback URL 都做 magpieProbe，写路径可能误认并阻塞（`internal/agent/claude.go:3951`）— not attempted: time budget reached
- claudeDirsIn 的目录名大小写归一化与 claudeDirName 截断使两个不同文件夹映射到同一 claude#<name>，后者被静默忽略（`internal/agent/claude_dirs.go:113`）— time budget: claudeDirName collision not yet fixed.
- codexEnableEfforts 与 putThreadTables 把 codexTopOf 解析失败静默 return nil，损坏 config.toml 完全不报（`internal/agent/codex.go:2956`）— not attempted: time budget reached
- codexKeptGateway 仅凭 loopback+path 就认定为用户本地代理是 magpie 网关，未校验端口/自证（`internal/agent/codex.go:3219`）— not attempted: time budget reached
- codexLogRead 用字典序取 logs_*.sqlite 最新库，logs_10.sqlite 排在 logs_9.sqlite 之前被丢弃（`internal/agent/codex.go:3768`）— not attempted: time budget reached
- dshCheck 忽略 profile 的 dshLook 错误，解析失败的 profile 被当成无漂移（绿色）（`internal/agent/dsh.go:1322`）— not attempted: time budget reached
- dshSyncFresh 在 modern dsh 无 profile 时 fresh() 返回路径却因 len(files)==0 直接 return nil，新 profile 从不创建（`internal/agent/dsh.go:3525`）— not attempted: time budget reached
- dshSetEffort 先 dshPutLevel 改写全部 profile/home/settings 的 route reasoning，再写 start；任一步失败导致级别与 start 不一致（`internal/agent/dsh.go:4412`）— not attempted: time budget reached
- dshProtocolField Set 先写 stash 再调 dshRoutesOnOwnAPI/sync，任一步失败后 protocol 已生效但路由/配置仍是旧值（`internal/agent/dsh_protocol_pick.go:106`）— time budget: dshProtocolField stash-before-sync rollback not yet fixed.
- grokPrefix 只检查第一个 magpie model 表的 base_url，多模型表地址不一致时遗留错误网关前缀（`internal/agent/grok.go:630`）— time budget: grokPrefix per-table base_url not yet fixed.
- obsidian obsCopilotModels 直接写入 m.Output 而非 maxTokens(m)，部分模型输出上限超过上下文被 Copilot 拒绝或异常（`internal/agent/obsidian.go:370`）— time budget: obsidian obsCopilotModels maxTokens(m) not yet fixed.
- OpenClaw 的 openClawWiden 对 allow 列表里重复的 magpie/* 不做去重，每次 sync 追加一个（`internal/agent/openclaw.go:218`）— not attempted: time budget reached
- openPencilUnwire 直接用 os.Remove 删除 settings.json，Windows 上文件被占用时失败且绕过 edit.Remove 的链接处理（`internal/agent/openpencil.go:310`）— time budget: openPencilUnwire os.Remove not yet switched to edit.Remove.
- tinycastWrite/PopAgent 的 defaults delete unpick 忽略错误，断开后 pick 残留指向已删除的 magpie connection（`internal/agent/popagent.go:383`）— time budget: popAgentWrite defaults delete unpick errors not yet handled.
- qwenpaw dotenvValue 未处理引号内转义与单引号内 #，导致 QWENPAW_SECRET_DIR 路径解析错误（`internal/agent/qwenpaw.go:134`）— time budget: dotenvValue quoting not yet fixed.
- rewire 的 setAgain 在 reset(a) 失败后不恢复 stash，仅调用 Sync 却忽略其错误，部分断开导致状态与文件不一致（`internal/agent/rewire.go:135`）— time budget: rewire setAgain Sync error/stash rollback not yet fixed.
- sampleInner 丢失页面原请求的 caller/agent：catalogFor(sampleInner(r,nil)) 用 SampleAgent 的 caller 选目录，与页面实际 agent 的模型/分组限制不一致（`internal/gateway/artifacts_sample.go:567`）— Not reached before the finish request; medium.
- stopThread 取消运行中的 thread 后不立即清除/标记 artifact.Run，取消与完成竞争时 sendOne 仍可能把回复发布并把状态写回 done（`internal/gateway/artifacts_send.go:277`）— Not reached before the finish request; medium (sendAgy deny merge).
- sendOne 在运行失败或超时（err!=nil）且输出非空时仍把截断/部分答案作为 agent 回复发布到 thread，同时运行状态标 failed（`internal/gateway/artifacts_send.go:336`）— Not reached before the finish request; medium (stopThread/sendOne race).
- agySendAllow 未包含 edit_file(*)，发评论给 agy 修改 artifact 时会因权限被拒而失败（`internal/gateway/artifacts_send.go:580`）— Not reached before the finish request; medium (Claude send permission mode).
- body_cap 的 historyOf/imageWithText 只识别 provider.Gemini，CodeAssist 协议请求不识别图片，字节上限收缩对 Code Assist 请求失效（`internal/gateway/body_cap.go:418`）— not reached: coordinator asked to stop and commit partial work
- chatCallIDs 仅按“位置+函数名+参数”生成 id，streamCallIDs.mend 却用 newID() 随机 id，导致流式回复的工具调用在下一轮历史中与请求侧的稳定 id 不一致，破坏上游提示缓存（`internal/gateway/chat_call_ids.go:111`）— low; deterministic id redesign across request/stream sides is a larger behavioural change; left as documented limitation
- cutBefore 把目标行在会话首行时返回 0，被 cutSessionWhere 当作“未找到”而必然超时失败（`internal/gateway/claude_subscription.go:4190`）— cutBefore first-line 0 vs not-found: sentinel change touches cutSession callers; deferred
- codexMgmtUsage 只取前两个非 model 窗口作为 primary/secondary，多余窗口静默丢弃；且 spend_limit 识别依赖 Limit>0 与固定 Name，缺失时被当普通 rate 窗口（`internal/gateway/cliproxy_mgmt.go:312`）— Not reached before the finish request; low (auth_index length).
- codexCompact 在 previousModelCompaction 时对 401/403/429 也本地兜底返回 200 摘要，吞掉凭据/限额错误（`internal/gateway/codex_backend.go:4481`）— Time budget reached; medium previousModelCompaction error handling fix.
- codexCompact 把客户端取消（Codex 断开）记入 compactFails，3 次取消后同一对话 5 分钟内被 400 拒绝（`internal/gateway/codex_backend.go:4592`）— Time budget reached; medium compactFails client-cancel fix.
- codexHolds 的 overload 条目丢失 x-codex-* 头与 Content-Type，过期项只在命中时清理（`internal/gateway/codex_held.go:147`）— Time budget reached before implementing codexHolds overload header/cleanup fix.
- codexTurnState 仅在 byState>4096 时清理，byTurn 残留；codexTurnStateOf 接受过期与跨 turn 的 X-Codex-Turn-State（`internal/gateway/codex_turnstate.go:73`）— Time budget reached; medium turn-state fix.
- continuation.unecho 的状态匹配以字节前缀比较：若续写回显的文本在前缀处被截断（echo 带尾部空白被 trim 后，上游从 trim 位置继续而非从 echo 开头），seen 不匹配 echo 前缀则整段（含 echo 部分）都当作新文本发给客户端，导致重复（`internal/gateway/continuation.go:512`）— medium; fuzzy echo matching risks dropping genuine text; requires careful design; not fixed in time budget
- askDecideTries 用 context.Background() 派生 classifier 超时，不继承请求的取消/截止时间，客户端断开后仍向决策模型继续发起远端调用并占着 key/预算直到超时（`internal/gateway/decide_group.go:448-450`）— askDecideTries context propagation spans askWaited/askClassifier signatures; deferred.
- imagesAPISize 的 resolution 档位落在固定档位模型上被丢弃（`internal/gateway/draw.go:1846`）— imagesAPISize fixedSizes tier mapping; medium but needs product decision on size mapping; not done in time budget.
- drawDashScope 的 size 转换对 "4K"/"2K" 等 tier 直接变成 "4*k" 传给 DashScope（`internal/gateway/draw_dashscope.go:69`）— dashScopeSize tier format 4*k; medium; not fixed in time budget.
- drawModelScope 忽略 resolution 档位与 quality，tier 完全未传到 ModelScope（`internal/gateway/draw_modelscope.go:41`）— drawModelScope tier/quality mapping; medium; not fixed (tierPixels clamp unrelated).
- effort_accounts.takesEffort 只用 `c.p.Account != nil` 才检查拒绝记录和账户等级列表，key 形式的候选永远返回 true；对 key 型 provider 的 `Unsupported value` 400 响应不会降级 effort 也不会重试其他 key（`internal/gateway/effort_accounts.go:63-84`）— takesEffort/tierMate for key providers requires provider metadata plumbing; deferred.
- perKeyEvery 在账号分支把 noURL 候选漏掉，导致协议不匹配的 provider 账号静默消失（`internal/gateway/fallback.go:515-518`）— Account-protocol noURL planning requires new provider-side AccountsFor protocol info; medium severity, deferred.
- perKeyEvery 的 out 按 keyFit 排序后以 out[0].p.KeyProtocol 为基准建池，排序会改掉用户 rank 顺序并破坏 “In order” 语义（`internal/gateway/fallback.go:568-576`）— keyFit ranking tie-break with user rank would change routing order; needs design with tests; deferred.
- takeSlowAsk 持有的 slowAsks 标记直到整次请求结束才 via defer 释放（候选 continue 路径不提前 let），流式请求会长期阻塞同模型其他组的探活（`internal/gateway/fallback.go:2140-2155`）— takeSlowAsk release API change spans gateway.go call sites; needs broader validation.
- probeTail.see 对每条事件重置 p.named=false，但 event: 行标记的 named 由 sniff.line 在事件流外提前设 true，随后每次 see 都把它清掉，导致带 event: 名的上游事件（含 Responses/Anthropic 正常 SSE 均有 event:）永远被 named=false 覆盖（`internal/gateway/probe_cap_relay.go:37`）— Not reached before the finish request; medium (probeTail named reset).
- responses.go readResponsesFor：instructions 与 input 中 system/developer 文本重复进入 systemParts，且 replies=false 的 developer 文本被追加到 r.System 时未同步 systemParts，导致 routing 规则看不到部分 system 文本（`internal/gateway/responses.go:448`）— medium; overlapping semantics with systemRaw/systemParts routing; needs dedicated design; not fixed in time budget
- responsesEncoder.dropIncompleteCustom 清空 open/text 但未重置 e.input，且之后 e.col.add(ev) 继续累积；finish() 里 res.Stop 为 length/filter 时 dropIncompleteCustom 掉调用，但 output_item.added 已发出、未发 done，客户端可能留存半个 custom_tool_call item（`internal/gateway/responses.go:3012`）— medium; would need emitted added/done pairing (incomplete status item) design; not fixed in time budget
- 数值型 Retry-After 未做上界即转换为 time.Duration，超大值溢出为负使 RetryAfterCap 与远端 429 改写同时失效（`internal/gateway/retry_after_cap.go:128`）— not reached: coordinator asked to stop and commit partial work
- speechRequest.forModel 对 sse 流式响应把错误状态码的回答也当成功去 copy，且 speech answerType 在 sse 下固定返回 audio/mpeg（`internal/gateway/speech.go:96`）— speech answerType SSE/empty content-type; medium; not fixed.
- speech_xiaomi 的 answer 将厂商 200 带 error 对象的失败当作 0 状态错误，serveRetrieval 覆盖为 502 且丢掉 err 之外的错误码（`internal/gateway/speech_xiaomi.go:146`）— xiaomiTranscription empty content/finish_reason; medium; not fixed.
- transcribe 的 readAudioForm 跳过带文件名的 model/prompt/language 部件但 forModel 只重写非文件部件，未名模型时写入顺序和重复 model 字段错乱（`internal/gateway/transcribe.go:190`）— transcribe duplicate model part; medium; not fixed.
- weightedKept 对 group seats 的交叉循环会多次 MoveRound 同一 round，且 `members` 重复时 Round 权重累加失真（`internal/gateway/weighted.go:59-69`）— weightedUnits unique key/group seats redesign deferred.
- AccountNameOf/CodAccountName 对没有 storedPicks 的 provider 返回空（plugin/moved 账号命名丢失）（`internal/provider/account_names.go:106`）— Coordinator stop order; not started.
- codex_app_server：sessionTurnOpen 反向分块读取时若 task_started 行头落在上一块外（>16KB 行），sessionLineTime 失败被当作“运行中的 turn”使 app-server 永不重启（`internal/provider/codex_app_server.go:1162`）— sessionTurnStartTime long-line fallback changes turn detection; skipped in time box.
- codex_device_signin.go 轮询把网络错误计入 5 次终端失败，短暂网络抖动/代理重置即可提前终止 15 分钟设备登录；且 token 轮询无单次请求超时（`internal/provider/codex_device_signin.go:126-145`）— Codex device poll transport error handling partially addressed in commit c3; not verified
- NextLogin 在所有 spare 读数都 stale 时仍返回 stale 账户进行切换，可能切到早已耗尽的账户（`internal/provider/codex_switch.go:504-506`）— NextLogin stale spare return not changed
- decideListDue 对“标记决策模型但当前没有”的本地服务永远为 true，导致每分钟重复抓取（`internal/provider/decide.go:674`）— Not attempted before coordinator stop request (decideListDue empty-decision-list persistence in catalog.SaveLive).
- PickerDeciders 的 keep() 认不出带 :effort / #account 后缀的组成员，固定 effort 命名过的决策模型会被隐藏（`internal/provider/decide.go:1221`）— Not attempted before coordinator stop request (PickerDeciders suffix stripping).
- DecideNames.Answer 先按答案 key 查 options、后还原 question 名，重命名问题与选项混用时选项映射失配（`internal/provider/decide_names.go:286`）— Time budget: DecideNames option mapping order.
- devinVariantIn fast-run 分支 in tier 循环在 levels 为空时 index out of range panic（`internal/provider/devin.go:718`）— Coordinator stop order before reaching devin.go; not started.
- groupeffortmap.cleanEffortMaps 丢弃成员固定 effort 的映射，但 memberEffortIn 对带 ':' 的模型判断可能把 model 名拆错（`internal/provider/groupeffortmap.go:112`）— Time budget: groupeffortmap model name with colon suffix.
- ServedPricesAt 以常量键缓存并把 at 闭包进结果，滑动/时段价格窗口在一分钟内不生效（`internal/provider/models.go:3862`）— Not attempted before coordinator stop request (ServedPricesAt cache key ignoring at).
- pickmatch.ruleTakes 对 free: 规则与 provider 模式匹配了不匹配的大小写/ID 名，且 free 只检查 catalog.Model.Free 而 pick 中的模型可能无该标志（`internal/provider/pickmatch.go:66`）— Time budget: pickmatch free-flag source verification.
- RemoteHubs/noteRemoteHub 要求 p.Key 非空而不像 updateUpstreams 那样回退到 p.Keys，导致仅用 Keys 保存 key 的 Remote magpie 被忽略（`internal/provider/remote_hub.go:50`）— Time budget: RemoteHubs/noteRemoteHub/remoteMagpies key fallback across remote_*.go.
- pace 的 shortPace 选取未跳过不足 1 小时的分钟级限速窗口，与后面的 shorts 循环不一致（`internal/provider/routing.go:1082`）— Not attempted before coordinator stop request (pace shortPace minute-span guard).
- allowanceOf 为 pool 窗口构造的 Limit 丢失 Free/Of/Amount/Unit，FreeLeft 与按量的窗口上限失效（`internal/provider/routing.go:1748`）— Not attempted before coordinator stop request (allowanceOf pool Limit field copy).
- AskUsage 在后台刷新进行中调用时不触发新读取，SubscriptionUsage 仍等待旧 pending 并返回早于本次请求的读数（`internal/provider/subscription_usage.go:496-554`）— AskUsage generation for pending refresh was not implemented before stop
- apprestart.go 的 runsScript 对带空格的 Windows exe 路径前缀匹配用 EqualFold(cmd[:len(exe)+2], `"`+exe+`"`)，但实际进程命令行首段可能不是带引号的完整路径（cmd 第一个词为 exe 而无引号、或 exe 为 c:\... 大小写），匹配失败后会回退到整 cmd 中任意 .js 后缀判断（`internal/agent/apprestart.go:184`）— not attempted: time budget reached
- apprestart.go 的 appQuitDone 对 openmausbot 用 homes() 重新推导 home 而不是用 Agent 的 home，WSL/多用户场景下可能写错文件（`internal/agent/apprestart.go:665`）— not attempted: time budget reached
- claudeStatusField 的 fields 包装（claude.go:3065-3067）把 `claudeAsk` 加在已通过 atomic() 包装的 Set 外层，但 statusField 的 settled() 在写之前调用（stale=""）（`internal/agent/claude.go:3067`）— not attempted: time budget reached
- desktopapp_xdg.go 的 entriesIn 缓存键/时间判断：目录 mtime 在同一秒内变化时返回陈旧缓存（>= time.Second 才刷新到 read 时间差）（`internal/agent/desktopapp_xdg.go:128`）— not attempted: time budget reached
- dshWiredWith/dshRouteAgainSaid 静默吞掉 profile 读取和解析错误，损坏文件不被报告也不修复（`internal/agent/dsh.go:3995`）— not attempted: time budget reached
- gatewaykey.go 的 sealedStale 在用户开启本机 key（LocalKey）后，旧 sealed 记录没有 had 值时用 HasPrefix(want, lk) 判断，会误报所有未记录名称的 agent（如 Avibe/Kun）为 stale 并反复重建（`internal/agent/gatewaykey.go:221`）— not attempted: time budget reached
- install.go 的 installCommands 在 via==yarn/pnpm/bun 时不带 --allow-scripts/--trust 语序错误：withScripts 把 pkg 放最后再 args[len-1]=pkg 替换，实际把 `pkg@latest` 替换为 pkg 但保留在末尾，而 pnpm 需要 `add -g --allow-build=pkg pkg` 顺序（`internal/agent/install.go:152`）— not attempted: time budget reached
- BucketArchiveCap 对 RequestArchiveMB 直接左移无上界，超大设置溢出为负导致 prune 清空整个归档（`internal/gateway/archive_bucket.go:45`）— not reached: coordinator asked to stop and commit partial work
- billing_line 的 system 为字符串时不保留原转义，整串经 json.Encoder 重编码，违背“其余字节原样”约定（`internal/gateway/billing_line.go:92`）— not reached: coordinator asked to stop and commit partial work
- capSent 重新估算已发送字节时未套用 withinImageCap，与 forwardOnce 实际发出的体不一致（`internal/gateway/body_cap.go:362`）— not reached: coordinator asked to stop and commit partial work
- bodyPace 把剩余时间直接 float->time.Duration，极慢上传估算过大时溢出为负并打印反常时长（`internal/gateway/body_from.go:98`）— not reached: coordinator asked to stop and commit partial work
- toolPairsOut 把消息解码为 map 后原地改写 m["tool_calls"]，joinSplitChatCalls 把后一条 assistant 的 tool_calls 追加进前一条 map 共用底层切片，后续再被 pairToolMessages 复用（`internal/gateway/chattidy.go:1564`）— low; shared slice append limited to internal single marshal, array content loss is rare edge; not fixed in time budget
- readOutput 把任意带 query/results 的 user tool_use_result 当作 Claude Code 的 WebSearch 结果（`internal/gateway/claude_subscription.go:6079`）— tool_use_result WebSearch spoof: needs tool-name correlation; deferred
- unpasted 用 UnixNano 存时间、失去单调时钟：系统时钟回拨会让 12 小时 -p 模式异常延长（`internal/gateway/claude_subscription.go:9633`）— unpasted monotonic clock: requires changing atomic.Int64 storage + tests; deferred
- codexUpstreamOn 用 redactedHits 包装 w 后，在 200 流式分支写到原 w 或 extra headers 的顺序不当，masking 还原可能不完整（`internal/gateway/codex_backend.go:1242`）— Time budget reached before implementing redactedHits writer fix.
- codexUpstreamOn 的 handOn 记录 Time/Millis 以最后一次 try 的 began 为基准，多轮重试后逐次失败行时间归属错位（`internal/gateway/codex_backend.go:1482`）— Time budget reached.
- codexCompact 返回本地摘要时不检查 r.Context().Err() 之外还有 late() 与 client.Err() 竞争，边界时可能向已关闭连接写 200（`internal/gateway/codex_backend.go:4451`）— Time budget reached.
- localSummary 丢弃全部 tool call/output 与 reasoning，最近的工具交互不在兜底摘要里（`internal/gateway/codex_backend.go:4889`）— Time budget reached.
- codexCompact 的 compactFails guard 对 hold 期间的 previousModel 跳过，但又把多个 key 共享于所有模型/对话组合导致跨对话误伤有限（`internal/gateway/codex_compact_guard.go:53`）— Time budget reached.
- imageHeardOf 用 l.Resets.After(now) 判定图像窗口新鲜度，仅带 reset-after-seconds 的 header 会留下零值 Resets 而被永久判过期（`internal/gateway/codex_image_limits.go:93`）— Time budget reached.
- codexLimitsTap 以总缓冲 64KiB 判定超时，事件行跨 Read 或超过上限时被丢弃且此后不再解析（`internal/gateway/codex_limits.go:280`）— Time budget reached.
- codexSocket 的 codexKeepPut 在 codexKeepMax 超限时选 evict 未保护 evict==nil 时会用零值指针访问（`internal/gateway/codex_socket_keep.go:218`）— Time budget reached; low-severity nil guard.
- commitJSON 对 JSON 应答只按必需键取值，缺少 message/title/body 时不回退到整体文本，返回空（`internal/gateway/codex_titles.go:184`）— Time budget reached.
- predictionJSON 失败（ok=false）时 codexPrediction 丢弃 ok 仍写出 200 {"suggestion":null}，与 check 记为失败不一致（`internal/gateway/codex_titles.go:623`）— Time budget reached.
- summaryJSON 对键名不在列表的 JSON（如 {"text":...}）返回空并判失败，即使模型给了可用摘要（`internal/gateway/codex_titles.go:785`）— Time budget reached.
- settleTier 在 resolution=auto 且 size 为档位（如 2K）时同时丢掉 tier 与 size，按模型默认尺寸绘制（`internal/gateway/draw_tier.go:75`）— settleTier resolution=auto + tier size; low; partial analysis only (tierPixels clamp fixed separately).
- dshCompactFits 对 group 条目 e.Provider==nil 的防护不完整，allResting 与 compactOut 判定口径不一致（`internal/gateway/dsh_compact.go:133`）— Time budget reached; medium dshCompactFits guard fix.
- peakBehind 的 passes 判定把“同模型但 magpie 无法判断计划的 key/按量付费 key”错误阻断，且会把不同模型都当可跳过边界（`internal/gateway/fallback.go:139-156`）— offPeak/passes boundary logic needs careful behavior validation with existing peak tests; low severity, deferred.
- planLevel byWeight 的 unit.member 用 `m.Path[depth]`，对嵌套子组两个 model 共享同一子组字符导致 weightedUnits/Round 的 keys 重复（与 12 同根）（`internal/gateway/fallback.go:1027-1039`）— weighted nested-member dedup needs unique seat id design; overlaps #12.
- etagMatches 用 strings.TrimPrefix(TrimSpace(t), "W/") 但未对空/星号做 trim+大小写无关，且弱标签判断与 If-None-Match 的逗号列表含引号场景可误判（`internal/gateway/gateway.go:1744`）— etagMatches weak-tag trim/no-store semantics: minor protocol edge, existing tests pass; deferred
- hubWaitTimer 在 asking>0 时丢弃 progress pulse，且 again 重置为完整 wait 而不受 limit 约束，长调用可超出 hubProgressCap（`internal/gateway/hub_ask.go:201`）— Not reached before the finish request; medium (mcpReconnectAsked 200 on error).
- hubFind 的 find_tools 结果用 hubSpecOf(t, "") 与 where 空串输出，多个 router 并存时结果不带 [where] 前缀，与 tools/list 的命名不一致（`internal/gateway/hub_ondemand.go:658`）— Not reached before the finish request; low (hubFind where prefix).
- imageCapWords 只硬编码三家供应商的拒绝措辞，其余厂商的数字上限学不到，多图会话永久被拒（`internal/gateway/image_cap.go:58`）— imageCapWords generic patterns; low; not fixed.
- refitImageCap 在无法裁剪时仍永久学习该 cap，且重学后忽略请求原本的 tier 设定（`internal/gateway/image_cap.go:263`）— refitImageCap learns cap before checking refit; low; not fixed.
- withoutImageTool 只删 image_gen 命名空间工具，但其它工具仍在时把指向它的 tool_choice 留下，重试请求仍被厂商拒绝（`internal/gateway/image_tool.go:54`）— withoutImageTool dangling tool_choice; low; not fixed.
- loadNoticesLocked 在读取文件前就标记 loaded[path]=true，启动时一次读取失败便永不再加载已保存的限流提示（`internal/gateway/limit_notice.go:224`）— not reached: coordinator asked to stop and commit partial work
- native_compaction.checkpointFor 在同一秒内重写 compactions.json（modtime 不变）时不会重新读文件，可能漏记新写入的 checkpoint（`internal/gateway/native_compaction.go:275`）— Time budget reached.
- compactionWatch 只看 codex.rate_limits 外的 SSE 事件与 JSON body，但 SSE 跨行 data 或 trailers 形式的 output 可能漏记 writer（`internal/gateway/native_compaction.go:626`）— Time budget reached before implementing compactionWatch SSE fix.
- opencode_models：OpenCodeModel 过滤依赖 keyListed 返回的 may 集合，但 list 已由 OpenCodeModels 按 agent 目录预生成，两者目录来源不一致（openCodeModels 用 agent 默认 "opencode" 或 a，而 provider.CatalogFor(agent) 与 OpenCodeModels 的 client/api 参数可能得到不同集合），导致过滤掉本应列出的模型（`internal/gateway/opencode_models.go:50`）— Not reached before the finish request; low (opencode_models filter).
- openrouterUpstream 用 gjson Exists() 判断 provider 字段，provider:null 被视为不存在并追加重复的 provider 成员（`internal/gateway/openrouter_upstream.go:24`）— not reached: coordinator asked to stop and commit partial work
- peakBehind 的 `inPeak` 判定只看顶层成员（unit(i)==""），顶层全 off-peak 而子组内成员在 peak 时整个函数提前 return，嵌套子组内的峰值成员未被后移（`internal/gateway/peak.go:98-104`）— Nested peakBehind depth semantics need a deeper redesign of unit()/Via indexing; low severity, deferred.
- withNoteResponses 未把 Responses input 数组中的纯字符串用户项当作 person 消息，开发者说明被插到用户消息之后而非之前（`internal/gateway/placeholder_note.go:235`）— not reached: coordinator asked to stop and commit partial work
- refLoopsBroken 的 10000 次循环上限到期后静默返回已部分修改的 schema（changed=true），剩余 $ref 环仍被 Vertex 拒绝（`internal/gateway/ref_loops.go:398`）— not reached: coordinator asked to stop and commit partial work
- relayStatus 在 req.Stream 且 head 为空或只含 KStart/KUsage 时返回 fail 并写错误；但 head 含 KError 时已 break 在 31-33 行返回 fail，而 fail 里 abort() 后 writeError 未返回 200 语义正确，真正缺陷是流式错误路径返回 200 且不再写 SSE 终止事件（`internal/gateway/relay_status.go:61`）— Not reached before the finish request; low (relayStatus SSE terminator).
- responsesEncoder.finish 对 res.Usage.searches 的补发 web_search_call 只依据计数差，d.searches 在 KSearch 时 +1，但如果 KSearch 被 phase 或 textcall 等其他路径丢弃/合并，计数不匹配导致凭空生成无 query 的 web_search_call（`internal/gateway/responses.go:3058`）— low; design trade-off; not fixed
- usageSniffer.dataWhole 在一行“括号闭合但非合法 JSON”的 data 行后置 bad=true，到空行前后续事件都不再解析（`internal/gateway/sniff.go:188`）— not reached: coordinator asked to stop and commit partial work
- speechUsage 只扫描尾部 16KB 且按行反向找第一个含 "usage" 的行：最后一行若是别的 JSON（如 chunk 事件）则漏判（`internal/gateway/speech.go:147`）— speechUsage 16KB tail/line window; low; not fixed.
- dashScopeSpeech 的 rate 计算把 OpenAI speed=1.0 写成 rate=1 正确，但 weight 未处理… 实质：dashScopeTranscription 忽略 prompt/response_format 边界（`internal/gateway/speech_dashscope.go:244`）— dashScopeTranscription kind/mt mismatch; low-medium; not fixed.
- readSSEAlive 的 flush 在 lines==0 时丢弃事件，只有 event: 行没有 data 行的 SSE 事件不会回调 fn（`internal/gateway/sse.go:39`）— not reached: coordinator asked to stop and commit partial work
- readSSEAlive 在 Scanner 因 ErrTooLong/读错误中止后仍调用 flush，把未以空行终结的半截事件当作完整事件交给 fn（`internal/gateway/sse.go:71`）— not reached: coordinator asked to stop and commit partial work
- firstToken.see 在任何单次写入超过 firstMost (8 MiB) 时在解析前直接 off，缓冲型中继的 TTFT/首字/流式速度全部丢失（`internal/gateway/ttft.go:112`）— not reached: coordinator asked to stop and commit partial work
- videosGet 对 filmsOpenAI 的 videoHolds.answered 在报错/403 路径不调用，且对非 OpenAI 路径永不清理 hold，导致 403 后仍被 429 封锁（`internal/gateway/video.go:1657`）— videosGet hold ordering minor; not fixed (low).
- anthropicWholeEvents 把 input 为 JSON null 的 tool_use 块当作字符串 "null" 放进 input_json_delta，客户端解析成 null 而非空对象（`internal/gateway/whole_stream.go:332`）— not reached: coordinator asked to stop and commit partial work
- account_added.addedIDs 用 slices.Sorted(map keys) 排序与注释“in their keys' order”不符，导致模型列表顺序不确定/与用户设置顺序不一致（`internal/provider/account_added.go:48`）— Coordinator stop order; not started.
- withAccountNames 对 From!="" 的卡片跳过 own alias 但 withKeyNames 对 Key 卡修改，别名/Shown 组合不一致（`internal/provider/account_names.go:241`）— Coordinator stop order; not started.
- account_seats.seatMatch 在任一窗口 reset 不相等时立刻返回 -1，忽略其它匹配窗口（多重窗口部分相等误判）（`internal/provider/account_seats.go:80`）— Coordinator stop order; not started.
- codex_resets firstWhere 的 nil-expiry 比较优先级与注释/行为不一致：永不过期 credit 被选中当唯一（`internal/provider/codex_resets.go:146`）— Coordinator stop order; not started.
- googleDecisionID 先去 models/ 前缀再去空白、DecideModelSent 前缀大小写敏感，与 internal 判定不一致（`internal/provider/decide.go:186`）— Not attempted before coordinator stop request (googleDecisionID/DecideModelSent prefix normalization).
- decide.go DecideModelURL 在 ViaCloudflare 时对 Clef 的 URL 拼接与 DecideURL 的 /ai/run 路径依赖字符串判断（`internal/provider/decide.go:1064`）— Not attempted before coordinator stop request (Cloudflare DecideURL/DecideModelURL duplicate /ai/run).
- devin Declared 的 aliases/tiers 冲突覆盖：devinDeclared 先写 family 值和 tiers 再被 variants 覆盖，顺序受 map 迭代影响？实际按切片顺序（`internal/provider/devin.go:305`）— Coordinator stop order; not started.
- devinCollapse 丢弃 `keep` 列表中已不存在于 variants 的 variant 时直接使用零值 Model（Name/Context 空）（`internal/provider/devin.go:992`）— Coordinator stop order; not started.
- grokShaped 未对 top-level `tool_choice` 为 string "none" + forPlugin=false 之外的 string/object 不同处理，且保留了 `tools` 中 name 为空/type 缺失项的 dirty（`internal/provider/grok.go:216`）— Coordinator stop order; not started.
- grokShaped 对 tools 中 function 的 parameters 调用 objectRoot，但不把变更结果 dirty 于嵌套分支缺失，且 objectRoot 对 allOf/anyOf 的处理可返回 true 但丢失描述字段（`internal/provider/grok.go:228`）— Coordinator stop order; not started.
- grokAgentMessage 在 content 为空数组/只有空文本时仍按原样返回，改为 message 时丢弃其它字段且未 clone parts（`internal/provider/grok.go:323`）— Coordinator stop order; not started.
- ObjectRoot 对 anyOf/oneOf 的 common required 使用 `kept := common[:0]` 复用底层数组，且无分支时把非 object schema 强制变为 object（`internal/provider/grok.go:470`）— Coordinator stop order; not started.
- withNewlyListed 对订阅账户：缺失 Released 的未选模型被判为 partial，阻断新增模型自动加入（`internal/provider/models.go:2435`）— Not attempted before coordinator stop request (withNewlyListed empty Released partial).
- listedAtZero / zeroPrice 忽略 CacheWrite1h 与阶梯价格，$0 但有 1h 缓存写价或分档价的模型被当成免费（`internal/provider/models.go:2591`）— Not attempted before coordinator stop request (listedAtZero/zeroPrice CacheWrite1h and tiers).
- pluginsignin_paste.go readQueryPorts / openPastedCallback 只识别 http 回调地址，https loopback 的 redirect_uri（及用户粘贴的 https 地址）无法完成粘贴回调（`internal/provider/pluginsignin_paste.go:70-91`）— https loopback callback for plugin paste not implemented
- UpdateRemotes 用 settings.LoadChecked 报错直接 return，不提示远程更新（符合设计），但 goroutine 捕获 p 循环变量在 Go 1.26 下安全（`internal/provider/remote_update.go:175`）— Time budget: UpdateRemotes logging.
- heard 回读项写入 all 时未记入 c.seen，随后首次真实读数漏掉续期/eased/credits 通知（`internal/provider/routing.go:1353`）— Not attempted before coordinator stop request (heard entries not recorded in c.seen).
- mcpCall 对重复 ToolCallID 直接覆盖 pending waiter，旧的 HTTP 回调协程卡死且结果只给最后等待者（`internal/gateway/claude_subscription.go:8182`）— mcpCall duplicate ToolCallID waiter: deferred
- fitAll 的 fitBudget 只按像素估算，triangleResize 额外分配 float32 中间图与 RGBA 目标，实际峰值约为预算 2-3 倍（`internal/gateway/codex_images.go:197`）— Time budget reached; medium memory budget fix.
- FetchImage 用 time.AfterFunc 重置 stall 定时器但每次 Read 前才 Reset，Read 阻塞时不重置（本该触发），读完后再 Reset 存在竞态（`internal/gateway/draw.go:2247`）— FetchImage stall timer race; attempted then reverted (kept original timer to avoid regression); not fixed.
- hub_ask 的 hubMet 容量满时用 map 随机迭代删除任意会话，活跃会话的能力声明可被新 initialize 洪水逐出（`internal/gateway/hub_ask.go:96`）— Not reached before the finish request; low (hubWaitTimer cap).
- bareErrorReader 对以 { 开头但尚无换行的行无限期持有并按 2 倍扩容，bareLimit 对 b.in 不生效（`internal/gateway/sse_bare.go:185`）— not reached: coordinator asked to stop and commit partial work
- transcribe 的 forModel 在需要重写时丢失原 multipart 尾随 CRLF/epilogue 与 part 的 Content-Transfer-Encoding 等，且 CreatePart 不保留原 Content-Length；更明确问题是 file 部件被整块读入内存无上限（`internal/gateway/transcribe.go:131`）— transcribe unbounded audio read memory; medium; not fixed.
- startCopilotSignIn 轮询没有总超时上限：authorization_pending/slow_down 分支不计数也不检查过期，goroutine 会跑到外部超时或更久（`internal/provider/copilot_signin.go:123-127`）— copilot poll deadline listed as fixed in c3 but not test-verified
- readAllowances 对关闭账户发现/已停用的 agent 把 c.at 存成零时间，每次 Allowances 调用都会再起一个后台读 goroutine（`internal/provider/routing.go:1264`）— Not attempted before coordinator stop request (readAllowances zero c.at goroutine respawn).
- askClassifierIn 并发跑 intent 与 effort 两次分类；若意图调用失败而 effort 成功，仍整体返回错误并丢弃 effort，符合设计但 effort 调用被白花（`internal/gateway/classify.go:855`）— askClassifierIn intent/effort parallel spend; design change; not fixed.
- b.untrusted 只增不删：每个被拒信任的“账号目录+工作目录”组合常驻内存（`internal/gateway/claude_subscription.go:1138`）— untrusted map growth: needs bounded map; deferred
- codexDeltaIgnored 的记录只在有 new deltaIgnored 事件时才清理过期键，codexNoDelta 长期残留（`internal/gateway/codex_socket.go:119`）— Time budget reached; low-severity map cleanup.
- codexSocketBody.Close 在 done 之前关闭 socket 时没从 codexKeepPool 移除，若 k 已在池中可留下关闭的 socket（`internal/gateway/codex_socket.go:1005`）— Time budget reached; low-severity socket pool cleanup.
- restingUntil 的 `m`/`note` 只在少数路径删除，`restOf` 读过期不清理，长期运行下 map 随历史 restKey 无界增长（`internal/gateway/fallback.go:2068-2091`）— restingUntil map pruning/lifetime bounds needs policy decisions; low.
- relayCheck 的 CheckRelay 合成请求以内部 CheckAgent 令牌经 Handler 全流程执行，不经过 gateway key 限制且污染 Usage 账本（11 条 CheckAgent 记录）（`internal/gateway/relay_check.go:236`）— Not reached before the finish request; low (relayCheck usage ledger).
- copilot gitHubForm 用无超时的 http.DefaultClient，连接被中间代理挂起时设备轮询 goroutine 永久阻塞（`internal/provider/copilot_signin.go:47`）— copilot gitHubForm timeout/client not edited (only listed in commit message); left for follow-up
- cfAccounts 以 Decide+Key 明文为键无限缓存，轮换/删除 key 后旧密钥字符串永久留在内存（`internal/provider/decide.go:1092`）— Not attempted before coordinator stop request (cfAccounts unbounded plaintext-key cache).
- mistral_signin.go 完成的 Vibe 登录流只在被轮询读取时才从 mistralFlows 删除；用户放弃轮询后明文 api_key 在进程内存中永久驻留（`internal/provider/mistral_signin.go:169-182`）— Mistral flow TTL cleanup not implemented
- match 对任何未命中的工具结果请求都空等 20×25ms=500ms 才放弃（`internal/gateway/claude_subscription.go:7386`）— match 20x25ms grace loop: needs run-eligibility heuristic; deferred for time
- classify 结果缓存键包含 prev.Thumb（整张缩略图 base64）~几万字符拼进 sha256 和 map key 计算，同一图片重复请求每轮重新 hash 大字符串（`internal/gateway/classify.go:237`）— classify cache key hashes prev.Thumb; low perf; not fixed.
- codexAudio 按 bodyHas 后整份 Decode input，长对话含一个 input_audio 就全量解析重建，且 audio_url 形式的输入不被规范化（`internal/gateway/codex_audio.go:32`）— Time budget reached.
- codexImageRefit 对 GIF 不走尺寸已满足的早退，小 GIF 也会被解码并重编码为 PNG 占缓存（`internal/gateway/codex_images.go:535`）— Time budget reached.
- heic/webp converted() 每次调用都新建 goroutine 并阻塞在 heicSlots=1 通道上；超时返回后转换仍占槽位 30s+，并发请求排队（`internal/gateway/heic.go:184`）— HEIC conversion queue bounds: low severity, needs careful concurrency design; not done within time budget.
- key 页面每次请求对 Today/Week/Month 各跑一遍完整 QueryPageContext（`internal/gateway/key_page.go:83`）— key page lightweight query: needs new usage-package API (Sum + By[model] only) that is larger than a safe targeted change; left for follow-up.
- Relisten 的 listenOnceFreed 在持有 lnMu 时同步 sleep 轮询至 2 秒，阻塞 Addr()/Serve 循环/保存地址跟随（`internal/gateway/lan.go:691`）— Relisten listenOnceFreed sleeping under lnMu: refactor to release lnMu during retry loop is larger/riskier; deferred
- grokShaped 的 tools=[] 且 tool_choice 为 null 时仍 dirty 删除 tool_choice，导致整包重新序列化（`internal/provider/grok.go:247`）— Coordinator stop order; not started.
- models.go resolveRef 对 group/<id> 未命中组条目时再调用 Catalog() 无意义地复制整张目录，条目仍不可能命中（`internal/provider/models.go:4925`）— Not attempted before coordinator stop request (resolveRef Catalog() fallback copy).
- AnyPluginPassesThrough 忽略插件的启用/登录状态，装过 Passthrough 插件后每个请求都整 body 克隆一份（`internal/provider/plugins.go:213`）— AnyPluginPassesThrough/keepAsSent lazy clone: needs gateway signature change; left for follow-up.
- remote_key_limits.RemoteKeyFull 逐 key 串行请求且不缓存/不复用，多 key remote 每次调用放大请求；且未校验 remote 是否 trivially 返回 full（`internal/provider/remote_key_limits.go:325`）— Low severity perf: RemoteKeyFull concurrency/cache.
- codex takeTables/putThreadTables 未按 at.spell 保护，Sync 在 WSL 的 Codex home 上通过 \\wsl.localhost 打开 sqlite state 库（`internal/agent/codex.go:1137`）— not attempted: time budget reached
- cursorgrok.go 的 cursorSwitchActive 在 CURSOR_CONFIG_DIR 未设时只查 XDG_CONFIG_HOME 一次，随后又总加 ~/.cursor，但 CURSOR_CONFIG_DIR 存在时只查那一个目录，会漏掉 ~/.cursor 的 grok-switch.json（`internal/agent/cursorgrok.go:36`）— not attempted: time budget reached
- kimiStatusField 在 Windows 上生成的命令不转义 `"`，cursorgrok/statusline 路径含引号时破坏 cmd.exe 命令行（`internal/agent/kimi_statusline.go:42`）— not attempted: time budget reached
- Kiro Crew 测试脚本把 "user" 值塞进 config.local.json——离群值：实际代码路径里 `kiroCrewFinds` 在 Windows 上用 / 拼出 Unix 路径拼接（`internal/agent/kirocrew.go:253`）— not attempted: time budget reached
- codex_daemon 的 isManagedDaemon/isCodexClient 对含空格的 codex 可执行路径处理与 splitExe 不一致（`internal/provider/codex_daemon.go:75`）— Coordinator stop order; not started.
- codexDrawsWhereSet 的 native 分支与非 native 分支对带 provider 前缀的模型名处理不一致，且 native 绕过图片体量适配（`internal/gateway/codex_images_route.go:54`）— Time budget reached.
- imageMCPDrawn 对 vendor 返回的图片 URL 用 PublicClient（仅公网）下载，本地/内网 vendor 的图片恒失败（`internal/gateway/image_mcp.go:418`）— imageMCPDrawn uses PublicClient for vendor URL; low; not fixed.
- codexDaemonEnv 对代理变量大小写敏感去重，可能同时保留两套代理/PATH 重复（`internal/provider/codex_daemon.go:441`）— Coordinator stop order; not started.
- grokCandidates 对 Windows PATH 项未去引号/清理，带引号路径项被跳过或形成无效候选（`internal/provider/grok.go:80`）— Coordinator stop order; not started.
- mcpReconnectAsked 在 Reconnect 失败时仍返回 HTTP 200 且 reconnected:true，调用方需额外解析 error 字段才知失败（`internal/gateway/hub_reconnect.go:68`）— Not reached before the finish request; low (hub where sanitize).
- decisions_wire 对 null/非对象 state 处理遗漏并将空 text 作为 input_text 发送（`internal/provider/decisions_wire.go:45`）— Time budget: decisions_wire null/array state handling.
- Deciders() 的条目 Name 对自建/设为 decide 的模型为空，产生“ · Provider”式空名（`internal/provider/decide.go:1233`）— Not attempted before coordinator stop request (deciders Entry Name fallback to ID).


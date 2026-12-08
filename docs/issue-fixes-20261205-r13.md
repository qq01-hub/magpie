# Magpie R13

目标为 100 个不同 Issue，GitHub 发布分支汇总了 83 项记录，包括原有 31 项和本次推送的 52 项

基线 `28350f9d6`，发布分支 `fix/r13-publish-current`

R12 审计后的补差 #9014、#9068、#9025 计入 R12，本表从其后的独立修复开始

## 公开发布记录（31 项）

其中 25 项附有原帖回复链接，#9136、#9189、#9182、#9193、#9196、#9190 附有 Issue 链接

| Issue 或原帖回复 | 改动 | 发布提交 |
| --- | --- | --- |
| [#9036](https://github.com/yetone/magpie/issues/9036#issuecomment-7438760925) | 菜单滚动测试通过共享导航错误函数处理 WebKit 切换页面中止的 drift 读取 | [6258ec568](https://github.com/qq01-hub/magpie/commit/6258ec56858377904e22e5109f36d0f115f5eef4) |
| [#9078](https://github.com/yetone/magpie/issues/9078#issuecomment-7439719811) | 导入来源显示横向滚动条，鼠标可访问末尾来源并保留其他勾选 | [07b6e536d](https://github.com/qq01-hub/magpie/commit/07b6e536df33c62064744455c518f19150b2a158) |
| [#9011](https://github.com/yetone/magpie/issues/9011#issuecomment-7439783195) | Memory 分页测试等待 Select 聚焦完成并向末行发送翻页按键 | [95e79a96f](https://github.com/qq01-hub/magpie/commit/95e79a96fbffc721a44b3efb5c1acf9540e5749d) |
| [#9111](https://github.com/yetone/magpie/issues/9111#issuecomment-7439936583) | Gallery 工具栏换行，420px 卡片、搜索与排序控件保持在页面内 | [0c5541fe8](https://github.com/qq01-hub/magpie/commit/0c5541fe88559b164f418f113a6ac3b6f2a6267f) |
| [#9128](https://github.com/yetone/magpie/issues/9128#issuecomment-7439937451) | Routing levels 在滚动与编辑器位置稳定后采样，保留点击不滚动断言 | [9337ca5bd](https://github.com/qq01-hub/magpie/commit/9337ca5bdf30d3ebaa497cce6b6b103837aee31d) |
| [#9069](https://github.com/yetone/magpie/issues/9069#issuecomment-7440036832) | 插件流中断保留已发送字节，并用最终响应 URL 标明断开的主机 | [e7cb79ca7](https://github.com/qq01-hub/magpie/commit/e7cb79ca7c82ed5fb51f4e31a989f49598d4313e) |
| [#9022](https://github.com/yetone/magpie/issues/9022#issuecomment-7440269314) | Appearance 测试避开被延迟模块阻塞的 load，并等待颜色过渡达到目标值 | [cee1a0dce](https://github.com/qq01-hub/magpie/commit/cee1a0dce) 及 [11d911143](https://github.com/qq01-hub/magpie/commit/11d911143a784ff1896bbeb1a210828b0b9acbfa) |
| [#9133](https://github.com/yetone/magpie/issues/9133#issuecomment-7440270131) | MCP OAuth 未声明 scope 时仍按授权服务器能力请求 offline_access | [8852d54fa](https://github.com/qq01-hub/magpie/commit/8852d54fa42270c84f2816de253ea1bfa0f5ab37) |
| [#9086](https://github.com/yetone/magpie/issues/9086#issuecomment-7440284113) | 搜索和组审阅归属发起会话，审阅保留独立 purpose，补齐浏览器导航错误收集 | [23ff2a608](https://github.com/qq01-hub/magpie/commit/23ff2a608f1a06be8e161027388765c6ffefb5e9) 及 [e7d8603a](https://github.com/qq01-hub/magpie/commit/e7d8603a0f762146b392807cd33e82c8d25e3e5f) |
| [#9110](https://github.com/yetone/magpie/issues/9110#issuecomment-7440709523) | 订阅入口测试点击名称以避开风险标签，并覆盖迁移后的兄弟订阅入口 | [e3ffa6493](https://github.com/qq01-hub/magpie/commit/e3ffa6493) 及 [42cb0272a](https://github.com/qq01-hub/magpie/commit/42cb0272a18aec59eda884e37d479cb69c079982) |
| [#9000](https://github.com/yetone/magpie/issues/9000#issuecomment-7440767977) | 本机 digest 略过根目录均缺失的项目，保留远端项目持久化、同步及缓存内容 | [c704790c8](https://github.com/qq01-hub/magpie/commit/c704790c89a7103bfb90886cb62cd7298e7be42a) |
| [#9095](https://github.com/yetone/magpie/issues/9095#issuecomment-7442232611) | OTLP 会话向 Langfuse 记录可用技能及成功加载的技能 | [64f6988dd](https://github.com/qq01-hub/magpie/commit/64f6988dd62f36ac5012475d2f4f0907086ea62a) 及 [7f8c0f827](https://github.com/qq01-hub/magpie/commit/7f8c0f82707edb73d42609219bf3e77bcd964ceb) |
| [#9074](https://github.com/yetone/magpie/issues/9074#issuecomment-7442233183) | ChatGPT WebSocket 设置贯穿保存、重载、CLI、GUI 及原生 Codex 请求 | [da95851d3](https://github.com/qq01-hub/magpie/commit/da95851d32ad117a57b16f5945ac82f70f1708ec) |
| [#9140](https://github.com/yetone/magpie/issues/9140#issuecomment-7442233851) | 修正模型种类菜单 guard 对应的资源文件名 | [6ff4e73ff](https://github.com/qq01-hub/magpie/commit/6ff4e73ff5651878770b6917c544a08210a105f6) |
| [#9139](https://github.com/yetone/magpie/issues/9139#issuecomment-7442234401) | 修正日文提示重复的 agent 占位符 | [b2fdf21ad](https://github.com/qq01-hub/magpie/commit/b2fdf21adb9ab6c9012dbf2808156a88628f2b71) |
| [#8796](https://github.com/yetone/magpie/issues/8796#issuecomment-7442235049) | 非 GitHub 技能仓库显示短仓库名并提供首字母头像，保留完整仓库搜索 | [6fc063375](https://github.com/qq01-hub/magpie/commit/6fc06337526f1dc1e04233beee8aa73e5fff2d89) |
| [#9079](https://github.com/yetone/magpie/issues/9079#issuecomment-7442235696) | Codex compact 配置保存失败时恢复限制、所有权和 Undo 状态 | [b19007b6a](https://github.com/qq01-hub/magpie/commit/b19007b6ad0ff2074040e8a00b037dd0dc061527) 及 [29aefdba6](https://github.com/qq01-hub/magpie/commit/29aefdba6d4c154ddc5e0f70905fc805b5cd8ced) |
| [#9118](https://github.com/yetone/magpie/issues/9118#issuecomment-7442236319) | Crush 技能副本使用符合其规则且与目录匹配的名称，覆盖迁移、编辑回写及目录碰撞保护 | [5e914c2c8](https://github.com/qq01-hub/magpie/commit/5e914c2c8d7786088718475e6139e58ec50bc60e) 及 [788ec9c47](https://github.com/qq01-hub/magpie/commit/788ec9c47bed498543e2bc4bcd404c032a7396e2) |
| [#9147](https://github.com/yetone/magpie/issues/9147#issuecomment-7442236898) | Hermes provider 缺失 discover_models 时默认关闭并保留显式设置 | [01ddcb3f9](https://github.com/qq01-hub/magpie/commit/01ddcb3f90a9aac3ce8bb87d0f90bd0184272806) |
| [#8820](https://github.com/yetone/magpie/issues/8820#issuecomment-7442237749) | Linux bind mount 文件 rename 返回 EBUSY 时原地写入并保留挂载 inode | [49431758e](https://github.com/qq01-hub/magpie/commit/49431758e5238565eaf1226706cdd7fc7babe664) |
| [#8603](https://github.com/yetone/magpie/issues/8603#issuecomment-7442238222) | 路由组账号模型列表导致拒绝时给出账号 Models 和 Routing 两处诊断 | [3b4332d81](https://github.com/qq01-hub/magpie/commit/3b4332d81d70deb6964c3ba4e4574823c1ad97df) |
| [#8969](https://github.com/yetone/magpie/issues/8969#issuecomment-7442238768) | spawn_agent 遵循 Codex 自有模型可见性开关 | [cdc287084](https://github.com/qq01-hub/magpie/commit/cdc2870844cf14611f7408edc340224255b8062b) |
| [#9119](https://github.com/yetone/magpie/issues/9119#issuecomment-7442286130) | Gemini CLI、Kimi Code、Qwen Code、Goose 和 Alma 的缺名技能副本补入库目录名 | [ddd782d18](https://github.com/qq01-hub/magpie/commit/ddd782d1833cdfb7faf9c7cb3478621f082cc3fb) |
| [#9049](https://github.com/yetone/magpie/issues/9049#issuecomment-7442286564) | Codex reset usage 读取使用测试上下文并在清理前等待最终读取 | [589750fb4](https://github.com/qq01-hub/magpie/commit/589750fb4936a2f02dcf048e024687bc08643571) |
| [#9146](https://github.com/yetone/magpie/issues/9146#issuecomment-7450881688) | Command Code 请求体超时的精确 400 错误进入 Retry-After 和同成员有限重试 | [7d0a786a9](https://github.com/qq01-hub/magpie/commit/7d0a786a9b8d60fe68e9a170ca3833a8d10c1260) |
| [#9136](https://github.com/yetone/magpie/issues/9136) | 手动挑选过的 agent 在新增 provider 后继续保留模型选择，新 provider 模型仍可从候选中显式加入 | [5b12a5bad](https://github.com/qq01-hub/magpie/commit/5b12a5bad) 及 [4f5e9bdc0](https://github.com/qq01-hub/magpie/commit/4f5e9bdc0) |
| [#9189](https://github.com/yetone/magpie/issues/9189) | 动态 partner preset 纳入 relay 余额探测，避免 partner provider 永远没有余额卡片 | [fcd3f2601](https://github.com/qq01-hub/magpie/commit/fcd3f2601) |
| [#9182](https://github.com/yetone/magpie/issues/9182) | fx MCP 客户端加入 hub 自行搜索工具列表，避免被错误降级为 find_tools 和 call_tool | [23d15b0e7](https://github.com/qq01-hub/magpie/commit/23d15b0e7) |
| [#9193](https://github.com/yetone/magpie/issues/9193) | relay 拒绝 null required schema 后按 provider/API 记忆并重试填充后的工具 schema | [d8c6dd5a3](https://github.com/qq01-hub/magpie/commit/d8c6dd5a3) |
| [#9196](https://github.com/yetone/magpie/issues/9196) | 多密钥 provider 即使各协议只有一个 key pool 也进入路由组候选 | [1b687655b](https://github.com/qq01-hub/magpie/commit/1b687655b) |
| [#9190](https://github.com/yetone/magpie/issues/9190) | Windows 下 PATHEXT 优先选择 `.ps1` 时通过 PowerShell 启动 Claude npm shim 并保留参数 | [338c65c04](https://github.com/qq01-hub/magpie/commit/338c65c04) |

## 验证

- #9036 原始自然 WebKit 检查通过，导航时注入原帖 drift 中止事件后最终 pageerror 断言失败，全部 11 个交互子测试通过
- 修复后菜单滚动、Memory stats 和共享收集函数在 Chromium 及 WebKit 合计 92/92 通过，同一 WebKit 事件注入继续启用
- Node 语法检查和 git diff --check 通过
- 检查使用离线 Linux Playwright 容器和临时 HOME
- 此项改动仅涉及测试，未运行全仓 Go 或完整 GUI 套件
- #9078 发布树双引擎导入定向检查 90/90，Windows 11 原生 Chrome 五语言三宽度检查 15/15
- #9078 原 CSS 的滚动条高度断言失败，更大定向套件 144/145，Safari 15 CSS 既有红项由 #9045 跟踪，Windows 10/Wails 宿主与完整 Go/GUI 套件未验证
- #9011 延后聚焦注入使旧测试在两引擎等待 200 行失败，修复后通过，禁用键盘翻页和限制 All 选择范围的变异均被捕获
- #9011 发布树双引擎五语言两宽度 22/22，原帖窄屏 viewport 超时与 macOS 高负载未复现，完整 Go/GUI 套件未运行
- #9111 最终测试配旧 CSS 出现 445px 超出 410px，修复发布树双引擎五语言六布局 60/60，分支基线 budget 两项通过，完整套件和原生桌面未验证
- #9128 注入 1600ms 位移，旧采样 10/10 失败，修复 10/10 通过，发布树五语言双引擎 10/10，完整套件及原生 WSL 未验证
- #9069 direct/hook/clone/redirect 旧实现红测，六场景修复后通过，发布树 FetchReset/UsageReset/StreamReset 的 race count=3 通过，17.152s
- #9069 早先整包超时，四项失败在原生目录通过，Pi 安装超时后跳过，整包仍未全绿，真实供应商流未验证
- #9022 提前请求模块的旧测试双引擎 load 超时，延迟颜色过渡四例旧红修复绿，最终发布树完整文件 44/44，完整套件与原生桌面未验证
- #9133 六场景真实 HTTP fixture 旧红修复绿，完整包及 race 通过，新回归 race count=20 通过，Linux/Windows vet 通过，发布树完整包 race 9.823s，真实 Ampcode 登录和全仓未验证
- #9086 发布树 gateway/usage/gui 目标 race count=3 全部通过，Linux/Windows vet 通过，浏览器初次 47/48 的导航错误修正后受影响文件 14/14，生成目录函数检查通过，完整套件与真实供应商未验证
- #9110 原入口 42/42、兄弟入口 163/163，发布树八文件 128/128，真实订阅登录及完整套件未运行
- #9000 原实现缺失项目回归失败，修复后完整 memory 包及 race 通过，发布树完整包 race 81.383s，Linux/Windows 全仓 vet 和两项 instructions 集成通过
- #9000 额外 tmpfs 初次触发两项既有测试失败，默认 /tmp 下各重复 20 次及整包/race 通过，tmpfs 原因未确认，原生 Windows 与全仓运行测试未验证
- #9095 focused Trace/Skill、race count=20、vet、build 通过，宽 race 保留原有 #4360 时区竞态，未运行完整仓库、原生 Windows 和真实 Langfuse
- #9074 provider、gateway、gui、cli 定向检查通过，GUI 双引擎五语言双宽度 140/140，Linux/Windows vet 和 nogui build 通过，完整套件和真实账号未验证
- #9140 目标及邻近 guard 3/3，完整 guard 另外两项属于 R12 #9093，未重复计数
- #9139 日文目标 1/1、i18n 邻近 8/8、双浏览器九项和 Paseo 20/20 通过，完整 GUI、Go 套件及原生应用未运行
- #8796 相关浏览器回归 53/53，GUI 脚本预算与图标 guard 通过，完整套件、原生宿主和真实 Codeup 安装未验证
- #9079 agent、provider、gui、cli focused 和 agent race count=20 通过，四包 vet 通过，完整仓库、原生系统和真实 Codex 会话未验证
- #9118 Crush 与 #9119 回归、Windows 原生目标、Linux/Windows vet 通过，新增目录碰撞回归在原始实现上两种插入顺序均红，在修正提交上重复三轮通过，完整 library 仅有已知 #8680 测试红，完整仓库和真实 agent 未验证
- #9147 Hermes 25/25、定向 race count=20、Linux/Windows/Darwin agent vet 通过，完整套件和真实 Hermes 客户端未验证
- #8820 bind mount 真实 EBUSY 回归、edit/steady/filememo/root 测试及 race 通过，完整仓库 vet 在相关包后停止
- #8603 定向测试、race count=3、Linux/Windows gateway vet 通过，完整套件、原生运行和真实 WorkBuddy 未验证
- #8969 gateway 定向、race count=20、Linux/Windows vet、Windows 编译和 focused 运行通过，Windows provider 另有两个未改动 cache guard 红项
- #9119 原始缺名回归 9 项红修复绿，Linux 定向 count=3、Windows 九项目标测试和 Linux/Windows library vet 通过，权限测试在 UID1000 下通过，完整 library 与真实 agent 未完整复跑
- #9049 原 helper 两项受控生命周期回归红，修复后 gateway focused 与 race count=20 通过，gateway vet 通过，完整 gateway 与仓库套件未运行
- #9146 原实现恢复和重试回归在单次 400 后结束，修复后发布树精确回归与 race count=5 通过，Linux/Windows gateway vet 通过，完整仓库和真实 Command Code 大请求未验证
- #9136 settingsapi 目标回归、键写入守卫和 GUI agent 模型选择/新增 provider 定向回归通过，发布树 provider 与 GUI 整包另有环境敏感基线失败，未运行完整仓库、原生桌面和真实 agent 会话
- #9189 动态 partner preset、内置 relay、余额探测和 partner feed 定向回归通过，未运行完整仓库、原生桌面和真实 partner 余额请求
- #9182 hub agent 识别、搜索关闭和 profile 路径定向回归通过，未运行完整仓库、原生客户端和真实 fx 会话
- #9193 required-null 的 Chat 直通、Messages 翻译、拒绝文案和 provider/API 记忆定向回归通过，gofmt 通过，未运行完整 gateway、真实 agentrouter 和原生桌面
- #9196 多密钥 provider 路由组候选定向回归通过，未运行完整 GUI、原生桌面和真实多密钥配置
- #9190 Linux proc 定向测试、Linux vet、gofmt 和 GOOS=windows/amd64 proc 测试编译通过，Windows 原生运行回归未在当前主机执行

## 本次发布分支补录（52 项）

以下提交已推送至 `fix/r13-publish-current`，表中记录分支上的代码状态与覆盖范围

| Issue | 改动 | 分支提交 | 范围或依赖 |
| --- | --- | --- | --- |
| #8848 | gateway: keep a body-timeout member available after failover | `953ec0eed` |  |
| #7980 | sessions: count shared Antigravity calls once | `463792d00` |  |
| #8015 | GUI 的 API 和产物链接保留代理挂载路径 | `26c59137c`、`70759261f`、`fb3a10fec` | 含登录、Passkey、插件 API 与产物跳转 |
| #8155 | fix gateway image caps after Responses compaction | `06a4b7a44` |  |
| #9177 | gateway: capture realtime key-check timing before upgrading | `a199f1a25` |  |
| #8830 | 兼容 Bash 工具接收 Zen shell 调用 | `dd92dad4b`、`579e87578` | 流式和聚合响应均保留夹在文本或推理之间的参数分片 |
| #9188 | provider: price yuan top-ups in USD | `4bfaae9bb` |  |
| #8150 | provider: recognize stamped Claude Max profile tiers | `36da85cab` |  |
| #8651 | gateway: disable Claude artifact scratchpads in subscription runs | `37b644875` |  |
| #8652 | sqlitedb: leave other apps' WAL stores untouched when reading | `a07795695` |  |
| #8490 | library: git-sourced skills keep LF scripts on Windows | `fad1c1163` | 脚本换行修复，POSIX 可执行元数据待处理 |
| #8482 | awake: an exited inhibitor is reaped while its hold is requested | `ced34b514` |  |
| #8641 | gui: keep long provider badges and counts inside agent cards | `c4b1934aa` |  |
| #9092 | provider: brief balance rebounds keep the depletion forecast | `2d7f2f7c2` |  |
| #8764 | gateway: time a sealed reasoning item's streamed start | `2779bfea8` |  |
| #8695 | gateway: preserve Anthropic searches in Responses replies | `ad857e4e8` |  |
| #8512 | fix(provider): prefer Claude plan access before usage credits | `5f691eb67` | 套餐账号优先选择 |
| #8355 | sessions: count Antigravity ACP calls from its default folder | `af79b2e2b` |  |
| #8835 | catalog: keep WorkBuddy2API image input declarations | `aa6727320` | WorkBuddy2API 图片输入 |
| #9112 | gateway: Command Code retries a refused thinking display first | `43071913b` |  |
| #9123 | davsync: Undo returns routing groups to their former default order | `d9668f3a2` |  |
| #9121 | agent: OpenCode discovery keeps model fields the user edited | `3ea830e9b` |  |
| #9114 | gateway: a sampling value refusal keeps later valid values | `0ec18b92f` |  |
| #9115 | agent: Pi keeps its original subagent pick across a fallback rename | `03778dfa3` |  |
| #9007 | gui tests: time the loading bird from its first insertion | `f71b1c00e` | 浏览器测试计时 |
| #9047 | library: confirm saved CLI agent assignments | `fdf4b906f` | CLI 分配提示，GUI 分配入口待实现 |
| #8663 | provider, gateway: discover plugin speech models by audio-only output | `5bf01dcae`、`04f0d9787` |  |
| #9167 | library: sync leaves own skills in linked roots in place | `951d55286` |  |
| #8298 | gateway: supply the missing chat chunk object on Copilot streams | `b8913c423` | 与 #7115 为同一缺陷 |
| #9101 | provider: restore a group's default masking and empty key bindings | `d9b511b97` |  |
| #9116 | usage: the unpriced note prices a namespaced model at its full id | `e8687147b` |  |
| #9026 | gateway: Claude subscription offers one web search implementation | `ef5dcdf16` |  |
| #8610 | gateway: recognize hyphenated content-filter refusals | `2c6451e48` |  |
| #8626 | plugin: preserve check-in sign-in state | `f9131fe6f` |  |
| #8664 | gateway: concurrent carried-seal refusals each retry | `037650f1c` |  |
| #8673 | gui: older appearance replies cannot replace the latest look | `b78df36cb` |  |
| #9073 | gateway: preserve untyped Gemini tool arguments | `cb2cbd0ec` |  |
| #9058 | gateway: a kept tool result waits for its account's lane | `12c05c65b` |  |
| #9129 | provider: an agy account's unavailable model fails over and rests alone | `ca3f4e3fc` |  |
| #9122 | gui: a failed gallery search shows its error after terminal results | `2ef6012cd` |  |
| #9102 | agent: dsh keeps hand-set output limits when routes regroup | `602d3b04d` |  |
| #9103 | gui, provider: hidden usage keys survive renaming | `8db69a970` |  |
| #9113 | site: keep release notes retryable after a bucket failure | `c2f8e67ea` |  |
| #8282 | gui, plugin: keep pending git updates actionable | `06ffed2b2` | R6 的后续版本 |
| #8661 | provider: match quota windows by own model IDs | `47c2748bd` | 当前基线的路由、用量预留和耗尽窗口，原补丁的用量估算部分依赖新版功能 |
| #9089 | agent: full Claude model names skip tiers whose provider is gone | `266347949` | Claude 完整家族模型名的 tier 回退 |
| #9005 | provider: move memory and job model references on id changes | `90acd4581` |  |
| #8670 | 每个忙碌账号显示本账号承接的请求进度 | `70b8782c1`、`f90fc5e11` | 回归使用发布基线的路由状态行 |
| #9137 | cap: a failed usage read and a reply not yet heard no longer count as a reading | `b235bc8f0` | 保留上游作者的 #9148 依赖 |
| #9148 | gateway: Claude usage claims wait for their rate-limit event | `02e58d9e1` |  |
| #9157 | routing: isolate the requests and accounts layout from flights | `0a686a935` |  |
| #9153 | gateway, provider: Meta API keys draw Muse Image on the images API | `c9ebad9cd` |  |

## 集成验证

- Windows Go 定向回归 81 个顶层测试通过，#8512 和 #9148 各有一个依赖 POSIX shell 的用例在 Windows 跳过
- 受影响的 Go 包通过 `go vet -tags nogui`，主程序通过 Windows `-tags nogui` 构建，变更文件通过 `gofmt`、JavaScript 语法和 Git diff 检查
- Node 的挂载路径和发布历史回归通过，调整挂载路径与路由进度的浏览器断言后，相关用例在 Chromium 和 WebKit 复跑通过
- 双引擎较宽测试首轮 291 通过、13 失败，失败组定向复跑通过，未在同一轮完整复跑所有浏览器用例
- Linux 容器在编译期间失联，Docker API 返回 500，`docker run` 最终因 `unexpected EOF` 退出 125，容器测试没有产出结果
- 验证范围为合并树定向回归，完整仓库套件和真实供应商请求尚未验证

## 计数与待处理事项

- 历史本地进度为 84 项，其中部分旧计数缺少逐项映射，本页按当前公开记录和实际集成提交列出可核对的成员
- #7652、#7710、#7855/#7078、#7856、#7916、#7921 在发布基线已有对应实现，相关改动随基线进入集成分支
- #8262、#8294、#8299、#8609、#8647、#9075、#9076、#9084 沿用此前轮次记录
- #9043 的评论恢复竞态仍待修复，#8543 的 524 复现仍未解决，#9120 缺少修复版通过记录
- #8870 的旧版回归未失败，#8908 的旧版验证依赖兼容替身，候选保留在原工作区供复核

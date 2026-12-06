# Magpie R13

目标 100 个不同 Issue，当前已核实修复、推送并回复 31 项

基线 `28350f9d6`，发布分支 `fix/r13-publish-current`

R12 审计后的补差 #9014、#9068、#9025 计入 R12，本表从其后的独立修复开始

| 原帖回复 | 改动 | 发布提交 |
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

## 计数

每项需有可访问的修复提交和原帖回复，实际 GitHub 贡献者数量取决于上游采纳和作者归属

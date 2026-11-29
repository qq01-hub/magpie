# Magpie issue 修复记录

这页记的是前 150 条之后这一轮做的修复，独立分支适合逐项查看，回复贴出前会再确认 issue 仍然开放且没有评论，已经发出的回复见[完整索引](issue-fixes-delivery-index.md)

### [#7834 Z-Image 在达摩院误走聊天接口](https://github.com/yetone/magpie/issues/7834)

`z-image-turbo` 原先拿到的是提示词回显，网关找不到图就报 502，目录和达摩院的原生接口判断都补上 Z-Image 之后，直连走原生绘图，普通中转仍走自己的 Images API

在本地模拟上游把 502 复现出来后，逐条核了两个接口收到的路径、模型和请求体，顺带跑了相近名称、带命名空间的模型、视频模型和已有的绘图路径，整合后 12 个测试、含子项 14 个全过，Windows 包 vet 通过，没用真实达摩院账号

采用了 paraself 给出的根因和补丁思路，提交保留了署名

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-7834-z-image-dashscope) · `1235f7ca9f61f6ea159853a48b45b7a699649e93`

### [#7851 资源库可给单个 Cursor 项目分配 Hook](https://github.com/yetone/magpie/issues/7851)

项目 Hooks 现在能选 Cursor，沿用全局的事件映射，把配置写到项目根目录的 `.cursor/hooks.json`，取消时收回 Magpie 写入的条目，用户已有或后来编辑的条目和注释保留

用临时项目先复现了 Cursor 无法分配和插件不写 Hook，再核了项目与全局隔离、重复分配、插件撤回、坏 JSON 和用户改动，关联的 12 个测试通过，最后补查仅增加注释时的撤回行为，相关 4 个测试及 5 个子项通过，包 vet 通过，没启动 Cursor 或执行 Hook

整合分支复跑了 5 个新增测试，含子项 10 个通过，无失败或跳过

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-7851-cursor-project-hooks) · `7aafbbd7f0bb092200dd17f630b10260e6d6bd03`

### [#8114 调优页只给本机检测到的 Agent 出卡](https://github.com/yetone/magpie/issues/8114)

调优页原先会从旧会话和残留配置里认出 Claude Code，即使本机没有安装也会显示卡片，现在卡片跟着本机检测状态走，装了的 Claude Code 或 Codex 在数据不足时仍可看到自己的卡，页面不会把没读到的数据写成零次调用

用原版页面资源跑新用例，双浏览器五语都能复现多出来的卡，最终 36 个浏览器案例和 8 个翻译检查全过，覆盖相同调优数据下检测列表变化、刷新失败、无设置的 Agent 和曲线首次绘制，核心脚本体积未提高预算

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-8114-tuning-installed-agents) · `6e35b3c151f82f67d64f0f01bf1d782b7927638e`

### [#8143 插件账号设置可以按稳定 ID 定位](https://github.com/yetone/magpie/issues/8143)

`account-concurrency`、`account-cap` 和 `account-models` 的列表现在会显示插件账号的稳定 ID，复制这个 ID 或沿用原显示名都可以，多个账号同时匹配会明确报错，报错不会把用户输入的未知选择器再打印出来

用隔离配置和两把假 key 验了三条命令的查找和写盘，核了同后缀、ID 与显示名或别名冲突、别名空格兼容、误贴完整 key 及另外一个账号的值保持不变，11 个精确测试和 Windows、Linux 两包 vet 通过

复核时在整合分支又跑了这次新增的 7 个 CLI 测试，含子项 10 个全过

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-8143-plugin-account-selector) · `5c8a5d01aebb3c620598c7258df6c197ed9957bc`

### [#7312 Remote Magpie 可单独选择 HTTP/1.1](https://github.com/yetone/magpie/issues/7312)

Remote Magpie 现在能在高级设置里单独打开 HTTP/1.1，默认仍按原来的 HTTP/2 协商，证书校验开关没有跟着放开，HTTP/1.1 只作用于自己配置的远端地址

本地 TLS 服务验证了默认 HTTP/2、切换后的 HTTP/1.1 和不受信证书仍被拒，界面双引擎五语两种宽度共 80 个主场景通过，Go 精确回归里有 15 个通过，另 1 个证书路径显示失败在固定基线同样存在，两个 WebKit 稳定性超时改串行后基线和当前都通过，没有把中断的邻近套件算成全绿

提交里保留了 Ander456 对根因的贡献

复核时在整合分支又跑了 TLS 协商及两条界面保存测试，3 个全过

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-7312-remote-http1) · `5be7fd63276bfc56dd7e4ef3deafb34735b38881`

### [#8073 Provider 和 Gateway Key 看不到语音模型](https://github.com/yetone/magpie/issues/8073)

Provider 编辑页和获取模型后的预览现在会分开列出转写、语音合成模型，Gateway Key 可以单独勾选这些模型，用户改过的本地 ID 和名字会保留，停用的供应商及模型不会混进可用列表

除了列表显示，还验证了保存后真正的 key 权限：只选一个语音模型不会放开其他模型，预览不会保存供应商，音频模型也不会出现在聊天勾选项里，原有向量和重排列表继续显示

复查中补齐了预览路径，修正了测试切页时取消后台请求的问题，并让供应商页复用已有模型目录，避免轮询时重复构建整份列表，独立分支 6 个 Go 测试及 Windows、Linux 的 provider/gui 包 vet 通过，合入后 10 个 Go 测试全过，包含目录读取、翻译和脚本预算守卫

音频界面 Chromium、WebKit 各 11 个测试通过，五语、1000/420 宽度都有覆盖，检索行双引擎 23 个测试通过，整合后 WebKit 音频又复验了 11 个并检查了 420 宽度截图，全部通过，期间有一次日语预览等待超时，原样重跑通过，未把那次失败记成全绿，没有调用真实音频服务

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-8073-audio-model-visibility) · `a4d70f07dcac889d9560123a330a034b3c077f0a`

### [#7884 Qoder 可以接入 billion-context](https://github.com/yetone/magpie/issues/7884)

Qoder 和 Qoder CN 接入 Magpie 的 BYOK 模型后，可以在资源库打开 billion-context，换模型、同步和网关换端口都会保留本地代理前缀，关闭后恢复当前网关地址，只改 Magpie 自己的供应商配置

旧代码下，两种 Qoder 都会在同步时丢掉前缀，资源库也没有对应入口，新增测试能复现这两处问题，独立分支复核及合入上游 `eb98cfe6c` 后的整合检查各有 10 个测试、含子项 22 个通过，覆盖其他供应商配置保留、重复开关、未连接时拒绝写入、Windows 文件被锁时保留原字节及解锁重试

独立分支已推送，issue 已回复，工作树已经清掉，这项没有运行真实 Qoder 或 bili，支持范围限于 BYOK 配置接入，不涉及 Qoder 订阅流量，也没有测实际压缩效果

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-7884-qoder-bili) · `e8844dfae325803b83b9d0f143c83091c0054c28`

### [#7861 时段倍率可只作用于指定模型](https://github.com/yetone/magpie/issues/7861)

同一供应商里的固定价模型原先也会被乘上时段倍率，现在每条规则可填模型 ID，留空沿用对全部模型生效的行为，编辑页可查看和修改，模型改名会迁移对应引用

复查账单时还发现，请求模型和实际服务模型不同时，请求明细会按请求模型选时段，汇总却按实际计费模型选时段，两边现在共用价格与时段规则的选择结果

回退到错误选择方式后，新增用例能抓到两种方向的误计价：应为 6 的费用变成 2，应为 4 的费用变成 12，恢复修复后通过，独立分支 5 个 Go 测试和 Windows、Linux 的 provider/usage 包 vet 通过，界面 Chromium、WebKit 五语两种宽度共 80 个用例全过

合入固定上游 `eb98cfe6c` 后又核了改名、模型替换、固定价格、块缓存和界面守卫，17 个测试、含子项 22 个全过，无失败或跳过，未跑全仓测试、race 或真实供应商请求

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-7861-model-rate-windows) · `92762d511179c2e10358992c1107bda02e9c6d99`

### [#8178 Git 仓库地址里的用户名也可能是 token](https://github.com/yetone/magpie/issues/8178)

安装技能时，HTTP/HTTPS 地址只要带用户信息就会被拒绝，放在用户名位置、没有冒号的 token 也不会进资源库配置，报错不回显地址里的凭据，并提示使用 Git credential helper 或 SSH key

原有的密码地址拦截保留，正常 HTTPS、SSH 用户名、scp 格式和本地仓库地址仍可解析，测试覆盖了编码后的 token、大写 HTTPS 和安装入口，检查配置文件时只接受文件不存在或成功读到内容，其他读取错误直接判失败

旧代码下新增测试会明确报出用户名 token 被接受，修复后独立分支和整合分支各 3 个测试通过，Windows、Linux 的 library 包 vet 通过，未运行全仓测试、race、真实远程克隆或凭据助手

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-8178-git-source-credentials) · `2a0751465d4dc8877791eb15d8b8c52537e3c742`

### [#8175 窄窗口里的 Cards/Table 按钮跑到屏幕外](https://github.com/yetone/magpie/issues/8175)

Usage 的 Allowances 标题行现在会随内容换行，高度跟着增加，Cards/Table、Used/Left、设置和隐藏账号按钮都保留，只改了这一行的布局

桌面模式的旧样式下，德语 420px 窗口会产生 464px 的内容宽度，Table 按钮也点不到，英语切换隐藏账号后同样会溢出，新测试覆盖这两条操作路径，未用网页模式的移动端样式掩盖问题

独立分支在 Chromium、WebKit、五种语言、900/420 宽度下，余额卡与带 Used/Left 两种状态共 40 个用例通过，相邻间距回归 20 个通过，整合后双引擎又复验了全部 40 个用例，无失败或跳过，德语 420 截图已检查，按钮清晰可见，未运行全 GUI 或全仓 Go 套件

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-8175-allowances-header) · `dfc441b9aa3964b7436c1d883b7bc6fc12da3c79`

### [#8165 隐藏账号没有遮住多把 API key](https://github.com/yetone/magpie/issues/8165)

隐藏账号现在会收集供应商全部 key 的显示值，有名字的 key 后缀也会遮住，供应商行、编辑器和提示文字一起变化，用户给 key 起的名字保留，关闭隐藏后能恢复，复制仍通过接口取所选 key 的完整值

旧代码下新测试找不到供应商行的遮罩，修复后可通过，最初的改动超了脚本体积预算，合并重复的收集逻辑后解决，未提高预算，最终 Chromium、WebKit 各 20 个新增及相邻用例通过，覆盖五种语言、1000/420 宽度和跨页面隐藏状态

独立分支及整合分支的类型、翻译、脚本体积三个守卫都通过，最终整合后又跑了双引擎全部 20 个新增用例，无失败或跳过，测试使用模拟 key，没有真实凭据，未跑全 GUI 或全仓 Go 套件

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-8165-key-masking) · `8162965bdcb456097f7cdc53e2b6ce0069d2f6a7`

### [#8184 错误提示里的供应商名字重复](https://github.com/yetone/magpie/issues/8184)

上游错误已经以供应商名字和冒号开头时，网关现在只显示一次名字，普通错误仍补上供应商名字，相似名字不会被误删，处理了错误解释、空消息兜底和最终给客户端的文本三处路径

同协议及协议转换的本地网关请求都能在旧代码复现 `Trae CN: Trae CN:`，另补了直接走空消息兜底的测试，确认状态码、原协议的数字错误码和额外字段保留，自定义说明也没有丢，冒号后有无空格以及插件附带建议都核过

独立分支 12 个测试、含子项 56 个通过，Windows、Linux 的 gateway 包 vet 通过，整合后复跑 11 个测试、含子项 39 个通过，无失败或跳过，未运行全仓测试或真实供应商、插件 Host

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-8184-provider-error-prefix) · `96f0b2cea03c0e72086d88a1d0f7723c46d7618c`

### [#8181 Windows 测试误认出本机安装的 DeepSeek Harness](https://github.com/yetone/magpie/issues/8181)

Windows 桌面应用的注册表发现现在遵守测试隔离标记，测试里删掉假的 dsh 后，不会再从真实注册表找到本机安装，正常运行时仍沿用原来的发现方式

新增测试提供假的注册表安装目录和版本，旧代码会把两者读出来，修复后返回空且根本不调用读取器，本机原来的 Library 测试也确实在 `dsh is still an agent here` 处失败，修复后能继续执行

继续验证时还查出第二个独立问题：Go 1.26 的 `t.TempDir` 读取 `GOTMPDIR`，Library 测试只改了另外三个临时目录变量，导致假 MCP 子进程被严格的 HOME 检查拒绝，已另作一笔提交把四个变量指向同一个 D 盘临时目录，隔离检查未放宽

独立分支和整合分支各跑了 5 个测试、含子项 11 个，注册表隔离、三个远端 Agent 场景和 stdio 子进程全部通过，无失败或跳过，Windows、Linux 的 agent/library 包 vet 通过，未跑全仓、race 或真实客户端，也未写真实注册表

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-8181-windows-app-sandbox) · `323b5d5f903cce44741b87423a68f14c5b760a3a`

### [#8186 Claude Code 首次启动改写模型别名后请求 404](https://github.com/yetone/magpie/issues/8186)

Claude Code 把 `sonnet[1m]` 迁移为 `sonnet-4-5-20250929[1m]` 后，Magpie 原先会把它当成主模型原名，回退也得到同一个名字，最终找不到模型，现在按对应档位读回，已有的网关回退就能找到用户选定的模型，不需要改网关的家族匹配规则

只识别档位加数字版本和八位日期的形式，供应商前缀、畸形名字和用户后来改选的模型保持原来的含义，同步和断开时也沿用已有所有权检查，没有写 Claude 的迁移标记

旧代码的配置读回测试和使用真实 Agent 回调的网关请求都明确失败，后者返回 404，修复后到达本地上游，覆盖四档位、带或不带 `[1m]`、显式供应商模型、其他 Agent 及用户改选后的保留，独立及整合分支各 9 个测试、含子项 19 个通过，无失败或跳过，Windows、Linux 的 agent/gateway 包 vet 通过，未跑全仓、race 或真实 Claude 客户端

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-8186-claude-tier-migration) · `ad49bc15d3a18353596352b3fd4edbfa3fc310a6`

### [#8179 路由入口冲突时仍能勾选实际不可达的 MCP 服务器](https://github.com/yetone/magpie/issues/8179)

可达性判断现在和路由入口创建共用冲突检查，资源库已有名为 `magpie` 的服务器、Agent 有自己的同名入口或 MCP 配置无法读取时，依赖路由的服务器不会被误选，直接连接已受支持的服务器仍然可用，用户原有入口保留

未分配任何服务器时也会显示冲突原因，Turn all on 和界面使用相同状态，停止的 WSL 根据已缓存能力和已知名称冲突判断，不会读取或启动该发行版

旧代码下两种冲突都会错误选中带环境变量的 HTTP 服务器，最终独立分支 10 个 Go 测试、含子项 22 个通过，界面 Chromium/WebKit 五语共 40 个新增及相邻案例通过，三项界面守卫和 Windows/Linux 的 library/gui 包 vet 通过

整合后重新跑了上述 10 个 Go 测试和三个守卫，13 个测试、含子项 25 个全过，双引擎 20 个新增浏览器案例也全过，无失败或跳过，未跑全仓、race、真实 WSL 或真实 MCP 服务

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-8179-router-reachability) · `6659745ec28a5de99a5ea8351b8e2ee14a4093b6`

### [#8191 子代理测试点击了手机布局里隐藏的标签栏](https://github.com/yetone/magpie/issues/8191)

420 宽度时原标签按钮还在 DOM 里，但已经隐藏，页面实际用顶部菜单切换，原测试按位置取按钮后得到空坐标，现在打开可见菜单，按翻译后的名称切换 Environment variables 和 Subagents，刷新前后都走真实点击，从 Hooks 到 RTK 的七项顺序及原有行为断言保留

Chromium 五语先复现了原来的空坐标失败，改用菜单后通过，WebKit 又查出样式尚未就绪时行高读成 `normal`，现在等到有效计算行高再测换行，没有放宽裁切或至少两行的断言

最终独立分支及整合分支都跑完 Chromium、WebKit 五语、420/1100 两种宽度，每次 10 个语言案例全部通过，TAP 含两个父项共 12 项，无失败或跳过，diff 检查通过，只修改浏览器测试，未运行全 GUI 或全仓 Go 套件

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-8191-subagents-tabs) · `6ea50f2983bd23d0e380a1e57a04c27a28b4c93c`

### [#7591 原生 Claude 插件测试没有转义 Windows 路径](https://github.com/yetone/magpie/issues/7591)

采用 miscos330 已贴出的原补丁，保留作者及协作署名，测试中三个 JSON 行的四个路径值交给现有 `mustJSON` 编码，Windows 的反斜杠不再把 `installed_plugins.json` 变成无效 JSON，应用代码没有改动

在本机先复现了 `want the user and the project record, got []`，补丁合入独立分支后，Claude 用户与项目记录、Codex 插件内容、路径边界、版本去重、项目设置和空列表共 6 个精确测试通过，整合分支重新跑这 6 个也全部通过，无失败或跳过

Windows、Linux 的 library 包 vet、gofmt 和 diff 检查通过，测试只读写隔离的本地 fixture，没有启动真实 Claude、Codex、插件 Host 或执行 Hook，未跑全仓或 race

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-7591-native-claude-json) · `5588cae2583c825bff34f345894ba1ffb2e133d2`

### [#7554 Windows 模型列表路径重复分配内存](https://github.com/yetone/magpie/issues/7554)

`LivePath` 直接在缓存根目录后拼 `models/<provider>.json`，不再先生成 `models.json` 再用 `filepath.Dir` 去掉文件名，路径含义保持一致，每次仍读取当前环境配置

本机原测试每次测出 4 次分配，拆开测量后确认 Windows 的 `os.Getenv` 本身有 3 次，`filepath.Dir` 多出 1 次，测试改为比较路径构造和读取根目录的差值，旧代码仍明确报 `4 vs 3`，修复后不再增加分配，没有写死 Windows 阈值，也没有把环境变量永久缓存

补了缓存目录切换、空值及相对路径回退、Windows 的 HOME/USERPROFILE 区别、切回原目录和不同供应商路径，独立分支和整合分支各 6 个精确测试通过，包含模型列表保存和缓存键的相邻行为，Windows/Linux 的 catalog 包 vet、gofmt 与 diff 检查通过，未跑全仓或 race

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-7554-live-model-path) · `ec22578b8f593343e426e2beb3457b6c8b13fa05`

### [#7590 Windows 遥测测试写错 Crush 和 Goose 配置位置](https://github.com/yetone/magpie/issues/7590)

采用 miscos330 的原补丁并保留署名，Crush 和 Goose 的测试改用 Windows 实际读取的配置位置，每个测试单独隔离 APPDATA 和 LOCALAPPDATA，另外补齐全局遥测开关的路径，并用临时 `.cmd` 假命令替代 Windows 上原有的跳过

旧代码下，报告中的三个测试各有 Crush、Goose 两项失败，最终独立分支和整合分支都通过 14 个顶层测试，含子项各 39 个，无失败或跳过，覆盖单个 Agent 与全局开关、用户原有配置保留、不可读配置、Claude 和 Codex 的相邻行为

Windows、Linux 的 agent 包 vet、gofmt 和 diff 检查通过，配置和假命令都在测试临时目录内，未启动真实客户端，未跑全仓或 race

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-7590-telemetry-windows) · `6974a7fe3522b9d88f1da259beae10fff1240579`

### [#8149 增加 Qianliu API 聊天预设](https://github.com/yetone/magpie/issues/8149)

按 issue 给出的接口增加 Qianliu API，聊天地址是 `https://www.plusapi.cn/v1`，模型列表用用户自己的 key 获取，不预填静态模型，也不绑定 DeepSeek 价格目录，原有厂商参考价逻辑保留，参考价不代表 Qianliu 实际收费

新增测试在旧代码上先报缺少预设，再通过本地 HTTP 服务检查原始域名、`GET /v1/models`、假 Bearer、返回模型和缓存写入，独立分支与整合分支各 5 个精确测试通过，无失败或跳过，包括重复添加预设、请求头保留和价格来源

Windows、Linux 的 provider 包 vet、gofmt 和 diff 检查通过，没有使用真实 key 或请求供应商，提交保留 xiaodilj-dev 的贡献署名

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-8149-qianliu-preset) · `dc63caedf025da5da0de8d003424807bc8a03f8b`

### [#7587 Hermes 测试在 Windows 共用同一个配置目录](https://github.com/yetone/magpie/issues/7587)

保留 miscos330 的原补丁，每个 Hermes 测试同时设置自己的 HOME 和 LOCALAPPDATA，另外把后加的 Anthropic 测试也接到同一个隔离方法，避免前一项留下的 profile 混进后一项，生产代码未改

先在原代码复现了 profile 列表混入其他测试数据，再把六个相关 profile 测试和四个 Anthropic 测试放在一起，打乱顺序连跑三轮，30 次顶层测试、含子项 39 次全过，整合后重新打乱顺序跑一轮，10 个顶层测试、含子项 13 个全过，无失败或跳过

Windows、Linux 的 agent 包 vet、gofmt 和 diff 检查通过，没有启动真实 Hermes、WSL 或其他客户端，未跑全仓或 race

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-7587-hermes-test-home) · `84c6ca929ad69b7f0d362993925bec06d8157ae5`

### [#8197 读取 dsh 版本时意外启动 DeepSeek Harness 桌面程序](https://github.com/yetone/magpie/issues/8197)

Windows 的桌面安装 shim 会经 `cmd.exe` 启动 GUI，绕过原有的 exe 检查，现在先识别报告中的桌面 shim，再从 APPDATA 下单独安装的 CLI 包读取版本，缺包、坏 JSON 或包名不符时返回未知版本，不退回执行桌面程序，直接调用 ProbeContext 也会拒绝该 shim

原代码下，新测试能抓到版本读取进入执行分支，以及直接探测没有拒绝桌面 shim，修复后的独立分支和整合分支各有 7 个精确测试、含子项 13 个通过，覆盖 `.cmd`、`.bat`、大小写、PATH 查找和普通命令仍可探测，所有 shim、包文件和 PE 文件都是临时 fixture，没有执行真实桌面程序

Windows、Linux 的 proc 包 vet、gofmt 和 diff 检查通过，早期选入的 Unix shell 测试在 Windows 跳过，未计入上面的通过数，未跑全仓或 race

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-8197-dsh-desktop-probe) · `260704d9c3d60b7f7bebd5993929f27bb4ac59c0`

### [#8199 GinWU 的贡献合并到 GinWU05](https://github.com/yetone/magpie/issues/8199)

GitHub 的提交记录确认 GinWU 是 GinWU05 使用的 Git 作者名，两个版本的提交归属及发布历史都已核对，现在通过现有名称映射合并为同一个贡献者，保留 `v0.1.569` 和 `v0.1.5080` 的记录，未增加在线查询或发布流程

旧映射下同样的两笔贡献会生成两行，新回归检查一行中仍保留两个版本，独立分支和整合分支各 5 个 Node 测试通过，包括原 Discord 映射、发布致谢和 X/GitHub 身份关联，diff 检查通过，未构建或发布网站

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-8199-contributor-alias) · `d91feacbfe7fef8af6b877a2f36816a394406411`

### [#8203 Memory 状态查询被整轮索引挡住](https://github.com/yetone/magpie/issues/8203)

索引仍按原来的互斥锁逐轮执行，最近一次失败改为独立的原子读取，状态接口不再为了读一条错误信息等待整轮 embedding 完成，成功清理旧向量时也会清掉上次错误

先用本地假模型暂停真实 Keep/Index 路径，原代码下 Now 明确超时，修复后索引还在运行时即可读到 Reading，另用写入失败验证错误可见、Poke 后恢复、取消能退出和归档后清理旧向量，独立分支及整合分支各 5 个精确测试通过，无失败或跳过

Windows、Linux 的 memembed 包 vet、gofmt 和 diff 检查通过，没有下载模型或运行真实推理，未跑全仓或 race，提交保留 issue 中根因分析的署名

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-8203-memory-status-lock) · `aab2cc3c75e743b9fbcc5f8f060b0ed4c2d374c4`

### [#7899 路由测试仍按旧的九种策略检查](https://github.com/yetone/magpie/issues/7899)

多出来的是已加入的“到期前逐个用完”，测试现在列出完整十种策略，并逐项核对中英文标签，原有的切换预览、取消、保存和插件开关检查都保留，生产代码未改

固定基线下四个开关测试都报 `10 !== 9`，更新后独立分支和整合分支各 12 个浏览器测试全过，覆盖 Chromium、WebKit、中英文、账号和 API key 两种供应商，以及 900/420 宽度，检查浏览选项时不提前提交、不重画编辑器、不滚动页面，Node 语法和 diff 检查通过

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-7899-routing-options-test) · `39fdaaacd935fa8794e1285b2d9b4aa9ae9e44aa`

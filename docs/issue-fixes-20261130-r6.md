# Magpie 修复记录 · R6

这一轮从上游 `53b3624ebb40f9ee90996f020a6c5a3e2622ce41` 开始，之前的交付在 [R5 记录](https://github.com/qq01-hub/magpie/blob/fix/unanswered-issues-20261129-r5/docs/issue-fixes-20261129-r5.md) 和 [前 175 条的索引](https://github.com/qq01-hub/magpie/blob/fix/unanswered-issues-20261129-r5/docs/issue-fixes-delivery-index.md)

R6 已收尾，本轮 25 条原帖回复与对应修复分支均已逐条核对，累计 200 条，目标 250 条，详见[交付索引](issue-fixes-delivery-index.md)

### #8242 同一小时到期的免费额度先用哪份

沿用了 bibibiu-84 的补丁，并把回归测试扩到 `expiring` 和 `free-cheapest` 两种策略。同一小时要失效的份额分别为 2%、20%、60% 时，两种策略现在都先用 60% 的账号。跨小时先看谁更早到期，未知到期时间的账号保留原顺序，付费账号仍按各自策略排序

旧代码在两个策略上都先选了 2%，修复后的两个定向用例连续跑了 3 次，整个 `internal/routes` 包也通过，在上游 `69dce314b8` 上整合后又复跑了 3 次，采用固定的账号额度数据，未连接真实 WorkBuddy 账号

[原帖](https://github.com/yetone/magpie/issues/8242) · [修复分支](https://github.com/qq01-hub/magpie/tree/fix/r6-8242-expiring-free-share) · `390a6a8ef0`

### #8244 窄屏隐私设置测试能走到真正的开关

440 像素宽的设置页把「隐私」收进了菜单，测试却一直等隐藏标签，部分 WebKit 用例还会在前一步点到隐藏的「按请求」按钮，现在测试从页面上可见的入口打开隐私设置，并在历史日期栏内选日期

英语、简中、繁中、日语和德语在 Chromium 与 WebKit 上共 10 项，独立复跑全部通过，保留了先打开请求正文、关闭显示后再检查正文隐藏的断言

[原帖](https://github.com/yetone/magpie/issues/8244) · [修复分支](https://github.com/qq01-hub/magpie/tree/fix/r6-8244-request-privacy-tab) · `bb068e7adc`

### #8243 Routing 和 Usage 显示完整的 VelaShell Copilot 名称

采用 joesdu 的终端图标并保留共同署名，`VelaShell Copilot/1.9.1` 在新请求中显示为 `VelaShell Copilot`，未知客户端也可保留多词产品名，历史记录已经丢失的原始 UA 无法还原

4 个 Go 识别测试和 4 个中英文双浏览器图标用例通过，GUI 的名称和图标检查以及三个相关 Go 包的 vet 也通过，Windows 的 `internal/agent` 和 `internal/usage` 整包测试仍有失败，账户映射与内存分配用例在未引入此补丁时也有失败，完整清单记在提交说明里

[原帖](https://github.com/yetone/magpie/issues/8243) · [修复分支](https://github.com/qq01-hub/magpie/tree/fix/r6-8243-velashell-name) · [验证记录](https://github.com/qq01-hub/magpie/commit/e64e969f879577bf8cb8b03d7f598d0154063df0)

### #8273 模型配置等长改写后，追加的会话用量能重新计入

WorkBuddy、WorkBuddy AI 和 CodeBuddy 处理追加会话时从同一份 `models.json` 内容取得摘要和模型归属，每次追加只读一次，能识别同一时间戳内等长改写的文件

18 个相关测试通过，在 Windows 人工固定文件时间复现旧行为，整合前还独立把 4 项含追加与恢复的回归跑了两次，Windows、Linux 和 macOS 的 vet 通过，Linux 测试可交叉编译，Windows 的 `internal/sessions` 整包仍有 5 个失败，提交说明列出了名称

[原帖](https://github.com/yetone/magpie/issues/8273) · [修复分支](https://github.com/qq01-hub/magpie/tree/fix/r6-8273-models-read) · [验证记录](https://github.com/qq01-hub/magpie/commit/b2add8e738ef6f95aa86060209b1e2e31a5773f0)

### #8210 临时查询其他更新频道

`magpie update check --channel every` 会显示该频道提供的版本和本机版本，查询不会写入保存的频道、下载或安装，原有的不带参数查询仍使用保存的频道

用本地发布源核对了 stable、daily 和 every，CLI 更新相关测试连跑 3 次，帮助、混合参数和设置文件逐字节比对通过，Windows 与 Linux 构建通过，完整 CLI 包在 Agent 字段测试超时，完整更新包有 2 项 Windows 打包测试失败

[原帖](https://github.com/yetone/magpie/issues/8210) · [修复分支](https://github.com/qq01-hub/magpie/tree/fix/r6-8210-update-check-channel) · [验证记录](https://github.com/qq01-hub/magpie/commit/7a54a01a984b87942aa1c90329ccdc8c80c766e1)

### #8259 开着 GUI 草稿时，CLI 刚保存的指令不会丢

用独立 CLI 进程改写指令后，在真实 `magpie web` 里保存旧草稿，Chromium 和 WebKit 都收到 HTTP 409 并保留了草稿，明确选择覆盖后才写入，锁不可用时两份文件都保持原内容，空配置目录首次保存也有回归覆盖，主审独立复跑了这三项 Go 测试

相邻 GUI 测试有 9 个 WebKit 用例失败，涉及其他 Library 页的布局和点击超时，整组为 145/154

[原帖回复](https://github.com/yetone/magpie/issues/8259#issuecomment-7270643769) · [提交](https://github.com/qq01-hub/magpie/commit/850b43c062a316a4cc8b917f30119f485594f16b)

### #8262 模板能选到还没有报价的 GLM-5.4

给两个供应商列出 GLM-5.3 和 GLM-5.4，原来的模板选了 5.3，修复后，同系列新版本可以借用旧版本的排序数据，带有明确报价的供应商仍用原价，4 个定向用例在分支和整合后均通过，覆盖交错列表、已知报价和价格上限

[原帖回复](https://github.com/yetone/magpie/issues/8262#issuecomment-7270645316) · [提交](https://github.com/qq01-hub/magpie/commit/3f621ec00b6b93005ec3e1ee37bd3cabd2fec95c)

### #8264 打开长会话就能看到开头和最新回复

首次读取扫描会话文件，页面先显示首尾，点开中间才取缺少的消息，测试核对了展开后的顺序、总轮数、读取权限和完整 Markdown 导出，中英双浏览器和两种宽度的 8 个界面用例全部通过，相邻测试首轮 141/143，翻译键修正后通过，日语 WebKit 超时项单独复跑通过

[原帖回复](https://github.com/yetone/magpie/issues/8264#issuecomment-7270646837) · [提交](https://github.com/qq01-hub/magpie/commit/2ce35adfae44480b510dc824cdeff7450defd330)

### #8284 在路由页点名字就能调整组或供应商

点击组名会前往组卡片并高亮，供应商名会打开对应编辑器，已删除的目标保留为文字，请求行其余位置仍可查看详情，五种语言、两种窗口宽度、两个浏览器引擎的导航测试共 22 项通过，翻译检查 8 项通过，相邻测试中途停止，无完整统计

[原帖回复](https://github.com/yetone/magpie/issues/8284#issuecomment-7270648426) · [提交](https://github.com/qq01-hub/magpie/commit/d803007b2b181426e09466e0978245a40d1c900e)

#8282 的替代修复已推到 fork，发帖前发现另一位贡献者已给出修复分支，本轮跳过该帖，累计数只含实际发布并读回的回复 [原帖已有的修复](https://github.com/yetone/magpie/issues/8282#issuecomment-7270505086)

### #8299 一个空格就能触发的 Windows 启动崩溃

Claude Code 的 `settings.json` 只含一个空格时，启动阶段的遥测代码会把解析结果 `nil` 缓存下来，下一次读同一文件时类型断言触发 panic，缓存修复后，连续读取空白配置和有效 JSON 都能返回预期状态，两份测试文件均逐字节保持原样

Windows 上的缓存与遥测测试均先红后绿，主审独立把缓存回归跑了 3 次，受影响的两个包通过 Linux vet，验证到了桌面启动使用的读取函数，未启动完整 WebView2 桌面应用

[原帖回复](https://github.com/yetone/magpie/issues/8299#issuecomment-7271362411) · [提交](https://github.com/qq01-hub/magpie/commit/5f2a04042e9c3b9b2bb3ba984a9081f036509431)

### #8274 测试机装有 Claude 时，桥接测试仍用自己的替身

Windows 上用两个受控的 Claude 安装和一个同目录命令检查，桥接和账号读取使用了沙箱里的 Claude，没有多跑版本探测，同目录命令仍能找到并执行，整个过程使用临时配置

[原帖回复](https://github.com/yetone/magpie/issues/8274#issuecomment-7272445746) · [提交](https://github.com/qq01-hub/magpie/commit/2f18bce19be827d5c45944c6bf2f82a7f766a2bb)

### #8279 后台会话采集测试等到真实轮询结束

给 watcher 加 7 秒启动延迟可以复现原来的 6 秒超时，修复后同样的延迟能通过，移除 watcher 启动则明确失败，真实启动、`usage.Append` 和 HTTP 采集端均在测试路径内，目标用例连续 20 次通过，11 项相关测试和包级 vet 通过，Windows 环境未运行 race 检查，也未在报告人的 mica 上重跑整套

[原帖回复](https://github.com/yetone/magpie/issues/8279#issuecomment-7272447333) · [提交](https://github.com/qq01-hub/magpie/commit/ee93ae070a4384c1276661c738b660ce872ad879)

### #8301 用全名调用 Usage only 供应商的检索模型

沿用 SadWood 的原始补丁，全名可在对应的 embedding 或 rerank 接口调用，裸名不会进自动路由，用错接口仍被拒绝，三个用例在整合分支各跑了两次，使用本地模拟上游

[原帖回复](https://github.com/yetone/magpie/issues/8301#issuecomment-7272449135) · [提交](https://github.com/qq01-hub/magpie/commit/c014db0b9cf239c972597b34b23083bcee4a6f55)

### #8288 路由组成员可以跟随某个供应商的最新型号

保留 LiuWei 的署名，在上游 `2fbdcb2fb` 上验证了 catalog、provider、gateway 和 CLI 的 11 个用例，模拟供应商新列出 GLM-5.4 后，别名会选中 5.4，仅获准使用 5.3 的密钥收到 403，上游没有多收一次请求，和 #8262 整合后又复验了 3 个包

[原帖回复](https://github.com/yetone/magpie/issues/8288#issuecomment-7272450822) · [提交](https://github.com/qq01-hub/magpie/commit/0e03f99e03b4238f0150e1f7acf3629c2f06fb18)

### #8201 Pi Bot 桌面应用导入

沿用 w01fb0ss 的补丁和上轮的链接校验修订，在当前上游复跑了 Agent 与 GUI 定向用例，覆盖导入解析、无效密钥、端点长度和配置不可读，上一轮的双浏览器 20 个场景也已通过，本次使用 Pi Bot v0.1.1 的解析夹具，未启动真实 Pi Bot 桌面应用

[原帖回复](https://github.com/yetone/magpie/issues/8201#issuecomment-7272658314) · [提交](https://github.com/qq01-hub/magpie/commit/9989825e7d4f83be9b76c48387ffaac77c0743f0)

#8298 的 fork 分支通过了定向回归，发帖前原帖已有两位贡献者回复，本轮跳过，#8306 在应用报告人的补丁前已有评论，也未计入

### #8304 等 Library 视图稳定后再测工具行的位置

保留原有 1 像素断言，WebKit 加入受控入场动画后旧采样可复现报告中的误报，注入 2 像素真实位移仍会失败，最终 WebKit 与 Chromium 在五种语言和两种宽度分别通过 10/10

[原帖回复](https://github.com/yetone/magpie/issues/8304#issuecomment-7274069972) · [提交](https://github.com/qq01-hub/magpie/commit/67a1b3a53f10686198d2eaace4a5f624e650acb0)

### #8217 遮盖裸露的 Google OAuth 和 AWS SSO 凭据

整合 jailbreak07 的原提交，旧规则漏掉两类合成 token，修复后 3 项 Windows 回归连续通过 3 次，普通 URL 与句末标点检查通过，在 R6 整合分支也复跑通过

[原帖回复](https://github.com/yetone/magpie/issues/8217#issuecomment-7274072039) · [提交](https://github.com/qq01-hub/magpie/commit/f8021e7233f90a0c6caab75f3f61b7236f6ed613)

### #7362 CLI 帮助说明裸模型 ID 如何命中同名路由组

保留 LiangChangtong 的提交署名，构建 Windows CLI，在临时配置目录运行 magpie group --help 确认有新说明，另有 4 个分组和网关路由测试通过

[原帖回复](https://github.com/yetone/magpie/issues/7362#issuecomment-7274074098) · [提交](https://github.com/qq01-hub/magpie/commit/bf97b5f3300056bc92f1add632aa89a7d09534a1)

### #7324 长会话脱敏只准备本次实际派发的分块

沿用 SpookySandwich 的提交，7,000 段合成输入在上游为一次派发预建 62 块，修复后只建 1 块且内容和偏移一致，7 项分块、签名字段、工具定义及参数测试通过，未复测原帖的吞吐量或分配倍数

[原帖回复](https://github.com/yetone/magpie/issues/7324#issuecomment-7274076193) · [提交](https://github.com/qq01-hub/magpie/commit/97f84870ead562a09572459e44de293563d4a454)

### #7169 按明确声明遮盖中文姓名及同一请求中较早的重复内容

应用 Laev 贴出的补丁，在 214 条消息里旧版本遮盖 0 处，修复后 4 处都能遮盖，9 项 Windows 定向回归覆盖扩展汉字、工具参数、签名字段和逐字节还原，测试使用合成姓名和本地替身模型

[原帖回复](https://github.com/yetone/magpie/issues/7169#issuecomment-7274078258) · [提交](https://github.com/qq01-hub/magpie/commit/02a7c8afbde3158778adc78d686745f4c1854c24)

### #8315 测试沙箱为默认 HTTP 传输启用回环限制

原帖两项 npm 版本测试在 Windows 通过，本地假代理复现旧行为，整合分支上的 3 项网络限制回归也通过，Windows 的 TestStandInsComeBeforeTheInstalled 仍有既有路径分隔符断言失败

[原帖回复](https://github.com/yetone/magpie/issues/8315#issuecomment-7275969145) · [提交](https://github.com/qq01-hub/magpie/commit/81868e2f6068d144e9a0134d0a48228571f14b24)

### #8317 WorkBuddy 国内版的 DeepSeek Flash 按工作日高峰计价

按 zane668 账本所示，国内版 deepseek-v4.1-flash 每个工作日的两个 UTC 高峰时段按双倍估价，周末、国际版和其他模型维持常价，两项定向测试在整合后通过，账本缺少法定节假日样本

[原帖回复](https://github.com/yetone/magpie/issues/8317#issuecomment-7275971396) · [提交](https://github.com/qq01-hub/magpie/commit/4a069a6a493dadde486edc171aa9e7f3149637d3)

### #8211 CLI 用小于千分之一的标记区分小额费用与真实零值

用 TwinJades 提供的 517 输入、7 输出 token 复现，摘要显示 ≈<$0.001，CSV 保留 0.000055，实零记录仍显示 ≈$0.000，4 项用量与 CLI 测试在整合后通过，Linux nogui 交叉构建通过

[原帖回复](https://github.com/yetone/magpie/issues/8211#issuecomment-7275973535) · [提交](https://github.com/qq01-hub/magpie/commit/6d7168e9a0ad866aa4ef2257f19fa065a0aa2510)

### #8294 窄屏德语状态提示不再挡住编辑器的复制按钮

在 440 像素窗口用真实指针点击复现，短状态可让点击到达弹窗，长错误信息仍可选取与滚动，最终 Chromium 和 WebKit 各通过 30 项，核心脚本预算通过，未测试原生 WebView2

[原帖回复](https://github.com/yetone/magpie/issues/8294#issuecomment-7275975538) · [提交](https://github.com/qq01-hub/magpie/commit/f69e06b93dba4bd34042249c33de68c9572fec0d)

### #7148 隐私模型缓存增量落盘，两个进程交替写入后仍可读回各自条目

沿用 SpookySandwich 的增量补丁，旧版写入第一条新增记录就替换整个文件，作者补丁在父子进程交替保存时又会丢掉子进程的条目，补上按文件加锁与合并后，两个进程在压缩阈值内仍能追加，11 项 Windows 定向测试在整合分支连续通过 3 次，覆盖同时冷启动、等长快照替换、旧格式和损坏尾帧，未测硬件写入速率或运行竞态检测器

[原帖回复](https://github.com/yetone/magpie/issues/7148#issuecomment-7275977496) · [提交](https://github.com/qq01-hub/magpie/commit/7ef9022cba0b719ffe30bd84d24ef05e32b7d1cf)

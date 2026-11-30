# Magpie 修复记录 · R6

这一轮从上游 `53b3624ebb40f9ee90996f020a6c5a3e2622ce41` 开始，之前的交付在 [R5 记录](https://github.com/qq01-hub/magpie/blob/fix/unanswered-issues-20261129-r5/docs/issue-fixes-20261129-r5.md) 和 [前 175 条的索引](https://github.com/qq01-hub/magpie/blob/fix/unanswered-issues-20261129-r5/docs/issue-fixes-delivery-index.md)

目前 R6 已回复 5 条，累计 180 条，原帖回复和分支见[交付索引](issue-fixes-delivery-index.md)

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

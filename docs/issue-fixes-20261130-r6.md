# Magpie 修复记录 · R6

这一轮从上游 `53b3624ebb40f9ee90996f020a6c5a3e2622ce41` 开始，之前的交付在 [R5 记录](https://github.com/qq01-hub/magpie/blob/fix/unanswered-issues-20261129-r5/docs/issue-fixes-20261129-r5.md) 和 [前 175 条的索引](https://github.com/qq01-hub/magpie/blob/fix/unanswered-issues-20261129-r5/docs/issue-fixes-delivery-index.md)

目前 R6 已回复 0 条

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

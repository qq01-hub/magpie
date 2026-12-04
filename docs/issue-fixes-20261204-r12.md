# Magpie R12

已修复并回复 15 个开放 Issue（R12 目标至少 50 项，当前完成 15 项）

基线：`151bc2ab4a9ae936b99f9ffe61adea21f0caf2ad`

| 原帖回复 | 改动 | 发布提交 |
| --- | --- | --- |
| [#8958](https://github.com/yetone/magpie/issues/8958#issuecomment-7408548523) | 自定义 OpenAI 图片媒体模型走 generations/edits 图片接口，图片请求使用 upstream wire model 名称并支持明确 403 接口回退 | [a149a747f](https://github.com/qq01-hub/magpie/commit/a149a747fa8a9f2df2ec685154b13437437243f) |
| [#8728](https://github.com/yetone/magpie/issues/8728#issuecomment-7408823012) | state/providers 到达竞态下重绘 Gateway 端口占用者文案，保留 Tailscale、进程、Magpie 自身和保留端口提示 | [ecbb05fac](https://github.com/qq01-hub/magpie/commit/ecbb05fac660d4d3a809835767f02bd10884e7ab) |
| [#8775](https://github.com/yetone/magpie/issues/8775#issuecomment-7408822990) | Messages 与图片 Chat 中继遇到 stream-only 400/422 或空响应时改用流式重试并通过共享 SSE 收集，malformed 部分输出返回 502 | [76159a91b](https://github.com/qq01-hub/magpie/commit/76159a91b8f05b7ab19d3e4d7699ca954596765b) |
| [#8922](https://github.com/yetone/magpie/issues/8922#issuecomment-7409356033) | Providers 编辑器为 Copilot、ChatGPT API 和 Gemini 唯一使用中账号补上 Remove，并复用 login/forget 路径 | [296d9b64f](https://github.com/qq01-hub/magpie/commit/296d9b64f8f0bc457f00e259ac756d3e771f4029) |
| [#8724](https://github.com/yetone/magpie/issues/8724#issuecomment-7409609680) | Library 首次 glance 和完整读取等待两个动画帧完成样式布局后再绘制，避免 WebKit Hooks 行高测量 NaN | [fd981de06](https://github.com/qq01-hub/magpie/commit/fd981de0673dab6f6d777c482d7c942575e6fc7e) |
| [#8675](https://github.com/yetone/magpie/issues/8675#issuecomment-7410023859) | nav-pages-order 仅忽略 WebKit 导航离开时中止 savings 请求的访问控制诊断，保留其他页面错误 | [67e8b644f](https://github.com/qq01-hub/magpie/commit/67e8b644f1fbff9ea91376fcbcb9d6966e2a9a77) |
| [#8696](https://github.com/yetone/magpie/issues/8696#issuecomment-7412527685) | 520px 以下隐藏未设置的网关密钥徽章，避免窄窗口空白换行并保持用量行紧凑 | [357a99a66](https://github.com/qq01-hub/magpie/commit/357a99a666f0ac4d6c49a7f5692826b1c3e6b7bf) |
| [#8909](https://github.com/yetone/magpie/issues/8909#issuecomment-7414836680) | 模型全隐藏时仍可查看、清除和填写已接入的 Claude Code 与 Claude Desktop 档位，窄窗口的二级菜单保持在视口内 | [972912ce5](https://github.com/qq01-hub/magpie/commit/972912ce537bd733df402f87dc2410908bd9396c) |
| [#8952](https://github.com/yetone/magpie/issues/8952#issuecomment-7415904579) | 五种语言的插件自动更新提示说明等待插件空闲，最长暂缓 12 小时，手动更新仍立即启动 | [9f3648f95](https://github.com/qq01-hub/magpie/commit/9f3648f9545a83b2db421d5ce9ce7638b0c98d8d) |
| [#8721](https://github.com/yetone/magpie/issues/8721#issuecomment-7416545811) | GUI 测试助手在点击前确认目标避开贴顶元素，保留提醒开关的滚动断言 | [685b300bf](https://github.com/qq01-hub/magpie/commit/685b300bf628d4c7f0ebac9de1c65a5ed7384614) |
| [#8970](https://github.com/yetone/magpie/issues/8970#issuecomment-7416656488) | Antigravity 的 WSL 模型目录优先保留各发行版自己的启动模型及推理档位 | [85fd1a69e](https://github.com/qq01-hub/magpie/commit/85fd1a69e87da2032baf8afeb18ecabe44a7ae42) |
| [#8792](https://github.com/yetone/magpie/issues/8792#issuecomment-7419059152) | Library 折叠列表展开后恢复窄屏视图滚动位置，避免重绘造成页面漂移 | [7d4851fb4](https://github.com/qq01-hub/magpie/commit/7d4851fb4789514b1f25a1393baa3b69b718ffe1) |
| [#8956](https://github.com/yetone/magpie/issues/8956#issuecomment-7419845637) | Usage Requests 将超长错误类型保留在 Status 提示中，避免挤掉缓存命中率等列 | [ef375f91d](https://github.com/qq01-hub/magpie/commit/ef375f91db7a45dea6077dd0d79904705d321b57) |
| [#8708](https://github.com/yetone/magpie/issues/8708#issuecomment-7420074995) | 移除 Copilot 拒绝测试受调度负载影响的 900ms 墙钟断言，保留行为断言 | [958aee31b](https://github.com/qq01-hub/magpie/commit/958aee31b8a09861bbaaa6a8656c49c5651f6952) |
| [#8971](https://github.com/yetone/magpie/issues/8971#issuecomment-7421290058) | 命名远端网关密钥卡使用掩码值作为 User，将原密钥名放入 Alias，避免 Hide accounts 隐藏整张卡并让按卡刷新继续生效 | [f40ed6431](https://github.com/qq01-hub/magpie/commit/f40ed64317663a9d4d0ce4b3e89eec305262a54d) |

## 验证

- #8958：离线 Docker gofmt、`go vet -tags nogui ./internal/gateway`、6 个 focused Gateway 测试通过
- #8728：离线 Playwright Chromium/WebKit 五语言 10/10，通过 node syntax、diff check、TestCoreScriptBudget
- #8775：离线 focused Gateway/GUI 测试、Gateway race、go vet、gofmt、diff check 通过
- #8922：离线 Playwright Chromium/WebKit 五语言 10/10 通过，node check 与 diff check 通过；TestCoreScriptBudget 受基线既有超预算影响
- #8724：离线 Playwright Chromium/WebKit 五语言 12/12 通过，node check 与 diff check 通过
- #8675：离线 Playwright Chromium/WebKit 五语言 10/10 通过，node check 与 diff check 通过
- #8696：离线 Playwright Chromium/WebKit 五语言双宽度 20/20 通过，node check 与 diff check 通过
- #8909：基于上游 `3d84b7855` 单独发布，离线 Playwright Chromium/WebKit 各 16/16，核心脚本预算、语法和 diff 检查通过，既有 desktop-tiers 偶发失败在未修改上游也有复现
- #8952：基于上游 `2445c1f4` 单独发布，离线双引擎 GUI 22/22、翻译键 4/4 及核心脚本预算通过
- #8721：协调器双引擎独立复跑 usage-alert 10/10、usage-ledger-reported 26/26，合跑观察到调用辅助函数前的用量明细导航超时
- #8970：基于上游 `cf9326251` 单独发布，原生和两个 NAT 发行版的模拟回归、agent/gateway 专项测试及 Linux 和 Windows 目标 vet 通过
- #8792：离线 Playwright 的 library-native-fold 在 Chromium 40/40、WebKit 41/41 通过，library-hooks 在两引擎各 5/5 通过，node check 与 diff check 通过
- #8956：离线 Playwright Chromium/WebKit 五语言 10/10，Requests 详情 6/6，TestCoreScriptBudget、node check 与 diff check 通过
- #8708：离线 Docker gofmt、Gateway vet 与两个 Copilot 拒绝专项测试通过
- #8971：最新上游 Provider 红测在旧实现下失败，离线 Docker `TestRemoteMagpieKeyLimits` 通过，Playwright Chromium/WebKit 五语言双宽度 20/20，node check 与 diff check 通过
- 未运行全仓 Go/GUI 套件、真实供应商或真实 relay 凭据联调

## 说明

R11 汇总见 [issue-fixes-20261203-r11.md](https://github.com/qq01-hub/magpie/blob/85d2a83851b2a60da90b2a74abeab59c1b771a97/docs/issue-fixes-20261203-r11.md)

R12 后续只计入经过发布树复验、推送 fork 并完成原帖回帖的项目

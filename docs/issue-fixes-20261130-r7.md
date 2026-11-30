# Magpie 修复记录 · R7

目前 R7 已回复 0 条，累计 200 条，目标 250 条，已发布的原帖回复见[交付索引](issue-fixes-delivery-index.md)

本轮整合分支从上游 `dfaca4f2c98cb7de3546995caee9a107b18bb2f2` 开始，前 200 条的修复分支和原帖回复保存在 [R6 固定版索引](https://github.com/qq01-hub/magpie/blob/8410d04a7b582c088f90ec543aa54f57c086ab04/docs/issue-fixes-delivery-index.md)

## 首组启动记录

| Issue | 验证进展 | 修复分支 |
| --- | --- | --- |
| [#4452](https://github.com/yetone/magpie/issues/4452) | 移植 RealTong 的 MCP 登录结果页，Windows 回环验证了成功、错误状态码、令牌交换次数和登录记录，页面转义与供应商回调回归也已通过 | [登录结果页](https://github.com/qq01-hub/magpie/tree/fix/r7-4452-mcp-signin-card) |
| [#8324](https://github.com/yetone/magpie/issues/8324) | 本地 HTTP 服务复现了探测与实际路由的流式设置不一致，整合分支已通过 Chat、Responses、Messages 和 Codex 探测在内的 7 项测试 | [流式探测](https://github.com/qq01-hub/magpie/tree/fix/r7-8324-streaming-probe) |
| [#8311](https://github.com/yetone/magpie/issues/8311) | 采用报告人提出的文档方案，说明网关摘要与完整请求明细的统计范围，真实 HTTP 处理入口验证同一会话中摘要计 1 条、明细计 2 条，站点搜索与入口测试通过 15 项，全站测试另有 86 项 SQLite 错误 | [用量接口说明](https://github.com/qq01-hub/magpie/tree/fix/r7-8311-usage-scope) |
| [#8307](https://github.com/yetone/magpie/issues/8307) | Windows 临时目录复现普通 JetBrains 配置被识别成 Air，修复后 3 项检测与配置测试连续通过 5 次，Windows 和 Linux 的 agent 包构建通过，未启动真实 IDE | [Air 检测](https://github.com/qq01-hub/magpie/tree/fix/r7-8307-air-detection) |
| [#8309](https://github.com/yetone/magpie/issues/8309) | 核验 DSH 标题请求的 64-token 预算、路由档位与关闭思考的请求格式 | 核验中 |

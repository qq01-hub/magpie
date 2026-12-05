# Magpie R13

目标 100 个不同 Issue，当前已核实修复、推送并回复 1 项

基线 `28350f9d6`，发布分支 `fix/r13-publish-current`

R12 审计后的补差 #9014、#9068、#9025 计入 R12，本表从其后的独立修复开始

| 原帖回复 | 改动 | 发布提交 |
| --- | --- | --- |
| [#9036](https://github.com/yetone/magpie/issues/9036#issuecomment-7438760925) | 菜单滚动测试通过共享导航错误函数处理 WebKit 切换页面中止的 drift 读取 | [6258ec568](https://github.com/qq01-hub/magpie/commit/6258ec56858377904e22e5109f36d0f115f5eef4) |

## 验证

- #9036 原始自然 WebKit 检查通过，导航时注入原帖 drift 中止事件后最终 pageerror 断言失败，全部 11 个交互子测试通过
- 修复后菜单滚动、Memory stats 和共享收集函数在 Chromium 及 WebKit 合计 92/92 通过，同一 WebKit 事件注入继续启用
- Node 语法检查和 git diff --check 通过
- 检查使用离线 Linux Playwright 容器和临时 HOME
- 此项改动仅涉及测试，未运行全仓 Go 或完整 GUI 套件

## 计数

每项需有可访问的修复提交和原帖回复，实际 GitHub 贡献者数量取决于上游采纳和作者归属

# Magpie R13

目标 100 个不同 Issue，当前已核实修复、推送并回复 11 项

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

## 计数

每项需有可访问的修复提交和原帖回复，实际 GitHub 贡献者数量取决于上游采纳和作者归属

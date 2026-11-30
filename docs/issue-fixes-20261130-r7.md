# Magpie · R7 修复小记

目前 R7 已回复 27 条，累计 227 条，本轮计划再做 100 条

[R6 小记](https://github.com/qq01-hub/magpie/blob/5fe44cbd8b1a915c265b4332d99b30b1c1eca41f/docs/issue-fixes-20261130-r6.md) · [修复分支和累计索引](issue-fixes-delivery-index.md)

## 已回复

- MCP 登录结束后，浏览器会显示和供应商登录一致的成功或失败页 [#4452](https://github.com/yetone/magpie/issues/4452#issuecomment-7276851778)
- 点供应商的测试按钮时，探测请求会遵守路由里的流式开关 [#8324](https://github.com/yetone/magpie/issues/8324#issuecomment-7276854009)
- 用量文档写清了两个接口的区别，网关摘要只计经手的调用，请求明细还包含代理直连的调用 [#8311](https://github.com/yetone/magpie/issues/8311#issuecomment-7276856285)
- 只有普通 JetBrains 配置目录时，Magpie 不会再反复添加 Air [#8307](https://github.com/yetone/magpie/issues/8307#issuecomment-7276858598)
- 分类器可以选另一个路由组，三语 FAQ 补上了写法和限制 [#5285](https://github.com/yetone/magpie/issues/5285#issuecomment-7277304649)
- Pi 连接本机网关就断开时，可以按故障排查页检查 Clash 的实际出口和直连规则 [#7654](https://github.com/yetone/magpie/issues/7654#issuecomment-7277310774)
- OpenMausBot 迁移测试在 Windows 上误判了文件权限 [#8341](https://github.com/yetone/magpie/issues/8341#issuecomment-7277976239)
- 修正重启测试里模拟的 OpenMausBot 进程路径 [#8342](https://github.com/yetone/magpie/issues/8342#issuecomment-7277980304)
- 多账号路由选项支持悬停和键盘聚焦查看说明 [#8336](https://github.com/yetone/magpie/issues/8336#issuecomment-7277983841)
- BoCloud 可用 API Key 添加，并读取账号可用的聊天模型 [#8334](https://github.com/yetone/magpie/issues/8334#issuecomment-7277987420)
- 浏览器请求不再被算成名叫 Mozilla 的 Agent，旧 Context 卡片也会合并 [#6173](https://github.com/yetone/magpie/issues/6173#issuecomment-7278046808)
- 路由组改名后哪些 Agent 会自动跟随，CLI 帮助里写清楚了 [#5284](https://github.com/yetone/magpie/issues/5284#issuecomment-7278050653)
- 写清路由组上下文上限和压缩阈值的区别，补上 OpenCode 示例 [#6581](https://github.com/yetone/magpie/issues/6581#issuecomment-7278198969)
- 火山方舟说明补上了两把 Key 共用时的选模和计费规则 [#3733](https://github.com/yetone/magpie/issues/3733#issuecomment-7278203181)
- Aside 离线恢复测试在 Windows 上改用能确定 CLI 缺失的测试身份 [#5951](https://github.com/yetone/magpie/issues/5951#issuecomment-7278444946)
- Ollama Cloud 支持原生 Responses，续聊时补回已保存的上下文 [#8246](https://github.com/yetone/magpie/issues/8246#issuecomment-7278448544)
- 供应商列表测试改为直接数读取次数，避免后台内存分配干扰结果 [#8168](https://github.com/yetone/magpie/issues/8168#issuecomment-7278452602)
- 脱敏文档补上可直接写入 Agent 指令的占位符说明 [#3711](https://github.com/yetone/magpie/issues/3711#issuecomment-7278455743)
- 390px 宽的贡献墙上，悬停卡片链接时行高保持稳定 [#8335](https://github.com/yetone/magpie/issues/8335#issuecomment-7278459725)
- 路由页点选 Agent 后可只看它的路径和请求，再点一次取消 [#7208](https://github.com/yetone/magpie/issues/7208#issuecomment-7278477984)
- 供应商明确拒绝过大的输出预算时，按它返回的上限重试 [#6399](https://github.com/yetone/magpie/issues/6399#issuecomment-7278481800)
- Insights 会把按 Key 关闭脱敏的请求计入原样发送 [#8213](https://github.com/yetone/magpie/issues/8213#issuecomment-7278488938)
- T3 Code 的 Windows 测试改用合法目录名，双引号转义单独验证 [#5130](https://github.com/yetone/magpie/issues/5130#issuecomment-7279173857)
- Windows 会话列表测试用带盘符的工作区 URI 核对本机目录 [#5957](https://github.com/yetone/magpie/issues/5957#issuecomment-7279177584)
- Claude 插件路径测试在 Windows 上接受两种分隔符，并核对完整路径 [#8340](https://github.com/yetone/magpie/issues/8340#issuecomment-7279181662)
- DSH 标题请求可为支持切换思考的阿里模型关闭思考 [#8309](https://github.com/yetone/magpie/issues/8309#issuecomment-7279186165)
- Pi 支持配置提示缓存键和会话亲和格式，重新同步时保留设置 [#8313](https://github.com/yetone/magpie/issues/8313#issuecomment-7279190430)

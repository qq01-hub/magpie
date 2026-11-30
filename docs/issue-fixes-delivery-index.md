# Magpie 修复索引

累计 276 条，本轮已回复 76 条

[前 200 条](https://github.com/qq01-hub/magpie/blob/8410d04a7b582c088f90ec543aa54f57c086ab04/docs/issue-fixes-delivery-index.md) · [本轮验证记录](issue-fixes-20261130-r7.md) · [累计明细](issue-fixes-delivery-index.json)

| 原帖回复 | 修复 | 我的分支 |
| --- | --- | --- |
| [#4452](https://github.com/yetone/magpie/issues/4452#issuecomment-7276851778) | MCP 登录结束后，浏览器会显示和供应商登录一致的成功或失败页 | [fix/r7-4452-mcp-signin-card](https://github.com/qq01-hub/magpie/tree/fix/r7-4452-mcp-signin-card) |
| [#8324](https://github.com/yetone/magpie/issues/8324#issuecomment-7276854009) | 点供应商的测试按钮时，探测请求会遵守路由里的流式开关 | [fix/r7-8324-streaming-probe](https://github.com/qq01-hub/magpie/tree/fix/r7-8324-streaming-probe) |
| [#8311](https://github.com/yetone/magpie/issues/8311#issuecomment-7276856285) | 用量文档写清了两个接口的区别，网关摘要只计经手的调用，请求明细还包含代理直连的调用 | [fix/r7-8311-usage-scope](https://github.com/qq01-hub/magpie/tree/fix/r7-8311-usage-scope) |
| [#8307](https://github.com/yetone/magpie/issues/8307#issuecomment-7276858598) | 只有普通 JetBrains 配置目录时，Magpie 不会再反复添加 Air | [fix/r7-8307-air-detection](https://github.com/qq01-hub/magpie/tree/fix/r7-8307-air-detection) |
| [#5285](https://github.com/yetone/magpie/issues/5285#issuecomment-7277304649) | 分类器可以选另一个路由组，三语 FAQ 补上了写法和限制 | [fix/r7-5285-intent-faq](https://github.com/qq01-hub/magpie/tree/fix/r7-5285-intent-faq) |
| [#7654](https://github.com/yetone/magpie/issues/7654#issuecomment-7277310774) | Pi 连接本机网关就断开时，可以按故障排查页检查 Clash 的实际出口和直连规则 | [fix/r7-7654-loopback-troubleshooting](https://github.com/qq01-hub/magpie/tree/fix/r7-7654-loopback-troubleshooting) |
| [#8341](https://github.com/yetone/magpie/issues/8341#issuecomment-7277976239) | OpenMausBot 迁移测试在 Windows 上误判了文件权限 | [fix/r7-8341-openmausbot-bots-mode](https://github.com/qq01-hub/magpie/tree/fix/r7-8341-openmausbot-bots-mode) |
| [#8342](https://github.com/yetone/magpie/issues/8342#issuecomment-7277980304) | 修正重启测试里模拟的 OpenMausBot 进程路径 | [fix/r7-8342-openmausbot-restart](https://github.com/qq01-hub/magpie/tree/fix/r7-8342-openmausbot-restart) |
| [#8336](https://github.com/yetone/magpie/issues/8336#issuecomment-7277983841) | 多账号路由选项支持悬停和键盘聚焦查看说明 | [fix/r7-8336-routing-hints](https://github.com/qq01-hub/magpie/tree/fix/r7-8336-routing-hints) |
| [#8334](https://github.com/yetone/magpie/issues/8334#issuecomment-7277987420) | BoCloud 可用 API Key 添加，并读取账号可用的聊天模型 | [fix/r7-8334-bocloud-preset](https://github.com/qq01-hub/magpie/tree/fix/r7-8334-bocloud-preset) |
| [#6173](https://github.com/yetone/magpie/issues/6173#issuecomment-7278046808) | 浏览器请求不再被算成名叫 Mozilla 的 Agent，旧 Context 卡片也会合并 | [fix/r7-6173-browser-agent](https://github.com/qq01-hub/magpie/tree/fix/r7-6173-browser-agent) |
| [#5284](https://github.com/yetone/magpie/issues/5284#issuecomment-7278050653) | 路由组改名后哪些 Agent 会自动跟随，CLI 帮助里写清楚了 | [fix/r7-5284-group-id-help](https://github.com/qq01-hub/magpie/tree/fix/r7-5284-group-id-help) |
| [#6581](https://github.com/yetone/magpie/issues/6581#issuecomment-7278198969) | 写清路由组上下文上限和压缩阈值的区别，补上 OpenCode 示例 | [fix/r7-6581-context-precedence-docs](https://github.com/qq01-hub/magpie/tree/fix/r7-6581-context-precedence-docs) |
| [#3733](https://github.com/yetone/magpie/issues/3733#issuecomment-7278203181) | 火山方舟说明补上了两把 Key 共用时的选模和计费规则 | [fix/r7-3733-ark-key-plans](https://github.com/qq01-hub/magpie/tree/fix/r7-3733-ark-key-plans) |
| [#5951](https://github.com/yetone/magpie/issues/5951#issuecomment-7278444946) | Aside 离线恢复测试在 Windows 上改用能确定 CLI 缺失的测试身份 | [fix/r7-5951-aside-offline-fixture](https://github.com/qq01-hub/magpie/tree/fix/r7-5951-aside-offline-fixture) |
| [#8246](https://github.com/yetone/magpie/issues/8246#issuecomment-7278448544) | Ollama Cloud 支持原生 Responses，续聊时补回已保存的上下文 | [fix/r7-8246-ollama-cloud-responses](https://github.com/qq01-hub/magpie/tree/fix/r7-8246-ollama-cloud-responses) |
| [#8168](https://github.com/yetone/magpie/issues/8168#issuecomment-7278452602) | 供应商列表测试改为直接数读取次数，避免后台内存分配干扰结果 | [fix/r7-8168-provider-info-alloc](https://github.com/qq01-hub/magpie/tree/fix/r7-8168-provider-info-alloc) |
| [#3711](https://github.com/yetone/magpie/issues/3711#issuecomment-7278455743) | 脱敏文档补上可直接写入 Agent 指令的占位符说明 | [fix/r7-3711-masking-agent-guidance](https://github.com/qq01-hub/magpie/tree/fix/r7-3711-masking-agent-guidance) |
| [#8335](https://github.com/yetone/magpie/issues/8335#issuecomment-7278459725) | 390px 宽的贡献墙上，悬停卡片链接时行高保持稳定 | [fix/r7-8335-contributor-hover](https://github.com/qq01-hub/magpie/tree/fix/r7-8335-contributor-hover) |
| [#7208](https://github.com/yetone/magpie/issues/7208#issuecomment-7278477984) | 路由页点选 Agent 后可只看它的路径和请求，再点一次取消 | [fix/r7-7208-routing-agent-filter](https://github.com/qq01-hub/magpie/tree/fix/r7-7208-routing-agent-filter) |
| [#6399](https://github.com/yetone/magpie/issues/6399#issuecomment-7278481800) | 供应商明确拒绝过大的输出预算时，按它返回的上限重试 | [fix/r7-6399-learned-output-cap](https://github.com/qq01-hub/magpie/tree/fix/r7-6399-learned-output-cap) |
| [#8213](https://github.com/yetone/magpie/issues/8213#issuecomment-7278488938) | Insights 会把按 Key 关闭脱敏的请求计入原样发送 | [fix/r7-8213-masking-off-insights](https://github.com/qq01-hub/magpie/tree/fix/r7-8213-masking-off-insights) |
| [#5130](https://github.com/yetone/magpie/issues/5130#issuecomment-7279173857) | T3 Code 的 Windows 测试改用合法目录名，双引号转义单独验证 | [fix/r7-5130-t3-fixture](https://github.com/qq01-hub/magpie/tree/fix/r7-5130-t3-fixture) |
| [#5957](https://github.com/yetone/magpie/issues/5957#issuecomment-7279177584) | Windows 会话列表测试用带盘符的工作区 URI 核对本机目录 | [fix/r7-5957-workspace-uri](https://github.com/qq01-hub/magpie/tree/fix/r7-5957-workspace-uri) |
| [#8340](https://github.com/yetone/magpie/issues/8340#issuecomment-7279181662) | Claude 插件路径测试在 Windows 上接受两种分隔符，并核对完整路径 | [fix/r7-8340-native-server-path](https://github.com/qq01-hub/magpie/tree/fix/r7-8340-native-server-path) |
| [#8309](https://github.com/yetone/magpie/issues/8309#issuecomment-7279186165) | DSH 标题请求可为支持切换思考的阿里模型关闭思考 | [fix/r7-8309-dsh-title-off](https://github.com/qq01-hub/magpie/tree/fix/r7-8309-dsh-title-off) |
| [#8313](https://github.com/yetone/magpie/issues/8313#issuecomment-7279190430) | Pi 支持配置提示缓存键和会话亲和格式，重新同步时保留设置 | [fix/r7-8313-pi-compat](https://github.com/qq01-hub/magpie/tree/fix/r7-8313-pi-compat) |
| [#4796](https://github.com/yetone/magpie/issues/4796#issuecomment-7279782351) | 额度刷新测试改为核对新读数，Windows 同一时钟刻度内也能验证 | [fix/r7-4796-usage-read](https://github.com/qq01-hub/magpie/tree/fix/r7-4796-usage-read) |
| [#6810](https://github.com/yetone/magpie/issues/6810#issuecomment-7279787814) | 页面重新读取后保留会话缓存，即使两次操作落在同一时钟刻度 | [fix/r7-6810-page-cache](https://github.com/qq01-hub/magpie/tree/fix/r7-6810-page-cache) |
| [#8347](https://github.com/yetone/magpie/issues/8347#issuecomment-7279794543) | 路由页空闲测试只统计供应商图标重载，排除站点图标请求 | [fix/r7-8347-routing-icon-requests](https://github.com/qq01-hub/magpie/tree/fix/r7-8347-routing-icon-requests) |
| [#8325](https://github.com/yetone/magpie/issues/8325#issuecomment-7279800003) | RTK 升级后直接显示已校验的版本，避免额外查询超时后显示为空 | [fix/r7-8325-rtk-upgrade-timeout](https://github.com/qq01-hub/magpie/tree/fix/r7-8325-rtk-upgrade-timeout) |
| [#6228](https://github.com/yetone/magpie/issues/6228#issuecomment-7279805136) | Grok Build 会话可从 updates.jsonl 阅读、搜索和导出 Markdown | [fix/r7-6228-grok-transcript](https://github.com/qq01-hub/magpie/tree/fix/r7-6228-grok-transcript) |
| [#7433](https://github.com/yetone/magpie/issues/7433#issuecomment-7279830180) | Sessions 展示前几天留下的未完成任务，可回到原会话 | [fix/r7-7433-unfinished-tasks-carryover](https://github.com/qq01-hub/magpie/tree/fix/r7-7433-unfinished-tasks-carryover) |
| [#6059](https://github.com/yetone/magpie/issues/6059#issuecomment-7280477848) | Windows 更新测试使用有效的程序文件，能实际走到重启失败和回滚 | [fix/r7-6059-update-fixture](https://github.com/qq01-hub/magpie/tree/fix/r7-6059-update-fixture) |
| [#8348](https://github.com/yetone/magpie/issues/8348#issuecomment-7280482593) | 繁中路由页的登录测试会等供应商页面打开后再核对账号 | [fix/r7-8348-routing-provider-view-ready](https://github.com/qq01-hub/magpie/tree/fix/r7-8348-routing-provider-view-ready) |
| [#8329](https://github.com/yetone/magpie/issues/8329#issuecomment-7280487130) | Web 后台测试直接使用子进程监听的端口，避免误连其他服务 | [fix/r7-8329-web-memory-port](https://github.com/qq01-hub/magpie/tree/fix/r7-8329-web-memory-port) |
| [#8332](https://github.com/yetone/magpie/issues/8332#issuecomment-7280492552) | 只统计提示词大小时减少字符串解码和内存分配 | [fix/r7-8332-promptof-allocations](https://github.com/qq01-hub/magpie/tree/fix/r7-8332-promptof-allocations) |
| [#7175](https://github.com/yetone/magpie/issues/7175#issuecomment-7280568790) | 网关暂停时也能让屏幕保持常亮 | [fix/r7-7175-continuous-screen-on](https://github.com/qq01-hub/magpie/tree/fix/r7-7175-continuous-screen-on) |
| [#6177](https://github.com/yetone/magpie/issues/6177#issuecomment-7280574613) | 用 Hindsight 图标显示两种客户端请求 | [fix/r7-6177-hindsight-icon](https://github.com/qq01-hub/magpie/tree/fix/r7-6177-hindsight-icon) |
| [#8214](https://github.com/yetone/magpie/issues/8214#issuecomment-7280579927) | 脱敏统计显示成功还原和未能还原的占位符数量 | [fix/r7-8214-restore-counts-i18n](https://github.com/qq01-hub/magpie/tree/fix/r7-8214-restore-counts-i18n) |
| [#8360](https://github.com/yetone/magpie/issues/8360#issuecomment-7280862467) | 模型设置测试只读取提供给客户端的推理档位 | [fix/r7-8360-offered-levels](https://github.com/qq01-hub/magpie/tree/fix/r7-8360-offered-levels) |
| [#8353](https://github.com/yetone/magpie/issues/8353#issuecomment-7280869047) | 远端订阅卡片排除已取消勾选的本机账号 | [fix/r7-8353-cards-on](https://github.com/qq01-hub/magpie/tree/fix/r7-8353-cards-on) |
| [#8167](https://github.com/yetone/magpie/issues/8167#issuecomment-7280874306) | 记忆整理首次耗尽输出预算且没有正文时再试一次 | [fix/r7-8167-tidy-reasoning-budget](https://github.com/qq01-hub/magpie/tree/fix/r7-8167-tidy-reasoning-budget) |
| [#7579](https://github.com/yetone/magpie/issues/7579#issuecomment-7281149946) | Docker 镜像和多架构索引都标明源码仓库 | [fix/r7-7579-oci-source](https://github.com/qq01-hub/magpie/tree/fix/r7-7579-oci-source) |
| [#6110](https://github.com/yetone/magpie/issues/6110#issuecomment-7281156691) | 补充 Codex 始终通过 magpie 发模型请求的设置方法 | [fix/r7-6110-codex-login-docs](https://github.com/qq01-hub/magpie/tree/fix/r7-6110-codex-login-docs) |
| [#8250](https://github.com/yetone/magpie/issues/8250#issuecomment-7281162684) | 插件发现页的测试等网格绘制到当前滚动位置再检查卡片 | [fix/r7-8250-plugin-discover-scroll-ready](https://github.com/qq01-hub/magpie/tree/fix/r7-8250-plugin-discover-scroll-ready) |
| [#5597](https://github.com/yetone/magpie/issues/5597#issuecomment-7281777460) | 账号导入测试读完验证中标题才放行模拟响应 | [fix/r7-5597-import-check-gate](https://github.com/qq01-hub/magpie/tree/fix/r7-5597-import-check-gate) |
| [#5832](https://github.com/yetone/magpie/issues/5832#issuecomment-7281783987) | Claude 设置测试识别 WebKit 切页时取消的 lanes 请求 | [fix/r7-5832-webkit-lanes-error](https://github.com/qq01-hub/magpie/tree/fix/r7-5832-webkit-lanes-error) |
| [#8237](https://github.com/yetone/magpie/issues/8237#issuecomment-7281790705) | 模型标签测试直接等待已打开的 Agent 行 | [fix/r7-8237-model-tag-nav-readiness](https://github.com/qq01-hub/magpie/tree/fix/r7-8237-model-tag-nav-readiness) |
| [#6158](https://github.com/yetone/magpie/issues/6158#issuecomment-7281797158) | 上报的 Amp 用量使用产品名称和图标 | [fix/r7-6158-amp-usage-icon](https://github.com/qq01-hub/magpie/tree/fix/r7-6158-amp-usage-icon) |
| [#6444](https://github.com/yetone/magpie/issues/6444#issuecomment-7282434029) | 局域网配色测试从地址行读取标签和复制按钮 | [fix/r7-6444-lan-palette-row](https://github.com/qq01-hub/magpie/tree/fix/r7-6444-lan-palette-row) |
| [#7140](https://github.com/yetone/magpie/issues/7140#issuecomment-7282441930) | 插件列表刷新时保留发现页底部的文档链接 | [fix/r7-7140-plugin-footer-identity](https://github.com/qq01-hub/magpie/tree/fix/r7-7140-plugin-footer-identity) |
| [#8174](https://github.com/yetone/magpie/issues/8174#issuecomment-7282447424) | 按 WSL 发行版分别读取和恢复 Codex 的上下文设置 | [fix/r7-8174-codex-wsl-tuned](https://github.com/qq01-hub/magpie/tree/fix/r7-8174-codex-wsl-tuned) |
| [#8322](https://github.com/yetone/magpie/issues/8322#issuecomment-7282453937) | 自建媒体路由组保留仍提供对应 API 的模型 | [fix/r7-8322-media-group-select-none](https://github.com/qq01-hub/magpie/tree/fix/r7-8322-media-group-select-none) |
| [#6618](https://github.com/yetone/magpie/issues/6618#issuecomment-7283222322) | 放大插件发现页里的推荐、排行和卡片图标 | [fix/r7-6618-discover-logo-size](https://github.com/qq01-hub/magpie/tree/fix/r7-6618-discover-logo-size) |
| [#7417](https://github.com/yetone/magpie/issues/7417#issuecomment-7283228633) | 补上 Synthetic 供应商预设、OpenCode 导入和额度读取 | [fix/r7-7417-synthetic-provider](https://github.com/qq01-hub/magpie/tree/fix/r7-7417-synthetic-provider) |
| [#8169](https://github.com/yetone/magpie/issues/8169#issuecomment-7283234508) | 腾讯中国套餐按别名读取目录，全球版保留厂商列表 | [fix/r7-8169-tencent-catalog](https://github.com/qq01-hub/magpie/tree/fix/r7-8169-tencent-catalog) |
| [#8215](https://github.com/yetone/magpie/issues/8215#issuecomment-7283241469) | 内置脱敏开关关闭时仍可单独运行自定义规则 | [fix/r7-8215-custom-redaction-rules](https://github.com/qq01-hub/magpie/tree/fix/r7-8215-custom-redaction-rules) |
| [#8119](https://github.com/yetone/magpie/issues/8119#issuecomment-7283248047) | 在本机路由记录中标出仅用 HTTP 库名的调用进程 | [fix/r7-8119-regular-client-name](https://github.com/qq01-hub/magpie/tree/fix/r7-8119-regular-client-name) |
| [#7033](https://github.com/yetone/magpie/issues/7033#issuecomment-7283943574) | 记住上次页面的测试识别重载时取消的后台读取 | [fix/r7-7033-last-page](https://github.com/qq01-hub/magpie/tree/fix/r7-7033-last-page) |
| [#7145](https://github.com/yetone/magpie/issues/7145#issuecomment-7283950748) | 模型测试的密钥提示用例保留页面异常并识别已取消的后台读取 | [fix/r7-7145-test-models-key-hint](https://github.com/qq01-hub/magpie/tree/fix/r7-7145-test-models-key-hint) |
| [#7923](https://github.com/yetone/magpie/issues/7923#issuecomment-7284071683) | 账号切换测试识别 WebKit 切页时取消的后台读取 | [fix/r7-7923-accounts-switch-alone](https://github.com/qq01-hub/magpie/tree/fix/r7-7923-accounts-switch-alone) |
| [#7924](https://github.com/yetone/magpie/issues/7924#issuecomment-7284078920) | 供应商地址重新打开后识别 WebKit 取消的后台读取 | [fix/r7-7924-provider-base-as-typed](https://github.com/qq01-hub/magpie/tree/fix/r7-7924-provider-base-as-typed) |
| [#8239](https://github.com/yetone/magpie/issues/8239#issuecomment-7284086240) | 自定义负载阈值测试等保存完成后再核对选项 | [fix/r7-8239-model-load-save-readiness](https://github.com/qq01-hub/magpie/tree/fix/r7-8239-model-load-save-readiness) |
| [#7082](https://github.com/yetone/magpie/issues/7082#issuecomment-7284542649) | 移动打包会话后清除旧目录缓存 | [fix/r7-7082-codex-packed-delete](https://github.com/qq01-hub/magpie/tree/fix/r7-7082-codex-packed-delete) |
| [#8338](https://github.com/yetone/magpie/issues/8338#issuecomment-7284548044) | Google MCP 授权请求携带离线访问参数 | [fix/r7-8338-oauth-offline](https://github.com/qq01-hub/magpie/tree/fix/r7-8338-oauth-offline) |
| [#6120](https://github.com/yetone/magpie/issues/6120#issuecomment-7284553284) | 按量 Key 的消费上限支持人民币 | [fix/r7-6120-cny-spend-cap](https://github.com/qq01-hub/magpie/tree/fix/r7-6120-cny-spend-cap) |
| [#7006](https://github.com/yetone/magpie/issues/7006#issuecomment-7284560600) | Codex 断开后再退出时继续接管旧会话 | [fix/r7-7006-codex-quit-relay](https://github.com/qq01-hub/magpie/tree/fix/r7-7006-codex-quit-relay) |
| [#8208](https://github.com/yetone/magpie/issues/8208#issuecomment-7284567349) | 资源库的 13 个入口按资源、客户端包和工具分组 | [fix/r7-8208-library-taxonomy](https://github.com/qq01-hub/magpie/tree/fix/r7-8208-library-taxonomy) |
| [#4284](https://github.com/yetone/magpie/issues/4284#issuecomment-7284776207) | 路由页写清可用账号数、成功次数和失败重试 | [fix/r7-4284-zh-routing](https://github.com/qq01-hub/magpie/tree/fix/r7-4284-zh-routing) |
| [#5675](https://github.com/yetone/magpie/issues/5675#issuecomment-7284779022) | 资源库支持自定义指令块的首尾标记 | [fix/r7-5675-instruction-markers](https://github.com/qq01-hub/magpie/tree/fix/r7-5675-instruction-markers) |
| [#7568](https://github.com/yetone/magpie/issues/7568#issuecomment-7284781896) | MiniMax 和 WorkBuddy 图像请求支持返回 URL | [fix/r7-7568-draw-format-url](https://github.com/qq01-hub/magpie/tree/fix/r7-7568-draw-format-url) |
| [#5059](https://github.com/yetone/magpie/issues/5059#issuecomment-7285295181) | 用量折线按各模型自己的数值绘制 | [fix/r7-5059-line-series-values](https://github.com/qq01-hub/magpie/tree/fix/r7-5059-line-series-values) |
| [#7912](https://github.com/yetone/magpie/issues/7912#issuecomment-7285298266) | 额度测试等待实际读取完成 | [fix/r7-7912-cap-wait-state](https://github.com/qq01-hub/magpie/tree/fix/r7-7912-cap-wait-state) |
| [#8180](https://github.com/yetone/magpie/issues/8180#issuecomment-7285301562) | 从本地入口文件安装的插件在资源库显示自己的图标 | [fix/r7-8180-local-plugin-icon](https://github.com/qq01-hub/magpie/tree/fix/r7-8180-local-plugin-icon) |
| [#8333](https://github.com/yetone/magpie/issues/8333#issuecomment-7285305456) | 组顾问按成员预算 | [fix/r7-8333-advisor-budget](https://github.com/qq01-hub/magpie/tree/fix/r7-8333-advisor-budget) |

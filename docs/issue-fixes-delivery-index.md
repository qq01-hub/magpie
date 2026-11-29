# Magpie 修复索引

目前已经提交并回复 170 条，这一轮新增 20 条，剩下的还在继续做

[前 150 条的记录](https://github.com/qq01-hub/magpie/blob/fix/unanswered-issues-20261129-r4/docs/issue-fixes-delivery-index.md) · [这一轮的改动和验证](issue-fixes-20261129-r5.md)

| Issue 与回复 | 改了什么 | 我的分支 | 提交 |
| --- | --- | --- | --- |
| [#7834](https://github.com/yetone/magpie/issues/7834#issuecomment-7251132459) | Z-Image 改走达摩院原生绘图接口 | [fix/r5-7834-z-image-dashscope](https://github.com/qq01-hub/magpie/tree/fix/r5-7834-z-image-dashscope) | `1235f7ca9f61f6ea159853a48b45b7a699649e93` |
| [#7851](https://github.com/yetone/magpie/issues/7851#issuecomment-7251133442) | Cursor 项目可以单独分配和撤回 Hooks | [fix/r5-7851-cursor-project-hooks](https://github.com/qq01-hub/magpie/tree/fix/r5-7851-cursor-project-hooks) | `7aafbbd7f0bb092200dd17f630b10260e6d6bd03` |
| [#8114](https://github.com/yetone/magpie/issues/8114#issuecomment-7251134228) | 调优页跟随本机 Agent 检测结果出卡 | [fix/r5-8114-tuning-installed-agents](https://github.com/qq01-hub/magpie/tree/fix/r5-8114-tuning-installed-agents) | `6e35b3c151f82f67d64f0f01bf1d782b7927638e` |
| [#7312](https://github.com/yetone/magpie/issues/7312#issuecomment-7251162828) | Remote Magpie 可以单独选择 HTTP/1.1 | [fix/r5-7312-remote-http1](https://github.com/qq01-hub/magpie/tree/fix/r5-7312-remote-http1) | `5be7fd63276bfc56dd7e4ef3deafb34735b38881` |
| [#8143](https://github.com/yetone/magpie/issues/8143#issuecomment-7251163727) | 插件账号设置支持复制列表中的稳定 ID | [fix/r5-8143-plugin-account-selector](https://github.com/qq01-hub/magpie/tree/fix/r5-8143-plugin-account-selector) | `5c8a5d01aebb3c620598c7258df6c197ed9957bc` |
| [#7884](https://github.com/yetone/magpie/issues/7884#issuecomment-7254091855) | Qoder 和 Qoder CN 的 BYOK 接入 billion-context | [fix/r5-7884-qoder-bili](https://github.com/qq01-hub/magpie/tree/fix/r5-7884-qoder-bili) | `e8844dfae325803b83b9d0f143c83091c0054c28` |
| [#7861](https://github.com/yetone/magpie/issues/7861#issuecomment-7254092724) | 时段倍率按模型生效，明细与汇总使用同一计价规则 | [fix/r5-7861-model-rate-windows](https://github.com/qq01-hub/magpie/tree/fix/r5-7861-model-rate-windows) | `92762d511179c2e10358992c1107bda02e9c6d99` |
| [#8073](https://github.com/yetone/magpie/issues/8073#issuecomment-7254093410) | 供应商编辑器和 Gateway Key 可以查看、选择语音模型 | [fix/r5-8073-audio-model-visibility](https://github.com/qq01-hub/magpie/tree/fix/r5-8073-audio-model-visibility) | `a4d70f07dcac889d9560123a330a034b3c077f0a` |
| [#8178](https://github.com/yetone/magpie/issues/8178#issuecomment-7254094166) | 拒绝 Git 地址用户名位置的 token，避免写进配置 | [fix/r5-8178-git-source-credentials](https://github.com/qq01-hub/magpie/tree/fix/r5-8178-git-source-credentials) | `2a0751465d4dc8877791eb15d8b8c52537e3c742` |
| [#8175](https://github.com/yetone/magpie/issues/8175#issuecomment-7254094915) | 窄窗口的 Allowances 按钮换行后仍可见、可点 | [fix/r5-8175-allowances-header](https://github.com/qq01-hub/magpie/tree/fix/r5-8175-allowances-header) | `dfc441b9aa3964b7436c1d883b7bc6fc12da3c79` |
| [#8165](https://github.com/yetone/magpie/issues/8165#issuecomment-7255274965) | 隐藏账号时遮住全部 API key 的显示值 | [fix/r5-8165-key-masking](https://github.com/qq01-hub/magpie/tree/fix/r5-8165-key-masking) | `8162965bdcb456097f7cdc53e2b6ce0069d2f6a7` |
| [#8184](https://github.com/yetone/magpie/issues/8184#issuecomment-7255276052) | 供应商错误前缀保留一次，错误字段不丢 | [fix/r5-8184-provider-error-prefix](https://github.com/qq01-hub/magpie/tree/fix/r5-8184-provider-error-prefix) | `96f0b2cea03c0e72086d88a1d0f7723c46d7618c` |
| [#8181](https://github.com/yetone/magpie/issues/8181#issuecomment-7255277169) | 隔离 Windows 注册表发现及 Go 1.26 测试临时目录 | [fix/r5-8181-windows-app-sandbox](https://github.com/qq01-hub/magpie/tree/fix/r5-8181-windows-app-sandbox) | `323b5d5f903cce44741b87423a68f14c5b760a3a` |
| [#8186](https://github.com/yetone/magpie/issues/8186#issuecomment-7255278546) | Claude 迁移后的带日期别名仍走选定档位 | [fix/r5-8186-claude-tier-migration](https://github.com/qq01-hub/magpie/tree/fix/r5-8186-claude-tier-migration) | `ad49bc15d3a18353596352b3fd4edbfa3fc310a6` |
| [#8179](https://github.com/yetone/magpie/issues/8179#issuecomment-7255279706) | MCP 路由入口冲突时不再误选不可达服务器 | [fix/r5-8179-router-reachability](https://github.com/qq01-hub/magpie/tree/fix/r5-8179-router-reachability) | `6659745ec28a5de99a5ea8351b8e2ee14a4093b6` |
| [#8191](https://github.com/yetone/magpie/issues/8191#issuecomment-7256737429) | 子代理测试改点可见菜单，保留标签顺序和换行断言 | [fix/r5-8191-subagents-tabs](https://github.com/qq01-hub/magpie/tree/fix/r5-8191-subagents-tabs) | `6ea50f2983bd23d0e380a1e57a04c27a28b4c93c` |
| [#7591](https://github.com/yetone/magpie/issues/7591#issuecomment-7256739654) | Claude 插件测试正确编码 Windows JSON 路径 | [fix/r5-7591-native-claude-json](https://github.com/qq01-hub/magpie/tree/fix/r5-7591-native-claude-json) | `5588cae2583c825bff34f345894ba1ffb2e133d2` |
| [#7554](https://github.com/yetone/magpie/issues/7554#issuecomment-7256760347) | 模型列表路径少一次分配，继续跟随环境变化 | [fix/r5-7554-live-model-path](https://github.com/qq01-hub/magpie/tree/fix/r5-7554-live-model-path) | `ec22578b8f593343e426e2beb3457b6c8b13fa05` |
| [#7590](https://github.com/yetone/magpie/issues/7590#issuecomment-7256762304) | 隔离 Windows 遥测测试目录，补上全局开关验证 | [fix/r5-7590-telemetry-windows](https://github.com/qq01-hub/magpie/tree/fix/r5-7590-telemetry-windows) | `6974a7fe3522b9d88f1da259beae10fff1240579` |
| [#8149](https://github.com/yetone/magpie/issues/8149#issuecomment-7256765001) | 新增 Qianliu API 聊天预设，按 key 获取模型 | [fix/r5-8149-qianliu-preset](https://github.com/qq01-hub/magpie/tree/fix/r5-8149-qianliu-preset) | `dc63caedf025da5da0de8d003424807bc8a03f8b` |

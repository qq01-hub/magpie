# Magpie R11

已修复并回复 39 个 Issue（汇总 2026-12-03 18:00 后的 R11 修复，含 R12 暂停时转入的 3 项，另有 4 项排查或确认回复）

[R10 汇总](https://github.com/qq01-hub/magpie/blob/45a7e88de0ea8602ea1b6c6afa81a2844db3dc72/docs/issue-fixes-20261202-r10.md)

| 原帖回复 | 改动 | 提交 |
| --- | --- | --- |
| [#8837](https://github.com/yetone/magpie/issues/8837#issuecomment-7376504718) | 项目 worktree 标签超预算时回退到项目键保留记忆摘要 | [3d8a8d317](https://github.com/qq01-hub/magpie/commit/3d8a8d3176adf56eff209269ca29ca49af83b82f) |
| [#8833](https://github.com/yetone/magpie/issues/8833#issuecomment-7376657464) | 资源库标签间距计算推迟到下一动画帧，避免 WebKit ResizeObserver 循环报错 | [11816a087](https://github.com/qq01-hub/magpie/commit/11816a087fa1bbbba620cb850783c5d7d244c2bb) |
| [#8856](https://github.com/yetone/magpie/issues/8856#issuecomment-7384830784) | 窗口重新聚焦时刷新侧栏网关地址，及时同步外部变更的端口 | [36b70e5d7](https://github.com/qq01-hub/magpie/commit/36b70e5d7f6aaba9b4da83898caf1c618f8b62df) |
| [#8847](https://github.com/yetone/magpie/issues/8847#issuecomment-7386504606) | 同步配置遇到同仓库不同引用规格的 Git 插件时不再误卸载 | [cf85ab43f](https://github.com/qq01-hub/magpie/commit/cf85ab43fba5b0c79179629ec2c3b1395fe9a77c) |
| [#8803](https://github.com/yetone/magpie/issues/8803#issuecomment-7386525632) | 重置模型规格覆盖时优先匹配已保存的字面量供应商 ID，避免误清同名存活供应商 | [63404923f](https://github.com/qq01-hub/magpie/commit/63404923f33a2bc9c3a9a7430377aef181fa7401) |
| [#8805](https://github.com/yetone/magpie/issues/8805#issuecomment-7386526573) | Responses 工具检索摘要纳入 custom 自由格式工具 | [f34c093e2](https://github.com/qq01-hub/magpie/commit/f34c093e232329875834629ded7a8dd3a49c4110) |
| [#8810](https://github.com/yetone/magpie/issues/8810#issuecomment-7386527772) | 进程身份识别测试避开测试进程自身 PID，消除新命名空间下的 PID 碰撞 | [172893a88](https://github.com/qq01-hub/magpie/commit/172893a8851799f66b9e3be5d6a363b60b8135ca) |
| [#8858](https://github.com/yetone/magpie/issues/8858#issuecomment-7386528725) | model-newest-first 测试按显示名称顺序断言 Other 供应商模型 | [47ad4ca3d](https://github.com/qq01-hub/magpie/commit/47ad4ca3de16b003f937001f2d7deeec2e7be2e1) |
| [#8861](https://github.com/yetone/magpie/issues/8861#issuecomment-7388880163) | settings-groups 测试补齐 Alerts 分组中的 alertMore 高级折叠项 | [8846bd308](https://github.com/qq01-hub/magpie/commit/8846bd308461e6c37ec664c6823ed2497933531d) |
| [#8864](https://github.com/yetone/magpie/issues/8864#issuecomment-7389517705) | 发布台账记录续抓页码，落后超过四页后可跨批次继续补全版本说明 | [81eaf4ff8](https://github.com/qq01-hub/magpie/commit/81eaf4ff8f05dbc444196db734fdd7edfc089480) |
| [#8866](https://github.com/yetone/magpie/issues/8866#issuecomment-7391662569) | 标题栏测试按 stack 或 message 识别 WebKit 导航取消请求并改用 commit 等待 | [977f5ca67](https://github.com/qq01-hub/magpie/commit/977f5ca67c1d7586e8470d92b71dd5a5bfe96e27) |
| [#8871](https://github.com/yetone/magpie/issues/8871#issuecomment-7391663327) | 无远程地址的非 git 项目记忆键附带本机安装标识，防止跨机同步串味 | [5844c856e](https://github.com/qq01-hub/magpie/commit/5844c856ea74043061534dd4bf6b7ad0049eadc5) |
| [#8872](https://github.com/yetone/magpie/issues/8872#issuecomment-7391664139) | Antigravity 工具响应后的后台任务文本保持在 user 回合，避免 Vertex 报末尾为 model 回合 | [317031820](https://github.com/qq01-hub/magpie/commit/3170318204f1a6ac7308acb8469b667a288583a8) |
| [#8865](https://github.com/yetone/magpie/issues/8865#issuecomment-7391793266) | 容器 Web 模式下检测到可用 Agent 时保留 Agents 和 Sessions 页面入口 | [43bdd9307](https://github.com/qq01-hub/magpie/commit/43bdd9307ba6c65a2cbd79e6f3b3ad8667a16a28) |
| [#8843](https://github.com/yetone/magpie/issues/8843#issuecomment-7395566493) | phone-sub-menu 无 Agent 资源库测试预期标签数更新为 4 个 | [01d933b49](https://github.com/qq01-hub/magpie/commit/01d933b4930d88e0f757820b65be411a469d7dc1) |
| [#8854](https://github.com/yetone/magpie/issues/8854#issuecomment-7395589857) | plugin-open-link 测试等待插件详情页打开后再点击关闭按钮 | [1e0bdfcac](https://github.com/qq01-hub/magpie/commit/1e0bdfcac6c0f8b8b567fd1aaae1543f1edf6b71) |
| [#8879](https://github.com/yetone/magpie/issues/8879#issuecomment-7395599563) | MAGPIE_ADDR 绑定非回环地址时内置 MCP stdio 桥改用网关密钥鉴权 | [33b486de3](https://github.com/qq01-hub/magpie/commit/33b486de3279a06511b9e108344e792b9fe4adc2) |
| [#8799](https://github.com/yetone/magpie/issues/8799#issuecomment-7395600139) | 网关支持将 google-vertex 的 /v1/embeddings 请求转换为 Vertex :embedContent | [56655e8f9](https://github.com/qq01-hub/magpie/commit/56655e8f991dd2199787a48b8d3fd1718a09b89f) |
| [#8804](https://github.com/yetone/magpie/issues/8804#issuecomment-7395793282) | 资源库 MCP JSON 编辑器与环境变量粘贴保留字符串字面量内的逗号 | [cb5932a82](https://github.com/qq01-hub/magpie/commit/cb5932a822a8cd6b267eb36a00b485932f273240) |
| [#8883](https://github.com/yetone/magpie/issues/8883#issuecomment-7395793743) | 修复 560px 窄宽下资源库三行技能条目顶部裁切与按钮换行 | [9838fe7a6](https://github.com/qq01-hub/magpie/commit/9838fe7a67c3a9decae4047775112a160a25d821) |
| [#8880](https://github.com/yetone/magpie/issues/8880#issuecomment-7395885724) | 远端 Memory 桥接传递项目与 Agent 元数据，并按网关密钥隔离路径项目 | [ef72acc97](https://github.com/qq01-hub/magpie/commit/ef72acc97efa76459c6aa3336d20d634b8eddaa0) |
| [#8806](https://github.com/yetone/magpie/issues/8806#issuecomment-7396497599) | usageSum 合并折叠项的 rates 直方图，用量总览 Other 行恢复中位数速度统计 | [2e39113bd](https://github.com/qq01-hub/magpie/commit/2e39113bdd2e516d5ea369f61eff4beae14224c2) |
| [#8885](https://github.com/yetone/magpie/issues/8885#issuecomment-7396573286) | 路由组规则改按转发调用方 Agent 匹配，不再误用直连中继发送方 magpie | [1cb050fc5](https://github.com/qq01-hub/magpie/commit/1cb050fc5bcbe645bf73fdff5c0f621c6f2cc37a) |
| [#8869](https://github.com/yetone/magpie/issues/8869#issuecomment-7396746165) | OpenCode Go 决策连通性测试直接探测已列出的决策模型，跳过缺少 /models 的地址 | [6bd149bcb](https://github.com/qq01-hub/magpie/commit/6bd149bcbfc2d476b8c5dbb902332bc3e71f5470) |
| [#8888](https://github.com/yetone/magpie/issues/8888#issuecomment-7396809578) | Pi 插件卸载命令失败时仍先清理 settings.json 条目再返回原命令错误 | [ac19fc46d](https://github.com/qq01-hub/magpie/commit/ac19fc46d4213364b8af48d8dcd1b6aeb7458f40) |
| [#8807](https://github.com/yetone/magpie/issues/8807#issuecomment-7396808914) | CapUsed 将未知 Span 的额度窗口视为预算窗口，不再按短时限额拦截 | [7a56d60ac](https://github.com/qq01-hub/magpie/commit/7a56d60ac064bedecc9a68e7eecbd700fa7b80ff) |
| [#8881](https://github.com/yetone/magpie/issues/8881#issuecomment-7397091105) | 路由卡判断成员与分组就绪状态时排除组内已关闭成员 | [df858fcca](https://github.com/qq01-hub/magpie/commit/df858fcca02c04c91557366d373ea2460c873acd) |
| [#8889](https://github.com/yetone/magpie/issues/8889#issuecomment-7397091413) | 路由组对外宣告不再合并单个成员的远端回环链路，保留成员级防环过滤 | [c8bdd9c40](https://github.com/qq01-hub/magpie/commit/c8bdd9c403f2f0a430336be774f9533591ceec71) |
| [#8876](https://github.com/yetone/magpie/issues/8876#issuecomment-7397162072) | 切换用量时间范围时若已有额度缓存则立即重绘每日额度条 | [14f6f817a](https://github.com/qq01-hub/magpie/commit/14f6f817a8637c39578732c6a32c4c8dcca48d66) |
| [#8891](https://github.com/yetone/magpie/issues/8891#issuecomment-7397188533) | 启用仅切换登录的 Codex 模式时同步清理 magpie 写入的 openai_base_url | [bb76ca39d](https://github.com/qq01-hub/magpie/commit/bb76ca39d9ff97dbaaac4adbd45d214d9f220131) |
| [#8890](https://github.com/yetone/magpie/issues/8890#issuecomment-7397213675) | 用户触发的 RTK 与 WSL 目标操作改用长等待查询运行态，页面读取保留 2 秒短探测 | [4a8b3e2c4](https://github.com/qq01-hub/magpie/commit/4a8b3e2c43855030736948ed9e613a2853ad700a) |
| [#8901](https://github.com/yetone/magpie/issues/8901#issuecomment-7398653974) | model-test-as 测试改按模型测试菜单项断言，不再因芯片新增操作触发总数失败 | [8ac6614c7](https://github.com/qq01-hub/magpie/commit/8ac6614c724d27dfebb34797a5d8a155e301cf3c) |
| [#8898](https://github.com/yetone/magpie/issues/8898#issuecomment-7398654486) | artifact-room 改为调用 site/shares.js 的 page 渲染真实链接页，修复会话握手报错 | [a26b4a994](https://github.com/qq01-hub/magpie/commit/a26b4a9941b12024f7c0c8fd48a687bbce1c0e7d) |
| [#8900](https://github.com/yetone/magpie/issues/8900#issuecomment-7398654916) | decide-endpoint-label 测试改用 recordNavigationErrors，忽略 WebKit 取消的后台读取 | [10d2a876a](https://github.com/qq01-hub/magpie/commit/10d2a876a70bcd9b4d2bde29d19c1fe401650b1b) |
| [#8739](https://github.com/yetone/magpie/issues/8739#issuecomment-7398655436) | name-suffix-no-names 忽略 WebKit 取消的后台读取并精准定位 relay 供应商行 | [b204aee35](https://github.com/qq01-hub/magpie/commit/b204aee35c4a2d81305cc39d04e73c517fec4eff) |
| [#8894](https://github.com/yetone/magpie/issues/8894#issuecomment-7398655939) | SaveGroup 保留已保存路由组既有被关闭分类器，避免无关改动无法保存 | [d5ee2bafd](https://github.com/qq01-hub/magpie/commit/d5ee2bafd0de4d2f1fd60eac47d9507a454df4c4) |
| [#8783](https://github.com/yetone/magpie/issues/8783#issuecomment-7403066009) | 插件安装或更新期间暂缓处理本进程引起的 Bun 依赖文件变化，避免全量刷新和重复重启 | [b31f2fe2b](https://github.com/qq01-hub/magpie/commit/b31f2fe2b65e6696e7f86b145c8ea2ac1d133b54) |
| [#8787](https://github.com/yetone/magpie/issues/8787#issuecomment-7403067352) | 资源库支持导入带顶层描述的 Claude Code Hook，同步和重命名时保留原条目 | [61e7455dd](https://github.com/qq01-hub/magpie/commit/61e7455dddcc8c334a259dde31beb455d1f13917) |
| [#8903](https://github.com/yetone/magpie/issues/8903#issuecomment-7403068750) | 路由页按远程路由组声明的供应商显示额度条，旧版未声明的额度保持未知 | [e0cc780da](https://github.com/qq01-hub/magpie/commit/e0cc780da39dd7b5379b91cca7779bd8ed4e705b) |

## 排查与确认回复

| 原帖回复 | 说明 |
| --- | --- |
| [#8836](https://github.com/yetone/magpie/issues/8836#issuecomment-7375621294) | 说明技能阅读器与规则编辑器已有路径链接，请补充版本、系统、Agent 与缺失条目路径 |
| [#8834](https://github.com/yetone/magpie/issues/8834#issuecomment-7375790049) | 定位 ZCode 容器内轮询登录路径，请补充插件版本、`/api/signin/<id>` 状态字段与 Docker 错误日志 |
| [#8827](https://github.com/yetone/magpie/issues/8827#issuecomment-7375791173) | 核对托盘 WebView2 隐藏与轻量模式行为，给出 `magpie serve` A/B 对比步骤与下次复现采集清单 |
| [#8886](https://github.com/yetone/magpie/issues/8886#issuecomment-7395794322) | 确认上游主线 `4824111c3` 已修复进程分配计数基准问题，无需额外补丁 |

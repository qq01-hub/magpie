# Magpie · R7 修复小记

R7 已收尾，共处理 91 个 Issue，其中 76 个已在原帖回复，最后 15 个只将修复合入 R7，前七轮累计回复 276 个

[R6 小记](https://github.com/qq01-hub/magpie/blob/5fe44cbd8b1a915c265b4332d99b30b1c1eca41f/docs/issue-fixes-20261130-r6.md) · [修复分支和累计索引](issue-fixes-delivery-index.md)

## 收尾合入的 15 项

| Issue | 修复 | R7 提交 |
| --- | --- | --- |
| [#3361](https://github.com/yetone/magpie/issues/3361) | 用量图按品牌配色，排名变化时颜色保持一致 | [4a2e057717](https://github.com/qq01-hub/magpie/commit/4a2e05771744216d40ba236b26f47eeec9219674) |
| [#4122](https://github.com/yetone/magpie/issues/4122) | 安装 Agent 时使用本机已有的 Node.js 包管理器 | [352df81241](https://github.com/qq01-hub/magpie/commit/352df81241aa45b3e41dae5de0ada4952c18f87f) |
| [#6635](https://github.com/yetone/magpie/issues/6635) | 模型提示显示低于 1M 的实际上下文长度 | [e870ef1d52](https://github.com/qq01-hub/magpie/commit/e870ef1d52d77b9d269ba256e20832934b94342e) |
| [#6763](https://github.com/yetone/magpie/issues/6763) | RTK 自更新识别并保留 Scoop 管理的安装 | [dddeab6d88](https://github.com/qq01-hub/magpie/commit/dddeab6d88d8b76b93253d0ae974195fb7c3b4bf) |
| [#7337](https://github.com/yetone/magpie/issues/7337) | 手动路由卡显示失效成员和原因 | [d060d7db83](https://github.com/qq01-hub/magpie/commit/d060d7db83d0d8e56a2bc32532ad22fd3e939e26) |
| [#8205](https://github.com/yetone/magpie/issues/8205) | 供应商密钥框支持显式显示和隐藏，Firefox 实机验收待做 | [63e6fac2df](https://github.com/qq01-hub/magpie/commit/63e6fac2df4b3a31c91219b7375f5858a2b6f58d) |
| [#8308](https://github.com/yetone/magpie/issues/8308) | 每个 Key 可单独设置月度重置时间和时区，兼容人民币上限 | [13130b39b7](https://github.com/qq01-hub/magpie/commit/13130b39b7eaf9e14a007a2e5b12278229ab44b9) |
| [#8321](https://github.com/yetone/magpie/issues/8321) | 按日压缩脱敏记录，归档与追加共用文件锁 | [de9ce4f933](https://github.com/qq01-hub/magpie/commit/de9ce4f933733413b04f5795c2d2c94dcb5c73c7) |
| [#8323](https://github.com/yetone/magpie/issues/8323) | 原生路由遵守模型选择，保留 Ark 媒体路径 | [fe8d62d947](https://github.com/qq01-hub/magpie/commit/fe8d62d9471cbf9409a0aa846a10a019d14a036a) |
| [#8352](https://github.com/yetone/magpie/issues/8352) | 远端卡片缺少 outlasts 时跳过称量，显式零值仍有效 | [6ea72c7ce6](https://github.com/qq01-hub/magpie/commit/6ea72c7ce621466e5898056691134cc4499cd6d8) |
| [#8364](https://github.com/yetone/magpie/issues/8364) | JetBrains Copilot 同步模型的思考能力和推理档位 | [46e61832ff](https://github.com/qq01-hub/magpie/commit/46e61832ff19a4f51ec2ba7e1f13c8be8f5ac99d) |
| [#8366](https://github.com/yetone/magpie/issues/8366) | Zoo Code 同步模型推理档位，保留导入配置中的有效选择 | [cd1a4c8f27](https://github.com/qq01-hub/magpie/commit/cd1a4c8f27897b57e317546cdb12bc6f48642c89) |
| [#8367](https://github.com/yetone/magpie/issues/8367) | Craft Agents 按模型声明是否支持思考 | [da2129be18](https://github.com/qq01-hub/magpie/commit/da2129be18c10aed8011d048ee9e511356429140) |
| [#8370](https://github.com/yetone/magpie/issues/8370) | 单独统计 DS Bot 桌面应用的请求与用量 | [19d59f5b96](https://github.com/qq01-hub/magpie/commit/19d59f5b9629480c335b5a52b3a7ec6a7b8a2827) |
| [#8377](https://github.com/yetone/magpie/issues/8377) | Vercel 预设支持用 Jev 和 Drex 处理 Decisions 请求 | [33645799c2](https://github.com/qq01-hub/magpie/commit/33645799c271f9a29d4e6ae9dc91908f44021e41) |

## 已回复的 76 项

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
- 额度刷新测试改为核对新读数，Windows 同一时钟刻度内也能验证 [#4796](https://github.com/yetone/magpie/issues/4796#issuecomment-7279782351)
- 页面重新读取后保留会话缓存，即使两次操作落在同一时钟刻度 [#6810](https://github.com/yetone/magpie/issues/6810#issuecomment-7279787814)
- 路由页空闲测试只统计供应商图标重载，排除站点图标请求 [#8347](https://github.com/yetone/magpie/issues/8347#issuecomment-7279794543)
- RTK 升级后直接显示已校验的版本，避免额外查询超时后显示为空 [#8325](https://github.com/yetone/magpie/issues/8325#issuecomment-7279800003)
- Grok Build 会话可从 updates.jsonl 阅读、搜索和导出 Markdown [#6228](https://github.com/yetone/magpie/issues/6228#issuecomment-7279805136)
- Sessions 展示前几天留下的未完成任务，可回到原会话 [#7433](https://github.com/yetone/magpie/issues/7433#issuecomment-7279830180)
- Windows 更新测试使用有效的程序文件，能实际走到重启失败和回滚 [#6059](https://github.com/yetone/magpie/issues/6059#issuecomment-7280477848)
- 繁中路由页的登录测试会等供应商页面打开后再核对账号 [#8348](https://github.com/yetone/magpie/issues/8348#issuecomment-7280482593)
- Web 后台测试直接使用子进程监听的端口，避免误连其他服务 [#8329](https://github.com/yetone/magpie/issues/8329#issuecomment-7280487130)
- 只统计提示词大小时减少字符串解码和内存分配 [#8332](https://github.com/yetone/magpie/issues/8332#issuecomment-7280492552)
- 网关暂停时也能让屏幕保持常亮 [#7175](https://github.com/yetone/magpie/issues/7175#issuecomment-7280568790)
- 用 Hindsight 图标显示两种客户端请求 [#6177](https://github.com/yetone/magpie/issues/6177#issuecomment-7280574613)
- 脱敏统计显示成功还原和未能还原的占位符数量 [#8214](https://github.com/yetone/magpie/issues/8214#issuecomment-7280579927)
- 模型设置测试只读取提供给客户端的推理档位 [#8360](https://github.com/yetone/magpie/issues/8360#issuecomment-7280862467)
- 远端订阅卡片排除已取消勾选的本机账号 [#8353](https://github.com/yetone/magpie/issues/8353#issuecomment-7280869047)
- 记忆整理首次耗尽输出预算且没有正文时再试一次 [#8167](https://github.com/yetone/magpie/issues/8167#issuecomment-7280874306)
- Docker 镜像和多架构索引都标明源码仓库 [#7579](https://github.com/yetone/magpie/issues/7579#issuecomment-7281149946)
- 补充 Codex 始终通过 magpie 发模型请求的设置方法 [#6110](https://github.com/yetone/magpie/issues/6110#issuecomment-7281156691)
- 插件发现页的测试等网格绘制到当前滚动位置再检查卡片 [#8250](https://github.com/yetone/magpie/issues/8250#issuecomment-7281162684)
- 账号导入测试读完验证中标题才放行模拟响应 [#5597](https://github.com/yetone/magpie/issues/5597#issuecomment-7281777460)
- Claude 设置测试识别 WebKit 切页时取消的 lanes 请求 [#5832](https://github.com/yetone/magpie/issues/5832#issuecomment-7281783987)
- 模型标签测试直接等待已打开的 Agent 行 [#8237](https://github.com/yetone/magpie/issues/8237#issuecomment-7281790705)
- 上报的 Amp 用量使用产品名称和图标 [#6158](https://github.com/yetone/magpie/issues/6158#issuecomment-7281797158)
- 局域网配色测试从地址行读取标签和复制按钮 [#6444](https://github.com/yetone/magpie/issues/6444#issuecomment-7282434029)
- 插件列表刷新时保留发现页底部的文档链接 [#7140](https://github.com/yetone/magpie/issues/7140#issuecomment-7282441930)
- 按 WSL 发行版分别读取和恢复 Codex 的上下文设置 [#8174](https://github.com/yetone/magpie/issues/8174#issuecomment-7282447424)
- 自建媒体路由组保留仍提供对应 API 的模型 [#8322](https://github.com/yetone/magpie/issues/8322#issuecomment-7282453937)
- 放大插件发现页里的推荐、排行和卡片图标 [#6618](https://github.com/yetone/magpie/issues/6618#issuecomment-7283222322)
- 补上 Synthetic 供应商预设、OpenCode 导入和额度读取 [#7417](https://github.com/yetone/magpie/issues/7417#issuecomment-7283228633)
- 腾讯中国套餐按别名读取目录，全球版保留厂商列表 [#8169](https://github.com/yetone/magpie/issues/8169#issuecomment-7283234508)
- 内置脱敏开关关闭时仍可单独运行自定义规则 [#8215](https://github.com/yetone/magpie/issues/8215#issuecomment-7283241469)
- 在本机路由记录中标出仅用 HTTP 库名的调用进程 [#8119](https://github.com/yetone/magpie/issues/8119#issuecomment-7283248047)
- 记住上次页面的测试识别重载时取消的后台读取 [#7033](https://github.com/yetone/magpie/issues/7033#issuecomment-7283943574)
- 模型测试的密钥提示用例保留页面异常并识别已取消的后台读取 [#7145](https://github.com/yetone/magpie/issues/7145#issuecomment-7283950748)
- 账号切换测试识别 WebKit 切页时取消的后台读取 [#7923](https://github.com/yetone/magpie/issues/7923#issuecomment-7284071683)
- 供应商地址重新打开后识别 WebKit 取消的后台读取 [#7924](https://github.com/yetone/magpie/issues/7924#issuecomment-7284078920)
- 自定义负载阈值测试等保存完成后再核对选项 [#8239](https://github.com/yetone/magpie/issues/8239#issuecomment-7284086240)
- 移动打包会话后清除旧目录缓存 [#7082](https://github.com/yetone/magpie/issues/7082#issuecomment-7284542649)
- Google MCP 授权请求携带离线访问参数 [#8338](https://github.com/yetone/magpie/issues/8338#issuecomment-7284548044)
- 按量 Key 的消费上限支持人民币 [#6120](https://github.com/yetone/magpie/issues/6120#issuecomment-7284553284)
- Codex 断开后再退出时继续接管旧会话 [#7006](https://github.com/yetone/magpie/issues/7006#issuecomment-7284560600)
- 资源库的 13 个入口按资源、客户端包和工具分组 [#8208](https://github.com/yetone/magpie/issues/8208#issuecomment-7284567349)
- 路由页写清可用账号数、成功次数和失败重试 [#4284](https://github.com/yetone/magpie/issues/4284#issuecomment-7284776207)
- 资源库支持自定义指令块的首尾标记 [#5675](https://github.com/yetone/magpie/issues/5675#issuecomment-7284779022)
- MiniMax 和 WorkBuddy 图像请求支持返回 URL [#7568](https://github.com/yetone/magpie/issues/7568#issuecomment-7284781896)
- 用量折线按各模型自己的数值绘制 [#5059](https://github.com/yetone/magpie/issues/5059#issuecomment-7285295181)
- 额度测试等待实际读取完成 [#7912](https://github.com/yetone/magpie/issues/7912#issuecomment-7285298266)
- 从本地入口文件安装的插件在资源库显示自己的图标 [#8180](https://github.com/yetone/magpie/issues/8180#issuecomment-7285301562)
- 组顾问按成员预算 [#8333](https://github.com/yetone/magpie/issues/8333#issuecomment-7285305456)

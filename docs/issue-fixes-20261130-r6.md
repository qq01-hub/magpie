# Magpie · R6 修复小记

这轮回了 25 个 Issue，前后共 200 个，每条末尾是原帖回复，代码分支都在[交付索引](issue-fixes-delivery-index.md)里

### 路由和用量

- 两份免费额度在同一小时到期时，先用剩余份额较大的账号 [#8242](https://github.com/yetone/magpie/issues/8242#issuecomment-7269831108)
- 模板能选中刚上线、还没有单独报价的 GLM-5.4 [#8262](https://github.com/yetone/magpie/issues/8262#issuecomment-7270645316)
- 路由组可以跟随指定供应商的最新型号，密钥的模型限制照常生效 [#8288](https://github.com/yetone/magpie/issues/8288#issuecomment-7272450822)
- 点路由页的组名或供应商名，就能打开对应设置 [#8284](https://github.com/yetone/magpie/issues/8284#issuecomment-7270648426)
- `Usage only` 供应商的 embedding 和 rerank 模型可以用全名调用 [#8301](https://github.com/yetone/magpie/issues/8301#issuecomment-7272449135)
- 路由和用量页会显示完整的 `VelaShell Copilot` 名称 [#8243](https://github.com/yetone/magpie/issues/8243#issuecomment-7269834735)
- WorkBuddy 和 CodeBuddy 的模型配置被等长改写后，后续会话用量也能记到正确的模型 [#8273](https://github.com/yetone/magpie/issues/8273#issuecomment-7269836178)
- WorkBuddy 国内版按工作日的两个高峰时段估算 DeepSeek Flash 的双倍费用 [#8317](https://github.com/yetone/magpie/issues/8317#issuecomment-7275971396)
- CLI 会把 `$0.000055` 显示为 `≈<$0.001`，CSV 保留原值 [#8211](https://github.com/yetone/magpie/issues/8211#issuecomment-7275973535)

### 日常使用

- CLI 和桌面端同时编辑指令时，保存旧草稿会提示冲突，两边的内容都能保住 [#8259](https://github.com/yetone/magpie/issues/8259#issuecomment-7270643769)
- 打开长会话先看得到开头和最新回复，中间的消息可以按需展开 [#8264](https://github.com/yetone/magpie/issues/8264#issuecomment-7270646837)
- 修了 Windows 上 Claude 配置文件只有空格时的启动崩溃 [#8299](https://github.com/yetone/magpie/issues/8299#issuecomment-7271362411)
- 桌面端可以导入 Pi Bot 配置，并在导入前检查链接 [#8201](https://github.com/yetone/magpie/issues/8201#issuecomment-7272658314)
- 窄屏德语界面的状态提示不会再挡住「复制配置」按钮 [#8294](https://github.com/yetone/magpie/issues/8294#issuecomment-7275975538)
- `magpie update check --channel every` 可以临时查其他频道，保留原来的更新设置 [#8210](https://github.com/yetone/magpie/issues/8210#issuecomment-7269837576)
- `magpie group --help` 补上了裸模型 ID 如何匹配同名路由组的说明 [#7362](https://github.com/yetone/magpie/issues/7362#issuecomment-7274074098)

### 隐私和性能

- 隐私缓存只追加有变化的条目，两个进程轮流保存也能读回各自的记录 [#7148](https://github.com/yetone/magpie/issues/7148#issuecomment-7275977496)
- 长会话脱敏按需准备分块，7,000 段输入的用例从预建 62 块减到 1 块 [#7324](https://github.com/yetone/magpie/issues/7324#issuecomment-7274076193)
- 请求里明确声明的中文姓名，在同一请求较早的消息里也会被遮盖 [#7169](https://github.com/yetone/magpie/issues/7169#issuecomment-7274078258)
- 补上了两类此前漏掉的凭据，Google OAuth 令牌和 AWS SSO 令牌 [#8217](https://github.com/yetone/magpie/issues/8217#issuecomment-7274072039)

### 测试

- 窄屏隐私测试从可见菜单打开设置，覆盖五种语言 [#8244](https://github.com/yetone/magpie/issues/8244#issuecomment-7269833045)
- Library 布局测试等入场动画结束再测量，仍能捕捉 2 像素的真实偏移 [#8304](https://github.com/yetone/magpie/issues/8304#issuecomment-7274069972)
- 后台会话采集测试会等到轮询完成，启动慢也能跑过 [#8279](https://github.com/yetone/magpie/issues/8279#issuecomment-7272447333)
- 桥接测试使用自己的 Claude 替身，同目录的其他命令仍然可用 [#8274](https://github.com/yetone/magpie/issues/8274#issuecomment-7272445746)
- 两个 npm 版本测试现在只访问本地服务，配置了代理也不会连到公网 [#8315](https://github.com/yetone/magpie/issues/8315#issuecomment-7275969145)

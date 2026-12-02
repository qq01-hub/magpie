# Magpie R9

已修复并回复 103/200 个 Issue

[R8 汇总](https://github.com/qq01-hub/magpie/blob/8f63de4473032ba8c468e7260da1f0996e5ed320/docs/issue-fixes-20261201-r8.md)

| 原帖回复 | 改动 | 提交 |
| --- | --- | --- |
| [#8445](https://github.com/yetone/magpie/issues/8445#issuecomment-7316826762) | 记忆的单条和批量确认按钮改为「确认使用」 | [4798dc4c1](https://github.com/qq01-hub/magpie/commit/4798dc4c1f88cf1dcd4c78ceb349e43d4ebe6b18) |
| [#8483](https://github.com/yetone/magpie/issues/8483#issuecomment-7316989956) | 插件等待下次签到时显示其提示，保留手动签到按钮 | [1014c2215](https://github.com/qq01-hub/magpie/commit/1014c2215e9fd77a34418d7eae380f3289997510) |
| [#8433](https://github.com/yetone/magpie/issues/8433#issuecomment-7317346960) | 模型列表带上订阅倍率、折前倍率和免费标记 | [a4b571c2e](https://github.com/qq01-hub/magpie/commit/a4b571c2ee4b1e493a5b6343c1edfe11149cba00) |
| [#8510](https://github.com/yetone/magpie/issues/8510#issuecomment-7317394329) | 脚本加载检查识别静态模块依赖及相对页面的导入 | [f0fbd2533](https://github.com/qq01-hub/magpie/commit/f0fbd253355fb6d9e93b1879cebf299b426192ae) |
| [#8477](https://github.com/yetone/magpie/issues/8477#issuecomment-7317420978) | WebSocket 测试的完成信号只关闭一次 | [b17cc5a06](https://github.com/qq01-hub/magpie/commit/b17cc5a06603f5e81042725f35d8570ade162f66) |
| [#8495](https://github.com/yetone/magpie/issues/8495#issuecomment-7317902376) | Dim 测试删除 SQLite 文件前归还缓存的读取句柄 | [b29dd614f](https://github.com/qq01-hub/magpie/commit/b29dd614f84584ec3b6c06e756796bc981c8bba8) |
| [#8502](https://github.com/yetone/magpie/issues/8502#issuecomment-7318126730) | 远端资源库超时后逐步延长自动重试间隔 | [31887dd58](https://github.com/qq01-hub/magpie/commit/31887dd5864527a7919882d5b1a7dfb65cebd19a) |
| [#8485](https://github.com/yetone/magpie/issues/8485#issuecomment-7318276927) | 文件缓存测试固定时钟，保留同一文件连续重写断言 | [bf3f2656f](https://github.com/qq01-hub/magpie/commit/bf3f2656ffe49e63adde002d98321c2f2fffaa64) |
| [#8488](https://github.com/yetone/magpie/issues/8488#issuecomment-7318287435) | 接入 Ollama 网页搜索，在 CLI 帮助及供应商列表中列出 | [a9ce07d77](https://github.com/qq01-hub/magpie/commit/a9ce07d7764ab23ce1d369f49743f039612982da) |
| [#8467](https://github.com/yetone/magpie/issues/8467#issuecomment-7318299380) | 下载测试分别验证总超时与停滞超时 | [f689f051e](https://github.com/qq01-hub/magpie/commit/f689f051e83ef3709051f722fd8a956746667cdf) |
| [#8506](https://github.com/yetone/magpie/issues/8506#issuecomment-7318747687) | 官方 Kimi 和 Moonshot 主机回放工具轮的推理内容 | [b27aee457](https://github.com/qq01-hub/magpie/commit/b27aee457e28ded585e7debe4d2deeac0f084b7d) |
| [#8456](https://github.com/yetone/magpie/issues/8456#issuecomment-7318758303) | 中转返回不识别模型时切换到路由组下一成员 | [f50bc14c1](https://github.com/qq01-hub/magpie/commit/f50bc14c11eab4b9716c9e43bd9cc85f2533f3d1) |
| [#8492](https://github.com/yetone/magpie/issues/8492#issuecomment-7318768643) | 等待路由的请求在解析后补上模型名 | [47b4bb257](https://github.com/qq01-hub/magpie/commit/47b4bb2576ef79f3d882d09a30ec4e50a03afdfa) |
| [#8496](https://github.com/yetone/magpie/issues/8496#issuecomment-7318853445) | 保存调用记录的测试按平台检查文件权限 | [54d815487](https://github.com/qq01-hub/magpie/commit/54d8154879b822204701a2bf40bb08dc8cd9be6c) |
| [#8516](https://github.com/yetone/magpie/issues/8516#issuecomment-7319071357) | 预览图片仅在实际渲染脚本与缓存版本一致时写入 | [04ba5a13d](https://github.com/qq01-hub/magpie/commit/04ba5a13d642d5f3bd739408fcc9dafd5fa3f1ac) |
| [#8417](https://github.com/yetone/magpie/issues/8417#issuecomment-7319080829) | 终端测试按截止时的结果判断是否需要重试 | [8d991901b](https://github.com/qq01-hub/magpie/commit/8d991901b077d76d80c6362b81b8f0d03ef92154) |
| [#8470](https://github.com/yetone/magpie/issues/8470#issuecomment-7319392178) | 固定供应商缓存测试的时钟，覆盖同大小、同修改时间的外部写入 | [675b55b86](https://github.com/qq01-hub/magpie/commit/675b55b86d221f2a57b071aa4069c0b3bc559943) |
| [#8475](https://github.com/yetone/magpie/issues/8475#issuecomment-7319405576) | 插件临时回退模型列表后，五分钟再查询一次 | [f40cdf31f](https://github.com/qq01-hub/magpie/commit/f40cdf31ffdbeaf875d1590dd38a2c5e8c69fd4b) |
| [#8451](https://github.com/yetone/magpie/issues/8451#issuecomment-7319541354) | WebKit 重载 Reasonix 设置页时识别两项中断的读取 | [3432fc946](https://github.com/qq01-hub/magpie/commit/3432fc9469ec1973cc08d27e238ed5cee0c77b91) |
| [#8437](https://github.com/yetone/magpie/issues/8437#issuecomment-7319549730) | 面板排列测试等待对应保存请求完成 | [244c8edad](https://github.com/qq01-hub/magpie/commit/244c8edadf04e6d77190a6c36175ae81c47d9d0a) |
| [#8487](https://github.com/yetone/magpie/issues/8487#issuecomment-7319559238) | 技能页在关闭自动更新或列表为空时也能找到开关 | [eacaec9fb](https://github.com/qq01-hub/magpie/commit/eacaec9fb8958adb5c8b814e3d1914298c400f3e) |
| [#8443](https://github.com/yetone/magpie/issues/8443#issuecomment-7319619377) | Artifacts 列表保留使用教程，可复制图表示例 | [938be26e4](https://github.com/qq01-hub/magpie/commit/938be26e4b696fe7b379a5b5e159d737801a6176) |
| [#8426](https://github.com/yetone/magpie/issues/8426#issuecomment-7319694660) | 勾选或取消仓库中的技能时保留滚动位置 | [8d448259d](https://github.com/qq01-hub/magpie/commit/8d448259de9e13d45fb13fd0dac6b2dbcd79e909) |
| [#8464](https://github.com/yetone/magpie/issues/8464#issuecomment-7319703348) | 小米 MiMo 显示可用余额和三个区域的 Token Plan 额度 | [4c03983d8](https://github.com/qq01-hub/magpie/commit/4c03983d8e6ebc8be37fe2984ecafe947fe3d2dd) |
| [#8518](https://github.com/yetone/magpie/issues/8518#issuecomment-7319956537) | Codex 桌面目录采用 Agent 设置的原生模型窗口 | [ecd2201e5](https://github.com/qq01-hub/magpie/commit/ecd2201e529c289b7663df66bc298fef4cf41987) |
| [#8436](https://github.com/yetone/magpie/issues/8436#issuecomment-7319965425) | 套餐名称测试等待全部账号汇总条绘制 | [fd2734452](https://github.com/qq01-hub/magpie/commit/fd2734452ee3a14fff667baef75290acfdd8ff07) |
| [#8452](https://github.com/yetone/magpie/issues/8452#issuecomment-7320245245) | 路由详情测试等待所选请求的解释绘制 | [7de8d062f](https://github.com/qq01-hub/magpie/commit/7de8d062ff89609edf78181b6e9f711cf8ba5839) |
| [#8406](https://github.com/yetone/magpie/issues/8406#issuecomment-7320379296) | Windows 测试使用原生工作区路径，仅跳过套接字文件交接 | [49ffc1c46](https://github.com/qq01-hub/magpie/commit/49ffc1c462440d0c0782fc1e4fa1c3230c61d6d5) |
| [#8471](https://github.com/yetone/magpie/issues/8471#issuecomment-7320387106) | 托盘重启测试使用虚拟时钟检查等待上下界 | [04d3327e3](https://github.com/qq01-hub/magpie/commit/04d3327e3b811a04633b9459320e42e453b267f8) |
| [#8504](https://github.com/yetone/magpie/issues/8504#issuecomment-7320500619) | omp 配置采用模型及路由组的图片上限，并跟随运行时更新 | [744cac62e](https://github.com/qq01-hub/magpie/commit/744cac62edff5138272d66938071535857969f51) |
| [#8480](https://github.com/yetone/magpie/issues/8480#issuecomment-7320565347) | 会话搜索测试直接打开会话页，保留输入法和防抖检查 | [120e52e00](https://github.com/qq01-hub/magpie/commit/120e52e00a4608136c0e756f51c90f25594ca1ac) |
| [#8479](https://github.com/yetone/magpie/issues/8479#issuecomment-7320572768) | 会话迁移测试从会话页进入预览和确认流程 | [f78af8b1c](https://github.com/qq01-hub/magpie/commit/f78af8b1c16ba2fba1e1836d682ed9a76ccc2d9e) |
| [#8493](https://github.com/yetone/magpie/issues/8493#issuecomment-7320692629) | 上传读完后再计时，稳定网关 504 测试 | [6fb95ec2b](https://github.com/qq01-hub/magpie/commit/6fb95ec2b15bebbefa5ca90f241fb99b76f6e87a) |
| [#8403](https://github.com/yetone/magpie/issues/8403#issuecomment-7320789653) | 用量图默认用蓝色和琥珀色区分前两个额度窗口 | [cb489a817](https://github.com/qq01-hub/magpie/commit/cb489a817371ac162abebd5f7c55926c3f731bb9) |
| [#8465](https://github.com/yetone/magpie/issues/8465#issuecomment-7320814336) | 给 Infinitary 的请求显示应用名称和图标 | [ada668d92](https://github.com/qq01-hub/magpie/commit/ada668d9205418e2bc627aac59fe788fa517e896) |
| [#8473](https://github.com/yetone/magpie/issues/8473#issuecomment-7320852655) | 插件容量测试先等宿主就绪，再验证名额和释放 | [421cbadf4](https://github.com/qq01-hub/magpie/commit/421cbadf43fc3f6ea0993bbd5ea24e24915fb9a8) |
| [#8478](https://github.com/yetone/magpie/issues/8478#issuecomment-7320996318) | 隐私页测试等会话权限列表返回后再检查标题和开关 | [e27e062e0](https://github.com/qq01-hub/magpie/commit/e27e062e0eb4c79f85e2bb94640c80f3c0192d4c) |
| [#8346](https://github.com/yetone/magpie/issues/8346#issuecomment-7321456423) | 缩短德语额度倒计时，保持账户状态单行显示 | [31449bea6](https://github.com/qq01-hub/magpie/commit/31449bea65597d1d2f5a346931d7a75e8cedcb4b) |
| [#8507](https://github.com/yetone/magpie/issues/8507#issuecomment-7321586848) | CLI 和 TUI 支持设置供应商配额组 | [61ed091a2](https://github.com/qq01-hub/magpie/commit/61ed091a21c2a50523b975f6c1974dbebb660370) |
| [#8394](https://github.com/yetone/magpie/issues/8394#issuecomment-7321680564) | 供应商退出登录后，标明给哪个智能体换模型 | [e3b94357f](https://github.com/qq01-hub/magpie/commit/e3b94357f51f14b57edb2329ab36fe6c6836ce00) |
| [#8472](https://github.com/yetone/magpie/issues/8472#issuecomment-7321899518) | 在独立进程测量状态写入的分配量，保留五次平均值和阈值 | [8e79a6fed](https://github.com/qq01-hub/magpie/commit/8e79a6fed3c4f0a087ff633669dbaf702fa13633) |
| [#8489](https://github.com/yetone/magpie/issues/8489#issuecomment-7322011984) | 终端助手等待工具就绪时，允许繁忙机器晚于十秒返回 | [eb6f2288a](https://github.com/qq01-hub/magpie/commit/eb6f2288a7af89df8f1255a1e426913b4b54e8e4) |
| [#8381](https://github.com/yetone/magpie/issues/8381#issuecomment-7322312629) | 在 Codex 目录中标记所选供应商模型可通过 Magpie API 使用 | [cbd513769](https://github.com/qq01-hub/magpie/commit/cbd513769056517343eb091b7c301e7a24186ef3) |
| [#8289](https://github.com/yetone/magpie/issues/8289#issuecomment-7322396688) | 设置页重绘时保留 Telegram API 保存点击，支持拖开取消 | [f75df89fb](https://github.com/qq01-hub/magpie/commit/f75df89fbf08a4fba0ba8bdd8a2325e83b2edbfc) |
| [#8503](https://github.com/yetone/magpie/issues/8503#issuecomment-7322593491) | 请求页按时间窗读取 Codex 会话身份，切换后复用页面 | [f72e33098](https://github.com/qq01-hub/magpie/commit/f72e33098df352a9a3aebea322c0fdbd00dd437b) |
| [#8405](https://github.com/yetone/magpie/issues/8405#issuecomment-7322692450) | 延长 agy 两个交互用例的点击等待时间 | [a53fb749f](https://github.com/qq01-hub/magpie/commit/a53fb749f0f75dc4e86d7ead1f535327ba15960b) |
| [#8241](https://github.com/yetone/magpie/issues/8241#issuecomment-7322738137) | 设置重绘时保留 Telegram 聊天 ID 输入焦点 | [5d193b052](https://github.com/qq01-hub/magpie/commit/5d193b052323ff6a70d05c878e4eeee3b2f89e33) |
| [#8427](https://github.com/yetone/magpie/issues/8427#issuecomment-7322987207) | 按供应商 ID 等待首 Token 设置用例的列表行稳定 | [f2824808f](https://github.com/qq01-hub/magpie/commit/f2824808f6ecbd08b1e56b45e8407fab0f9d002d) |
| [#8494](https://github.com/yetone/magpie/issues/8494#issuecomment-7323589585) | 用量概览合并并发汇总，两秒内复用结果 | [235772735](https://github.com/qq01-hub/magpie/commit/2357727357fff03b19315fcfd1e656152e112cd4) |
| [#8414](https://github.com/yetone/magpie/issues/8414#issuecomment-7323627498) | Claude 账号进入超额用量后默认使用五分钟缓存 | [3966e1c1f](https://github.com/qq01-hub/magpie/commit/3966e1c1f0be8fa1987fec15193c06acc8dc9656) |
| [#8276](https://github.com/yetone/magpie/issues/8276#issuecomment-7323637350) | 按下一轮输入控制测试替身的延迟会话行 | [5120bddcf](https://github.com/qq01-hub/magpie/commit/5120bddcfe166bcf37988221fe9ba7cdf696ac27) |
| [#8523](https://github.com/yetone/magpie/issues/8523#issuecomment-7323812266) | Codex Desktop 接入前说明共享模型列表影响，支持取消 | [56238c6b5](https://github.com/qq01-hub/magpie/commit/56238c6b529aa8bdd69542eacd21f8bd94a647f2) |
| [#8522](https://github.com/yetone/magpie/issues/8522#issuecomment-7323847321) | Claude 重启后恢复已结束或等待工具结果的会话 | [b11a6c7f4](https://github.com/qq01-hub/magpie/commit/b11a6c7f48841992e7efcd147bec99c5e526e051) |
| [#8497](https://github.com/yetone/magpie/issues/8497#issuecomment-7323913432) | 顶部插件开关按实际高度排列，避免遮住模型列表 | [41fac9462](https://github.com/qq01-hub/magpie/commit/41fac94625c272f190a9a627f42516216bd010b6) |
| [#8521](https://github.com/yetone/magpie/issues/8521#issuecomment-7324250343) | onUsage 记录每次请求的上游主机与实际协议 | [425bcd415](https://github.com/qq01-hub/magpie/commit/425bcd4158f4299a4813caaa9740d8b1a0482919) |
| [#8277](https://github.com/yetone/magpie/issues/8277#issuecomment-7324569831) | 等待后台模型列表就绪后再检查 Codex 上下文设置 | [2bc7eb062](https://github.com/qq01-hub/magpie/commit/2bc7eb062018e128a3923e270a890c0be35e4902) |
| [#8519](https://github.com/yetone/magpie/issues/8519#issuecomment-7324856047) | onProvider 取得每次实际发送所用的上游来源地址 | [189bb00ec](https://github.com/qq01-hub/magpie/commit/189bb00ec8dea2133f999d21cf53c4679ffcf209) |
| [#8283](https://github.com/yetone/magpie/issues/8283#issuecomment-7325210598) | 供应商编辑器布局测试只过滤 WebKit 的已知通知 | [5d51b477e](https://github.com/qq01-hub/magpie/commit/5d51b477e3f673c4d47f023eb2fd217af4943e82) |
| [#8278](https://github.com/yetone/magpie/issues/8278#issuecomment-7325632291) | 让连接保活测试等到实际回包再验证断线释放 | [cdaaa7e12](https://github.com/qq01-hub/magpie/commit/cdaaa7e128202128c7bdf34cdb67654ff347216c) |
| [#8453](https://github.com/yetone/magpie/issues/8453#issuecomment-7325681024) | 测量添加页图标对齐前先把目标行滚到可见位置 | [d1b940d23](https://github.com/qq01-hub/magpie/commit/d1b940d23fa2a7e89dd78abeb11ca6c0581e6526) |
| [#8204](https://github.com/yetone/magpie/issues/8204#issuecomment-7325888277) | 仅在运行网关的进程提供立即读取和立即整理 | [fef3a327c](https://github.com/qq01-hub/magpie/commit/fef3a327caf089c8b8876b380e66c40d71e18620) |
| [#8536](https://github.com/yetone/magpie/issues/8536#issuecomment-7331389521) | 统一启动器测试中模拟软件仓库的路径分隔符 | [3f61e7bea](https://github.com/qq01-hub/magpie/commit/3f61e7bea806248e36a000bb2e65bebe833553d3) |
| [#8234](https://github.com/yetone/magpie/issues/8234#issuecomment-7331440483) | 为内置插件标签的点击留出足够时间 | [10b44ba99](https://github.com/qq01-hub/magpie/commit/10b44ba9923178d7a18cf82088b729fefaf172c0) |
| [#8408](https://github.com/yetone/magpie/issues/8408#issuecomment-7331839991) | StepFun 的 step-5 聊天请求默认使用 reasoning_content 格式 | [81ded4f2f](https://github.com/qq01-hub/magpie/commit/81ded4f2fe11559c6fad424b6445c045ccae60ef) |
| [#8430](https://github.com/yetone/magpie/issues/8430#issuecomment-7332018923) | 中断后续接时保留已送达的工具调用 | [d913b488a](https://github.com/qq01-hub/magpie/commit/d913b488a11487961af5e39ad07fe80c79f11926) |
| [#8398](https://github.com/yetone/magpie/issues/8398#issuecomment-7332452309) | Codex 会话和每日统计按调用的服务等级及上下文计价 | [8f79ddff5](https://github.com/qq01-hub/magpie/commit/8f79ddff541a337a59aed1eaef8cf57af4c7c596) |
| [#8457](https://github.com/yetone/magpie/issues/8457#issuecomment-7332869911) | Chat 转发工具截图时保留工具文本，图片随下一条用户消息发送 | [667c4e13f](https://github.com/qq01-hub/magpie/commit/667c4e13ff0d8e85dfcf4705ad7ee09986f05937) |
| [#8544](https://github.com/yetone/magpie/issues/8544#issuecomment-7333133680) | 聊天页上传 Word 时说明支持格式，并提示转为 PDF | [c4fe9c597](https://github.com/qq01-hub/magpie/commit/c4fe9c5976cc19a81f16e3ab81b411c94c792ac7) |
| [#8469](https://github.com/yetone/magpie/issues/8469#issuecomment-7333214105) | 排队流保活测试改用虚拟时钟，收到 40 个客户端事件后再放行 | [ae6103222](https://github.com/qq01-hub/magpie/commit/ae61032221271005f7de2479117990aa072a3fe6) |
| [#8530](https://github.com/yetone/magpie/issues/8530#issuecomment-7333395596) | 新增全局简短输出开关，尊重调用方已设置的 verbosity | [4209f86cf](https://github.com/qq01-hub/magpie/commit/4209f86cf63f044d90a59ff071094c05fb7669e1) |
| [#8546](https://github.com/yetone/magpie/issues/8546#issuecomment-7333510703) | 模型选择器检查识别配额组的多选范围 | [889e68565](https://github.com/qq01-hub/magpie/commit/889e68565439367048553c8ae99b02be24db27da) |
| [#8541](https://github.com/yetone/magpie/issues/8541#issuecomment-7333541668) | 路由折叠行测试使用实际追踪序号，并等待 429 标签出现 | [108130b8d](https://github.com/qq01-hub/magpie/commit/108130b8dbb6e39e2e96e61a33002bdf9c85e4c6) |
| [#8540](https://github.com/yetone/magpie/issues/8540#issuecomment-7333652657) | 路由回答数据测试按实际更新时间生成序号，第二条回答可正常显示 | [945740815](https://github.com/qq01-hub/magpie/commit/945740815a79edaea400650b417d3dc617fde656) |
| [#8310](https://github.com/yetone/magpie/issues/8310#issuecomment-7334030095) | 翻译过的 Chat 对话在已有 WebSocket 上继续，只发送新输入 | [5a4d01456](https://github.com/qq01-hub/magpie/commit/5a4d01456b54be67b5fc598006e20b84232bcdfd) |
| [#8551](https://github.com/yetone/magpie/issues/8551#issuecomment-7334267494) | 断开 Pi 时保留用户后来手动选择的子代理模型 | [8ef3c5344](https://github.com/qq01-hub/magpie/commit/8ef3c5344e78f9dff4814f1f921d8ddc722e2b84) |
| [#7785](https://github.com/yetone/magpie/issues/7785#issuecomment-7334642932) | 供应商行显示已保存的账号和密钥总数 | [532dcd309](https://github.com/qq01-hub/magpie/commit/532dcd309d8fa0e95b8471ddc63b1b7b39b9a9e3) |
| [#8562](https://github.com/yetone/magpie/issues/8562#issuecomment-7334847128) | 插件登录后首次打开即可看到新模型 | [fcff0aaf2](https://github.com/qq01-hub/magpie/commit/fcff0aaf2c78a30186047afbce88e925900fcbda) |
| [#8563](https://github.com/yetone/magpie/issues/8563#issuecomment-7334977324) | 408 提示说明客户端上传时限及排查位置 | [f14f1dff3](https://github.com/qq01-hub/magpie/commit/f14f1dff3b35f2e80542ef8e5d303d877b2a2e6d) |
| [#8547](https://github.com/yetone/magpie/issues/8547#issuecomment-7335088215) | 按 Cindy 账号分别读取 agy 会话、用量和 Memory | [ca97cbab3](https://github.com/qq01-hub/magpie/commit/ca97cbab39980b2cd8eb9cffb882a9202016effb) |
| [#8548](https://github.com/yetone/magpie/issues/8548#issuecomment-7335193870) | 自定义供应商可指定 Decisions 端点 | [83275aa4f](https://github.com/qq01-hub/magpie/commit/83275aa4f8e81835eeb3db21ac4f6ab0b43ecedd) |
| [#8542](https://github.com/yetone/magpie/issues/8542#issuecomment-7335268657) | Codex 只切换登录时可关闭自动切换并手动选号 | [446c125e3](https://github.com/qq01-hub/magpie/commit/446c125e3d7c7e590b86fbb874dbcd9480c505b2) |
| [#8550](https://github.com/yetone/magpie/issues/8550#issuecomment-7335558379) | 技能编辑器随窗口放大，长正文单独滚动 | [f3aed487b](https://github.com/qq01-hub/magpie/commit/f3aed487b4d8627c99ff1d35cc3346dd98b50448) |
| [#8572](https://github.com/yetone/magpie/issues/8572#issuecomment-7336448288) | 技能来源选择测试先将复选框滚到表头下方 | [95bc228f1](https://github.com/qq01-hub/magpie/commit/95bc228f19d8b33e62f07600fd6a0188843b3348) |
| [#8553](https://github.com/yetone/magpie/issues/8553#issuecomment-7336493961) | CLI 新增显式 disconnect 命令，并区分查看与断开 | [5d16b41fa](https://github.com/qq01-hub/magpie/commit/5d16b41fa5bcda89a5a4dd405c183719bd935c0b) |
| [#8567](https://github.com/yetone/magpie/issues/8567#issuecomment-7337006169) | 资源库仅在弹窗有未保存修改时询问丢弃 | [20e867810](https://github.com/qq01-hub/magpie/commit/20e8678109511c9e9cb457ceddb6d40bcb02c637) |
| [#8575](https://github.com/yetone/magpie/issues/8575#issuecomment-7337045039) | Alma 重复读取测试直接验证是否复用已解码列表 | [5d2dbfd9b](https://github.com/qq01-hub/magpie/commit/5d2dbfd9b8328364887527b43aa97186411c8f67) |
| [#8578](https://github.com/yetone/magpie/issues/8578#issuecomment-7337349274) | 配额曲线测试等待色觉辅助开关渲染完成 | [b200a8722](https://github.com/qq01-hub/magpie/commit/b200a87225b254edbd2574868afa15edbb09a0bd) |
| [#8566](https://github.com/yetone/magpie/issues/8566#issuecomment-7337907871) | 模型列表测试等待保存和重绘完成 | [e2bea7dd5](https://github.com/qq01-hub/magpie/commit/e2bea7dd5d79b34760c3eeeb0b4b7e44cde3c642) |
| [#8569](https://github.com/yetone/magpie/issues/8569#issuecomment-7338111080) | 贡献卡翻面时逐帧检查阴影 | [7516dccd7](https://github.com/qq01-hub/magpie/commit/7516dccd780c49746300071ca9e230e7d3cd7312) |
| [#8583](https://github.com/yetone/magpie/issues/8583#issuecomment-7338168311) | 用量菜单测试单独核对隐藏操作 | [17886710e](https://github.com/qq01-hub/magpie/commit/17886710e0fc8d5149bea32e3b8ed0cc5c6eb4b1) |
| [#8587](https://github.com/yetone/magpie/issues/8587#issuecomment-7338276223) | 技能未能放回原目录时显示备份位置 | [876ea27ff](https://github.com/qq01-hub/magpie/commit/876ea27ff7b3b52676b22d6c80145bef709a8f59) |
| [#8071](https://github.com/yetone/magpie/issues/8071#issuecomment-7338312237) | 添加技能弹层为换行后的 Agent 选择栏留出空间 | [c626c9aaa](https://github.com/qq01-hub/magpie/commit/c626c9aaa84b02cceff4cd72dff293416878a6da) |
| [#8594](https://github.com/yetone/magpie/issues/8594#issuecomment-7338600419) | OpenCode Go 月额度不再挤占短时限额 | [3fff80f13](https://github.com/qq01-hub/magpie/commit/3fff80f139797ea9bffd4708ed20d16111220411) |
| [#8591](https://github.com/yetone/magpie/issues/8591#issuecomment-7338730147) | 配置列表刷新时保留当前按下的按钮 | [1bf21190b](https://github.com/qq01-hub/magpie/commit/1bf21190b9f6f38c6aafb13fdb13f118988c77ff) |
| [#8592](https://github.com/yetone/magpie/issues/8592#issuecomment-7338786859) | 关闭全局技能时清除失效的项目排除项 | [73ea6a3ce](https://github.com/qq01-hub/magpie/commit/73ea6a3ce8d718c16db5a777530a3f821a7de68d) |
| [#8586](https://github.com/yetone/magpie/issues/8586#issuecomment-7338902479) | Intel Mac 上的 Guard 直接使用 CPU 后端 | [1d6c8a19a](https://github.com/qq01-hub/magpie/commit/1d6c8a19aa7c9d37d78dea040edcfc52a6a4818a) |
| [#8590](https://github.com/yetone/magpie/issues/8590#issuecomment-7339155968) | 路由页区分 T3 Code 启动的 Codex 和直接运行的 Codex | [142c7ebe2](https://github.com/qq01-hub/magpie/commit/142c7ebe27a113eb2a1c95adf512009a178f1cac) |
| [#8600](https://github.com/yetone/magpie/issues/8600#issuecomment-7339361880) | 资源库侧栏展开时按实际内容限制高度 | [5974e3844](https://github.com/qq01-hub/magpie/commit/5974e3844be5e8b26da1f9bf9a26c156241d845f) |
| [#7991](https://github.com/yetone/magpie/issues/7991#issuecomment-7339419974) | 侧栏图标到达后保留同步标签的键盘焦点 | [02d1beb13](https://github.com/qq01-hub/magpie/commit/02d1beb13e2366174a20a01ebf40089fa19f7918) |
| [#8603](https://github.com/yetone/magpie/issues/8603#issuecomment-7339534921) | 指定账号被本地模型列表拦下时给出检查命令 | [d1abc0638](https://github.com/qq01-hub/magpie/commit/d1abc06388f5eab215b4b6b7e87909cab7e97f10) |
| [#8599](https://github.com/yetone/magpie/issues/8599#issuecomment-7339653012) | Z.ai 优先使用自己的美元价格目录 | [d43d79a82](https://github.com/qq01-hub/magpie/commit/d43d79a82eb7d3b38c34293b58ef983f46f37d78) |
| [#8606](https://github.com/yetone/magpie/issues/8606#issuecomment-7339837873) | 会话汇总测试固定在同一个本地日历日 | [05575e5c7](https://github.com/qq01-hub/magpie/commit/05575e5c74611d8c1bd524dc815c9f9444d32290) |
| [#8609](https://github.com/yetone/magpie/issues/8609#issuecomment-7340460841) | ZCode 支持设置并恢复内置子代理的模型 | [0d6167f2a](https://github.com/qq01-hub/magpie/commit/0d6167f2a0d33c225a6106bb3034b0f5f4100438) |

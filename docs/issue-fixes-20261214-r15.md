# Magpie R15

五处改动分开提了，复现用例都放在各自的提交里 [看完整 diff](https://github.com/qq01-hub/magpie/compare/8e0b4906a75287a859d2dc7ec85e6b48aedb8483...34ec1c034a1c44abcbbc5a80f7fc0631e16b2953)

## 挑模型时，列表只剩一行

把窗口调到 `1100 × 600`，滚到 Codex 的「挑选」按钮正好在窗口中间，点开「挑选」，再打开「只显示我勾选的模型」，中文界面里就只剩 66 px 用来翻模型了

原来弹窗只能往按钮上面或下面挤，两边都放不下时，我让它跨过按钮，顺手把指向按钮的小箭头收起来

同一个位置再打开，列表有 354 px 高，窗口缩到 420 px 宽也还有 336 px，能滚到底勾选最后一个模型

[#10185](https://github.com/yetone/magpie/issues/10185#issuecomment-7695501474) · [cb4dd4e0d](https://github.com/qq01-hub/magpie/commit/cb4dd4e0dcb88d6a3dc5a6f9be56260d63c0bf1b)

## 用量里有两行一模一样的 `Model X · Remote`

给 Remote Magpie 下的 `a/model-x` 和 `b/model-x` 各记一次调用，按「模型 · 供应商」拆开看，次数都对，光看名字却分不出哪次走了哪家

打开上游穿透后，排行和图表里就能看到 `Model X · Remote › Relay A` 和 `Model X · Remote › Relay B`

老记录也能带出上游名，取的是当前远端模型目录里的名字，目录里查不到，或是关掉了穿透，就照旧显示 `Model X · Remote`

[#10184](https://github.com/yetone/magpie/issues/10184#issuecomment-7695535471) · [f0fa061b6](https://github.com/qq01-hub/magpie/commit/f0fa061b6277ce6ca200d52513d40847d40a1b7e)

## 展开请求正文后，得往回翻一屏才能找到按钮

我把「请求与响应」「查看用量」「重放」这排按钮挪到了请求列表上方，路由步骤、正文和上下文卡都在按钮前面，遮罩提示跟着详情标题走

按原帖的量法，在 `440 × 900` 的中文界面里，从按钮下沿量到「请求」标题上沿，收起正文时原来隔了 701 px，展开后隔了 1111 px，改完两次都是 27 px

再切到另一条没有上下文卡的记录，间距也一样，点「请求与响应」才会加载新选中那条的正文

[#10183](https://github.com/yetone/magpie/issues/10183#issuecomment-7697492744) · [7532b7271](https://github.com/qq01-hub/magpie/commit/7532b727160596385ab00ee59b8f325e6fee47c7)

## Agent 里找不到模型，该去哪里改？

供应商关了，或是设成了「仅看用量」，现在在模型列表里搜它的名字就能看到原因，点旁边的按钮可以直接去改这家的设置

`magpie visible` 的情况更容易让人误会，比如 Kimi 和 GLM 来自同一家，把这家排除后，两行看起来都像是自己关掉的

现在这两行会标「范围外」，鼠标放上去能看到勾选会放宽可见范围，勾上 Kimi，两行的标记一起消失，GLM 依然关着

「全部」顶部也会列出「设置 › 模型」里有几条停用规则，一条通配符就可能匹配好几个模型，所以这里按规则计数

[#10181](https://github.com/yetone/magpie/issues/10181#issuecomment-7697507515) · [a382be16c](https://github.com/qq01-hub/magpie/commit/a382be16c148ee206640783a971bd04440fa5941)

## 两个「豆包工作」，安装前怎么认？

原帖里两张卡片的名字、图标和简介都一样，把仓库名摆出来就好认多了

- `miaocell/magpie-doubao-work-auth`
- `ai-doubao/magpie-feishu-doubao-work-reverse`

市场里碰到重名，卡片上就多放一行完整的仓库名或 npm 包名，长名字在窄屏上会换行

搜仓库名往往只会命中一张卡片，所以我把重名判断放在搜索之前，搜完还能对着仓库名确认一遍

[#10175](https://github.com/yetone/magpie/issues/10175#issuecomment-7697514684) · [34ec1c034](https://github.com/qq01-hub/magpie/commit/34ec1c034a1c44abcbbc5a80f7fc0631e16b2953)

---

上面的尺寸都在 Windows 上用 Chromium 和 WebKit 量过，原帖提到的 macOS 原生窗口和 Android 真机还没试，远端用量和插件市场用的是测试数据

## 一个仓库里有好几个技能目录，怎么只装其中一个？

Find skills 和 Discover 的安装弹窗现在按完整父目录分组，勾选目录会选中当前筛选结果里还没安装的技能，也可以单独勾选几项，提交安装时保留仓库内的原始相对路径

两个入口分别用 Chromium 和 WebKit 验证过目录勾选和提交路径

[#10174](https://github.com/yetone/magpie/issues/10174#issuecomment-7700516941) · [6e1b9c3bf](https://github.com/qq01-hub/magpie/commit/6e1b9c3bfff496a95c15fc18c177a2922ae9a685)

## 星辰会话到达轮数上限后，压缩怎么继续？

星辰拒绝远程压缩时返回 HTTP 400 `session_turn_limit_exceeded`，Magpie 收到这个错误就用已有的本地摘要逻辑完成压缩，并跳过这个请求的上游兼容性重试

用模拟上游验证了 Chat 和 Responses 两条路径，每条只发出一次上游请求，随后返回 HTTP 200 和保留关键上下文的本地摘要，Windows 构建也已通过，实际星辰会话在压缩后的下一轮有待部署后验证

[cdf1ffd72](https://github.com/qq01-hub/magpie/commit/cdf1ffd7225c9b2fc72346351a6d99dcbeb1e87f) · [b1b519b9f](https://github.com/qq01-hub/magpie/commit/b1b519b9f78c435d99cab37af3aa48cb03abdafe)

## 星辰会话到 80 轮时主动压缩

Responses 请求识别到实际星辰供应商并达到 80 个用户轮次后，Magpie 先在本地生成摘要再把压缩后的历史交给上游，保留 system、developer、注入上下文、最近历史和工具结果，不额外发送 Magpie 自己的 compaction SSE

79 轮继续原样上游，80 轮和更长历史走本地摘要，已有原生压缩或压缩重试中的请求保持原路径，定向测试覆盖轮次重置、Chat 和 Responses 的限轮兜底，Windows 隔离构建已通过，实际星辰会话在部署后的下一轮有待验证

[1eb1bea](https://github.com/qq01-hub/magpie/commit/1eb1bea)

## MiniMax 中国的按量密钥怎么查钱包余额？

连接 MiniMax 中国官方主机时，Magpie 用 `sk-api-` 密钥查询钱包，Usage 和额度接口都能显示人民币余额，包括零和负数

显式余额查询优先，Coding Plan 密钥继续读取计划窗口

模拟上游验证覆盖同一供应商下主键是 Coding Plan、副键是按量密钥的场景，两张卡分别显示计划额度和钱包余额，测试也覆盖接口错误状态、显式覆盖、国际站和自定义主机的边界

[#10163](https://github.com/yetone/magpie/issues/10163#issuecomment-7703119015) · [32fe1e952](https://github.com/qq01-hub/magpie/commit/32fe1e952008451d2191ff91aaf609f14f1a7ff3)

## WebKit 切页时，哪些错误应该让测试失败？

用量、路由、连接和账号等测试共用页面错误收集器，WebKit 切页或刷新时中断的 `magpie.test/api/` 请求可能报访问控制错误，收集器按错误文本和测试主机识别这类通知，外部域名的访问控制错误和 Chromium 的报错仍会触发断言

用量和路由相关 Chromium 回归通过 68/68，WebKit 并发运行时 `plan-credits` 点击标签超时，单跑通过 18/18

[#10122](https://github.com/yetone/magpie/issues/10122#issuecomment-7714862726) · [#10098](https://github.com/yetone/magpie/issues/10098#issuecomment-7714875959) · [99c4a4ada](https://github.com/qq01-hub/magpie/commit/99c4a4ada)

连接页刷新后可能直接恢复设置页，重复点击设置会折叠侧栏，测试现在等页面恢复后再决定是否打开设置，两个引擎的 6 个定向用例通过

公开地址和收集器回归通过 22/22，`card-gap` 的英文 420px 用例通过，三个宽屏用例在并发运行时点击超时，WebKit 单跑通过 11/11

[#5972](https://github.com/yetone/magpie/issues/5972#issuecomment-7715432710) · [#6090](https://github.com/yetone/magpie/issues/6090#issuecomment-7715433812) · [#9684](https://github.com/yetone/magpie/issues/9684#issuecomment-7715434887) · [#9685](https://github.com/yetone/magpie/issues/9685#issuecomment-7715436085) · [#9805](https://github.com/yetone/magpie/issues/9805#issuecomment-7715437167) · [#9876](https://github.com/yetone/magpie/issues/9876#issuecomment-7715438221) · [5567a9753](https://github.com/qq01-hub/magpie/commit/5567a9753)

## 预算编辑器按回车时为什么超时？

输入金额后焦点已在预算框内，测试直接通过页面键盘发送回车，覆盖非法金额拒绝和有效金额提交，WebKit 和 Chromium 各通过 10/10

[#10124](https://github.com/yetone/magpie/issues/10124#issuecomment-7715079079) · [882c2903f](https://github.com/qq01-hub/magpie/commit/882c2903f)

## 会话搜索与设置页交互

会话列表筛选到空结果后检查搜索框仍有焦点，按 Escape 后检查输入清空、三条会话恢复，Windows 双引擎会话概览通过 56/56

[#10059](https://github.com/yetone/magpie/issues/10059#issuecomment-7715510293) · [2b59bc8cd](https://github.com/qq01-hub/magpie/commit/2b59bc8cd)

账号发现开关在隐私页重绘后先滚动到按钮中心可点击的位置，关于页给设置入口和日志请求留出 30 秒，已保存代理测试也将交互超时调整到 30 秒，Windows 双引擎并发 2 通过 74/74，原帖的 macOS 高负载场景待验证

[#9692](https://github.com/yetone/magpie/issues/9692#issuecomment-7715641214) · [#10086](https://github.com/yetone/magpie/issues/10086#issuecomment-7715642630) · [#10095](https://github.com/yetone/magpie/issues/10095#issuecomment-7715643985) · [38c0d19d0](https://github.com/qq01-hub/magpie/commit/38c0d19d0)

## 状态提示与密钥权重

23 个测试文件的 31 处等待统一检查预期文案，超时记录当前正文、标题及调用方传入的请求记录，Chromium 短超时验证覆盖提示清空后仍保留标题的情况

密钥权重测试在按钮进入视口后重新记录滚动位置，分别检查选择路由和编辑权重的点击，钥匙串测试单独响应更新通知，Windows 双引擎运行 key-weight、keychain-retry 和 sync-note-show 通过 16/16

[#7130](https://github.com/yetone/magpie/issues/7130#issuecomment-7715963699) · [#9679](https://github.com/yetone/magpie/issues/9679#issuecomment-7715965004) · [b600eb25f](https://github.com/qq01-hub/magpie/commit/b600eb25f)

## 编辑器底栏遮挡

Windows WebKit 下配额组测试的周期和查询余额按钮会被底栏或窗口拖动区域遮挡，子代理文件路径也有两份相同报告，测试复用 inEditor 滚轮操作，保留真实点击及请求断言，配额组未保存场景与子代理页合计通过 16/16

[#10235](https://github.com/yetone/magpie/issues/10235#issuecomment-7716404033) · [#9942](https://github.com/yetone/magpie/issues/9942#issuecomment-7716404960) · [#10121](https://github.com/yetone/magpie/issues/10121#issuecomment-7716405851) · [dc851a0bb](https://github.com/qq01-hub/magpie/commit/dc851a0bb)

## 分组编辑器里的供应商名称和高级选项

日语 420px WebKit 下点击第二个供应商名称后，确认框曾超时，测试在两次返回时都等供应商弹窗关闭，用滚轮让名称和高级选项露出并确认命中位置，Windows 双引擎合跑通过 28/28，原帖的 macOS 高负载环境未复现

[#10106](https://github.com/yetone/magpie/issues/10106#issuecomment-7716650047) · [#10050](https://github.com/yetone/magpie/issues/10050#issuecomment-7716650962) · [65d6c2559](https://github.com/qq01-hub/magpie/commit/65d6c2559)

## 切换密钥时编辑器跟着账号行滚动

Windows WebKit 聚焦账号行后，弹窗重绘曾让编辑器滚动 22 像素，开关现在按账号 ID 恢复焦点，弹窗在账号行或开关获得焦点时跳过滚动补偿，测试先用滚轮定位，再检查开关前后的滚动位置，双引擎 20/20 通过

[#5835](https://github.com/yetone/magpie/issues/5835#issuecomment-7716817058) · [ce18b1f9b](https://github.com/qq01-hub/magpie/commit/ce18b1f9b)

## 项目标题、语言选择与来源添加

两次进入资料库后都检查项目标题的点击位置，繁中语言选择器在布局断言后滚入可点击区域，来源列表在添加前确认按钮可达再记录滚动位置，三份测试与密钥开关合跑通过 51/51，未模拟 mote 的负载

[#9408](https://github.com/yetone/magpie/issues/9408#issuecomment-7716819867) · [#9035](https://github.com/yetone/magpie/issues/9035#issuecomment-7716818010) · [#6659](https://github.com/yetone/magpie/issues/6659#issuecomment-7716818933) · [6ce4917bb](https://github.com/qq01-hub/magpie/commit/6ce4917bb)

## 路由折叠、ZCode 模型菜单和插件源保存

两份折叠测试等页面动画结束后再点击，ZCode 在记录滚动位置前确认模型菜单可达，插件源测试在修正无效地址后确认保存按钮可达，Windows 双引擎两组分别通过 54/54 和 22/22，未复现原帖高负载与 WSL 环境，#4542 附带的 provider-fetch-again 失败另待验证

[#10102](https://github.com/yetone/magpie/issues/10102#issuecomment-7716949080) · [#8832](https://github.com/yetone/magpie/issues/8832#issuecomment-7716949977) · [#6566](https://github.com/yetone/magpie/issues/6566#issuecomment-7716950915) · [#4542](https://github.com/yetone/magpie/issues/4542#issuecomment-7716951869) · [be3eeef2b](https://github.com/qq01-hub/magpie/commit/be3eeef2b)

## 展开大量密钥时保持滚动位置

Windows 复现全部六处失败，Chromium 展开列表时编辑区偏移 16 像素，重绘前释放即将消失的展开按钮锚点，保留筛选框焦点，批量删除确认前的两次请求均为 `/api/update/using`，测试单独模拟该接口，继续检查其他写入，双引擎通过 16/16

[#10096](https://github.com/yetone/magpie/issues/10096#issuecomment-7717182526) · [d46fdff45](https://github.com/qq01-hub/magpie/commit/d46fdff45)

## 手机导航与技能仓库标题

手机「更多」按 13 个资料库标签核对名称与顺序，网关模式补全空资料库模拟数据，GitLab 仓库标题按 `me/review` 检查，工具提示和跳转地址继续核对完整域名，Windows 双引擎分别通过 20/20、24/24、6/6

[#9802](https://github.com/yetone/magpie/issues/9802#issuecomment-7717375077) · [#9803](https://github.com/yetone/magpie/issues/9803#issuecomment-7717375979) · [#9808](https://github.com/yetone/magpie/issues/9808#issuecomment-7717376861) · [2b3592165](https://github.com/qq01-hub/magpie/commit/2b3592165)

## 资料库按钮与 Kiro 移除提示

资料库在 700px 繁中界面复现按钮命中偏移，测试改为在同一次页面执行里滚动、测量并核对命中的是当前按钮或其子元素，两轮均通过 22/22

Kiro 测试分别核对当前托管账号和 CLI 自有账号的移除提示，继续验证确认前没有提交、确认后提交正确账号，Windows Chromium 和 WebKit 通过 8/8

[#9798](https://github.com/yetone/magpie/issues/9798#issuecomment-7717529094) · [#9801](https://github.com/yetone/magpie/issues/9801#issuecomment-7717528190) · [98c120437](https://github.com/qq01-hub/magpie/commit/98c120437)

### 同步、窄屏路由与分组倍率

- 同步异常后等待 Desktop 列表出现新模型，延迟 300 毫秒时通过，阻断回调时仍在 20 秒等待上限后失败，两项同步用例连续三轮通过 [#10091](https://github.com/yetone/magpie/issues/10091#issuecomment-7717692066) · [c6b791158](https://github.com/qq01-hub/magpie/commit/c6b791158)
- 手机网页允许长路由选项在按钮内换行，Windows WebKit 德语下的 6 像素横向溢出消失，双引擎五种语言通过 10/10 [#7132](https://github.com/yetone/magpie/issues/7132#issuecomment-7717886083) · [935eca6](https://github.com/qq01-hub/magpie/commit/935eca6)
- 单 Key 在供应商名称旁显示中转站分组倍率，多 Key 逐行显示，未知倍率留空，复用已有读取结果，双引擎五种语言通过 10/10 [#10162](https://github.com/yetone/magpie/issues/10162#issuecomment-7717876884) · [f05772fc2](https://github.com/qq01-hub/magpie/commit/f05772fc2)

### Windows 双引擎回归补记

- #6981 延长测试中的 429 状态文本，覆盖窄栏截断、悬停全文和模型名完整显示，90/90 通过，提交 `4f03403c2`
- #9174 删除失败后分别检查页面和编辑器的滚动位置，并确认删除按钮仍在视口内，16/16 通过，提交 `b2f105225`
- #7807 在 S3 和 WebDAV 两个方向都等按钮中心可以点击后再记录滚动位置，4/4 通过，提交 `d4f65b96f`
- #7192 连续编辑代理时等待本次保存重绘完成，保留单次提交和重新加载后的字段检查，30/30 通过，提交 `3d6cb29`，原帖的 Linux 并发负载环境尚未复测
- #8785 网关读取流量计数时附带 `sampled_ms`，页面按采样间隔计算速率，旧版响应沿用页面时钟，Go 接口测试和双倍速模拟时钟的双引擎回归 36/36 通过，提交 `d7e595b69`

- #9163 模拟接口只在保存分组时写入首字等待时间，检查无效输入零提交、有效输入单次提交，以及 2.5 分钟换算成 150 秒，20/20 通过，提交 `5acb5d18c`
- #10055 在 WebKit 日语宽屏用例中主动取消退出动画，复现弹窗停在 `held out` 的问题，改为等待动画完成或取消后清理遮罩，并检查当前弹窗仍属于本次关闭操作，20/20 通过，提交 `d318a9465`，原帖中断动画的具体诱因待确认
- #9678 WebKit 中文用例复现保存后状态栏为空，改用保存按钮定位器点击，保留无条件暂停的拒绝提示和填入时段后的保存内容检查，14/14 通过，提交 `16a0f8d`

- #9713 模拟保存延迟 250 毫秒时，原用例读到 `undefined`，拖动和键盘排序改为等保存完成再核对顺序，延迟场景通过，常规双引擎通过 16/16，提交 `1e7d3df48`
- #9677 等待资料库响应，在当前技能按钮上同步滚动，避免重绘替换节点时操作失效，双引擎通过 102/102，提交 `5ba824774`
- #6017 Windows WebKit 复现提交前包名变空，插件市场刷新时复用手动安装表单，安装失败保留输入，成功后清空本次提交的包名，代理错误场景通过 12/12，本地目录、Git 和手机布局通过 76/76，提交 `0b1b4ea`

### 待复现

- #9704 在 Windows 运行原始用例通过 19/20，Chromium 德语 420 像素用例在拖动排序后等待 Home 排到首位时超时，原帖所述选择 Home 时菜单超出视口的现象未复现

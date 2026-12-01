# Magpie · R8 修复小记

R8 已结束，共合入 12 项修复，其中 11 项已在上游原帖回复并逐条核对，表中的 Issue 链接直达回帖

另有 [#7474](https://github.com/yetone/magpie/issues/7474) 已合入，保留了 Eason412 的原作者署名，修复 Claude Code 系统提示重复发送的问题，收尾时尚未回帖 [修复提交](https://github.com/qq01-hub/magpie/commit/6d7c78164f217a6d86136974f3662971987eadc9)

[R7 汇总](https://github.com/qq01-hub/magpie/blob/75ef849f1bdab709c940c827e1454a8e50c1d165/docs/issue-fixes-20261130-r7.md)

| Issue | 修复 | 提交 |
| --- | --- | --- |
| [#2673](https://github.com/yetone/magpie/issues/2673#issuecomment-7297798494) | 用虚拟时钟验证更新重启的空闲等待 | [eb0f78d469](https://github.com/qq01-hub/magpie/commit/eb0f78d469b566818f72c8877db0a7239725da95) |
| [#8390](https://github.com/yetone/magpie/issues/8390#issuecomment-7297992609) | Antigravity 与 agy 正确识别共享技能目录 | [d8500858be](https://github.com/qq01-hub/magpie/commit/d8500858be42ea459fe6424112f5393bc5cab159) |
| [#5257](https://github.com/yetone/magpie/issues/5257#issuecomment-7298067326) | 让 find_tools 优先返回匹配动作的图片生成工具 | [b4f6ce7350](https://github.com/qq01-hub/magpie/commit/b4f6ce7350cd4067cd675dbbaf803e564b54749a) |
| [#6505](https://github.com/yetone/magpie/issues/6505#issuecomment-7298157336) | doneHold 测试假服务支持重试请求 | [b104c3a195](https://github.com/qq01-hub/magpie/commit/b104c3a195bb07bf933949b0cd5f3d2eef633a42) |
| [#8369](https://github.com/yetone/magpie/issues/8369#issuecomment-7298159551) | Grok Build 在模型选择与同步后保留 billion-context 前缀 | [a3980f47bc](https://github.com/qq01-hub/magpie/commit/a3980f47bca0031589fb60a45c4d7f728af11a92) |
| [#8376](https://github.com/yetone/magpie/issues/8376#issuecomment-7298161139) | Linux 清理缓存后仍能使用已安装的 Bun | [58e6d9a079](https://github.com/qq01-hub/magpie/commit/58e6d9a079ea38fe904d7ebadeb901217daea2da) |
| [#5649](https://github.com/yetone/magpie/issues/5649#issuecomment-7298324811) | 内置搜索支持 Jina 和中国大陆备用地址 | [df30829ad4](https://github.com/qq01-hub/magpie/commit/df30829ad41b4597083e13e6685e15c0f7679226) |
| [#7580](https://github.com/yetone/magpie/issues/7580#issuecomment-7298327767) | HRouter 预设支持导入与人民币余额显示 | [2999b5a853](https://github.com/qq01-hub/magpie/commit/2999b5a85352ba0e6ab6a248034e6b547d5f28fd) |
| [#8368](https://github.com/yetone/magpie/issues/8368#issuecomment-7298401834) | Kun 连接和模型同步时发送完整模型能力 | [1677666c83](https://github.com/qq01-hub/magpie/commit/1677666c8364605077b76a1d1ece315bbb0ec69a) |
| [#8392](https://github.com/yetone/magpie/issues/8392#issuecomment-7298403838) | 为显式模型启动保留 Pi 的 magpie 供应商目录 | [19d792211e](https://github.com/qq01-hub/magpie/commit/19d792211e54731f19c5917ec5978cdcd943de1a) |
| [#2699](https://github.com/yetone/magpie/issues/2699#issuecomment-7298557694) | 单独测量 Desktop 子代理未配置时的零分配路径 | [a2ad00712a](https://github.com/qq01-hub/magpie/commit/a2ad00712a9c6c38c7e5a1fe21ef582d316b1e65) |

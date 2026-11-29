# Magpie issue 修复记录

这页记的是前 150 条之后这一轮做的修复，独立分支适合逐项查看，回复贴出前会再确认 issue 仍然开放且没有评论

### [#7834 Z-Image 在达摩院转回了聊天接口](https://github.com/yetone/magpie/issues/7834)

`z-image-turbo` 原先拿到的是提示词回显，网关找不到图就报 502，目录和达摩院的原生接口判断都补上 Z-Image 之后，直连走原生绘图，普通中转仍走自己的 Images API

在本地模拟上游把 502 复现出来后，逐条核了两个接口收到的路径、模型和请求体，顺带跑了相近名称、带命名空间的模型、视频模型和已有的绘图路径，整合后 12 个测试、含子项 14 个全过，Windows 包 vet 通过，没用真实达摩院账号

采用了 paraself 给出的根因和补丁思路，提交保留了署名

[独立分支](https://github.com/qq01-hub/magpie/tree/fix/r5-7834-z-image-dashscope) · `1235f7ca9f61f6ea159853a48b45b7a699649e93`

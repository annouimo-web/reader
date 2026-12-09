# Reader

面向人与 AI 协作工程的轻量仓库阅读与审核工具，属于 Annouimo 网站体系，保留独立使用目标。以真实工程结构、高层代码、研究文档和 Git 版本为阅读对象，不建设 IDE 或额外知识系统。思想上延续 Tinpika 对认知投入性价比的研究。

## 当前主线

website 的固定快照前端原型已得到阶段性认可，下一步建设 Core 并接入公开 GitHub 仓库，优先匿名访问，保持纯静态部署；细节随实际使用迭代。Core 初版设计阶段已完成，下一步交付实现及 website 接入；尚未启动代码开发。

- [当前设计](docs/design.md) · [高层接口草案](docs/core.ts)。
- [本阶段开发交接](docs/agents/core-handoff.md)：一次完成 Core 实现与 website 接入，交付实际预览。
- [前端源码](https://github.com/annouimo-web/website/tree/dev/src/reader)：website 负责全部界面、公共设计、构建及部署，本仓库负责通用 Core。
- [开发预览](https://annouimo-web.github.io/website/reader/)（共享预览，核对[实际版本](https://annouimo-web.github.io/website/revision.txt)）。
- [协作约定](AGENTS.md)；[历史研究记录](docs/agents/)。

新版开发基线暂为 dev/core（已有 dev/native，Git 不允许同时创建 dev）；旧研究分支保留，main 暂保留旧 Claristruct 实现。

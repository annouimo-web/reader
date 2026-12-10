# Reader

面向人与 AI 协作工程的轻量仓库阅读与审核工具，属于 Annouimo 网站体系，可直接阅读任意支持的公开仓库。以真实工程结构、高层代码、研究文档和 Git 版本为阅读对象，不建设 IDE 或额外知识系统。思想上延续 Tinpika 对认知投入性价比的研究。

## 当前主线

Core 通过匿名或可选 PAT 认证的 GitHub API 读取公开仓库，按提交固定目录与正文，使用浏览器 IndexedDB 缓存公开 Git 对象（默认 128 MiB，支持按最后访问时间清理）。Website 维护完整阅读界面，并以 Git 提交锁定 Core 依赖。Reader 随 Website 公开站构建，不单设前端构建目标。

- 人工阅读： [数据模型](src/types.ts) → [读取流程](src/reader.ts) → [固定快照](src/snapshot.ts) → [比较规则](src/compare.ts)。[公开入口](src/index.ts) 与 [设计边界](docs/design.md)。
- [前端源码](https://github.com/annouimo-web/website/tree/dev/src/public/sections/software/reader)：website 负责全部界面、公共设计、构建及部署，本仓库负责通用 Core。
- [开发预览](https://annouimo-web.github.io/website/public/software/reader/)（共享预览，核对[实际版本](https://annouimo-web.github.io/website/revision.txt)）。
- [协作约定](AGENTS.md)；[历史研究记录](docs/agents/)。

新版 TypeScript Core 已成为 `main`，后续开发从 `dev` 开展。旧 [Claristruct](https://github.com/annouimo-web/reader/tree/archive-claristruct) 与 [Native Reader](https://github.com/annouimo-web/reader/tree/archive-native) 通过归档标签保留。Website 当前使用的固定 Core 版本为 `1b00848`；Reader 前端已合入 website/dev，本阶段不正式上线。

Node.js 24 下运行 `npm ci`（安装并编译 TypeScript）与 `npm test`。

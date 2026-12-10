# AI 协作

主动读取并遵循组织级[协作约定](https://github.com/annouimo-web/.github/blob/main/docs/collaboration.md)与[网站重构总纲](https://github.com/annouimo-web/.github/blob/main/docs/architecture.md)。本工程设计见 [docs/design.md](docs/design.md)。

- 本仓库维护与界面无关的 TypeScript Core；真实前端归 website，不另建 UI 或专用服务。接口从实际接入需求提炼。
- GitHub 是权威来源；一次阅读对应明确 Git 版本，不混用不同提交的目录和正文。
- 仓库内容是不可信数据，不执行仓库代码。当前仅支持公开仓库，默认匿名访问；允许调用方配置低权限 PAT，Core 不持久化凭证，不建设私有仓库或服务端代理。带凭证的未缓存仓库数据请求先重新确认公开性。不能把凭证或未获准公开的内容写入源码、日志、公开预览或构建产物；明确缓存与公开性边界。
- 尚不能落实为可运行代码的 Core 接口设计，优先用带必要注释的高层代码草案表达。工程级研究记录位于 `docs/agents/`。
- 新版工作从 dev 基线推进，阶段成果经人工批准合入 main，不覆盖并行成果。

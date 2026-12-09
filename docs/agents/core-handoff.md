# Core 初版实现与接入交接

当前阶段：设计已获认可；一次完成 Core 和真实前端接入，提交可体验预览。不是生产发布授权。

## 入口

- Reader：`annouimo-web/reader`，从 `dev/core` 最新提交出发；读 [README](../../README.md)、[AGENTS](../../AGENTS.md)、[design.md](../design.md)、[Core 入口](../../src/index.ts)。
- website：`annouimo-web/website`，`dev`；设计基线 [5ed19c9](https://github.com/annouimo-web/website/commit/5ed19c9b3feaad2cde116ccf2183bd2fd991e01e)，阅读真实 `src/reader`、共享组件、构建及测试，核对最新变更。
- [组织协作约定](https://github.com/annouimo-web/.github/blob/main/docs/collaboration.md)；历史记录按需查阅，不作为当前设计。

## 实施主线

```ts
// 调用语义示意，具体接口服从实测和高层代码可读性。
// Core：公开仓库发现、固定版本、真实目录、按需内容、缓存。
const repos = await reader.listRepositories(owner);
const branches = await reader.listBranches(repo);
const current = await reader.open(repo, branch);
const bytes = await current.readFile(path);
const baseline = await reader.open(repo, baselineCommit);
const changes = compare(baseline, current);

// website：保持真实原型布局，共享组件；持有用户设置、阅读状态。
// 显式刷新、历史选择、结构差异及按需正文 Diff；安全运行时呈现。
```

Reader 构建为可安装 TypeScript 包。website 以 npm Git 依赖（示意 `github:annouimo-web/reader#<完整SHA>`）接入真实提交并提交 lockfile。不要复制 Core 或让 Core 反向依赖 website；先验证干净安装、包导出与浏览器构建。工作分支按协作约定，先提交 Core，再固定依赖并集成至 website dev；若权限不足，不伪造提交或部署。

按已确认设计完成整个阅读流程，包括关注所有者和隐藏仓库、归档过滤、分支和历史、固定 Snapshot、路径搜索、Markdown/源码/图片及内部引用、版本比较和本地基准、缓存与异常。用真实 GitHub 公开数据替代原型固定样本作为正常数据源；测试夹具可保留但不能伪装实时数据。保留原型已认可的导航布局、公共控件及独立静态构建目标。不要无故重做视觉设计。

不建设私有仓库、PAT 管理、服务端代理、全文索引、整仓离线下载、专用包发布系统、正式 Release 或软件/研究栏目导入功能。匿名限额不足时如实报告并测量，不擅自引入凭证或绕过限额。具体 API、依赖、阈值、渲染实现由实现者验证和决定；不要求机械照搬草案签名。

## 验收（一次整体交付）

| 场景 | 需要验证 |
|---|---|
| 真实读取 | 公开所有者/仓库/分支分页；完整树（含截断补齐）；未预置文件可读；图片及内部引用固定提交 |
| 版本审核 | 新提交提示不替换正在读的内容；历史切换、路径恢复、两个提交净变化、基准持久保存及按需文本 Diff |
| 缓存 | SHA 复用、重复读取不重复请求、清理不丢设置、容量管理、临时失败保留数据、明确不可访问后停止读取 |
| 安全 | Markdown/HTML/SVG/链接不执行外部仓库代码；路径及大小边界；仅公开数据，无凭证泄露 |
| 集成 | Core 测试、干净 npm 安装、website Reader 构建及既有预览/相关目标回归；真实浏览器桌面和窄屏场景 |
| 交付 | Core SHA、website SHA、测试结果、实测请求数量及限制、预览 URL 与 revision 对应；未通过项明确报告 |

运行现有构建和预览工作流，核对实际 [预览](https://annouimo-web.github.io/website/reader/) 与 [revision](https://annouimo-web.github.io/website/revision.txt)。不要将仅提交源码当作已发布。禁止未经人工批准合入应用 main 或修改生产配置。阶段结束后更新 README 主线，已落实设计由真实高层代码承担，不重复维护平行接口草案；保留历史记录。

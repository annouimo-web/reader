# Arbor

用工程语义和 Git 阶段阅读人与 AI 协作的成果。Go + MyGo 原生桌面应用，仅阅读远程已提交内容。

## 开始阅读

安装系统 Git 2.33 或更高版本，在仓库菜单输入 GitHub 的 owner/repo、HTTPS 或 SSH 地址。首次完整裸克隆，之后可离线阅读。需要认证时请事先配置系统 Git 的凭据或 SSH 密钥。只有点击“获取更新”才同步全部分支，远程删除和改写也会反映到本地。移除仅删除 Arbor 的阅读副本和现场。

- 左右切换分支，上看较早阶段，下看较新阶段。也可以在顶栏滑动或点击箭头。点击当前分支或按 ⌘G 打开真实历史图，⌘O 切换仓库，⌘R 获取更新。Linux 使用 Ctrl。
- 工程结构默认铺满窗口。目录可展开，箭头入口定位关注列，右键可复制路径或 GitHub 固定链接。“原始树”显示真实名称和层级。
- 修改的文本先看左右差异，可切完整正文。整文件增删直接阅读，删除文件来自前一阶段。Esc 返回。每个分支分别记住文件和位置。
- [semantic.toml](semantic.toml) 补充真实目录与文件的职责、方法和关注列。形成可独立阅读的成果时同步修改 [commits.toml](commits.toml)。未提供标注的仓库也可浏览。

首次启动若没有 Arbor 工作区，会复制 Reader 的配置、裸仓库和分支阅读现场，保留旧数据。迁移前请退出旧版并留出副本所需空间。已有 Arbor 工作区优先，不重复导入。

## 本地构建

Go 1.27.3，MyGo v1.0.0-beta.11。macOS 13+ 或 Linux（GTK 4.14+ 和中文字体）。

```sh
go test ./...
go tool mygo vet .
go run .
go tool mygo build
```

跨平台构建用 `go tool mygo build -platform darwin/arm64,linux/amd64`。输出在 dist/，签名、公证与 DMG 需要 macOS。数据在系统用户配置目录下的 Arbor/。调试时用 `go tool mygo skills get automation` 获取匹配版本的说明。

数学排版、字体和图标的上游与许可证见 [licenses](licenses/)。公式支持常用 TeX 子集。HTML 仅阅读源码，不嵌入网页或 PDF。大文件、未知编码及超长行会给出提示。

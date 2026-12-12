# Reader 原生化调研 · 2026-12-12

**可以进入开发。** Go + MyGo 原生窗口能承载现有阅读流程。最关键的中文正文内数学排版、真实窗口自动操作和截图均已跑通。建议先做可重复的行为对照，再实现读取、导航和比较。尚不能承诺完整 KaTeX 等价、所有图片格式、三端成品性能或签名发布。

下文“实测”指本次执行或看图确认，“源码”指代码及官方资料，“建议”是第二阶段选择。A 表示规则可直接移植，B 表示由 AI 选型和验证。没有 C 类阻塞项。

## 产品基线

- [Reader Core](../../src/index.ts) 的 dev 与 main 同为 a007ce0，和 Website 锁定的 d414516 无文件差异。以 [Website dev 8fc8686 的依赖](https://github.com/annouimo-web/website/blob/8fc8686/package.json) 为准，README 中的 1b00848 已过时。下文前端路径相对 [Reader 界面目录](https://github.com/annouimo-web/website/tree/8fc8686/src/public/sections/software/reader)。
- [设计边界](../design.md)、[旧交接](core-handoff.md) 与现行代码要分开看。归档 Native/Claristruct 不作基准。Website [39413a5](https://github.com/annouimo-web/website/commit/39413a5) 移除注释审阅，[ebaf30b](https://github.com/annouimo-web/website/commit/ebaf30b) 简化版本流程，6d34a32 清除面包屑残留，450c16d 固定工程状态图标。HTML 只读源码，不恢复注释折叠、面包屑、内嵌 PDF 或网页预览。Core 有路径搜索，当前界面没有搜索入口，不扩成 IDE。
- 实测在隔离副本用 Node 24.22.3 执行 Core 的 npm ci、npm test，8/8 通过。Website 安装锁定依赖后构建 public、preview。用 [浏览器回归脚本](https://github.com/annouimo-web/website/blob/8fc8686/scripts/agents/reader-preview.test.mjs) 启动本地静态服务，临时指定系统 Chromium 并插入截图。默认模拟 API 全流程和 READER_LIVE=1 均通过。后者真实打开 annouimo-web/website 的 dev，7 次 API 请求，README 标题 Website，固定链接指向 8fc8686，缩窄后关闭返回导航。无真实 PAT。模拟数据覆盖多头、撤权等难以稳定重现的场景。

### 实测画面与复验路径

以相同提交执行 npm run build:preview 和 node scripts/agents/reader-preview.test.mjs。下表行号是原脚本的截图位置。保存状态描述和重放定位，临时 PNG 不进仓库。

|位置|操作与可见结果|
|---|---|
|194–203，1440×900|新上下文进 /website/public/software/reader/。顶栏选仓库，中央书本图标、“添加阅读来源”和单一主按钮。无 GitHub 请求，按钮打开仓库或关注弹窗。|
|245–295|隐藏已打开仓库不打断阅读。无效分支或 SHA 保留上次位置，丢失路径回根。工程状态按点击加载，工作流分组，查看不改变阅读版本。|
|310–350|点 notes 和 src，外围项随选择展开、收紧。点 README，左侧选中，右侧纸面显示 Fixed snapshot、链接、绿色 SVG、上标、着色代码和字面脚本。切换源码，Astro 注释原样可读。|
|355–416|查更新后旧文件仍在，明确阅读新版本后看比较。两列目录旁的 main.js 同屏显示红删绿增、行号和高亮，能切回正文、读已删 legacy.js。|
|418–457，390×844|打开 snippet.html 后正文独占，脚本作为文字。限流不清屏，重载恢复，清缓存保留基准，确认撤权则收起正文。|
|507–582|多头历史分页、比较，窄屏版本历史以遮罩对话框覆盖阅读区，图线、分支标识与提交并列，关闭返回。|

### 源码契约与迁移分工

|范围|必须保留|实现判断|
|---|---|---|
|入口与工作区|直接打开公开库与关注独立。支持账户或组织、取消关注、隐藏、归档开关、刷新、会话内各库位置和跨启动最后位置。无记录不联网。|A，移植 workspace/links.ts、repositories.ts、app/session.ts。owner 与 repo 参数互斥，保留 branch、commit、path 和 github 输入，GitHub tree/blob 按最长分支匹配。分享固定 SHA，不附跟踪分支。B，原生接受粘贴现有链接，外部窗口仍能打开网页。|
|读取|[Reader](../../src/reader.ts) 打开完整 40 位 SHA，提交指向递归树，截断则丢弃局部结果逐目录补齐。条目含 path/type/sha/mode/size，正文按 blob SHA 取 Base64。无本地工作树、git 命令、执行或写回。|A，Go net/http + encoding/json，按仓库和对象合并在途读取。移植 [路径规则](../../src/agents/path.ts)，逐段解码，拒绝越根和编码分隔符。异步换文件后丢弃旧结果。|
|安全与状态|[github.ts](../../src/agents/github.ts) 匿名优先，候选 PAT 验证后替换，仅发 GitHub API，认证不跟重定向，每次实际仓库数据请求前重查公开性和全名。401 不降级，403/429 按额度与退避，20 秒超时。|A，保留认证代次与 [撤权代次](../../src/agents/store.ts)。确认非公开、迁移或元数据 404/410/451 后清对应缓存，旧快照永久失效。临时失败保留内容。工程状态单独查最近 10 次 Actions 和 Pages，不缓存、不轮询，校验外链。|
|本地数据|workspace/preferences.ts 的 annouimo.reader.preferences.v1 保存 owners、hidden、archived、baselines、lastReading（repo/branch/commit/path）。Token 独立键 annouimo.reader.github-token.v1。[IndexedDB](../../src/agents/cache.ts) annouimo-reader/objects 按序列化字节计 128 MiB，LRU，支持用量、按年龄、库或全部清理。|B，用户配置目录原子写同字段 JSON，PAT 用系统钥匙串，不可用时明确仅本次。缓存目录独立，按键哈希存对象与访问时间，失败降级内存。保留已读基准，清理不碰偏好。浏览器存储不会自动共享，不扫描浏览器配置。|
|工程导航|navigation/model.ts、classification.ts 的阅读优先级、自然排序、单目录压缩及别名、外围弱化。根 semantic.toml 普通文件 ≤256 KiB，点号为根，目录与 files 子表用 name、method，目录可有 leaf。允许计划路径，真实类型优先，不隐藏源码。|A，按声明顺序解 TOML，保留语义开关、缺失提示与属性差异。缺配置视为空，解析失败不推断全删。B，ui.Tree、List 与列组合，共享选中路径，保留各列滚动和焦点。|
|版本与比较|跟踪分支、远端 tip、正在读的 SHA、repo:branch 已读基准四者独立。获取更新与阅读最新版分开。可标记已读、指定或移除基准。跟踪头、默认头、当前和基准去重，固定起点每页 25，按父关系排图，保留未加载父边。|A，移植 git/controller.ts、panel.ts、graph-layout.ts 及 [净变化](../../src/compare.ts)。同库按路径比较 SHA、类型、mode，跳过双目录，不猜重命名。B，自绘图线叠原生语义行，祖先汇总增删改，保留删除路径，自动看差异。|
|正文与差异|reading/content.ts、file-view.ts、code.ts。blob 硬限 5 MiB，文本 512 KiB，严格 UTF-8 且无 NUL。差异每侧 256 KiB，缺侧为空，行差异 250 ms，正文相同提示模式变化。默认换行，可切源码、预览、换行、全屏、关闭。|B，保留先显示再高亮、Shiki 失败仍可读的体验。用下文只读组件，核对行号和行末换行。行数统计遵循 session.ts 选中优先、批次最多四个、低额度停算，数字未知不当零。超限、PDF 或不支持内容保留固定 GitHub 入口。|

## MyGo 适配与视觉（B）

实测工具链 Go 1.27.3。检查 [MyGo bf8401c](https://github.com/egoist/mygo/tree/bf8401c) 的源码、官方中文文档、示例和当时最新标签 v1.0.0-beta.11（3913640）。下文除特别说明外，框架测试和 CLI 来自 bf8401c。MyGo 为 MIT，仍在 beta，不能从 CLI 的短版本号推断提交。

- **阅读。** [markdown.View](https://github.com/egoist/mygo/blob/bf8401c/ui/markdown/view.go) 放进 ScrollView。Web 运行时是 markdown-it（html=false）加 KaTeX，不能直接采用 MyGo 全部默认扩展。按样本收敛表格、删除线、自动链接和软换行，关闭额外提示块、提及、脚注等。特别测行内格式 HTML 在 MyGo 被解释的问题，必要时按语法节点显示字面标签。OnLink 接管相对路径与锚点，外部只放行 http、https、mailto，GitHub 仓库链接转阅读入口，issue 留在浏览器。AnchorBlock 对齐 file-view.ts 的小写、保留字母数字下划线空格连字符、空格转横线和重复标题后缀。普通跳转、跨块选取及复制的官方测试通过。全包 TestViewFootnoteLinks 失败且单测复现，脚注不属于 Web 默认语法，不能据此宣称所有跳转可靠。
- **代码。** [editor.DiffView](https://github.com/egoist/mygo/blob/bf8401c/docs-zh/ui/diff-viewer.md) 和只读代码编辑器提供选区、按可见行排版及语法色。TestDiff 前缀测试通过。选合并视图，禁编辑、禁默认折叠差异上下文。用真实 Astro、TS、Go、TOML 和无扩展文件核对语言覆盖。若行匹配与 diffLines 不同，先用 Web 期望校验，再决定是否只复用绘制。不要为配色引入 Node。
- **图像。** [官方格式说明](https://github.com/egoist/mygo/blob/bf8401c/docs-zh/ui/image.md)。PNG/JPEG 用 DecodeBitmap，GIF 动画用 Video + NewGIFDecoder，WebP 注册 x/image/webp，SVG 用 ParseSVG 处理错误。框架图像相关选测通过。复杂 SVG、动画 WebP、AVIF、ICO 未证明等价，后两项需另接解码器。按真实样本验证纯 Go 或系统解码，并限制像素、帧数与解码内存。LoadImage 只取同快照资源，模拟 Web 临近视口 150px 加载，失败占位，不请求远端、不执行脚本、不解析外部引用，不把仓库路径传给本机文件加载器。
- **层次。** 实看 ArcMD 数学快照，侧栏用低对比背景分区，正文单独成面，数学块居中。另跑 [MyGo Notes](https://github.com/egoist/mygo/blob/bf8401c/examples/notes/main.go)，900×613 中选中行底色明显，标题和工具条分层。保留 Reader 的紧凑顶栏、安静底色、目录优先级、小图标、固定阅读宽度和空白，避免套入笔记编辑工具。正文以系统中文回退和约 1.75 行高起步，代码等宽。悬浮用轻底色，选中同时用侧标和字重，键盘焦点独立描边，增删保留符号。
- **布局与动作。** 直接用 model.ts 的 layout 作断言。宽屏每级 220、正文争取 700、至少 420，放不下时早期层级并入 280 的树。小于 700 时单列，打开文件或阅读全屏隐藏导航。原生以 DIP 起算，用 699/700/701 和深层路径测边界。ui.Split 可约束面板，优先保留原自动布局，List 做可视行，ScrollView 分别记位置。切列做短位移动画，尊重减弱动态，快速连续选取取消旧过渡，滚动不等网络。主题跟随系统，快捷键走 ui.Shortcut 和平台 Cmd 映射，弹窗先接 Escape。Linux 原生窗口和键盘已测，触控板惯性、高 DPI 跨屏、系统剪贴板与输入法仍需实机。

## 数学排版（B，优先落地）

**选取 ArcMD 的纯 Go 排版核心和必要绘制代码。** [ArcMD 20652df](https://github.com/Ciao1019/ArcMD/tree/20652df) 的 go.mod 锁 MyGo beta.9。[internal/tex](https://github.com/Ciao1019/ArcMD/tree/20652df/internal/tex) 自行解析 TeX 子集，LayoutInline / LayoutWidth 通过 Measure 回调取得字形指标，产出 Box 和文字、线、路径等 Ops。没有可直接导入的独立数学库，Go 的 internal 边界也阻止跨仓库引用。

[math.go](https://github.com/Ciao1019/ArcMD/blob/20652df/internal/editor/math.go) 的测量、缓存和 paintFormula 绑定 Editor、textlayout、MyGo Painter；mathfonts.go 还连 PDF 和 x/image/sfnt。建议固定上游 SHA，连测试复制 tex 的排版部分，剥离编辑状态、PDF、OMML 与应用依赖，只适配测量、字形注册及绘制。保留 ArcMD MIT 版权声明，按 [来源清单](https://github.com/Ciao1019/ArcMD/blob/20652df/third_party/README.md) 保留相关 Textus 与 KaTeX 通知。实际嵌入 Main 常规/粗、Math 斜/粗斜、AMS 和 Size1 六份原版字体，附 SIL OFL 1.1 和保留字体名条款。KaTeX 的 JS 不参与原生绘制。

### 验证与复现

1. 在 ArcMD 临时副本运行 ARCMD_SNAPSHOT 指向临时目录的 app 数学测试。检查 reading、fractions、editing-dark、matrix-delimiters-2x 等画面，分数线、矩阵括号与积分可辨。筛选运行时 internal/tex 通过，app 的 TestMembershipMathRenderAndExport 因 PDF 提取文本断言失败。PDF 不在本次功能范围。未做全套 ArcMD 升级认证。
2. 在临时 internal/editor 包写测试，分别用 go.mod replace 指向 bf8401c 和独立 modfile 指向 beta.11。用 ui.NewTester 建 440×150 视图，markdown.View 启用 parser.ExtDollarMath。InlineMath 调 LayoutInline，将 W、Ascent、Descent 分别映射 Width、Height、Depth，在 r.Y + Ascent 画基线。Math 调 Layout 后用 ui.Box.Draw 和 p.Theme() 画。两个版本均通过，编译后的 beta.11 测试也在禁网沙箱内通过。这里只复用了编辑器内部方法，独立精简后的包还需回归。
3. 实看亮暗截图，中文“中文行内 $x^2$ 与 $\frac{a_1}{\sqrt{b}}$ 之后。”未缺字或裁切。前一式来自 Web 测试 README。14 DIP 正文下两式上/下占高分别 15.6/4、18.16/12.36 DIP。分式会撑高行，不能固定行盒。块式 `\int_0^1 x^2 dx = \frac{1}{3}\quad \begin{pmatrix}1&2\\3&4\end{pmatrix}` 在 20 DIP 为 199×55，两主题前景随正文变色。未接钩子时窗口只显示美元源码。框架 TestInlineMathCopy 通过，复制回带分隔符源码。
4. 从网站研究入口指向的 [电推进仓库 a4d16bc](https://github.com/Annouimo/electric-propulsion-lab/tree/a4d16bc) 全部 Markdown（含 archive）剔除三反引号围栏后，提取独占行双美元块 26 个。KaTeX renderToString 与两版探针均接受 26/26，后者检查 err 和 Op.Error。例见 archive/2026-12-07-before-projects/experiments/free_expansion/research.md 的方差、协方差表达式。该检查不能排除静默错排，未逐式比图。
5. 在 bf8401c 上 Go benchmark，字形已热，分式样本 20 DIP 重新 Layout 15.63 µs、6132 B、45 次分配，Editor.formula 同 ID 命中约 40 ns、零分配。后者走默认块字号，仅代表查缓存，不含绘制。建议按源码、行内/块、字号、可用宽度和字体版本限量缓存几何，主题只换画笔。缩放重新测量，离屏不持续重绘。

Web reading/markdown.ts 禁可信命令，限制 500 次展开和 20 em。ArcMD 有 64 层嵌套限制，语法与资源限制不等同。第二阶段补异常输入、宏、长矩阵、中文 text、断行与缩放样本，限制输入、操作数和分配，失败保留可复制源码及提示。若真实常用表达式缺口大，再评估离线 [MathJax TeX→SVG](https://docs.mathjax.org/en/latest/output/svg.html)，需额外 JS 执行环境、字形路径、SVG 兼容和基线适配，未实测。当前证据不支持引入第二套引擎或自研。

## AI 自主验证闭环

**实测环境可用，需要补工具。** Debian 13 amd64 原来的 go 命令不是 Go 编译器，也没有 DISPLAY。临时放入 Go 1.27.3、Xvfb、GTK 4.18.6、Graphene、Cairo script interpreter、LZO，使用已有 Noto CJK、X11 虚拟屏和 GSK_RENDERER=cairo。无窗口测试不用 Xvfb。临时依赖不随提交保留。

1. 在框架源码运行 go run ./cmd/mygo skills，列出 automation、maintenance、native-modules。应用内按 [官方入口](https://github.com/egoist/mygo/blob/bf8401c/cmd/mygo/template/shared/.agents/skills/mygo-skills/SKILL.md) 用 go tool mygo skills get automation。实用的 [CLI 指南](https://github.com/egoist/mygo/blob/bf8401c/cmd/mygo/skills/automation/SKILL.md) 也可由 mygo-automation skills 输出。
2. 复制 examples/counter-native，在 import 中加 `_ "github.com/egoist/mygo/plugins/automation"`，窗口改 540×400，末行换成含中文、加粗、链接、标题和行内美元式的 markdown.View。用同提交构建 ./plugins/automation/cmd/mygo-automation。下面是运行步骤，需在已有图形会话或虚拟屏执行，第二段用另一个终端。

```sh
MYGO_AUTOMATION=/tmp/probe.sock ./probe

mygo-automation open --socket /tmp/probe.sock
mygo-automation snapshot
mygo-automation screenshot before.png
mygo-automation press @e4 --settle
mygo-automation screenshot after.png
mygo-automation key Up --settle
mygo-automation key F12
mygo-automation screenshot inspector.png
```

3. 实际树含 button、disabled、link、heading。此次 @e4 是 Increment，按后 0→1，Reset 启用，前后 PNG 与差异一致。Up 到 2。F12 截图看见 Elements、Performance、Issues 和 Column/Row/Button，停靠面板挤窄内容使公式换行。Notes 的独立会话可读选中 treeItem。不要硬编码引用号，Markdown 自动 key 含内部状态，应用控件用明确 Key、Label，按角色和状态断言。截图另查裁切、字形和层次，元素树无法证明这些。
4. 实测 apptest 通过，ui 包 Inspector、Tree、Split、List、Selection、Automation 前缀选测通过。用 [ui.NewTester](https://github.com/egoist/mygo/blob/bf8401c/docs-zh/ui/testing.md) 的 Resize、SetDark、Advance、Image 做确定性布局回归，apptest 测假桌面菜单和窗口，真实系统再测剪贴板、焦点、缩放。beta.11 也单独复现脚注失败，行内公式复制通过。调试 socket 限本机临时目录，真实凭证不进树、记录或截图。发布探针设置环境变量后报告 mygo_noinspector，未创建 socket。

**建议的自主流程。** 把 Web 脚本里的路径、分支、预期文本、网络次数和夹具固化为同一组场景输入。先录 Web，再构建原生，按相同动作回放。逐步比较 SHA、路径、基准、可见控件、错误与请求，按宽度和主题并看截图。失败保留最小夹具、动作、前后图和树差异，先修首个分歧，再跑单例和全套。不要自动更新失败基准。无需人解释每次视觉差异，只有功能损失或产品契约变化才升级讨论。

## Web 性能基线

实测 AMD EPYC 9V74 云容器，限 2 核、8 GiB。Chromium 156.0.8078.79 headless，单页 1440×900，减弱动态，Playwright 驱动本地 preview 构建。三次独立新进程、新上下文，文件系统缓存未清，云主机有其他任务。下表为中位数和范围，适合定位成本，不作平台承诺。

|项目|结果|起止与统计范围|
|---|---|---|
|进程冷启动可操作|911 ms（810–1477）|launch 前至进入空工作区、自动点击打开并等到关闭按钮可见，含浏览器、CDP 与页面初始化，不含构建和起服务|
|真实 Website dev|树 2399 ms（2121–2460），首次 README 471 ms（339–845）|从同一上下文带参数导航到根 README 节点可见，再从程序点击到正文 h1 可见加两次动画帧，含网络|
|切换|首次 package.json 841 ms（834–870），回 README 50 ms（33–99）|点节点至代码 pre 或标题可见加两帧，未等全部着色完成|
|稳定内存|299 MiB（约 299–300）|README 显示后等 3 秒再观察 10 秒，末次取 CDP SystemInfo.getProcessInfo 所列 7 个 Chromium 进程的 /proc/PID/smaps_rollup PSS 之和|
|空闲 CPU|单核 1.3%（0.3–1.6%）|同一 10 秒窗口累计 cpuTime 增量除以墙钟时间。内存与 CPU 均含浏览器宿主和子进程，排除 Node、静态服务、测试控制器|

**压力样本，单次。** 在脚本树 one 的 src 下增加 2000 个引用 old 的 JS 项，README 换为标题 Long 和 4000 段“中文文档 abcdefghijklmnopqrstuvwxyz。”。模拟网络，导航到根可见 592 ms，Playwright 点击 src 到 main.js 可见 339 ms，点 README 到标题文本出现 225 ms。对 data-file 每帧加 120 px，跳过首帧，120 个间隔中位 16.7 ms、P95 17 ms、最大 114.7 ms。测的是脚本帧间隔，不能代表屏幕实际呈现或触控板惯性。

**建议验收目标。** 同机发布构建，冷启动到能响应打开动作中位 ≤600 ms，典型工作区全应用 PSS ≤150 MiB，稳定 60 秒单核平均 ≤0.5%。缓存切换 P95 ≤100 ms，2000 项展开 ≤150 ms，长文在 60 Hz 下 P95 ≤20 ms，定位超过 50 ms 的停顿。至少 10 次新进程、30 次热切换，固定快照和网络回放，真实网络另列。浏览器独占整套进程与原生整套进程比较只回答独立启动场景，已有浏览器另测增量。三端各自复跑，用同平台同口径，禁用检查器和录屏，分开记录网络等待、首屏、着色完成及峰值。上述预算尚未由原生成品证明。

## 工程、发布和第二阶段顺序

- 建议从 Reader dev 分支另开工作分支，在 native/ 放独立 Go module、入口与按需拆分的 internal 包。根 npm 包、Website 锁定和现有 CI 不动。Go 标准库优先，TOML 解析器须能保留声明顺序。提交 go.mod、go.sum、mygo.json 和授权文件，框架与 tool 统一锁 beta.11。升级单独提交，重跑 Markdown、公式、树、CLI 和包检查。复用现有测试数据与预期，TypeScript 留作对照，不嵌入运行时。
- **实测打包陷阱。** 用源码 CLI 构建 beta.11 的独立最小程序，默认 deb 额外依赖 WebKitGTK。按 ArcMD 的 mygo.json 显式设 `"linux":{"webview":false}` 后重建，dpkg-deb -f 查看 Depends 仅剩 libgtk-4-1 (>= 4.14)。产出 11.9 MB 可执行文件、desktop、tar.gz、deb、rpm、PKGBUILD。此大小只代表探针。应用只用 Content: ui.View，不创建网页窗口。
- 按 [分发文档](https://github.com/egoist/mygo/blob/bf8401c/docs-zh/distribution.md) 在对应系统跑 go tool mygo build。Linux 测 X11/Wayland 和 GTK 最低版本，Windows 测 exe、安装程序、中文字体及每屏 DPI，macOS 测 app/DMG、Cmd、Retina、签名和公证。未实测 Windows、macOS、实际安装卸载或签名。先交可本地验收的包与校验和，发行凭证由发布环境提供，不以跨编译代替实机验证。
- **实施顺序与退出条件**
  1. 固定上述双仓版本和夹具。将 [Core 测试](../../test) 转为 Go 表驱动用例，先过撤权、限流、截断树、路径、缓存、比较，再接真实公开库。
  2. 优先把公式适配从 Editor 拆出，同步跑中文选区、锚点、图片格式、长文、代码与差异，逐式并看 Web。未补齐的能力保留为失败用例。
  3. 接入工作区、导航、历史图和工程状态，重放上表，覆盖空、慢、失败、恢复、深浅、宽窄、键盘与重复切换。速度和内存退化用采样定位，确认无后台轮询。
  4. 在干净 runner 复建和安装，确认无 WebView 依赖、无调试入口、凭证不泄露、链接能回落到原站。交包和验收摘要，原 Web 保持可用。仅在成品验收后另议切换。

package ui

// 采用 MyGo 原生窗口与组件，充分发挥桌面环境的布局、输入和系统集成能力。
// 以原 Reader 的信息组织与阅读体验为参考，不要求像素级复刻。
// ArcMD 是视觉与交互品质标杆，不是外观模板；实际运行并对照其排版与界面细节。
// Huncrow 是同框架原生应用的性能参考：https://huncrow.com/zh-hans/
// 官方网站源码 d7b28c41 宣传约 42 ms 冷启、80 MB 内存及 120 fps，
// 这些是上游公布的数据，未独立实测，不直接作为 Arbor 验收门禁。
// 重视冷启动、稳定内存、空闲 CPU、阶段切换及长文滚动；分别测量首帧和
// 真实仓库可交互就绪时间，注明平台、硬件、仓库、缓存状态及统计口径。
// 优先让必要内容可读可操作，非必要历史图和正文等按需加载，避免重复工作。
// 空闲不主动轮询或无意义重绘，不为追求数字引入复杂架构。
//
// 界面安静、紧凑、精致、流畅，语义树的信息层次与中英文混排优先。
// 克制背景、边界、强调色和 Diff 色彩，统一字体、间距、图标及状态反馈，
// 参考 Huncrow 的统一主题 Palette，不建设多套主题系统。
// 文件及目录图标采用 Huncrow 所用的 Material Icon Theme 上游 MIT SVG 资源，
// 按真实名称、完整文件名及扩展名识别，保留自身颜色，按需解析复用。
// 仅嵌入所需资源并保留授权声明，不直接移植 Huncrow 的 AGPL 应用代码。
// 图标表达文件类型，文字和变化标记表达 Git 状态，避免混淆。
// 下一轮打磨保留首版统一配色与原生阅读组件，检查明暗主题下状态色、对比度与排版。
// 明暗主题均须实际检查。短暂过渡服务于空间连续性和即时反馈，可被打断，
// 遵循系统减少动态效果设置，不阻碍操作。
// AI 自主设计、运行、截图对照并迭代；功能完成不等于视觉完成。

// 单排顶栏只保留仓库选择、平铺的分支阅读单元、获取更新三个区域。
// 每个分支单元在同一行呈现真实分支名和当前语义阶段标题，分支名较弱，标题为主。
// 压缩顶栏高度与不必要的内边距，保留阶段箭头与二维导航。
// 不将分支选择与 Commit 选择拆成两个控件，不建设双排顶栏。
// 选中单元明确高亮，其他分支也显示各自阅读阶段；宽度与排列尽量稳定。
// 单击其他分支恢复其阅读现场；左右键、横向滑动切换分支，
// 上下键、纵向滑动及单元内上下箭头切换当前分支的相邻阶段。
// 阶段导航长期保留；键盘与手势限定在合适的焦点或指针区域，不干扰正文。
// 分支较多时横向容纳，保证当前分支可见，不自动按更新时间重排。
// 获取更新一次同步当前仓库所有分支；不增加单独刷新或比较按钮。
// 点击当前分支可进入历史图，取消状态栏重复的历史入口。
// 阶段序号、日期、SHA 等辅助信息适当弱化；完整 summary 应方便阅读，
// 不长期截断为一行，也不为其引入复杂面板或增加常驻工具栏。
//
// 保留完整分支与版本面板作为低频操作，通过原生菜单或其他就近入口访问，
// 不单独占据主界面高频按钮。面板以真实多分支 Git 图为基础，突出语义节点、
// 合并和分支头，弱化但保留普通提交，不建设折叠分组或任意两版本比较。
// 图的具体布局、入口、快捷键与手势反馈由 AI 实测优化。
//
// 只面向桌面端，不建设移动端适配。语义文件树默认占据整个主工作区，
// 打开文件进入覆盖整个工作区的独立阅读层，顶栏版本导航保留；
// 不挤压、重排列宽或破坏文件树状态，返回即恢复原工程阅读现场。
// Markdown 正文采用舒适阅读宽度；源码与左右分栏 Diff 充分利用工作区宽度。
// 文件阅读与工程结构共用单一窗口，不建设复杂多窗口管理。
// 根目录列与平铺关注列形成统一阅读空间，以轻分隔代替独立圆角卡片和厚边框。
// 根据实际内容及窗口空间分配合理的自然列宽，不机械等分；收敛行距、内边距及留白，
// 改善语义说明换行，避免因展开或版本变化频繁抖动。
// 无手动布局管理。以宽桌面窗口为主要使用场景，窄窗口仅保证基本可操作
// 和横向滚动，不为兼顾窄窗口牺牲正常窗口体验或专门投入适配。
// 保留第二版的整体布局、Git 状态色及统一阅读空间，仅细化视觉层次。
// 分支切换采用轻微横向过渡，阶段切换采用纵向过渡；工程树与正文阅读层的进入、
// 返回保持视觉连续性。选中、悬停、按下等状态反馈一致，动画可被打断，遵循系统减少动态效果。
// 获取更新及加载阶段时保留有效内容，局部反馈进度；不以空白工作区作为过渡。
// 第二版 Linux 实测启动至树约 259 ms、PSS 64.2 MiB，短时静置 CPU 未检测到增量；
// 当前资源表现已足够好，保持优势即可。优先改善实际可见的阶段切换、目录动画
// 和长文滚动不稳定，避免仅缩短动画或为数字引入复杂设施；macOS 实际体验优先。
// 低频操作就近放入菜单、
// 上下文操作或系统快捷键，不建设永久可见的通用文件工具栏。
// 有变化时才呈现相关差异操作；不为低频功能占用主界面。
// 保留文本及路径复制、原始文件树阅读入口；适用时可打开对应远程文件链接。
// 不建设全库搜索、独立阅读历史、收藏书签及复杂设置系统。
import (
	"fmt"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"math"
	"os"

	"time"
)

type palette struct{ bg, paper, line, ink, muted, accent, tint, hover, green, red, amber s.Color }

func colors(dark bool) palette {
	h := s.Hex
	if dark {
		return palette{h("#181b20"), h("#1e2228"), h("#343941"), h("#e3e7ec"), h("#9ea8b6"), h("#80d5c9"), h("#203e3c"), h("#2b313a"), h("#76ce97"), h("#f39492"), h("#e5b673")}
	}
	return palette{h("#f6f7f9"), h("#ffffff"), h("#e3e7eb"), h("#242e3a"), h("#697786"), h("#08776e"), h("#e1f3ef"), h("#edf1f5"), h("#188150"), h("#c5474e"), h("#ab6611")}
}

var feedback = ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true})

func row(label string, click func(), c palette) ui.Element {
	return ui.Row().Role(ui.RoleButton).Focusable().Label(label).OnClick(click).Style(s.Align(s.Center), s.Gap(6), s.Radius(6), s.Padding(6, 9), feedback, s.Cursor(s.CursorPointer), s.Hover(s.Background(c.hover)), s.Pressed(s.Background(c.tint)), s.Focused(s.Background(c.tint)))
}
func label(v string, size float32, color s.Color) ui.Element {
	return ui.Text(v).Style(s.FontSize(size), s.TextColor(color))
}
func small(v string, fn func(), c palette) ui.Element {
	return row(v, fn, c).Children(func() { label(v, 13, c.ink).Style(s.NoWrap(true)) })
}
func space() { ui.Box().Style(s.Grow(1)) }
func (a *App) View() {
	a.ctx = ui.Current()
	light, dark := ui.LightTheme().WithAccent(colors(false).accent), ui.DarkTheme().WithAccent(colors(true).accent)
	a.ctx.SetThemes(light, dark)
	if os.Getenv("ARBOR_DARK") == "1" {
		a.ctx.SetTheme(dark)
	}
	ui.Shortcut(0, ui.KeyEscape, a.back)
	ui.Shortcut(ui.Cmd, ui.KeyO, a.manage)
	ui.Shortcut(ui.Cmd, ui.KeyG, a.historyPanel)
	ui.Shortcut(ui.Cmd, ui.KeyR, func() {
		if a.panel.Peek() == "" {
			a.load(a.project, true)
		}
	})
	for key, d := range map[ui.Key][2]int{ui.KeyUp: {0, 1}, ui.KeyDown: {0, -1}, ui.KeyLeft: {-1, 0}, ui.KeyRight: {1, 0}} {
		ui.Shortcut(0, key, func() {
			if a.branch != nil && a.branch.File == "" {
				a.move(d[0], d[1])
			}
		})
	}
	ui.Dynamic(func() {
		c := colors(a.ctx.Theme().Dark)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(c.bg), s.TextColor(c.ink), s.FontSize(14)).Children(func() {
			ui.Dynamic(func() { a.rev.Get(); a.bar(c) })
			ui.Show(func() bool { return a.message.Get() != "" }, func() {
				ui.Row().Style(s.Padding(4, 14), s.Align(s.Center), s.Background(c.tint)).Children(func() {
					ui.Text(a.message).Style(s.Grow(1), s.FontSize(13), s.TextColor(c.ink), s.MaxLines(3)).Tooltip(a.message)
					small("关闭提示", func() { a.message.Set("") }, c)
				})
			})
			ui.Dynamic(func() {
				a.body.Get()
				switch a.panel.Get() {
				case "repos", "remove":
					a.manager(c)
				case "history":
					a.graph(c)
				default:
					if a.tree == nil {
						space()
						return
					}
					if a.branch.File != "" {
						a.document(c)
					} else {
						a.overview(c)
					}
					a.dx, a.dy = 0, 0
				}
			})
		})
	})
	a.ctx.After(0, a.start)
}
func (a *App) bar(c palette) {
	ui.Row().Style(s.Height(46), s.NoShrink(true), s.Padding(4, 10), s.Align(s.Center), s.Gap(9), s.Background(c.paper), s.BorderWidth(0, 0, 1, 0), s.BorderColor(c.line)).Children(func() {
		name := "Arbor"
		if a.project != nil {
			name = a.project.Name()
		}
		row("选择仓库", a.manage, c).Style(s.NoShrink(true), s.MaxWidth(func() float32 { return min(230, a.ctx.Size().Get().Width*.21) })).Children(func() {
			logo(24)
			label(name, 14, c.ink).Style(s.FontWeight(650), s.MaxLines(1)).Tooltip(name)
			chevron(false, false, c.muted)
		})
		ui.Box().Style(s.Width(1), s.Height(26), s.Background(c.line))
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Overflow(s.ScrollX), s.Gap(5), s.Align(s.Center)).OnScroll(a.scrollBranches).Children(func() {
			for _, b := range a.branches {
				selected := b == a.branch
				ink, sub := c.ink, c.muted
				el := ui.Row().Style(s.Width(func() float32 { return min(430, max(264, (a.ctx.Size().Get().Width-340)/float32(len(a.branches)))) }), s.Height(36), s.NoShrink(true), s.Align(s.Center), s.Radius(8), s.Gap(3))
				if selected {
					ink = c.accent
					sub = c.muted
					el.Style(s.Background(c.tint))
				}
				el.ContextMenu(func(m *ui.Menu) {
					m.Item("分支与版本").OnClick(a.historyPanel)
					m.Item("复制提交 SHA").OnClick(func() { a.copy(b.ID) })
				})
				el.Children(func() {
					title := a.title(b)
					row(b.Name, func() {
						if selected && a.pending == nil {
							a.historyPanel()
						} else {
							a.switchTo(b)
						}
					}, c).Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Padding(4, 10)).Tooltip(b.Name + " · " + title + "\n" + a.history.ByID[b.ID].Summary).Children(func() {
						label(b.Name, 12, sub).Style(s.MaxLines(1), s.MaxWidth(113), s.NoShrink(true))
						label(title, 13, ink).Style(s.Grow(1), s.MinWidth(0), s.MaxLines(1), s.FontWeight(600))
					})
					if selected {
						ui.Column().Style(s.Width(27), s.Padding(0, 3, 0, 0)).Children(func() {
							for _, v := range []struct {
								name string
								dir  int
							}{{"上一阶段", 1}, {"下一阶段", -1}} {
								end := b.Index() >= 0 && (b.Index()+v.dir < 0 || b.Index()+v.dir >= len(b.Stages))
								row(v.name, func() { a.move(0, v.dir) }, c).Disabled(func() bool { return end && a.status.Get() == "" }).Style(s.Height(17), s.Padding(0), s.Justify(s.Center)).Tooltip(v.name).Children(func() {
									chevron(v.dir > 0, false, c.accent)
								})
							}
						})
					}
				})
				if selected {
					ui.Watch(func() float32 { return a.ctx.Size().Get().Width }, func(_, _ float32) {
						a.ctx.After(16*time.Millisecond, func() {
							if el.Valid() && a.branch == b {
								el.ScrollIntoView(ui.ScrollIntoViewOptions{})
							}
						})
					})
				}
			}
		})
		ui.Dynamic(func() {
			if msg := a.status.Get(); msg != "" && msg != "读取阶段" && msg != "打开文件" {
				ui.Spinner()
				label(msg, 12, c.muted)
				if msg == "打开工作区" {
					return
				}
				small("取消", func() {
					if a.cancel != nil {
						a.cancel()
					}
				}, c)
			} else if a.project != nil {
				row("获取更新", func() { a.load(a.project, true) }, c).Style(s.NoShrink(true), s.BorderWidth(1), s.BorderColor(c.line)).Children(func() {
					if msg != "" {
						label("…", 18, c.accent)
						label(msg, 13, c.muted)
					} else {
						label("↻", 18, c.accent)
						label("获取更新", 13, c.ink)
					}
				})
			}
		})
	})
}
func (a *App) scrollBranches(e ui.ScrollEvent) bool {
	if e.Momentum || time.Since(a.wheel) < 240*time.Millisecond {
		return true
	}
	x, y := float64(e.DX), float64(e.DY)
	if math.Max(math.Abs(x), math.Abs(y)) < 2 {
		return true
	}
	a.wheel = time.Now()
	if math.Abs(x) > math.Abs(y) {
		a.move(int(math.Copysign(1, x)), 0)
	} else {
		a.move(0, -int(math.Copysign(1, y)))
	}
	return true
}
func (a *App) manager(c palette) {
	ui.ScrollView().Style(s.Grow(1), s.Align(s.Center), s.Padding(55, 24)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(620), s.Gap(14), s.Padding(28), s.Background(c.paper), s.Radius(14), s.BorderColor(c.line), s.BorderWidth(1)).Children(func() {
			if a.panel.Peek() == "remove" && a.target != nil {
				label("移除 "+a.target.Name()+"？", 20, c.ink)
				label("将删除 Arbor 管理的本地裸仓库及阅读位置。远程仓库不受影响。", 14, c.muted)
				ui.Row().Style(s.Gap(10)).Children(func() { ui.Button("取消").OnClick(a.back); ui.Button("确认移除").OnClick(a.remove) })
				return
			}
			ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
				logo(36)
				label("Arbor", 22, c.ink).Style(s.FontWeight(650))
				space()
				if a.project != nil {
					small("返回", a.back, c)
				}
			})
			label("添加远程 Git 仓库。首次完整下载，之后可离线阅读。", 14, c.muted)
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.TextInput(a.draft).Placeholder("owner/repo、HTTPS 或 SSH 地址").OnSubmit(a.add).Style(s.Grow(1), s.Height(38)).Label("远程地址").AutoFocus()
				ui.PrimaryButton("添加仓库").OnClick(a.add).Style(s.Height(38))
			})
			if a.state == nil {
				return
			}
			for _, p := range a.state.Projects {
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					row(p.Name(), func() { a.load(p, false) }, c).Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Column().Style(s.Gap(4)).Children(func() {
							label(p.Name(), 15, c.ink).Style(s.FontWeight(600))
							label(p.URL, 12, c.muted).Style(s.MaxLines(1))
						})
					})
					small("移除", func() {
						if !a.busy() {
							a.target = p
							a.panel.Set("remove")
						}
					}, c)
				})
			}
		})
	})
}
func (a *App) statusLine(c palette) {
	b := a.branch
	h := a.history.ByID[b.ID]
	ui.Row().Style(a.sceneMotion(), s.MinHeight(32), s.NoShrink(true), s.Padding(1, 14), s.Gap(10), s.Align(s.Center)).Children(func() {
		v := fmt.Sprintf("%d / %d", len(b.Stages)-b.Index(), len(b.Stages))
		if b.Index() < 0 {
			v = "固定快照"
		}
		label(v, 12, c.muted)
		label(h.Date+"   "+h.ID[:8], 12, c.muted).Tooltip(h.ID)
		if h.Summary == "" {
			space()
		} else {
			ui.ScrollView().Style(s.Grow(1), s.MinWidth(0), s.MaxHeight(86), s.Padding(4, 2)).Children(func() { label(h.Summary, 12, c.ink).Style(s.Width(s.Fill)).Tooltip(h.Summary) })
		}
		if a.tree.Before != "" {
			counts(a.tree.Nodes["."], c)
		}
		text := "原始树"
		if b.Raw {
			text = "语义树"
		}
		small(text, func() { a.remember(); a.detach(); b.Raw = !b.Raw; a.render() }, c)
	})
}

// Keep the large reading surface sharp at rest. The leading strip carries
// direction while changed rows move between their own matched positions.
func (a *App) sceneMotion() s.Attr {
	return s.Of(s.Enter(s.X(a.dx), s.Y(a.dy), s.Opacity(.72)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 165 * time.Millisecond}, Pose: true, Opacity: true}))
}

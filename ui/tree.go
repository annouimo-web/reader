package ui

import (
	"embed"
	"fmt"
	"github.com/annouimo-web/reader/navigation"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"path"
	"strings"
	"time"
)

//go:embed icons/*.svg
var icons embed.FS
var parsed = map[string]*ui.SVG{}

// 保留现有彩色目录图标，优先参考 Material Icon Theme 上游名称与扩展名映射扩大覆盖。
// 图标颜色由类型决定，不随机分配，也不随 Git 状态改变；未知名称自然回退。
func icon(n *navigation.Node, size float32) {
	f := strings.ToLower(path.Base(n.Path))
	k := strings.TrimPrefix(path.Ext(f), ".")
	fallback := "document"
	if n.Dir {
		fallback = "folder-base"
		k = "folder-" + strings.TrimPrefix(f, ".")
		if kind := map[string]string{"navigation": "views", "reading": "lib", "repository": "database", "workspace": "core", "scripts": "scripts", "ui": "ui", "licenses": "config", "docs": "docs", "test": "test", "tests": "test", "icons": "images", "src": "src", "app": "app", "fonts": "font"}[f]; kind != "" {
			k = "folder-" + kind
		}
	} else {
		if t := map[string]string{"readme.md": "readme", "license": "license", "go.mod": "go-mod", "go.sum": "go-mod", ".gitignore": "git", "dockerfile": "docker"}[f]; t != "" {
			k = t
		} else if t := map[string]string{"md": "markdown", "ts": "typescript", "js": "javascript", "mjs": "javascript", "rs": "rust", "py": "python", "tsx": "react", "jsx": "react", "png": "image", "jpg": "image", "webp": "image", "gif": "image", "yml": "yaml"}[k]; t != "" {
			k = t
		}
	}
	img := parsed[k]
	if img == nil {
		b, err := icons.ReadFile("icons/" + k + ".svg")
		if err != nil {
			b, _ = icons.ReadFile("icons/" + fallback + ".svg")
		}
		img, _ = ui.ParseSVG(b)
		if img != nil {
			parsed[k] = img
		}
	}
	if img != nil {
		ui.Image(img).Style(s.Width(size), s.Height(size), s.NoShrink(true))
	}
}
func logo(z float32, c palette) {
	ui.Box().Style(s.Width(z), s.Height(z), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, c.accent, z*.25)
		for _, x := range []float32{.21, .53} {
			p.Fill(ui.Rect{X: r.X + x*z, Y: r.Y + .25*z, W: z * .26, H: z * .5}, c.paper, z*.045)
		}
		p.Line(r.X+.6*z, r.Y+.36*z, r.X+.72*z, r.Y+.36*z, 1.5, c.accent)
	})
}
func chevron(up, side bool, col s.Color) {
	ui.Box().Style(s.Width(10), s.Height(17), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		x, y := r.X+5, r.Y+6
		if side {
			p.StrokePolyline([][2]float32{{x - 2, y - 4}, {x + 2, y}, {x - 2, y + 4}}, 1.5, col)
			return
		}
		v := float32(1.7)
		if up {
			v = -v
		}
		p.StrokePolyline([][2]float32{{x - 4, y - v}, {x, y + v}, {x + 4, y - v}}, 1.5, col)
	})
}
// 目标：文件名称和目录名称按真实 Git 状态着色（新增绿、修改琥珀、删除红，
// 删除文件可带删除线；仍存在但内部有变化的目录为修改色）。关注列入口用箭头表达，
// 不再用强调色覆盖名称的 Git 状态。语义变化单独表达，图标保留类型色。
// 文件优先显示增删行数，折叠目录显示后代文件数量，展开后避免重复汇总；
// 未知或二进制行数不伪造为零。两个根元数据 TOML 始终弱化。
func counts(n *navigation.Node, c palette) {
	for i, v := range n.Counts {
		if v > 0 {
			prefix := []string{"+", "~", "−"}[i]
			if n.Change.Kind == "R" {
				prefix = "↗"
			}
			text := prefix
			if n.Dir {
				text += fmt.Sprint(v)
			}
			label(text, 12, []s.Color{c.green, c.amber, c.red}[i]).Style(s.FontWeight(650))
		}
	}
}
// 关注列共用轻量阅读空间；无 columns 时同样保持紧凑的工程全貌，
// name 与 method 就近排版，原始路径按需查看，不将三者横向分散到整个窗口。
func (a *App) overview(c palette) {
	a.statusLine(c)
	b := a.branch
	a.columns = map[string]*ui.ScrollState{}
	horizontal := ui.NewScrollState()
	a.horizontal = horizontal
	nodes := a.tree.Columns
	if b.Raw {
		nodes = nodes[:1]
	}
	width := func() float32 {
		w := a.ctx.Size().Get().Width - 24
		return max(208, min(360, (w-10*float32(len(nodes)-1))/float32(len(nodes))))
	}
	ui.Row().TrackScroll(horizontal).Style(s.Padding(0, 12, 12), s.Grow(1), s.MinHeight(0), s.Gap(10), s.Overflow(s.ScrollX)).Children(func() {
		for i, n := range nodes {
			w := width
			if len(nodes) == 1 {
				w = func() float32 { return max(320, a.ctx.Size().Get().Width-24) }
			}
			a.column(c, n, i, w)
		}
	})
	a.ctx.After(time.Millisecond, func() { horizontal.ScrollTo(b.X, 0) })
}
func (a *App) column(c palette, n *navigation.Node, i int, width func() float32) {
	b := a.branch
	change := ui.NewSignal(0)
	sc := ui.NewScrollState()
	a.columns[n.Path] = sc
	ui.Column().Style(s.Width(width), s.Height(s.Fill), s.NoShrink(true), s.Background(c.paper), s.BorderWidth(1), s.BorderColor(c.line), s.Radius(10)).Children(func() {
		ui.Column().Style(s.Padding(13, 13, 11), s.Gap(5), s.BorderWidth(0, 0, 1, 0), s.BorderColor(c.line)).Tooltip(n.Path).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(7)).Children(func() {
				if i == 0 {
					logo(18, c)
				} else {
					icon(n, 19)
				}
				v := n.Label(b.Raw)
				if i == 0 && (b.Raw || v == ".") {
					v = a.project.Name()
				}
				label(v, 15, c.ink).Style(s.Grow(1), s.FontWeight(650))
				if i != 0 {
					counts(n, c)
				}
			})
			if !b.Raw {
				details(n, c)
			}
		})
		ui.ScrollView().TrackScroll(sc).Style(s.Grow(1), s.MinHeight(0), s.Padding(7, 6, 20)).Children(func() {
			ui.Dynamic(func() {
				change.Get()
				a.children(c, n, 0, change)
			})
		})
	})
	a.ctx.After(time.Millisecond, func() { sc.ScrollTo(0, b.Columns[n.Path]) })
}
func details(n *navigation.Node, c palette) {
	if n.Info != n.Prior {
		v := n.Prior.Name + "  " + n.Prior.Method
		if strings.TrimSpace(v) == "" {
			v = "新增语义"
		} else {
			v = "原 · " + v
		}
		label(v, 12, c.amber)
	}
	if n.Method != "" {
		label(n.Method, 12, c.muted)
	}
}
// 默认展开依据整列实际可用空间和文字换行高度，而非各目录独立估算。
// 兼顾宏观结构、语义与变化优先，保留 leaf 和用户主动展开/折叠的行为。
// 展开、折叠与版本演进时，稳定身份的节点平滑移动，新旧节点自然出现、消失；
// 不因过渡阻断连续操作或破坏阅读位置。
func (a *App) children(c palette, parent *navigation.Node, depth int, change *ui.Signal[int]) {
	b := a.branch
	var compact []*navigation.Node
	indent := float32(min(depth, 7) * 13)
	wide := (len(a.tree.Columns) == 1 || b.Raw) && a.ctx.Size().Get().Width >= 810
	for _, child := range parent.Children {
		n := child
		if (!b.Raw || n.Path == "semantic.toml" || n.Path == "commits.toml") && n.Compact(b.File) && !b.Open[n.Path] {
			compact = append(compact, n)
			continue
		}
		title := n.Label(b.Raw)
		for !b.Raw && n.Dir && !n.Column && n.Info == (navigation.Info{}) && len(n.Children) == 1 && n.Children[0].Dir && !n.Children[0].Column && n.Children[0].Info == (navigation.Info{}) {
			n = n.Children[0]
			title += "/" + path.Base(n.Path)
		}
		link := n.Column && !b.Raw
		open, ok := b.Open[n.Path]
		if !ok {
			// Keep a large changed directory discoverable without pushing its siblings off screen.
			free := a.ctx.Size().Get().Height - 210
			estimate := float32(len(n.Children)*32 + len(parent.Children)*30)
			open = (b.Raw || !n.Leaf) && (n.Changed() && (estimate <= free*2 || len(n.Children) < 10) || n.Marked && !b.Raw && (depth == 0 || estimate < free) && len(n.Children) < 22)
			if n.Column && b.Raw {
				open = false
			}
		}
		ink := c.ink
		if link {
			ink = c.accent
		}
		if n.Deleted {
			ink = c.red
		}
		p := n.Path
		el := row(p, func() {
			if link {
				a.locate(n)
				return
			}
			if n.Dir {
				b.Open[p] = !open
				change.Update(func(i int) int { return i + 1 })
			} else {
				a.read(p, "", false, false)
			}
		}, c)
		el.Style(s.Width(s.Fill), s.Padding(6, 6, 6, 6+indent), s.Gap(5), s.Align(s.Start)).Tooltip(p).ContextMenu(func(m *ui.Menu) { a.pathMenu(m, p, n.Deleted) })
		el.Children(func() {
			if n.Dir && !link {
				chevron(false, !open, c.muted)
			} else if n.Dir {
				label("→", 12, c.accent)
			} else {
				ui.Box().Style(s.Width(10))
			}
			icon(n, 16)

			text := ui.Column()
			text.Style(s.Grow(1), s.MinWidth(0), s.Gap(3))
			if wide {
				text.Style(s.Width(335-indent), s.Grow(0))
			}
			text.Children(func() {
				weight := 500
				if n.Dir || n.Name != "" && !b.Raw {
					weight = 600
				}
				label(title, 14, ink).Style(s.FontWeight(weight))
				if !b.Raw && !link && !wide {
					details(n, c)
				}
				if n.Change.Kind == "R" {
					label("← "+n.Change.Old, 11, c.muted)
				}
			})
			if wide {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
					if !b.Raw {
						details(n, c)
					}
				})
				if n.Name != "" || path.Dir(n.Path) != "." {
					label(n.Path, 12, c.muted).Style(s.MaxWidth(360), s.MaxLines(1)).Tooltip(n.Path)
				}
			}
			if n.Semantic && n.Info == n.Prior && !open && !b.Raw {
				label("语义", 11, c.amber)
			}
			if !open || !n.Dir || link {
				counts(n, c)
			}
		})
		if n.Dir && open && !link {
			a.children(c, n, depth+1, change)
		}
	}
	if len(compact) == 0 {
		return
	}
	ui.Row().Style(s.Wrap(true), s.Padding(4, 2, 5, 8+indent), s.Gap(3), s.Width(s.Fill)).Children(func() {
		for _, n := range compact {
			row(n.Path, func() {
				if n.Dir {
					b.Open[n.Path] = !b.Open[n.Path]
					change.Update(func(i int) int { return i + 1 })
				} else {
					a.read(n.Path, "", false, false)
				}
			}, c).Style(s.Padding(3), s.Gap(3), s.MaxWidth(s.Fill)).Tooltip(n.Path).ContextMenu(func(m *ui.Menu) { a.pathMenu(m, n.Path, n.Deleted) }).Children(func() {
				icon(n, 12)
				label(path.Base(n.Path), 11, c.muted).Style(s.Shrink(1))
				counts(n, c)
			})
		}
	})

}
func (a *App) locate(n *navigation.Node) {
	for i, col := range a.tree.Columns {
		if col == n {
			a.horizontal.ScrollTo(float32(i)*max(218, min(370, (a.ctx.Size().Get().Width-14)/float32(len(a.tree.Columns)))), 0, ui.Smooth)
			a.columns[n.Path].ScrollTo(0, 0, ui.Smooth)
			a.ctx.Toast(n.Path)
			return
		}
	}
}

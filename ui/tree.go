package ui

import (
	"embed"
	"fmt"
	"github.com/annouimo-web/reader/navigation"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"maps"
	"path"
	"strings"
	"time"
)

//go:embed icons/*.svg
var icons embed.FS
var folderIcons = map[string]string{
	"workflows": "ci", "workers": "cloudflare", "view": "views", "script": "scripts",
	"util": "utils", "utilities": "utils", "pages": "views", "layouts": "views",
	"templates": "views", "lib": "lib", "vendor": "lib", "assets": "resource",
	"media": "images", "static": "public", "resources": "resource", "examples": "examples",
	"packages": "lib", "projects": "project", "internal": "core", "cmd": "command",
	"bin": "scripts", "tools": "tools", "data": "database", "config": "config",
	"settings": "config", "build": "config", "dist": "archive", "archive": "archive",
	"tests_data": "test", "testdata": "test", "styles": "css", "components": "components",
	"font": "font", "git": "git", "github": "github", "navigation": "views",
	"reading": "lib", "repository": "database", "workspace": "core", "scripts": "scripts",
	"ui": "ui", "licenses": "config", "docs": "docs", "test": "test",
	"tests": "test", "icons": "images", "src": "src", "app": "app",
	"fonts": "font"}
var namedIcons = map[string]string{
	"package.json": "npm", ".gitmodules": "git", ".gitattributes": "git", "license.md": "license",
	"license.txt": "license", "readme": "readme", "go.work": "go-mod", "cargo.lock": "lock",
	"package-lock.json": "lock", "readme.md": "readme", "license": "license", "go.mod": "go-mod",
	"go.sum": "go-mod", ".gitignore": "git", "dockerfile": "docker"}
var extensionIcons = map[string]string{
	"ttf": "font", "otf": "font", "woff": "font", "woff2": "font",
	"csv": "table", "tsv": "table", "htm": "html", "mdx": "markdown",
	"markdown": "markdown", "cjs": "javascript", "cts": "typescript", "mts": "typescript",
	"jsonc": "json", "jsonl": "json", "h": "c", "cc": "cpp",
	"hpp": "cpp", "cxx": "cpp", "scss": "css", "less": "css",
	"jpeg": "image", "bmp": "image", "avif": "image", "ico": "image",
	"icns": "image", "tiff": "image", "md": "markdown", "ts": "typescript",
	"js": "javascript", "mjs": "javascript", "rs": "rust", "py": "python",
	"tsx": "react", "jsx": "react", "png": "image", "jpg": "image",
	"webp": "image", "gif": "image", "yml": "yaml"}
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
		if kind := folderIcons[strings.TrimPrefix(f, ".")]; kind != "" {
			k = "folder-" + kind
		}
	} else {
		if t := namedIcons[f]; t != "" {
			k = t
		} else if t := extensionIcons[k]; t != "" {
			k = t
		}
	}
	img := parsed[k]
	if img == nil {
		b, err := icons.ReadFile("icons/" + k + ".svg")
		if err != nil {
			k = fallback
			if cached := parsed[k]; cached != nil {
				ui.Image(cached).Style(s.Width(size), s.Height(size), s.NoShrink(true))
				return
			}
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
	if n.Metadata() {
		return
	}
	if !n.Dir {
		ch := n.Change
		if ch.Kind == "" {
			return
		}
		if ch.Known && (ch.Added > 0 || ch.Removed > 0) {
			if ch.Added > 0 {
				label(fmt.Sprintf("+%d", ch.Added), 11, c.green).Style(s.NoShrink(true))
			}
			if ch.Removed > 0 {
				label(fmt.Sprintf("−%d", ch.Removed), 11, c.red).Style(s.NoShrink(true))
			}
		} else {
			label(map[string]string{"A": "+", "D": "−", "M": "~", "R": "↗", "T": "⇄"}[ch.Kind], 12, nodeInk(n, c))
		}
		return
	}
	for i, v := range n.Counts {
		if v > 0 {
			text := []string{"+", "~", "−"}[i] + fmt.Sprint(v)
			label(text, 12, []s.Color{c.green, c.amber, c.red}[i]).Style(s.FontWeight(650))
		}
	}
}

// 关注列共用轻量阅读空间；无 columns 时同样保持紧凑的工程全貌，
// name 与 method 就近排版，原始路径按需查看，不将三者横向分散到整个窗口。
// 保持第二版多列与普通单列布局，改善各关注列标题区的视觉基准及正文起始关系，
// 不为机械对齐制造大段空白。区分列标题、目录/文件语义名称及说明的字重层次，
// 避免所有语义名称过粗。保留当前颜色、图标和紧凑排列。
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
	preferred := naturalWidths(nodes, b.Raw)
	strip := ui.Row().TrackScroll(horizontal)
	if len(nodes) == 1 {
		strip.Style(s.Justify(s.Center))
	}
	strip.Style(s.Grow(1), s.MinHeight(0), s.Background(c.paper), s.Overflow(s.ScrollX)).Children(func() {
		for i, n := range nodes {
			a.column(c, n, i, func() float32 { return fitWidth(preferred, i, a.ctx.Size().Get().Width) })
		}
	})
	a.ctx.After(time.Millisecond, func() { horizontal.ScrollTo(b.X, 0) })
}
func (a *App) column(c palette, n *navigation.Node, i int, width func() float32) {
	b := a.branch
	change := ui.NewSignal(0)
	sc := ui.NewScrollState()
	a.columns[n.Path] = sc
	ui.Column().Style(s.Width(width), s.Height(s.Fill), s.NoShrink(true), s.Background(c.paper), s.BorderWidth(0, 0, 0, float32(min(i, 1))), s.BorderColor(c.line)).Children(func() {
		ui.Column().Style(s.Padding(8, 10), s.Gap(3), s.BorderWidth(0, 0, 1, 0), s.BorderColor(c.line)).Tooltip(n.Path).Children(func() {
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
				label(v, 14, nodeInk(n, c)).Style(s.Grow(1), s.FontWeight(650))

			})
			if !b.Raw {
				details(n, c)
			}
		})
		viewport := ui.ScrollView().TrackScroll(sc)
		measured := ui.NewSignal(float32(0))
		ui.Watch(a.ctx.Size().Get, func(_, _ ui.Size) {
			a.ctx.After(16*time.Millisecond, func() {
				if viewport.Valid() {
					if h := viewport.LayoutBounds().H; h > 0 {
						measured.Set(h - 12)
					}
				}
			})
		})
		viewport.Style(s.Grow(1), s.MinHeight(0), s.Padding(4, 4, 14)).Children(func() {
			plan := ui.NewMemoFunc(func() map[*navigation.Node]bool {
				change.Get()
				size := a.ctx.Size().Get()
				available := measured.Get()
				if available <= 0 {
					available = size.Height - 138 - wrapped(n.Method, 12, width()-26)
				}
				return expansion(n, b, width(), available)
			}, maps.Equal[map[*navigation.Node]bool, map[*navigation.Node]bool])
			ui.Dynamic(func() {
				a.children(c, n, 0, change, plan.Get())
			})
		})
	})
	a.ctx.After(time.Millisecond, func() {
		if a.columns[n.Path] == sc {
			sc.ScrollTo(0, b.Columns[n.Path])
		}
	})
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
func (a *App) children(c palette, parent *navigation.Node, depth int, change *ui.Signal[int], expanded map[*navigation.Node]bool) {
	b := a.branch
	var compact []*navigation.Node
	indent := float32(min(depth, 7) * 13)
	for _, child := range parent.Children {
		n := child
		if n.Metadata() || (!b.Raw && n.Compact(b.File) && !b.Open[n.Path]) {
			compact = append(compact, n)
			continue
		}
		title := n.Label(b.Raw)
		for compressible(n, b.Raw) {
			n = n.Children[0]
			title += "/" + path.Base(n.Path)
		}
		link := n.Column && !b.Raw
		open := expanded[n]
		ink := nodeInk(n, c)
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
				a.read(p, "", n.Deleted && a.tree.Nodes[p] != n)
			}
		}, c)
		el.Style(s.Width(s.Fill), s.Padding(4, 6, 4, 5+indent), nodeMotion(a, n), s.Gap(4), s.Align(s.Start)).Tooltip(p).ContextMenu(func(m *ui.Menu) { a.pathMenu(m, p, n.Deleted) })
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
			text.Style(s.Grow(1), s.MinWidth(0), s.Gap(2))
			if b.Raw || len(a.tree.Columns) == 1 {
				text.Style(s.Grow(0), s.Shrink(1))
			}
			text.Children(func() {
				weight := 500
				if n.Dir || n.Name != "" && !b.Raw {
					weight = 600
				}
				label(title, 13, ink).Style(s.FontWeight(weight))
				if !b.Raw && !link {
					details(n, c)
				}
				if n.Change.Kind == "R" {
					label("← "+n.Change.Old, 11, c.muted)
				}
			})
			if n.Semantic && n.Info == n.Prior && !open && !b.Raw {
				label("语义", 11, c.amber)
			}
			if !open || !n.Dir || link {
				counts(n, c)
			}
		})
		if n.Dir && open && !link {
			a.children(c, n, depth+1, change, expanded)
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
					a.read(n.Path, "", n.Deleted && a.tree.Nodes[n.Path] != n)
				}
			}, c).Style(s.Padding(3), s.Gap(3), s.MaxWidth(s.Fill)).Tooltip(n.Path + " " + n.Change.Kind).ContextMenu(func(m *ui.Menu) { a.pathMenu(m, n.Path, n.Deleted) }).Children(func() {
				icon(n, 12)
				label(path.Base(n.Path), 11, c.muted).Style(s.Shrink(1))
				counts(n, c)
			})
		}
	})

}
func (a *App) locate(n *navigation.Node) {
	var offset float32
	widths := naturalWidths(a.tree.Columns, false)
	for i, col := range a.tree.Columns {
		if col == n {
			a.horizontal.ScrollTo(offset, 0, ui.Smooth)
			a.columns[n.Path].ScrollTo(0, 0, ui.Smooth)
			a.ctx.Toast(n.Path)
			return
		}
		offset += fitWidth(widths, i, a.ctx.Size().Get().Width)
	}
}
func nodeInk(n *navigation.Node, c palette) s.Color {
	switch {
	case n.Metadata():
		return c.muted
	case n.Deleted || n.Change.Kind == "D":
		return c.red
	case n.Added || n.Change.Kind == "A":
		return c.green
	case n.Counts != [3]int{} || n.Change.Kind != "":
		return c.amber
	}
	return c.ink
}

type rowKey struct {
	project, branch, path string
	dir, raw              bool
}

func nodeMotion(a *App, n *navigation.Node) s.Attr {
	return s.Of(s.Enter(s.Opacity(0), s.Y(-4)), s.Exit(s.Opacity(0)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond}, ExitDuration: 85 * time.Millisecond, Colors: true, Position: true, Opacity: true, Pose: true, Match: rowKey{a.project.Folder, a.branch.Name, n.Path, n.Dir, a.branch.Raw}}))
}

package ui

import (
	"github.com/annouimo-web/reader/workspace"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"strings"
	"time"
)

// 进一步参考 Huncrow 的 gitx/graph.go 和 app/gitgraph.go 的视觉与操作体验：
// 清晰的轨道排列、转折、连线和颜色，紧凑提交行，突出分支头、合并和当前阅读节点。
// 保留 Arbor 的语义阶段层次，普通提交弱化但真实可见，不虚构拓扑、不折叠分组。
// 长历史按需呈现，定位和滚动平滑；保持真实父子关系。
// 保留第二版图谱样式，使用确有多个活跃分支及复杂分叉、合并的仓库或夹具验证
// 轨道可辨识性、分支头定位、长历史滚动与语义节点选择；按实际问题细化留白。
// 参考实现思路，不直接移植 AGPL 代码。
func (a *App) graph(c palette) {
	if a.branch == nil {
		return
	}
	rows := a.history.Graph()
	selected := a.branch.ID
	at, lanes := 0, 1
	for i, r := range rows {
		if r.ID == selected {
			at = i
		}
		lanes = max(lanes, r.Lane+1)
	}
	var locate func(int)
	ui.Row().Style(s.Align(s.Center), s.Padding(3, 14), s.Gap(14)).Children(func() {
		small("‹  返回阅读", a.back, c)
		label("分支与版本", 16, c.ink).Style(s.FontWeight(650))
		label(a.project.Name(), 13, c.muted)
		space()
		small("当前版本", func() { locate(at) }, c)
		small("分支头", func() {
			for i, v := range rows {
				if v.ID == a.history.Heads[a.branch.Name] {
					locate(i)
					return
				}
			}
		}, c)
	})
	laneWidth := min(float32(21), 240/float32(lanes))
	list := ui.List(rows, func(r workspace.Row) string { return r.ID }, func(r workspace.Row, _ ui.ListRow) {
		bg, ink := c.paper, c.ink
		if r.ID == selected {
			bg = c.tint
			ink = c.accent
		}
		major := r.Title != "" || len(r.Heads) > 0 || len(r.Parents) > 1
		height := float32(28)
		if major {
			height = 34
			if r.Summary != "" {
				height = 47
			}
		}
		row(r.Label(), func() { a.selectCommit(r.ID) }, c).Style(s.Width(s.Fill), s.Height(height), s.Radius(0), s.Background(bg), s.Padding(0, 15), s.Gap(10), s.Hover(s.Background(c.hover))).Tooltip(r.ID + "\n" + r.Subject + "\n" + r.Summary).Children(func() {
			ui.Box().Style(s.NoShrink(true), s.Width(laneWidth*float32(lanes)+4), s.Height(s.Fill)).Draw(func(p *ui.Painter, box ui.Rect) {
				x := func(i int) float32 { return box.X + 8 + float32(i)*laneWidth }
				mid := box.Y + box.H/2
				color := func(i int) s.Color {
					return []s.Color{c.accent, s.Hex("#8280df"), s.Hex("#398fc9"), c.amber, c.green, c.red}[i%6]
				}
				for _, e := range r.Edges {
					y := box.Y
					if e.From == r.Lane {
						y = mid
					}
					left, right, bottom := x(e.From), x(e.To), box.Y+box.H
					if left == right {
						p.Line(left, y, right, bottom, 1.8, color(e.To))
						continue
					}
					var curve ui.Path
					bend := (bottom - y) * .58
					curve.MoveTo(left, y).CubeTo(left, y+bend, right, bottom-bend, right, bottom)
					p.StrokePath(&curve, 1.8, color(e.To))
				}
				if r.Incoming {
					p.Line(x(r.Lane), box.Y, x(r.Lane), mid, 1.8, color(r.Lane))
				}
				dot := func(radius float32, col s.Color) {
					p.Fill(ui.Rect{X: x(r.Lane) - radius, Y: mid - radius, W: radius * 2, H: radius * 2}, col, radius)
				}
				if r.ID == selected {
					dot(8, c.accent)
					dot(6, bg)
				}
				if major {
					dot(4.6, color(r.Lane))
				} else {
					dot(2.8, color(r.Lane))
				}
				if len(r.Parents) > 1 {
					dot(2.4, bg)
				}
			})
			if len(r.Heads) > 0 {
				label(strings.Join(r.Heads, " · "), 12, c.accent).Style(s.Background(c.tint), s.Padding(2, 7), s.MaxWidth(170), s.Radius(5), s.MaxLines(1))
			}
			if len(r.Parents) > 1 {
				label("合并", 12, c.amber)
			}
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				if major {
					label(r.Label(), 13, ink).Style(s.FontWeight(600), s.MaxLines(1))
					if r.Summary != "" {
						label(r.Summary, 12, c.muted).Style(s.MaxLines(1))
					}
				} else {
					label(r.Subject, 13, c.muted).Style(s.MaxLines(1))
				}
			})
			label(r.ID[:8]+"    "+r.Date, 12, c.muted).Style(s.NoShrink(true))
		})
	}).EstimatedRowHeight(30)
	locate = func(i int) { list.ScrollTo(i, s.Center, ui.Smooth) }
	list.Style(s.Grow(1), s.Width(s.Fill), s.Background(c.paper))
	a.ctx.After(time.Millisecond, func() { list.ScrollTo(at, s.Center) })
}

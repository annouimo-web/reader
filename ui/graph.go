package ui

import (
	"github.com/annouimo-web/reader/workspace"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"strings"
	"time"
)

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
	ui.Row().Style(s.Align(s.Center), s.Padding(8, 18), s.Gap(14)).Children(func() {
		small("‹  返回阅读", a.back, c)
		label("分支与版本", 16, c.ink).Style(s.FontWeight(650))
		label(a.project.Name(), 13, c.muted)
		space()
		label("选择提交以阅读固定快照", 12, c.muted)
	})
	laneWidth := min(float32(18), 240/float32(lanes))
	list := ui.List(rows, func(r workspace.Row) string { return r.ID }, func(r workspace.Row, _ ui.ListRow) {
		bg, ink := c.paper, c.ink
		if r.ID == selected {
			bg = c.tint
			ink = c.accent
		}
		major := r.Title != "" || len(r.Heads) > 0 || len(r.Parents) > 1
		height := float32(35)
		if major {
			height = 60
		}
		row(r.Label(), func() { a.selectCommit(r.ID) }, c).Style(s.Width(s.Fill), s.Height(height), s.Radius(0), s.Background(bg), s.Padding(0, 20), s.Gap(14), s.Hover(s.Background(c.hover))).Tooltip(r.ID + "\n" + r.Subject + "\n" + r.Summary).Children(func() {
			ui.Box().Style(s.Width(laneWidth*float32(lanes)+12), s.Height(s.Fill)).Draw(func(p *ui.Painter, box ui.Rect) {
				x := func(i int) float32 { return box.X + 8 + float32(i)*laneWidth }
				mid := box.Y + box.H/2
				color := func(i int) s.Color { return []s.Color{c.accent, c.amber, c.muted, c.green}[i%4] }
				for _, e := range r.Edges {
					y := box.Y
					if e.From == r.Lane {
						y = mid
					}
					p.StrokePolyline([][2]float32{{x(e.From), y}, {x(e.To), box.Y + box.H}}, 1.6, color(e.To))
				}
				if len(r.Heads) == 0 || hasIncoming(rows, r.ID) {
					p.Line(x(r.Lane), box.Y, x(r.Lane), mid, 1.4, color(r.Lane))
				}
				rad := float32(3)
				if major {
					rad = 5
				}
				p.Fill(ui.Rect{X: x(r.Lane) - rad, Y: mid - rad, W: rad * 2, H: rad * 2}, color(r.Lane), rad)
			})
			if len(r.Heads) > 0 {
				label(strings.Join(r.Heads, " · "), 12, c.accent).Style(s.Background(c.tint), s.Padding(4, 8), s.MaxWidth(170), s.Radius(5), s.MaxLines(1))
			}
			if len(r.Parents) > 1 {
				label("合并", 12, c.amber)
			}
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				if major {
					label(r.Label(), 14, ink).Style(s.FontWeight(600), s.MaxLines(1))
					if r.Summary != "" {
						label(r.Summary, 12, c.muted).Style(s.MaxLines(1))
					}
				} else {
					label(r.Subject, 13, c.muted).Style(s.MaxLines(1))
				}
			})
			label(r.ID[:8]+"    "+r.Date, 12, c.muted).Style(s.NoShrink(true))
		})
	}).EstimatedRowHeight(42)
	list.Style(s.Grow(1), s.Width(s.Fill), s.Background(c.paper))
	a.ctx.After(time.Millisecond, func() { list.ScrollTo(at, s.Center) })
}
func hasIncoming(rows []workspace.Row, id string) bool {
	for _, r := range rows {
		if r.ID == id {
			break
		}
		for _, p := range r.Parents {
			if p == id {
				return true
			}
		}
	}
	return false
}

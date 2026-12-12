package ui

import (
	"context"
	"github.com/annouimo-web/reader/reading"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"net/url"
	"strings"
	"time"
)

func (a *App) pathMenu(m *ui.Menu, p string, old bool) {
	id := a.tree.ID
	if old {
		id = a.tree.Before
	}
	m.Item("复制路径").OnClick(func() { a.copy(p) })
	m.Item("复制提交 SHA").OnClick(func() { a.copy(id) })
	base := strings.TrimSuffix(a.project.URL, ".git")
	base = strings.Replace(base, "git@github.com:", "https://github.com/", 1)
	base = strings.Replace(base, "ssh://git@github.com/", "https://github.com/", 1)
	if strings.HasPrefix(base, "https://github.com/") {
		kind := "/blob/"
		if (!old && a.tree.Files[p].ID == "") || (old && a.tree.Old[p].ID == "") {
			kind = "/tree/"
		}
		u := base + kind + id + "/" + (&url.URL{Path: p}).EscapedPath()
		m.Item("复制固定链接").OnClick(func() { a.copy(u) })
		m.Item("在 GitHub 打开").OnClick(func() { a.ctx.OpenURL(u) })
	}
}

// 保留首版已具备的原生 Markdown、源码及左右 Diff 阅读体验，不重做通用阅读设施。
// 验证进入/返回、差异折叠展开、选择复制和跨阶段滚动位置恢复，保证连续阅读。
func (a *App) document(c palette) {
	b, d := a.branch, a.doc
	diff := d != nil && d.Diff && b.Mode == "diff"
	ui.Row().Style(a.sceneMotion(), s.Padding(5, 14), s.Align(s.Center), s.Gap(9), s.Height(46)).Children(func() {
		small("‹  工程结构", a.back, c)
		label(b.File, 14, c.ink).Style(s.Grow(1), s.MaxLines(1), s.FontWeight(600)).Tooltip(b.File).ContextMenu(func(m *ui.Menu) { a.pathMenu(m, b.File, a.previous || d != nil && d.Kind == "D") })
		if d == nil {
			return
		}
		switch d.Kind {
		case "D":
			label("已删除 · 上一阶段", 12, c.red)
		case "A":
			label("新增", 12, c.green)
		case "R":
			label("原路径 "+d.From, 12, c.amber).Style(s.MaxWidth(220), s.MaxLines(1))
		case "上一阶段":
			label(d.Kind, 12, c.amber)
		}
		set := func(mode string) {
			a.remember()
			a.detach()
			b.Y = 0
			b.Mode = mode
			a.anchor = ""
			a.render()
		}
		if diff {
			small("收起上下文", func() {
				if a.source != nil && a.source.Diff != nil {
					a.source.Diff.CollapseAll()
				}
			}, c)
			label(a.tree.Before[:8]+"  →  "+a.tree.ID[:8], 12, c.muted)
			for _, v := range []struct {
				name string
				dir  int
			}{{"上一处", -1}, {"下一处", 1}} {
				small(v.name, func() {
					if a.source != nil {
						ds := a.source.Diff
						i, inside := ds.CurrentHunk()
						if !inside && v.dir < 0 {
							i++
						}
						if n := len(ds.Hunks()); n > 0 {
							ds.GoToHunk((i + v.dir + n) % n)
						}
					}
				}, c)
			}
		}
		if d.Diff {
			if diff {
				small("完整正文", func() { set("full") }, c)
			} else {
				small("左右差异", func() { set("diff") }, c)
			}
		}
		if d.Markdown && !diff {
			if b.Mode == "source" {
				small("预览", func() { set("full") }, c)
			} else {
				small("源码", func() { set("source") }, c)
			}
		}
		small("复制路径", func() { a.copy(b.File) }, c)
	})
	if d == nil {
		label("无法读取当前文件", 15, c.muted).Style(s.Padding(28))
		return
	}
	if d.Image == nil && (!d.Markdown || b.Mode == "source" || diff) {
		v := reading.ViewSource(d, diff)
		a.source = v
		y := b.Y
		a.ctx.After(time.Millisecond, func() {
			if a.source == v {
				v.Restore(y)
			}
		})
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	sc := ui.NewScrollState()
	a.paper = sc
	ui.ScrollView().TrackScroll(sc).Style(s.Grow(1), s.Align(s.Center), s.Padding(32, 26, 60), s.Background(c.paper)).Children(func() {
		if d.Image != nil {
			ui.Image(func() ui.ImageSource { return d.Image }).Style(s.MaxWidth(s.Fill))
			return
		}
		ui.Column().Style(s.MaxWidth(780), s.Width(s.Fill)).Children(func() {
			d.View(ctx, a.anchor, func(p, h string, old bool) { a.read(p, h, old) }, d.ID == a.tree.Before)
		})
	})
	if a.anchor == "" {
		y := float32(b.Y)
		a.ctx.After(10*time.Millisecond, func() {
			if a.paper == sc {
				sc.ScrollTo(0, y)
			}
		})
	}
}

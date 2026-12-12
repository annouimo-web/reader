package ui

import (
	"context"
	"fmt"
	"github.com/Annouimo/Arbor/navigation"
	"github.com/Annouimo/Arbor/reading"
	"github.com/Annouimo/Arbor/repository"
	"github.com/Annouimo/Arbor/workspace"
	"github.com/egoist/mygo/ui"
	"os"

	"path/filepath"
	"slices"
	"strings"
	"time"
)

type App struct {
	state                         *workspace.State
	project                       *workspace.Project
	repo                          repository.Repo
	history                       *workspace.History
	branches                      []*workspace.Branch
	branch                        *workspace.Branch
	tree                          *navigation.Snapshot
	doc                           *reading.Document
	source                        *reading.Source
	paper, horizontal             *ui.ScrollState
	columns                       map[string]*ui.ScrollState
	ctx                           *ui.Context
	rev, body                     *ui.Signal[int]
	panel, status, message, draft *ui.Signal[string]
	cancel                        context.CancelFunc
	seq                           int
	closed                        bool
	target                        *workspace.Project
	anchor                        string
	previous                      bool

	wheel   time.Time
	pending *workspace.Branch
	dx, dy  float32
}

func New() *App {
	return &App{rev: ui.NewSignal(0), body: ui.NewSignal(0), panel: ui.NewSignal(""), status: ui.NewSignal(""), message: ui.NewSignal(""), draft: ui.NewSignal("")}
}
func (a *App) start() {
	a.work("打开工作区", func(ctx context.Context) func() {
		s, err := workspace.Open()
		if err == nil {
			err = repository.Check(ctx)
		}
		return func() { a.restore(s, err) }
	})
}
func (a *App) restore(s *workspace.State, err error) {
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	a.state = s

	for _, p := range s.Projects {
		if p.Folder == s.Selected {
			a.load(p, false)
			return
		}
	}
	if len(s.Projects) > 0 {
		a.load(s.Projects[0], false)
	} else {
		a.panel.Set("repos")
	}
}
func (a *App) remember() {
	if a.branch == nil {
		return
	}
	b := a.branch
	if a.paper != nil {
		b.Y = float64(a.paper.Y())
	}
	if a.source != nil {
		b.Y = a.source.Scroll()
	}
	if a.horizontal != nil {
		b.X = a.horizontal.X()
	}
	for p, st := range a.columns {
		b.Columns[p] = st.Y()
	}
}
func (a *App) detach() {
	a.source = nil
	a.paper = nil
	a.horizontal = nil
	a.columns = nil
}
func (a *App) save() {
	if a.state != nil {
		if err := a.state.Save(); err != nil {
			a.message.Set(err.Error())
		}
	}
}
func (a *App) Close() {
	if a.closed {
		return
	}
	a.closed = true
	if a.cancel != nil {
		a.cancel()
	}
	a.remember()
	a.save()
}
func (a *App) refresh()   { a.rev.Update(func(i int) int { return i + 1 }); a.render() }
func (a *App) render()    { a.body.Update(func(i int) int { return i + 1 }) }
func (a *App) busy() bool { return a.status.Peek() != "" }

// Workers only own immutable inputs. A late callback cannot replace a newer scene.
// 下一轮须消除切换阶段时先清空再加载的生硬感：保留完整旧快照，
// 新快照（含当前文件及必要资源状态）准备好后再一致地替换版本标识、树和正文。
// 读取失败保留有效现场并说明原因；允许快速连续导航取消过期读取，
// 不让旧回调或过期动画覆盖新现场，不混用版本。远程同步与本地阅读的并发按实际安全边界处理。
func (a *App) work(label string, job func(context.Context) func()) {
	if a.cancel != nil {
		a.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.seq++
	seq := a.seq
	a.status.Set(label)
	a.message.Set("")
	go func() {
		done := job(ctx)
		a.ctx.Post(func() {
			if a.closed || a.seq != seq {
				return
			}
			a.status.Set("")
			if ctx.Err() != nil {
				a.pending = nil
				a.message.Set("已取消")
				return
			}
			done()
		})
	}()
}
func (a *App) manage() {
	if a.busy() {
		return
	}
	a.remember()
	a.save()
	a.detach()
	a.message.Set("")
	a.panel.Set("repos")
}
func (a *App) add() {
	if a.busy() || a.state == nil {
		return
	}
	url, e := repository.Remote(a.draft.Peek())
	if e != nil {
		a.message.Set(e.Error())
		return
	}
	for _, p := range a.state.Projects {
		if p.URL == url {
			a.load(p, false)
			return
		}
	}
	a.load(&workspace.Project{URL: url}, false)
}
func (a *App) remove() {
	if a.busy() {
		return
	}
	p := a.target
	if p == nil {
		return
	}
	s := a.state
	if p == a.project {
		a.project = nil
		a.branch = nil
		a.history = nil
		a.tree = nil
		a.branches = nil
		a.doc = nil
		s.Selected = ""
	}
	s.Projects = slices.DeleteFunc(s.Projects, func(v *workspace.Project) bool { return v == p })
	a.target = nil
	a.save()
	if err := os.RemoveAll(filepath.Join(s.Root, p.Folder)); err != nil {
		a.message.Set(err.Error())
	}
	a.panel.Set("repos")
	a.refresh()
}
func (a *App) load(p *workspace.Project, fetch bool) {
	if a.busy() || p == nil {
		return
	}
	a.remember()
	a.save()
	newRepo := p.Folder == ""
	root := a.state.Root
	r := repository.Repo{Dir: filepath.Join(root, p.Folder)}
	label := "正在读取"
	if newRepo {
		label = "正在克隆"
	} else if fetch {
		label = "正在同步"
	}
	a.work(label, func(ctx context.Context) func() {
		var err error
		var h *workspace.History
		if newRepo {
			r, err = repository.Clone(ctx, root, p.URL)
		} else if fetch {
			err = r.Fetch(ctx)
		}
		if err == nil {
			h, err = workspace.Load(ctx, r)
		}
		if err != nil && newRepo && r.Dir != "" {
			os.RemoveAll(r.Dir)
		}
		return func() {
			if err != nil {
				a.message.Set(err.Error())
				if a.project == nil {
					a.panel.Set("repos")
				}
				return
			}
			a.remember()
			warning := h.Warning
			var branches []*workspace.Branch
			var selected *workspace.Branch
			for _, name := range h.Branches {
				scene := p.Scenes[name]
				if scene != nil {
					scene = scene.Clone()
				}
				b, lost := h.Restore(name, scene)
				if lost {
					warning = name + " 历史已改写，已回到最新阶段"
				}
				branches = append(branches, b)
				if name == p.Current {
					selected = b
				}
			}
			if selected == nil {
				selected = branches[0]
				if p.Current != "" {
					warning = "原分支已删除，已切换到 " + selected.Name
				}
			}
			a.prepare(r, selected, warning, true, func() {
				if newRepo {
					p.Folder = filepath.Base(r.Dir)
					a.state.Projects = append(a.state.Projects, p)
					a.draft.Set("")
				}
				if fetch {
					a.ctx.Toast("已同步全部远程分支")
				}
				a.state.Selected = p.Folder
				a.project, a.repo, a.history, a.branches = p, r, h, branches
				p.Scenes = map[string]*workspace.Scene{}
				for _, b := range branches {
					p.Scenes[b.Name] = b.Scene
				}
			})
		}
	})
}

// Only local, immutable reads supersede one another. Fetch and clone serialize
// changes to repository membership and refs.
func (a *App) locked() bool { return a.busy() && a.pending == nil }
func (a *App) destination() *workspace.Branch {
	if a.pending != nil {
		return a.pending
	}
	return a.branch
}
func (a *App) switchTo(b *workspace.Branch) {
	if a.locked() {
		return
	}
	a.remember()
	a.navigate(b.Copy(), "")
}
func (a *App) move(x, y int) {
	if a.locked() || a.branch == nil || a.panel.Peek() != "" {
		return
	}
	a.remember()
	base := a.destination()
	if x != 0 {
		i := slices.IndexFunc(a.branches, func(b *workspace.Branch) bool { return b.Name == base.Name }) + x
		if i >= 0 && i < len(a.branches) {
			a.switchTo(a.branches[i])
		}
		return
	}
	next := base.Copy()
	if next.Move(y) {
		a.navigate(next, "")
	}
}
func (a *App) selectCommit(id string) {
	if a.locked() {
		return
	}
	a.remember()
	next := a.branch.Copy()
	warning := "侧线提交 · 独立快照"
	for _, b := range append([]*workspace.Branch{a.branch}, a.branches...) {
		if slices.Contains(b.Line, id) {
			next = b.Copy()
			warning = ""
			break
		}
	}
	next.ID = id
	next.Side = warning != ""
	next.Previous = false
	next.Mode = ""
	a.navigate(next, warning)
}
func (a *App) navigate(b *workspace.Branch, warning string) {
	if a.tree != nil && a.branch.Name == b.Name && a.tree.Before == b.ID {
		if node := a.tree.Nodes[b.File]; node != nil && node.Change.Kind == "R" {
			b.File = node.Change.Old
		}
	}
	a.pending = b.Copy()
	a.prepare(a.repo, b, warning, false, func() {
		for i, v := range a.branches {
			if v.Name == b.Name {
				a.branches[i] = b
				break
			}
		}
		a.project.Scenes[b.Name] = b.Scene
	})
}
func (a *App) prepare(r repository.Repo, b *workspace.Branch, warning string, loading bool, commit func()) {
	label := "读取阶段"
	if loading {
		label = "准备快照"
	}
	a.work(label, func(ctx context.Context) func() {
		t, err := navigation.Load(ctx, r, b.ID, b.Before())
		var d *reading.Document
		if err == nil {
			if t.Warning != "" {
				warning = t.Warning
			}
			if b.File != "" {
				if t.Files[b.File].ID == "" && !b.Previous {
					for _, n := range t.Nodes {
						if n.Change.Kind == "R" && n.Change.Old == b.File {
							b.File = n.Path
							break
						}
					}
				}
				if t.Files[b.File].ID == "" && t.Old[b.File].ID == "" {
					warning = "此阶段没有 " + b.File
					b.File = ""
					b.Y = 0
					b.Mode = ""
					b.Previous = false
				} else {
					if t.Files[b.File].ID == "" && t.Nodes[b.File] != nil && t.Nodes[b.File].Dir {
						b.Previous = true
					}
					d, err = reading.Read(ctx, r, t, b.File, b.Previous)
					if err != nil && loading && a.tree == nil {
						warning = err.Error()
						err = nil
						d = nil
						b.File = ""
						b.Mode = ""
						b.Y = 0
						b.Previous = false
					}
				}
			}
		}
		return func() {
			a.pending = nil
			if err != nil {
				a.message.Set(err.Error())
				return
			}
			a.remember()
			a.dx, a.dy = 0, 0
			if old := a.branch; old != nil && !loading {
				if old.Name != b.Name {
					a.dx = 18
					for _, v := range a.branches {
						if v.Name == old.Name {
							break
						}
						if v.Name == b.Name {
							a.dx = -18
							break
						}
					}
				} else {
					a.dy = 12
					if b.Index() > old.Index() {
						a.dy = -12
					}
					b.X, b.Columns, b.Open = old.X, old.Columns, old.Open
					if old.File == b.File {
						b.Y = old.Y
					}
				}
			}
			commit()
			a.detach()
			a.branch, a.tree, a.doc = b, t, d
			a.project.Current = b.Name
			a.anchor = ""
			a.previous = b.Previous

			if d != nil {
				setMode(b, d, "")
			}
			a.panel.Set("")
			a.message.Set(warning)
			a.refresh()
			a.save()
		}
	})
}
func setMode(b *workspace.Branch, d *reading.Document, anchor string) {
	if b.Mode == "" && d.Diff && anchor == "" {
		b.Mode = "diff"
	}
	if b.Mode == "diff" && !d.Diff {
		b.Mode = ""
	}
}
func (a *App) read(p, anchor string, previous bool) {
	if a.busy() || a.tree == nil {
		return
	}
	a.remember()
	b, t, r := a.branch, a.tree, a.repo
	a.work("打开文件", func(ctx context.Context) func() {
		d, e := reading.Read(ctx, r, t, p, previous)
		return func() {
			if e != nil {
				a.message.Set(e.Error())
				return
			}
			a.remember()
			a.detach()
			b.Mode = ""
			b.Y = 0
			b.File = p
			b.Previous = previous
			a.anchor, a.previous, a.doc = anchor, previous, d
			setMode(b, d, anchor)
			a.dx, a.dy = 16, 0
			a.render()
			a.save()
		}
	})
}
func (a *App) back() {
	if a.busy() {
		if a.cancel != nil {
			a.cancel()
		}
		return
	}
	if a.panel.Peek() == "remove" {
		a.panel.Set("repos")
		return
	}
	if a.panel.Peek() != "" {
		if a.project != nil {
			a.panel.Set("")
			a.render()
		}
		return
	}
	if a.branch != nil && a.branch.File != "" {
		a.remember()
		a.detach()
		a.dx, a.dy = -16, 0
		a.branch.File = ""
		a.branch.Y = 0
		a.branch.Mode = ""
		a.doc = nil
		a.previous = false
		a.branch.Previous = false
		a.save()
		a.render()
	}
}
func (a *App) historyPanel() {
	if a.history == nil || a.busy() {
		return
	}
	a.remember()
	a.detach()
	a.panel.Set("history")
}
func (a *App) title(b *workspace.Branch) string {
	c := a.history.ByID[b.ID]
	if c == nil {
		return "—"
	}
	return strings.TrimSpace(c.Label())
}
func (a *App) copy(v string) { a.ctx.WriteClipboard(v); a.ctx.Toast(fmt.Sprintf("已复制 · %s", v)) }

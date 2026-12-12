package ui

import (
	"context"
	"fmt"
	"github.com/annouimo-web/reader/navigation"
	"github.com/annouimo-web/reader/reading"
	"github.com/annouimo-web/reader/repository"
	"github.com/annouimo-web/reader/workspace"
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
	fileError                     string
	wheel                         time.Time
}

func New() *App {
	return &App{rev: ui.NewSignal(0), body: ui.NewSignal(0), panel: ui.NewSignal(""), status: ui.NewSignal(""), message: ui.NewSignal(""), draft: ui.NewSignal("")}
}
func (a *App) start() {
	s, err := workspace.Open()
	if err != nil {
		a.message.Set(err.Error())
		return
	}
	a.state = s
	if err = repository.Check(context.Background()); err != nil {
		a.panel.Set("repos")
		a.message.Set(err.Error())
		return
	}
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
				} else {
					a.render()
				}
				return
			}
			if newRepo {
				p.Folder = filepath.Base(r.Dir)
				a.state.Projects = append(a.state.Projects, p)
				a.draft.Set("")
			}
			if fetch {
				a.ctx.Toast("已同步全部远程分支")
			}
			a.state.Selected = p.Folder
			a.project = p
			a.repo = r
			a.history = h
			a.branches = nil
			a.branch = nil
			a.tree = nil
			warning := h.Warning
			scenes := map[string]*workspace.Scene{}
			for _, name := range h.Branches {
				b, lost := h.Restore(name, p.Scenes[name])
				if lost {
					warning = name + " 历史已改写，已回到最新阶段"
				}
				scenes[name] = b.Scene
				a.branches = append(a.branches, b)
				if name == p.Current {
					a.branch = b
				}
			}
			p.Scenes = scenes
			if a.branch == nil {
				a.branch = a.branches[0]
				if p.Current != "" {
					warning = "原分支已删除，已切换到 " + a.branch.Name
				}
			}
			a.panel.Set("")
			a.openStage(warning)
		}
	})
}
func (a *App) switchTo(b *workspace.Branch) {
	if a.busy() {
		return
	}
	a.remember()
	a.branch = b
	a.panel.Set("")
	a.openStage("")
}
func (a *App) move(x, y int) {
	if a.busy() || a.branch == nil || a.panel.Peek() != "" {
		return
	}
	if x != 0 {
		i := slices.Index(a.branches, a.branch) + x
		if i >= 0 && i < len(a.branches) {
			a.switchTo(a.branches[i])
		}
		return
	}
	a.remember()
	if a.branch.Move(y) {
		a.openStage("")
	}
}
func (a *App) selectCommit(id string) {
	if a.busy() {
		return
	}
	candidates := append([]*workspace.Branch{a.branch}, a.branches...)
	for _, b := range candidates {
		if slices.Contains(b.Line, id) {
			a.remember()
			a.branch = b
			b.ID = id
			b.Side = false
			b.Previous = false
			b.Mode = ""
			a.panel.Set("")
			a.openStage("")
			return
		}
	}
	// An unreferenced merged side commit remains readable without adding a branch.
	a.remember()
	a.branch.ID = id
	a.branch.Side = true
	a.branch.Previous = false
	a.branch.Mode = ""
	a.panel.Set("")
	a.openStage("侧线提交 · 独立快照")
}
func (a *App) openStage(warning string) {
	b := a.branch
	a.project.Current = b.Name
	a.doc = nil
	a.tree = nil
	a.previous = false
	a.anchor = ""
	a.fileError = ""
	a.refresh()
	a.save()
	r, id, before := a.repo, b.ID, b.Before()
	a.work("读取阶段", func(ctx context.Context) func() {
		t, e := navigation.Load(ctx, r, id, before)
		return func() {
			if e != nil {
				a.message.Set(e.Error())
				return
			}
			a.tree = t
			if t.Warning != "" {
				warning = t.Warning
			}
			if b.File != "" {
				if t.Nodes[b.File] == nil {
					for _, n := range t.Nodes {
						if n.Change.Kind == "R" && n.Change.Old == b.File {
							b.File = n.Path
							break
						}
					}
				}
				if n := t.Nodes[b.File]; (n != nil && !n.Dir) || (b.Previous && t.Old[b.File].ID != "") {
					a.read(b.File, "", b.Previous, true)
				} else {
					warning = "此阶段没有 " + b.File
					b.File = ""
					b.Y = 0
				}
			}
			a.refresh()
			if warning != "" {
				a.message.Set(warning)
			}
		}
	})
}
func (a *App) read(p, anchor string, previous, restore bool) {
	if a.busy() || a.tree == nil {
		return
	}
	a.remember()
	b, t, r := a.branch, a.tree, a.repo
	if !restore {
		b.Mode = ""
		b.Y = 0
	}
	b.File = p
	b.Previous = previous
	a.anchor = anchor
	a.previous = previous
	a.doc = nil
	a.fileError = ""
	a.work("打开文件", func(ctx context.Context) func() {
		d, e := reading.Read(ctx, r, t, p, previous)
		return func() {
			if e != nil {
				a.fileError = e.Error()
			} else {
				a.doc = d
				if b.Mode == "" && d.Diff && anchor == "" {
					b.Mode = "diff"
				}
				if b.Mode == "diff" && !d.Diff {
					b.Mode = ""
				}
			}
			a.render()
			a.save()
		}
	})
}
func (a *App) back() {
	if a.busy() {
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

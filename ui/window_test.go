package ui

import (
	"github.com/annouimo-web/reader/navigation"
	"github.com/annouimo-web/reader/workspace"
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
)

func TestWorkspace(t *testing.T) {
	a := New()
	root := &navigation.Node{Path: ".", Dir: true}
	dir := &navigation.Node{Path: "src", Dir: true, Column: true, Info: navigation.Info{Name: "源码"}}
	folder := &navigation.Node{Path: "src/view", Dir: true}
	folder.Children = []*navigation.Node{{Path: "src/view/main.go", Info: navigation.Info{Name: "应用入口"}}}
	dir.Children = []*navigation.Node{folder}
	root.Children = []*navigation.Node{dir}
	a.tree = &navigation.Snapshot{Columns: []*navigation.Node{root, dir}, Nodes: map[string]*navigation.Node{".": root}}
	a.project = &workspace.Project{URL: "https://example.org/r"}
	a.history = &workspace.History{ByID: map[string]*workspace.Commit{"12345678": {ID: "12345678", Title: "原生阅读"}}}
	a.branch = &workspace.Branch{Scene: workspace.NewScene(), Name: "dev", Stages: []string{"12345678"}}
	a.branch.ID = "12345678"
	a.branches = []*workspace.Branch{a.branch}
	tt := ui.NewTester(func() {
		a.ctx = ui.Current()
		ui.Dynamic(func() {
			a.body.Get()
			c := colors(a.ctx.Theme().Dark)
			ui.Column().Children(func() { a.bar(c); a.overview(c) })
		})
	}, 1050, 690)
	tt.Advance(time.Second)
	if !tt.HasText("源码") || tt.HasText("应用入口") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("src/view"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("应用入口") {
		t.Fatal(tt.Texts())
	}
	tt.SetDark(true)
	tt.Resize(880, 540)
	tt.Advance(time.Second)
	if !tt.HasText("应用入口") {
		t.Fatal("lost expansion")
	}
	if len(tt.Untracked()) != 0 || len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}

func TestColumnBudget(t *testing.T) {
	scene := &workspace.Branch{Scene: workspace.NewScene()}
	branch := func(p string) *navigation.Node {
		return &navigation.Node{Dir: true, Path: p, Marked: true, Children: []*navigation.Node{{Path: p + "/f", Info: navigation.Info{Method: "解释一行"}, Prior: navigation.Info{Method: "解释一行"}}}}
	}
	a, b, c := branch("a"), branch("b"), branch("c")
	b.Counts[1] = 1
	c.Counts[0] = 1
	c.Leaf = true
	c.Prior = c.Info
	root := &navigation.Node{Dir: true, Path: ".", Children: []*navigation.Node{a, b, c}}
	open := expansion(root, scene, 260, 145)
	if open[a] || !open[b] || open[c] {
		t.Fatalf("priority %v", open)
	}
	scene.Open["b"] = false
	scene.Open["c"] = true
	open = expansion(root, scene, 200, 80)
	if open[b] || !open[c] {
		t.Fatal("manual choice lost")
	}
	if wrapped("长说明 mixed 需要换行", 12, 45) <= wrapped("长说明 mixed 需要换行", 12, 300) {
		t.Fatal("wrapping ignored")
	}
}

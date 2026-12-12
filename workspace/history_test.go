package workspace

import (
	"github.com/annouimo-web/reader/navigation"
	"github.com/annouimo-web/reader/repository"
	"os"
	"path/filepath"
	"testing"
)

func TestStages(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	r := repository.Repo{Dir: dir}
	git := func(args ...string) string {
		t.Helper()
		s, e := r.Run(ctx, args...)
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	write := func(p, s string) {
		if e := os.WriteFile(filepath.Join(dir, p), []byte(s), 0600); e != nil {
			t.Fatal(e)
		}
	}
	git("init", "-b", "trunk")
	git("config", "user.name", "Test")
	git("config", "user.email", "test@example.org")
	write("commits.toml", "title='开始'")
	os.Mkdir(filepath.Join(dir, "src"), 0700)
	write("src/a", "A")
	write("old", "deleted")
	write("semantic.toml", "['.']\ncolumns=['src','src','ghost']\n[src]\nname='旧名'")
	git("add", ".")
	git("commit", "-m", "first")
	git("checkout", "-b", "side")
	write("feature", "a")
	write("commits.toml", "title='侧线'")
	git("add", ".")
	git("commit", "-m", "topic")
	git("checkout", "trunk")
	git("mv", "src/a", "src/b")
	git("rm", "old")
	write("semantic.toml", "['.']\ncolumns=['src','src','ghost']\n[src]\nname='新名'")
	git("commit", "-am", "rename")
	git("merge", "--no-ff", "side", "-m", "merge")
	write("x", "tail")
	git("add", ".")
	git("commit", "-m", "tail")
	h, e := Load(ctx, r)
	if e != nil {
		t.Fatal(e)
	}
	b, _ := h.Restore("trunk", nil)
	if len(b.Stages) != 3 || len(h.Graph()) != 5 || h.ByID[b.Stages[2]].Title != "开始" {
		t.Fatalf("%v", b)
	}
	b.Move(1)
	if h.ByID[b.ID].Title != "" {
		t.Fatal("merge inherited annotation")
	}
	snap, e := navigation.Load(ctx, r, b.ID, b.Before())
	if e != nil {
		t.Fatal(e)
	}
	if len(snap.Columns) != 2 || !snap.Nodes["old"].Deleted || snap.Nodes["src/b"].Change.Old != "src/a" || snap.Nodes["src"].Prior.Name != "旧名" {
		t.Fatalf("%+v", snap)
	}
	if snap.Nodes["."].Counts != [3]int{1, 1, 1} || snap.Nodes["feature"].Change.Added != 1 || !snap.Nodes["src/b"].Change.Known {
		t.Fatal(snap.Nodes["."], snap.Nodes["src/b"])
	}
	b.Move(-1)
	write("commits.toml", "title='第二步'")
	git("commit", "-am", "2")
	write("commits.toml", "title='第三步'")
	git("commit", "-am", "3")
	h, e = Load(ctx, r)
	if e != nil {
		t.Fatal(e)
	}
	b, lost := h.Restore("trunk", b.Scene)
	if lost || h.ByID[b.ID].Title != "第二步" {
		t.Fatal(b)
	}
	git("checkout", "-b", "topic")
	write("commits.toml", "title='侧支成果'")
	git("commit", "-am", "side")
	git("checkout", "trunk")
	git("merge", "--no-ff", "--no-commit", "topic")
	write("commits.toml", "title='集成'")
	git("commit", "-am", "integration")
	h, e = Load(ctx, r)
	if e != nil || h.ByID[h.Heads["trunk"]].Title != "集成" {
		t.Fatal("integration", e)
	}
	git("branch", "-D", "side")
	git("checkout", "--orphan", "rewrite")
	git("commit", "-m", "rewrite")
	h, e = Load(ctx, r)
	if e != nil {
		t.Fatal(e)
	}
	if _, lost = h.Restore("rewrite", b.Scene); !lost || h.Heads["side"] != "" {
		t.Fatal("branch state")
	}
}
func TestRemote(t *testing.T) {
	for _, s := range []string{"/tmp/r", "file:///tmp/test", "ext::sh", "--upload-pack=x", "https://x:y@host/git"} {
		if _, e := repository.Remote(s); e == nil {
			t.Fatal(s)
		}
	}
}

func TestReplacedPaths(t *testing.T) {
	r := repository.Repo{Dir: t.TempDir()}
	ctx := t.Context()
	git := func(args ...string) string {
		out, e := r.Run(ctx, args...)
		if e != nil {
			t.Fatal(e)
		}
		return out
	}
	write := func(p, body string) {
		f := filepath.Join(r.Dir, p)
		if e := os.MkdirAll(filepath.Dir(f), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(f, []byte(body), 0600); e != nil {
			t.Fatal(e)
		}
	}
	git("init", "-b", "main")
	git("config", "user.name", "Test")
	git("config", "user.email", "test@example.org")
	write("a", "old")
	write("b/item", "deleted")
	write("commits.toml", "title='start'")
	git("add", ".")
	git("commit", "-m", "base")
	git("rm", "-r", "a", "b")
	write("a/item", "new\nline")
	write("b", "\x00binary")
	write("commits.toml", "title='new'")
	write("semantic.toml", "['.']\ncolumns=['z','a']")
	write("z/one", "one")
	git("add", ".")
	git("commit", "-m", "swap")
	s, e := navigation.Load(ctx, r, "HEAD", "HEAD^")
	if e != nil {
		t.Fatal(e)
	}
	root := s.Nodes["."]
	if root.Counts != [3]int{3, 0, 2} || !s.Nodes["a"].Dir || s.Nodes["b"].Dir || s.Nodes["b"].Change.Known || s.Nodes["a/item"].Change.Added != 2 || root.Children[0].Path != "z" {
		t.Fatal(root)
	}
	deleted := map[string]bool{}
	for _, n := range root.Children {
		if n.Deleted {
			deleted[n.Path] = n.Dir
		}
	}
	if dir, ok := deleted["a"]; !ok || dir || !deleted["b"] || !s.Nodes["b/item"].Deleted {
		t.Fatal(deleted)
	}
}

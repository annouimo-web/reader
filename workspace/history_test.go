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
	snap, e := navigation.Load(ctx, r, b.ID, b.Before())
	if e != nil {
		t.Fatal(e)
	}
	if len(snap.Columns) != 2 || !snap.Nodes["old"].Deleted || snap.Nodes["src/b"].Change.Old != "src/a" || snap.Nodes["src"].Prior.Name != "旧名" {
		t.Fatalf("%+v", snap)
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

package workspace

import (
	"github.com/Annouimo/Arbor/repository"
	"os"
	"path/filepath"
	"testing"
)

func TestUpgrade(t *testing.T) {
	base := t.TempDir()
	fresh, err := openAt(base)
	if err != nil || len(fresh.Projects) > 0 || fresh.Root != filepath.Join(base, "Arbor") {
		t.Fatal(fresh, err)
	}
	old := filepath.Join(base, "Reader")
	folder := "repo-9"
	r := repository.Repo{Dir: filepath.Join(old, folder)}
	if err = os.MkdirAll(r.Dir, 0700); err != nil {
		t.Fatal(err)
	}
	url := "https://github.com/annouimo-web/reader"
	for _, args := range [][]string{{"init", "--bare"}, {"remote", "add", "origin", url}} {
		if _, err = r.Run(t.Context(), args...); err != nil {
			t.Fatal(err)
		}
	}
	scene := NewScene()
	scene.File = "src/main.go"
	scene.Y = 177
	scene.Open["src"] = true
	legacy := State{Selected: folder, Root: old, Projects: []*Project{{URL: url, Folder: folder, Current: "dev", Scenes: map[string]*Scene{"dev": scene}}}}
	if err = legacy.Save(); err != nil {
		t.Fatal(err)
	}
	s, err := openAt(base)
	if err != nil {
		t.Fatal(err)
	}
	p := s.Projects[0]
	b := p.Scenes[p.Current]
	if b.File != scene.File || b.Y != 177 || !b.Open["src"] || s.Selected != p.Folder || p.URL != "https://github.com/Annouimo/Arbor" {
		t.Fatal(s, p)
	}
	for dir, want := range map[string]string{r.Dir: url, filepath.Join(s.Root, p.Folder): p.URL} {
		got, e := (repository.Repo{Dir: dir}).Run(t.Context(), "remote", "get-url", "origin")
		if e != nil || got != want+"\n" {
			t.Fatal(e, got)
		}
	}
	s.Projects = nil
	s.Selected = ""
	if err = s.Save(); err != nil {
		t.Fatal(err)
	}
	again, err := openAt(base)
	if err != nil || len(again.Projects) != 0 {
		t.Fatal("reimport", err)
	}
}
func TestUpgradeFailure(t *testing.T) {
	base := t.TempDir()
	old := filepath.Join(base, "Reader")
	if err := os.MkdirAll(filepath.Join(old, "repo-a"), 0700); err != nil {
		t.Fatal(err)
	}
	s := State{Root: old, Projects: []*Project{{Folder: "repo-a"}, {Folder: "repo-missing"}}}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	if _, err := openAt(base); err == nil {
		t.Fatal("partial import")
	}
	if entries, err := os.ReadDir(filepath.Join(base, "Arbor")); err != nil || len(entries) != 0 {
		t.Fatal(entries, err)
	}
}

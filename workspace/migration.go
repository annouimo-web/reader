package workspace

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Annouimo/Arbor/repository"
)

// The runtime can create Arbor/logs before our first window opens. The
// workspace file, not the directory, is the commit point. Never move Reader's
// files or reuse an existing destination, even after an interrupted upgrade.
func (s *State) migrate(root string) (err error) {
	var created []string
	defer func() {
		if err != nil {
			for _, dir := range created {
				os.RemoveAll(dir)
			}
		}
	}()
	for _, p := range s.Projects {
		src := filepath.Join(s.Root, p.Folder)
		if info, e := os.Lstat(src); e != nil || !info.IsDir() {
			return fmt.Errorf("无法读取旧仓库 %s", p.Folder)
		}
		dest, e := os.MkdirTemp(root, "repo-")
		if e != nil {
			return e
		}
		created = append(created, dest)
		if e = os.CopyFS(dest, os.DirFS(src)); e != nil {
			return e
		}
		if s.Selected == p.Folder {
			s.Selected = filepath.Base(dest)
		}
		p.Folder = filepath.Base(dest)
		if url := updatedURL(p.URL); url != p.URL {
			r := repository.Repo{Dir: dest}
			if _, e = r.Run(context.Background(), "remote", "set-url", "origin", url); e != nil {
				return e
			}
			p.URL = url
		}
	}
	s.Root = root
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(root, ".upgrade-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Link(tmp.Name(), filepath.Join(root, "workspace.json"))
}

func updatedURL(url string) string {
	for _, base := range []string{"https://github.com/", "git@github.com:", "ssh://git@github.com/"} {
		if strings.EqualFold(strings.TrimSuffix(strings.TrimSuffix(url, "/"), ".git"), base+"annouimo-web/reader") {
			return base + "Annouimo/Arbor"
		}
	}
	return url
}

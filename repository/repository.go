package repository

// 首版面向远程开发成果的阅读与审核：用户添加远程 Git 仓库，
// Reader 通过系统 Git 获取至自己管理的本地仓库，仅阅读已提交的内容。
// 所有读取使用这一套 Git 设施，不重复实现 Git 对象数据库或持久化对象缓存。
//
// 仅管理 Reader 自己获取的仓库副本，不修改远程仓库。
// 首版不开放用户已有本地仓库，不阅读工作区或暂存区，
// 不建设文件监听、外部编辑器联动或为这些候选功能预留抽象。
//
// 添加远程仓库时执行完整 Bare Clone，不创建工作区，不使用浅克隆或部分克隆。
// 远程是唯一权威，本地裸仓库只是阅读副本，不产生独立分支或本地开发状态。
// 一次显式获取更新同步当前仓库的所有远程分支及提交：新增、移动、
// 非快进更新及删除均以远程为准。同步删除已不存在的分支引用，不自行合并。
// 同一次更新获取远程默认分支信息；不可用时明确处理，不假定永远是 main。
// 网络或认证失败不视为远程删除；保留上次成功获取的状态并明确提示。
// 不自动轮询，不提供多种下载策略。
// 已下载的提交、历史和正文直接从本地 Git 对象库读取，可离线阅读。
// 首次下载体积和耗时以实际个人工程为准，不为尚未出现的大仓库场景增加设施。
// 仅建设简单的远程仓库添加、切换与移除；移除时明确本地副本的处理，
// 不涉及远程删除。具体交互由 AI 在实际窗口中自主设计并验证。
import (
	"context"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func Check(ctx context.Context) error {
	s, e := (Repo{}).Run(ctx, "version")
	var a, b int
	fmt.Sscanf(s, "git version %d.%d", &a, &b)
	if e != nil || a < 2 || a == 2 && b < 33 {
		return fmt.Errorf("需要系统 Git 2.33 或更高版本，请安装后重试")
	}
	return nil
}

var scp = regexp.MustCompile("^[a-zA-Z0-9._-]+@[a-zA-Z0-9.-]+:[^:]+$")

func Remote(raw string) (string, error) {
	v := strings.TrimSpace(raw)
	if regexp.MustCompile("^[a-zA-Z0-9_-]+/[a-zA-Z0-9_.-]+$").MatchString(v) {
		v = "https://github.com/" + v
	}
	u, err := url.Parse(v)
	if !strings.ContainsAny(v, "\r\n\t ") && (scp.MatchString(v) || err == nil && (u.Scheme == "https" && u.User == nil || u.Scheme == "ssh" && !strings.Contains(u.User.String(), ":")) && u.Hostname() != "" && u.Path != "" && u.RawQuery == "" && u.Fragment == "") {
		return v, nil
	}
	return "", fmt.Errorf("请输入 HTTPS、SSH 远程地址或 GitHub 的 owner/repo，不要包含密码")
}

const refspec = "+refs/heads/*:refs/heads/*"

func Clone(ctx context.Context, root, remote string) (Repo, error) {
	v, e := Remote(remote)
	if e != nil {
		return Repo{}, e
	}
	if e = os.MkdirAll(root, 0700); e != nil {
		return Repo{}, e
	}
	dir, e := os.MkdirTemp(root, "repo-")
	if e != nil {
		return Repo{}, e
	}
	r := Repo{dir}
	if _, e = (Repo{}).Run(ctx, "clone", "--bare", "--no-local", "--", v, dir); e == nil {
		_, e = r.Run(ctx, "config", "remote.origin.fetch", refspec)
	}
	if e != nil {
		os.RemoveAll(dir)
		return Repo{}, e
	}
	return r, nil
}
func (r Repo) Fetch(ctx context.Context) error {
	out, e := r.Run(ctx, "ls-remote", "--symref", "origin", "HEAD")
	if e != nil {
		return e
	}
	var head string
	if f := strings.Fields(out); len(f) >= 3 && f[0] == "ref:" && strings.HasPrefix(f[1], "refs/heads/") {
		head = f[1]
	}
	if head == "" {
		return fmt.Errorf("远程未提供默认分支，已保留上次的快照")
	}
	if _, e = r.Run(ctx, "fetch", "--atomic", "--prune", "--no-recurse-submodules", "origin", refspec); e != nil {
		return e
	}

	_, e = r.Run(ctx, "symbolic-ref", "HEAD", head)
	return e
}

type Entry struct {
	Path, Mode, ID string
	Size           int64
}

func (r Repo) Tree(ctx context.Context, id string) (map[string]Entry, error) {
	out, e := r.Run(ctx, "ls-tree", "-rlz", id)
	if e != nil {
		return nil, e
	}
	m := map[string]Entry{}
	for row := range strings.SplitSeq(out, "\x00") {
		meta, p, ok := strings.Cut(row, "\t")
		if !ok {
			continue
		}
		f := strings.Fields(meta)
		if len(f) != 4 {
			continue
		}
		n, _ := strconv.ParseInt(f[3], 10, 64)
		m[p] = Entry{p, f[0], f[2], n}
	}
	return m, nil
}
func (r Repo) Read(ctx context.Context, f Entry, max int64) (string, error) {
	if f.ID == "" || f.Mode == "160000" {
		return "", fmt.Errorf("无法预览此对象")
	}
	if f.Size > max {
		return "", fmt.Errorf("文件过大（%.1f MiB），请在远程查看", float64(f.Size)/1048576)
	}
	return r.Run(ctx, "cat-file", "blob", f.ID)
}

type Change struct {
	Kind, Old      string
	Added, Removed int
	Known          bool
}

// 同一对固定快照的路径变化与增删行数优先由系统 Git 批量取得，
// 保留 rename、类型互换及二进制/未知行数信息，不逐个读取文件自算行数。
func (r Repo) Diff(ctx context.Context, from, to string) (map[string]Change, error) {
	m := map[string]Change{}
	if from == "" {
		return m, nil
	}
	out, e := r.Run(ctx, "diff", "--no-ext-diff", "--no-textconv", "--raw", "--numstat", "-z", "-M", from, to, "--")
	if e != nil {
		return nil, e
	}
	f := strings.Split(out, "\x00")
	for len(f) > 1 && strings.HasPrefix(f[0], ":") {
		fields := strings.Fields(f[0])
		if len(fields) < 5 {
			return nil, fmt.Errorf("无效 Git 差异")
		}
		k, p := fields[4][:1], f[1]
		f = f[2:]
		old := p
		if k == "R" && len(f) > 0 {
			p = f[0]
			f = f[1:]
		}
		m[p] = Change{Kind: k, Old: old}
	}
	for len(f) > 1 {
		stat := strings.SplitN(f[0], "\t", 3)
		f = f[1:]
		if len(stat) != 3 {
			return nil, fmt.Errorf("无效 Git 行数")
		}
		p := stat[2]
		if p == "" && len(f) >= 2 {
			p = f[1]
			f = f[2:]
		}
		c, ok := m[p]
		if !ok {
			continue
		}
		a, ea := strconv.Atoi(stat[0])
		d, ed := strconv.Atoi(stat[1])
		if ea == nil && ed == nil {
			c.Added += a
			c.Removed += d
			c.Known = true
		}
		m[p] = c
	}
	return m, nil
}

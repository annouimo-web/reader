package repository

// 系统 Git 是 Reader 唯一的 Git 实现，也是必要的运行依赖。
// 缺少 Git 或版本不满足要求时给出明确提示，不内置 Git，
// 不引入 go-git、libgit2 或通过 GitHub API 回退读取。
// 首版不依赖 GitHub API，不建设所有者发现、关注、Actions、Pages、
// PAT 管理或 API 限额设施；Git 访问使用系统 Git 的认证能力。
//
// 目录、对象、引用、历史与差异交给 Git；只封装实际需要的命令。
// 裸仓库更新明确配置全分支 refspec 及 prune，支持远程非快进更新；
// 不能假定裸克隆的默认 Fetch 行为会同步全部分支。优先原子更新引用。
// 不为同步远程分支而强制清除 Git 中已经存在的不可达对象。
// 通过参数调用，不拼接 Shell 命令。处理必要的取消、错误与安全边界；
// 不执行仓库内容，也不启用不必要的外部差异程序或过滤器。
import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Repo struct{ Dir string }

func (r Repo) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "core.hooksPath=/dev/null", "-c", "protocol.allow=never", "-c", "protocol.https.allow=always", "-c", "protocol.ssh.allow=always", "-c", "gc.auto=0", "--no-replace-objects"}, args...)...)
	cmd.Dir = r.Dir
	cmd.WaitDelay = 2 * time.Second
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "GIT_") {
			cmd.Env = append(cmd.Env, v)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	return cmd
}
func (r Repo) Run(ctx context.Context, args ...string) (string, error) {
	cmd := r.command(ctx, args...)
	var errbuf bytes.Buffer
	cmd.Stderr = &errbuf
	b, e := cmd.Output()
	if e != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("Git %s: %w %s", args[0], e, strings.TrimSpace(errbuf.String()))
	}
	return string(b), nil
}

// Batch reads avoid spawning one Git process per historical annotation.
// 合并节点须区分从任一父提交自然继承的 commits.toml 与真正新写入的标注。
// 不能只凭相对第一父的差异认定新语义阶段；用真实 Git 测试覆盖侧支继承和新集成标注。
func (r Repo) Markers(ctx context.Context) (map[string]string, error) {
	out, err := r.Run(ctx, "log", "--branches", "--full-history", "--sparse", "--diff-merges=combined", "--no-renames", "--raw", "--no-abbrev", "--format=%H", "--", "commits.toml")
	if err != nil {
		return nil, err
	}
	var ids, objects []string
	var id string
	for line := range strings.Lines(out) {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) == 1 {
			id = f[0]
		}
		// Combined raw records list only paths differing from every parent.
		parents := len(f[0]) - len(strings.TrimLeft(f[0], ":"))
		if parents > 0 && len(f) >= 2*parents+4 && strings.HasPrefix(f[parents], "100") {
			blob := f[2*parents+1]
			if slices.Contains(f[parents+1:2*parents+1], blob) {
				continue
			}
			ids = append(ids, id)
			objects = append(objects, blob)
		}
	}
	m := map[string]string{}
	if len(ids) == 0 {
		return m, nil
	}
	cmd := r.command(ctx, "cat-file", "--batch")
	cmd.Stdin = strings.NewReader(strings.Join(objects, "\n") + "\n")
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	defer func() { pipe.Close(); cmd.Wait() }()
	rd := bufio.NewReader(pipe)
	for _, key := range ids {
		line, e := rd.ReadString('\n')
		if e != nil {
			return nil, e
		}
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) != 3 {
			return nil, fmt.Errorf("无法读取阶段标注")
		}
		n, e := strconv.ParseInt(f[2], 10, 64)
		if e != nil || n < 0 {
			return nil, fmt.Errorf("无效 Git 对象")
		}
		if n > 262144 {
			if _, e = io.CopyN(io.Discard, rd, n+1); e != nil {
				return nil, e
			}
			continue
		}
		b := make([]byte, n+1)
		if _, e = io.ReadFull(rd, b); e != nil {
			return nil, e
		}
		m[key] = string(b[:n])
	}
	return m, nil
}

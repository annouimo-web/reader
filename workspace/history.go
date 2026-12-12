package workspace

// 语义提交是对真实 Git 历史的轻量补充，与语义文件树的思想一致。
// 根目录 commits.toml 只保存当前语义节点，Git 历史保存其演进。
// 初版用 title 表达阶段成果名称，summary 简述实际变化及意义；
// AI 在形成值得人阅读的成果时与成果一同更新，不填写当前提交自身的 SHA。
// 不要求逐提交标注，不建设覆盖率、门禁或独立历史数据库。
//
// 版本面板是一张统一的语义 Git 图，以真实提交、父子边和远程分支引用为基础。
// 保留多分支拓扑、分支头及合并关系；同一提交不因多个分支引用而复制。
// 语义节点突出名称和说明，普通提交以紧凑、低视觉权重的节点呈现，
// 合并与分支头等重要结构信息清晰可辨；原始节点直接可见、可选择，
// 不用按阶段折叠提交，也不另建传统的全量历史管理界面。
// 历史可按需浏览，不能为了视觉简化虚构或改变真实父子关系。
// 参考 Huncrow 的 gitx/graph.go 与 app/gitgraph.go，分离拓扑布局与原生绘制；
// 虚拟列表、按需加载和稳定提交标识恢复滚动位置按实际需要采用。
// 不从分支名称或提交消息臆造合并来源；快进更新不虚构合并提交。
//
// 没有语义标注的仓库仍能阅读真实 Git 图和任意可用提交。
// 未标注的新提交正常可见；无效标注不妨碍阅读。
// 各分支的阶段导航沿自身主线组织，相邻比较不按图的视觉行顺序。
// 合并关系必须可见；合入目标分支可作为成果集成阶段，不把侧支阶段强行
// 混入目标分支的连续阅读。快进合并不虚构节点。
// 无语义标记的新尾部可以作为临时阶段，原始提交仍直接可访问。
// 合并时自然继承任一父提交的语义标注不等于重新编写阶段说明；
// 可保留真实合并节点作为集成阶段，使用其自身真实提交信息，不能冒充侧支的语义成果。
// 主动新增的集成标注应正确识别。合并边界、首节点及非快进更新的推导须用真实 Git 历史验证。
// 分支名与当前阶段共同表达工作方向和进展，不另建 branches.toml。
import (
	"context"
	"fmt"
	"github.com/annouimo-web/reader/repository"
	"github.com/pelletier/go-toml/v2"
	"slices"
	"strings"
)

type Commit struct {
	ID, Subject, Date, Title, Summary string
	Parents, Heads                    []string
}

func (c *Commit) Label() string {
	if c.Title != "" {
		return c.Title
	}
	if c.Subject != "" {
		return c.Subject
	}
	return c.ID[:8]
}

type History struct {
	Order    []*Commit
	ByID     map[string]*Commit
	Branches []string
	Heads    map[string]string
	Warning  string
}

func Load(ctx context.Context, r repository.Repo) (*History, error) {
	refs, e := r.Run(ctx, "for-each-ref", "--format=%(refname:strip=2) %(objectname)", "refs/heads")
	if e != nil {
		return nil, e
	}
	h := &History{ByID: map[string]*Commit{}, Heads: map[string]string{}}
	head, _ := r.Run(ctx, "symbolic-ref", "HEAD")
	def := strings.TrimPrefix(strings.TrimSpace(head), "refs/heads/")
	for row := range strings.Lines(refs) {
		name, id, _ := strings.Cut(strings.TrimSpace(row), " ")
		h.Heads[name] = id
		if name == def {
			h.Branches = append([]string{name}, h.Branches...)
		} else {
			h.Branches = append(h.Branches, name)
		}
	}
	if len(h.Heads) == 0 {
		return h, fmt.Errorf("远程没有可读分支")
	}
	if h.Heads[def] == "" {
		h.Warning = "默认分支不可用，已选择 " + h.Branches[0]
	}
	out, e := r.Run(ctx, "log", "--branches", "--topo-order", "--no-show-signature", "--format=%H%x09%P%x09%cs%x09%s")
	if e != nil {
		return nil, e
	}
	markers, e := r.Markers(ctx)
	if e != nil {
		return nil, e
	}
	for row := range strings.Lines(out) {
		f := strings.SplitN(strings.TrimSuffix(row, "\n"), "\t", 4)
		if len(f) != 4 {
			continue
		}
		c := &Commit{ID: f[0], Parents: strings.Fields(f[1]), Date: f[2], Subject: f[3]}
		if v, ok := markers[c.ID]; ok {
			var a struct{ Title, Summary string }
			if toml.Unmarshal([]byte(v), &a) == nil && strings.TrimSpace(a.Title) != "" {
				c.Title = strings.TrimSpace(a.Title)
				c.Summary = a.Summary
			}
		}
		h.Order = append(h.Order, c)
		h.ByID[c.ID] = c
	}
	for _, b := range h.Branches {
		c := h.ByID[h.Heads[b]]
		if c == nil {
			return nil, fmt.Errorf("无法读取分支 %s", b)
		}
		c.Heads = append(c.Heads, b)
	}
	return h, nil
}

// Lanes carry unresolved parent IDs down to their actual row. Every parent,
// including one already pending on another lane, gets an edge.
type Edge struct{ From, To int }
type Row struct {
	*Commit
	Lane     int
	Incoming bool
	Edges    []Edge
}

func (h *History) Graph() []Row {
	var lanes []string
	var rows []Row
	for _, c := range h.Order {
		lane := -1
		for i, id := range lanes {
			if id == c.ID {
				lane = i
				break
			}
		}
		incoming := lane >= 0
		if lane < 0 {
			lane = slices.Index(lanes, "")
			if lane < 0 {
				lane = len(lanes)
				lanes = append(lanes, c.ID)
			} else {
				lanes[lane] = c.ID
			}
		}
		row := Row{Commit: c, Lane: lane, Incoming: incoming}
		for i, id := range lanes {
			if i != lane && id != "" {
				row.Edges = append(row.Edges, Edge{i, i})
			}
		}
		lanes[lane] = ""
		for _, p := range c.Parents {
			j := -1
			for k, id := range lanes {
				if id == p {
					j = k
					break
				}
			}
			if j < 0 {
				if lanes[lane] == "" {
					j = lane
				} else {
					for k, id := range lanes {
						if id == "" {
							j = k
							break
						}
					}
				}
				if j < 0 {
					j = len(lanes)
					lanes = append(lanes, "")
				}
				lanes[j] = p
			}
			row.Edges = append(row.Edges, Edge{lane, j})
		}
		for len(lanes) > 0 && lanes[len(lanes)-1] == "" {
			lanes = lanes[:len(lanes)-1]
		}
		rows = append(rows, row)
	}
	return rows
}

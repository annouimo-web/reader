package navigation

// 真实工程结构是导航的基础，目录和文件不因未声明语义而消失。
// 保留以阅读价值组织工程的思想：突出入口、核心内容和当前阅读路径，
// 弱化外围材料，而不是为工程增加强制阅读顺序或覆盖门禁。
// 延续旧版通用阅读分类，入口文档和程序入口优先，普通源码不因无语义标注而弱化。
// 次要节点在所属目录末尾以较小字号、图标和较低对比度横向紧凑排列、自动换行，
// 不隐藏路径，不另建分类目录或配置属性。一般次要节点有语义、真实变化或处于
// 阅读路径时恢复正常展示。agents/ 不享有特殊分类、图标或默认阅读权重，
// 与其他普通目录按同一规则处理。
// 根目录 semantic.toml 和 commits.toml 始终保持次要节点的紧凑样式，
// 即使自身新增、修改、删除或有语义标注，也不提升展开或排列优先级。
// 其真实变化仍可查看，语义与阶段变化通过对应节点和版本导航呈现；
// 元数据自身的 Diff 不应重复突出或挤占工程成果的默认阅读空间。
// 两个根元数据文件的自身增删改不计入默认工程变化汇总及变化优先展开判断；
// 真实变化仍可查阅，对应语义节点的变化仍独立表达。
// 选中与键盘焦点仍清晰，文件始终可以直接阅读。
//
// 语义文件树是主要阅读对象，而不是正文的辅助侧栏：默认占据整个工作区。
// 最左侧保留根目录树，右侧按 AI 给出的顺序平铺关注目录，各列内部为可折叠树。
// 关注目录可处于任意真实目录深度；遇到其他独立成列的目录时保留其原位置和入口，
// 停止在当前列重复展开，选择入口即可定位对应列。所有列共享同一棵工程树。
// 一个仓库版本只有一套布局，不引入组、分页、递归工作区或用户布局编辑。
// 人只需展开、折叠、定位和阅读。没有布局声明时仍可直接阅读普通语义树。
// 列排列尽量稳定，根列保留，关注列超出窗口时允许横向滚动。
// 同层关注目录入口的相对顺序与 columns 一致，不为排序而破坏真实父子层级。
//
// 文件树本身用于宏观阅读，默认充分展开具有语义的内容及通往语义节点的路径，
// 未标注的外围子树保持紧凑，leaf 作为默认认知终点，所有真实目录仍可手动展开。
// 尽可能将主要工程结构与语义信息容纳在当前桌面工作区的一屏内。
// 空间不足时优先展开本阶段存在真实文件或语义变化的子树，收敛未变化的细节，
// 保留整体职责结构、真实层级与变化汇总；不因一屏目标隐藏内容或截断必要语义。
// 超出空间仍可滚动、展开和阅读，不设置屏高门禁，也不要求 AI 为适应高度删减信息。
// 折叠的目录汇总后代变化；leaf 不因变化而无条件展开全部内部实现。
// 尽量保持阅读现场，自动展开策略不反复覆盖用户的主动操作。
// 以整列空间预算决定默认展开范围，考虑实际渲染高度和语义换行，
// 无关注列时优先展示工程全貌，避免少数目录内部细节挤占空间。
// 具体策略由 AI 在真实仓库和不同窗口尺寸中验证。
//
// 节点以紧凑树形列表呈现，不为每个节点建设卡片。
// name 优先呈现，method 作为可选小字自然换行，原始路径随时可查看。
// 真实文件增删改与语义名称、建设方式的变化分别表达，重要语义变化原位呈现新旧内容。
// 删除节点可在比较上下文中保留旧位置和语义，不冒充当前快照仍存在的文件。
// 文件与目录在同一路径互换时，不能因节点索引冲突丢失任一方向的真实增删；
// 完整表达变化及统计，必要时可阅读上一阶段被删除的对象，不改变当前真实结构。
import (
	"context"
	"github.com/annouimo-web/reader/repository"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
)

type Node struct {
	Path  string
	Rank  int
	Added bool
	Info
	Prior                                  Info
	Change                                 repository.Change
	Dir, Column, Semantic, Marked, Deleted bool
	Counts                                 [3]int
	Children                               []*Node
}

func (n *Node) Changed() bool { return n.Semantic || n.Counts != [3]int{} }
func (n *Node) Label(raw bool) string {
	if !raw && n.Name != "" {
		return n.Name
	}
	return base(n.Path)
}
func parent(p string) string { return path.Dir(p) }
func base(p string) string   { return path.Base(p) }

type Snapshot struct {
	ID, Before string
	Nodes      map[string]*Node
	Columns    []*Node
	Files, Old map[string]repository.Entry
	Warning    string
}

func Load(ctx context.Context, r repository.Repo, id, before string) (*Snapshot, error) {
	files, e := r.Tree(ctx, id)
	if e != nil {
		return nil, e
	}
	old := map[string]repository.Entry{}
	if before != "" {
		old, e = r.Tree(ctx, before)
		if e != nil {
			return nil, e
		}
	}
	changes, e := r.Diff(ctx, before, id)
	if e != nil {
		return nil, e
	}
	current, err := parse(ctx, r, files)
	prior, oldErr := parse(ctx, r, old)
	t := &Snapshot{ID: id, Before: before, Nodes: map[string]*Node{}, Files: files, Old: old}
	if err != nil || oldErr != nil {
		t.Warning = "semantic.toml 无法解析或读取，已停用语义比较"
	}
	// A historical object may share a path with a current object of another type.
	shadows := map[string]*Node{}
	var add func(string, bool) *Node
	add = func(p string, dir bool) *Node {
		index := t.Nodes
		if n := index[p]; n != nil && n.Dir != dir {
			index = shadows
		}
		if n := index[p]; n != nil {
			return n
		}
		n := &Node{Path: p, Dir: dir}
		if !dir {
			n.Change = changes[p]
		}
		index[p] = n
		if p != "." {
			up := add(parent(p), true)
			up.Children = append(up.Children, n)
		}
		return n
	}
	root := add(".", true)
	for p := range files {
		add(p, false)
	}
	for p, ch := range changes {
		if ch.Kind == "D" {
			add(p, false)
		}
	}
	existed := map[string]bool{}
	for p := range old {
		for q := parent(p); q != "." && !existed[q]; q = parent(q) {
			existed[q] = true
		}
	}
	t.Columns = []*Node{root}
	root.Column = true
	for _, p := range current["."].Columns {
		if n := t.Nodes[p]; n != nil && n.Dir && !n.Column && hasCurrent(n, files) {
			n.Rank = len(t.Columns)
			n.Column = true
			t.Columns = append(t.Columns, n)
		}
	}
	cmp := collate.New(language.Und, collate.Numeric, collate.IgnoreCase)
	var visit func(*Node)
	visit = func(n *Node) {
		p := n.Path
		n.Deleted = p != "." && files[p].ID == ""
		if n.Dir {
			n.Deleted = p != "."
		}
		for _, c := range n.Children {
			visit(c)
			if !c.Deleted {
				n.Deleted = false
			}
			if c.Metadata() {
				continue
			}
			n.Marked = n.Marked || c.Marked
			n.Semantic = n.Semantic || c.Semantic
			for i, v := range c.Counts {
				n.Counts[i] += v
			}
		}
		n.Added = before != "" && n.Dir && p != "." && !n.Deleted && !existed[p]
		n.Info = current.info(p, n.Dir)
		q := p
		if n.Change.Kind == "R" {
			q = n.Change.Old
		}
		n.Prior = prior.info(q, n.Dir)
		if n.Deleted {
			n.Info = n.Prior
		}
		if before != "" && t.Warning == "" && !n.Deleted && !n.Added && n.Change.Kind != "A" && n.Info != n.Prior {
			n.Semantic = true
		} else {
			n.Prior = n.Info
		}
		n.Marked = n.Marked || n.Info != (Info{}) || n.Column
		switch n.Change.Kind {
		case "A":
			n.Counts[0]++
		case "D":
			n.Counts[2]++
		case "":
		default:
			n.Counts[1]++
		}
		sort.Slice(n.Children, func(i, j int) bool {
			a, b := n.Children[i], n.Children[j]
			x, y := priority(a), priority(b)
			if a.Column && b.Column {
				return a.Rank < b.Rank
			}
			if x == y && a.Column != b.Column {
				return a.Column
			}
			if a.Path == b.Path {
				return !a.Deleted && b.Deleted
			}
			if x != y {
				return x < y
			}
			v := cmp.CompareString(a.Path, b.Path)
			if v == 0 {
				return a.Path < b.Path
			}
			return v < 0
		})
	}
	visit(root)
	return t, nil
}
func hasCurrent(n *Node, m map[string]repository.Entry) bool {
	if !n.Dir {
		return m[n.Path].ID != ""
	}
	return slices.ContainsFunc(n.Children, func(c *Node) bool { return hasCurrent(c, m) })
}
func priority(n *Node) int {
	if n.Column {
		return 4
	}
	p := strings.ToLower(base(n.Path))
	if strings.HasPrefix(p, "readme.") {
		return 0
	}
	if p == "design.md" || p == "architecture.md" {
		return 1
	}
	if p == "agents.md" {
		return 2
	}
	if strings.HasPrefix(p, "main.") {
		return 3
	}
	if n.Dir {
		return 4
	}
	return 5
}

var secondary = regexp.MustCompile(`^(go\.(mod|sum|work)|package(-lock)?\.json|pyproject\.toml|cargo\.toml|.*\.lock|makefile|dockerfile|license.*|changelog.*|.*\.config\..*|tsconfig.*\.json|\..+|.*\.min\.(js|css))$`)

func (n *Node) Compact(active string) bool {
	if n.Metadata() {
		return true
	}
	if n.Marked || n.Changed() || n.Path == active || strings.HasPrefix(active, n.Path+"/") {
		return false
	}
	p := strings.ToLower(base(n.Path))
	if n.Dir {
		return strings.Contains(" .github .vscode archive records vendor third_party node_modules dist build target assets icons fonts images fixtures snapshots testdata examples notes cache generated ", " "+p+" ")
	}
	return secondary.MatchString(p)
}
func (n *Node) Metadata() bool {
	return !n.Dir && (n.Path == "semantic.toml" || n.Path == "commits.toml")
}

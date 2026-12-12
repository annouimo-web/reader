package navigation

// semantic.toml 是对真实文件树的可选、渐进语义补充。
// 延续现有 name、method、leaf 与文件标注的含义，不要求覆盖完整树，
// 不另建独立知识对象系统。声明不能覆盖实际文件类型或隐藏真实源码。
// 仅解释真实存在的目录和文件；不存在或类型不符的语义声明不生成虚拟节点。
// 工程设计通过真实文件及必要注释表达，不建设未来路径或规划节点机制。
// 相邻阶段的真实删除节点属于 Git 比较结果，不受此限制。
// 固定提交阅读时，语义信息与正文、目录来自同一提交。
// 缺失、解析失败与读取失败应区别处理，不能把未知状态解释为全部语义删除。
// 布局由 AI 随工程语义维护：只需表达有序的关注目录，允许跨目录深度。
// 不要求标注，不引入组、布局坐标、用户布局管理或容量门禁。
// 根目录 ["."] 的可选 columns 字符串数组按从左到右的顺序指定关注列，
// 元素为仓库根目录相对路径；根列隐式存在，不需要列入数组。
// 允许跨目录深度及祖先与后代同时成列，按真实树边界避免重复展开。
// 缺省或空数组回退普通语义树，无效路径、重复项不妨碍阅读。
// 不要求关注目录另外声明 name 或 method，不规定列数上限。
import (
	"context"
	"github.com/annouimo-web/reader/repository"
	"github.com/pelletier/go-toml/v2"
)

type Info struct {
	Name, Method string
	Leaf         bool
}
type declaration struct {
	Name, Method string
	Leaf         bool
	Columns      []string
	Files        map[string]Info
}
type semantics map[string]declaration

func parse(ctx context.Context, r repository.Repo, files map[string]repository.Entry) (semantics, error) {
	m := semantics{}
	if f, ok := files["semantic.toml"]; ok && f.Mode != "120000" {
		s, e := r.Read(ctx, f, 512<<10)
		if e != nil {
			return nil, e
		}
		if e = toml.Unmarshal([]byte(s), &m); e != nil {
			return nil, e
		}
	}
	return m, nil
}
func (m semantics) info(p string, dir bool) Info {
	if dir {
		d := m[p]
		return Info{d.Name, d.Method, d.Leaf}
	}
	d := m[parent(p)]
	return d.Files[base(p)]
}

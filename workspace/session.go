package workspace

// 首版只阅读已提交内容；每次呈现固定在一个确定提交，
// 目录、正文、语义和资源保持一致。
//
// 每个远程分支拥有独立的阅读现场，切换分支时恢复当前阶段、文件、
// 目录展开、阅读位置和正文/差异状态；不把切换分支解释为跨分支比较。
// 切换阶段时尽可能保留当前文件及阅读位置，已打开文件随阶段更新正文及差异。
// 文件不再存在时按相邻阶段的删除状态处理，或明确提示不可用，不混用旧快照。
// 关闭文件阅读层恢复原文件树布局、展开状态及滚动位置。
// 一次更新取得各分支的新阶段；处于原分支最新阶段的阅读现场可进入
// 第一个新阶段，已在历史或中间阶段阅读的现场保持原位置，后续阶段自然延伸。
// 其他分支的更新不能因当前分支正在阅读而丢失；切换过去可继续阅读。
// 可显示当前位置之后的阶段数量，不代表已读或审核进度。
// 更新失败保持原阅读状态；分支删除或历史改写导致版本不可用时明确提示并回退。
// 阶段切换先准备目标快照再一致地提交阅读现场；过期读取可取消，
// 加载或失败时不清空当前有效内容，不将新版本标题与旧版本正文混在一起。
//
// 比较只服务于相邻建设阶段：选择语义节点自动比较该节点与同一阅读主线
// 的前一阶段，结果融入工程导航和正文，不另建比较模式。
// 首个阶段无前序时直接阅读；普通提交仍可作为固定快照阅读。
// 多个新增语义阶段依次切换，不将其净变化混成默认比较。
// 不建设任意两提交比较、跨分支比较、手工基准或标记已读。
// 没有语义标注时可比较更新前后的快照；未归纳尾部可作为临时阶段。
import (
	"maps"
	"slices"
)

type Scene struct {
	Previous, Side      bool
	ID, File, Mode, Tip string
	Open                map[string]bool
	Y                   float64
	X                   float32
	Columns             map[string]float32
	Tails               []string
	Raw                 bool
}

func NewScene() *Scene { return &Scene{Open: map[string]bool{}, Columns: map[string]float32{}} }

type Branch struct {
	Name string
	*Scene
	Stages []string // latest first
	Line   []string
}

func (b *Branch) Index() int { return slices.Index(b.Stages, b.ID) }
func (b *Branch) Before() string {
	i := b.Index()
	if i >= 0 && i+1 < len(b.Stages) {
		return b.Stages[i+1]
	}
	return ""
}
func (b *Branch) Move(dir int) bool {
	i := b.Index()
	if i < 0 {
		at := slices.Index(b.Line, b.ID)
		i = 0
		for i < len(b.Stages) && slices.Index(b.Line, b.Stages[i]) < at {
			i++
		}
		if dir < 0 {
			i--
		}
	} else {
		i += dir
	}
	if i < 0 || i >= len(b.Stages) {
		return false
	}
	b.ID = b.Stages[i]
	b.Side = false
	b.Previous = false
	b.Mode = ""
	return true
}
func (h *History) Restore(name string, s *Scene) (*Branch, bool) {
	if s == nil {
		s = NewScene()
	}
	if s.Open == nil {
		s.Open = map[string]bool{}
	}
	if s.Columns == nil {
		s.Columns = map[string]float32{}
	}
	b := &Branch{Name: name, Scene: s}
	tip := h.Heads[name]
	tails := map[string]bool{}
	for _, id := range s.Tails {
		tails[id] = true
	}
	if s.Tip != "" && s.Tip != tip {
		tails[s.Tip] = true
	}
	s.Tails = nil
	for id := tip; id != ""; {
		c := h.ByID[id]
		if c == nil {
			break
		}
		b.Line = append(b.Line, id)
		if tails[id] && c.Title == "" {
			s.Tails = append(s.Tails, id)
		}
		if id == tip || c.Title != "" || len(c.Parents) > 1 || tails[id] {
			b.Stages = append(b.Stages, id)
		}
		if len(c.Parents) == 0 {
			break
		}
		id = c.Parents[0]
	}
	lost := s.ID != "" && !slices.Contains(b.Line, s.ID) && !(s.Side && h.ByID[s.ID] != nil)
	if lost || s.ID == "" {
		s.ID = tip
		s.Side = false
		s.Previous = false
		s.Mode = ""
	} else if s.ID == s.Tip && s.Tip != tip {
		b.Move(-1)
	}
	s.Tip = tip
	return b, lost
}

func (s *Scene) Clone() *Scene {
	v := *s
	v.Tails = slices.Clone(s.Tails)
	v.Open = maps.Clone(s.Open)
	v.Columns = maps.Clone(s.Columns)
	return &v
}
func (b *Branch) Copy() *Branch { v := *b; v.Scene = b.Scene.Clone(); return &v }

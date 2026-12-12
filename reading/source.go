package reading

// 源码和版本差异是阅读与审核对象，不提供编辑、提交或合并。
// 优先使用 MyGo 的只读代码、语法高亮和差异呈现能力。
// 参考 Huncrow 的 languages.go、editor.go、diff.go、diff_overview.go：
// 优先使用 MyGo 语言识别与 Tokenizer，按真实项目补充缺失语言（尤其 Astro）；
// 研究 DiffView 的行对齐、滚动关联、变化跳转、位置恢复和过期异步结果防护。
// 可借鉴窄变化概览条，避免建设完整代码 minimap 或额外工具栏。
// 大文件、超长行、非文本与未知编码按实际能力安全降级，不使窗口阻塞。
// MyGo 的比较呈现须与系统 Git 的变化事实核对，不额外自研比较算法。
// Git 负责生成实际版本差异，Reader 负责工程层次、变化汇总及可读呈现。
// 不自行建设 Git 差异算法或完整代码编辑器。
// 默认差异来自当前阶段与前一阶段的固定快照，融入普通工程阅读；
// 不提供任意两个提交或跨分支的比较工具。
// 文本内容发生修改时默认展示左右分栏的行级 Diff，充分利用独立阅读区域。
// 左右对应上一阶段与当前阶段，相关行对齐，滚动保持关联；可按需查看完整内容。
// 大段未变内容可适当收敛并允许展开，不丢失上下文。
// 保留已验证的左右分栏呈现，统一剩余英文界面提示（含未修改行折叠提示）；
// 实际验证折叠/展开、复制、变化跳转、关联滚动与位置恢复，不重写成熟组件。
// 整文件新增、删除、未变化时直接按文件类型展示完整内容，不铺满单色 Diff。
// 仅移动或重命名且内容未变时同样直接阅读，标明路径变化；有内容变化仍展示 Diff。
// 删除文件读取上一阶段快照，明确其状态；非文本或不支持预览的文件合理降级。
import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/editor"
	"path"
	"strings"
)

type Source struct {
	Code *editor.State
	Diff *editor.DiffState
}

func buffer(p, s string) *editor.Buffer {
	b := editor.NewBuffer(s)
	lang := editor.LanguageForText(p, s)
	if strings.EqualFold(path.Ext(p), ".astro") {
		lang = astroLanguage()
	}
	b.SetLanguage(lang)
	return b
}
func ViewSource(d *Document, diff bool) *Source {
	v := &Source{}
	b := buffer(d.Path, d.Text)
	if diff {
		v.Diff = &editor.DiffState{Old: buffer(d.Path, d.Old), New: b, Layout: editor.DiffSplit, Wrap: true, ContextLines: 8}
		editor.DiffView(v.Diff).Style(style.Grow(1), style.Width(style.Fill))
	} else {
		v.Code = &editor.State{Buffer: b, ReadOnly: true, SoftWrap: true, NoScrollPastEnd: true}
		editor.View(v.Code).Style(style.Grow(1), style.Width(style.Fill))
	}
	return v
}
func (s *Source) Scroll() float64 {
	if s.Diff != nil {
		return s.Diff.ScrollY()
	}
	return s.Code.ScrollY()
}
func (s *Source) Restore(y float64) {
	if s.Diff != nil {
		s.Diff.SetScrollY(y)
	} else {
		s.Code.SetScrollY(y)
	}
}

// Astro frontmatter is TypeScript. Only the opening fence at byte zero
// changes languages. Delegate both multi-line states to MyGo.
func astroLanguage() *editor.Language {
	html := editor.LanguageFor("page.html")
	ts := editor.LanguageFor("module.ts")
	l := *html
	l.Name = "Astro"
	l.Tokenizer = editor.TokenizerFunc(func(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
		const script = 1
		const markup = 2
		mode := state & 3
		if (mode == 0 || mode == script) && strings.TrimSpace(line) == "---" {
			next := uint64(script)
			if mode == script {
				next = markup
			}
			return append(tokens, editor.Token{End: len(line), Kind: editor.TokenMeta}), next
		}
		tokenizer := html.Tokenizer
		if mode == script {
			tokenizer = ts.Tokenizer
		} else {
			mode = markup
		}
		tokens, next := tokenizer.Tokenize(line, state>>2, tokens)
		return tokens, next<<2 | mode
	})
	return &l
}

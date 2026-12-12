package reading

// 优先复用 MyGo 的原生 Markdown、文本与图片展示能力。
// 保留真实仓库文档的阅读、选择、复制及内部引用能力；
// 固定提交的引用资源不混用其他版本。
// Markdown 与其他文本采用相同的默认阅读规则：内容有修改时先展示文本 Diff，
// 可以切换至完整渲染正文或原始文本；整文件新增、删除或未变化时直接渲染正文。
// 删除文档的正文及其引用资源取自上一阶段，明确标明删除状态。
// 不建设渲染后的 Markdown 结构化 Diff；图片按原生预览能力处理。
//
// 仓库内容是不可信数据，不执行代码、脚本或活动内容。
// HTML 只作为源码或安全的字面内容处理，不恢复网页或 PDF 内嵌预览。
// 按实际内容和性能验证决定渲染边界，不为旧 Web 渲染细节引入运行时。
// 保留已表现良好的原生正文、数学与 Diff 阅读体验；重点验证长文连续滚动稳定性，
// 优先确认 macOS 的真实表现，再按测量结果处理卡顿，不重写成熟渲染设施。
import (
	"bytes"
	"context"
	"fmt"
	"github.com/annouimo-web/reader/navigation"
	"github.com/annouimo-web/reader/repository"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	_ "golang.org/x/image/webp"
	"image"
	"net/url"
	"path"
	"strings"
	"unicode/utf8"
)

type Document struct {
	Path, Text, Old, ID, Kind, From string
	Diff, Markdown                  bool
	Image                           ui.ImageSource
	Files                           map[string]repository.Entry
	Repo                            repository.Repo
}

func decode(p, s string) (ui.ImageSource, error) {
	if strings.EqualFold(path.Ext(p), ".svg") {
		if len(s) > 2<<20 {
			return nil, fmt.Errorf("SVG 过大")
		}
		return ui.ParseSVG([]byte(s))
	}
	b := []byte(s)
	cfg, _, e := image.DecodeConfig(bytes.NewReader(b))
	if e != nil {
		return nil, e
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 32000 || cfg.Height > 32000 || cfg.Width*cfg.Height > 40000000 {
		return nil, fmt.Errorf("图片尺寸过大")
	}
	return ui.DecodeBitmapScaled(b, 4096)
}
func text(s string) error {
	if !utf8.ValidString(s) || strings.IndexByte(s, 0) >= 0 {
		return fmt.Errorf("二进制文件或非 UTF-8 编码")
	}
	for line := range strings.Lines(s) {
		if len(line) > 65536 {
			return fmt.Errorf("单行超过 64 KiB，请在远程查看")
		}
	}
	return nil
}
func Read(ctx context.Context, r repository.Repo, t *navigation.Snapshot, p string, previous bool) (*Document, error) {
	d := &Document{Path: p, ID: t.ID, Files: t.Files, Repo: r}
	n := t.Nodes[p]
	if previous || n != nil && n.Deleted {
		d.ID = t.Before
		d.Files = t.Old
		d.Kind = "上一阶段"
	}
	if n != nil && !previous {
		d.Kind = n.Change.Kind
		d.From = n.Change.Old
	}
	f := d.Files[p]
	if f.ID == "" {
		return nil, fmt.Errorf("此阶段没有该文件")
	}
	ext := strings.ToLower(path.Ext(p))
	switch ext {
	case ".png", ".gif", ".jpg", ".jpeg", ".webp", ".svg":
		s, e := r.Read(ctx, f, 16<<20)
		if e != nil {
			return nil, e
		}
		d.Image, e = decode(p, s)
		return d, e
	case ".pdf":
		return nil, fmt.Errorf("PDF 请在远程查看")
	case ".md", ".markdown":
		d.Markdown = true
	}
	s, e := r.Read(ctx, f, 2<<20)
	if e != nil {
		return nil, e
	}
	if e = text(s); e != nil {
		return nil, e
	}
	d.Text = s
	if d.Markdown && len(s) > 768<<10 {
		d.Markdown = false
	}
	if old := t.Old[d.From]; old.ID != "" && old.ID != f.ID && (d.Kind == "M" || d.Kind == "R") {
		if v, err := r.Read(ctx, old, 2<<20); err == nil && text(v) == nil {
			d.Old = v
			d.Diff = true
		}
	}
	return d, nil
}
func (d *Document) resolve(link string) (string, string) {
	u, e := url.Parse(link)
	if e != nil || u.Scheme != "" || u.Host != "" || strings.HasPrefix(link, "//") || strings.ContainsAny(u.Path, "\\\x00") {
		return "", ""
	}
	p := u.Path
	if p == "" {
		p = d.Path
	} else if !strings.HasPrefix(p, "/") {
		p = path.Join(path.Dir(d.Path), p)
	} else {
		p = path.Clean(strings.TrimPrefix(p, "/"))
	}
	if d.Files[p].ID == "" {
		return "", ""
	}
	return p, u.Fragment
}
func (d *Document) View(ctx context.Context, anchor string, follow func(string, string, bool), old bool) {
	o := &markdown.Options{Extensions: parser.Default | parser.ExtDollarMath, Theme: &markdown.Theme{FontSize: 16, LineHeight: 1.58, BlockSpacing: 0.95}}
	if anchor != "" {
		o.Anchor = ui.NewSignal(anchor).Get
	}
	o.OnLink = func(link string) {
		if p, a := d.resolve(link); p != "" {
			follow(p, a, old)
			return
		}
		if u, e := url.Parse(link); e == nil && (u.Scheme == "https" || u.Scheme == "http" || u.Scheme == "mailto") {
			ui.Current().OpenURL(link)
		} else {
			ui.Current().Toast("此版本中没有对应文件")
		}
	}
	o.LoadImage = func(link string) (ui.ImageSource, error) {
		p, _ := d.resolve(link)
		if p == "" {
			return nil, fmt.Errorf("只读取同版本仓库图片")
		}
		s, e := d.Repo.Read(ctx, d.Files[p], 16<<20)
		if e != nil {
			return nil, e
		}
		return decode(p, s)
	}
	mathOptions(o)
	markdown.View(d.Text, o)
}

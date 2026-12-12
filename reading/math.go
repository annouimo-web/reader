package reading

// 公式使用原生排版，优先提取第一阶段已验证的 ArcMD 纯 Go 排版核心，
// 适配 MyGo 的行内和独立数学对象，剥离编辑器、PDF 等无关依赖。
// 保留必要的授权声明与字体来源；使用实际研究文档验证中文混排、
// 公式基线、明暗主题、复制和异常降级。不假定已完整兼容 KaTeX。
// 验证最终版本独立公式居中、中文混排及主题一致性，保留首版原生排版成果。
import (
	"github.com/annouimo-web/reader/reading/tex"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"math"
)

// Adapted from ArcMD 20652df, internal/editor/math.go (MIT, licenses/ArcMD).
const mathFont = "KaTeX_Main, KaTeX_AMS, KaTeX_Size1, Times New Roman, STIX Two Text, Noto Serif, serif"

type formulaRenderer struct{ mathGlyphs map[mathGlyphKey]mathGlyph }

func mathOptions(o *markdown.Options) {
	e := new(formulaRenderer)
	o.InlineMath = func(src string, size float32) (markdown.InlineObject, bool) {
		if len(src) > 8192 {
			return markdown.InlineObject{}, false
		}
		b, err := tex.LayoutInline(src, size, e.mathMeasurer())
		if err != nil || b.W > 900 {
			return markdown.InlineObject{}, false
		}
		return markdown.InlineObject{Width: b.W, Height: b.Ascent, Depth: b.Descent, Draw: func(p *ui.Painter, r ui.Rect) {
			e.paintFormula(p, b, r.X, r.Y+b.Ascent, p.Theme())
		}}, true
	}
	o.Math = func(src string) {
		if len(src) > 16384 {
			ui.Text(src)
			return
		}
		b, err := tex.LayoutWidth(src, 19, 710, e.mathMeasurer())
		if err != nil {
			ui.Text(src)
			return
		}
		// A scrollable flex row measures its contents without a width constraint.
		// Center ordinary formulas directly, scroll only the wide ones.
		block := func() {
			ui.Box().Style(style.Width(style.Fill), style.MinWidth(b.W+8), style.Height(b.Ascent+b.Descent+20)).Draw(func(p *ui.Painter, r ui.Rect) {
				e.paintFormula(p, b, r.X+(r.W-b.W)/2, r.Y+10+b.Ascent, p.Theme())
			}).Label(src).ContextMenu(func(m *ui.Menu) {
				m.Item("复制公式").OnClick(func() { ui.Current().WriteClipboard("$$" + src + "$$") })
			})
		}
		if b.W > 550 {
			ui.Row().Style(style.Overflow(style.ScrollX), style.Width(style.Fill)).Children(block)
		} else {
			block()
		}
	}
}

type mathGlyphKey struct {
	text         string
	size         float32
	face         tex.Face
	italic, bold bool
}

type mathGlyph struct {
	layout                           func(*ui.Painter, float32, float32, style.Color)
	width, ascent, descent, baseline float32
}

// glyphs keeps a formula run's layout and line metrics for both measurement
// and painting, which would otherwise each copy the layout's lines.
func (e *formulaRenderer) glyphs(face tex.Face, text string, size float32, italic, bold bool) mathGlyph {
	if size > 0 {
		size = float32(math.Round(float64(size)*20)) / 20
	}
	key := mathGlyphKey{text, size, face, italic, bold}
	if glyph, ok := e.mathGlyphs[key]; ok {
		return glyph
	}
	if e.mathGlyphs == nil || len(e.mathGlyphs) > 4096 {
		e.mathGlyphs = map[mathGlyphKey]mathGlyph{}
	}
	// A registration failure still leaves the system serif fallbacks usable.
	_ = loadMathFonts()
	family := mathFont
	if face == tex.FaceAMS {
		family = mathAMSFamily + ", " + family
	} else if italic {
		family = "KaTeX_Math, " + family
	}
	weight := 400
	if bold {
		weight = 700
	}
	layout := ui.ShapeText(text, style.Of(style.Font(family), style.FontSize(size), style.Italic(italic), style.FontWeight(weight)), 0)
	w, h := layout.Width, layout.Height
	glyph := mathGlyph{layout: func(p *ui.Painter, x, y float32, c style.Color) { p.Text(layout, x, y, c) }, width: w, ascent: h * .8, descent: h * .2}
	if lines := layout.Lines; len(lines) > 0 {
		glyph.ascent, glyph.descent, glyph.baseline = lines[0].Ascent, lines[0].Descent, lines[0].Baseline
	}
	e.mathGlyphs[key] = glyph
	return glyph
}

func (e *formulaRenderer) measureMath(face tex.Face, text string, size float32, italic, bold bool) (w, ascent, descent float32) {
	glyph := e.glyphs(face, text, size, italic, bold)
	return glyph.width, glyph.ascent, glyph.descent
}

func (e *formulaRenderer) mathMeasurer() tex.Measure {
	return tex.Measure{Text: e.measureMath, Ink: mathGlyphInk, GlyphRight: mathGlyphRight}
}

func (e *formulaRenderer) paintFormula(p *ui.Painter, box tex.Box, x, y float32, t *ui.Theme) {
	e.paintFormulaScaled(p, box, x, y, 1, t)
}

// paintFormulaScaled draws a formula directly at its target font size instead
// of scaling pre-shaped glyphs through a painter transform, keeping multiple
// formulas on the same surface crisp on whole screen pixels and preventing
// fraction rules or radical strokes from thinning below a readable hairline.
func (e *formulaRenderer) paintFormulaScaled(p *ui.Painter, box tex.Box, x, y, scale float32, t *ui.Theme) {
	if scale <= 0 {
		return
	}
	hairline := func(v float32) float32 {
		sv := v * scale
		if v > 0 && scale < 1 {
			return max(min(v, 0.85), sv)
		}
		return sv
	}
	for _, op := range box.Ops {
		switch op.Kind {
		case "text":
			glyph := e.glyphs(op.Face, op.Text, max(4, op.Size*scale), op.Italic, op.Bold)
			color := t.Text
			if op.Error {
				color = t.Danger
			}
			glyph.layout(p, x+op.X*scale, y+op.Y*scale-glyph.baseline, color)
		case "rule":
			w, h := op.W*scale, op.H*scale
			if op.H > op.W {
				w = hairline(op.W)
			} else {
				h = hairline(op.H)
			}
			p.Fill(ui.Rect{X: x + op.X*scale, Y: y + op.Y*scale, W: w, H: h}, t.Text, 0)
		case "dash-h":
			op.DashRects(func(rx, ry, w, h float32) {
				p.Fill(ui.Rect{X: x + rx*scale, Y: y + ry*scale, W: w * scale, H: hairline(h)}, t.Text, 0)
			})
		case "dash-v":
			op.DashRects(func(rx, ry, w, h float32) {
				p.Fill(ui.Rect{X: x + rx*scale, Y: y + ry*scale, W: hairline(w), H: h * scale}, t.Text, 0)
			})
		case "frame":
			p.Border(ui.Rect{X: x + op.X*scale, Y: y + op.Y*scale, W: op.W * scale, H: op.H * scale}, t.Text, op.Width*scale, 0)
		case "outline":
			var path ui.Path
			px := func(u float32) float32 { return x + (op.X+u)*scale }
			py := func(v float32) float32 { return y + (op.Y+v)*scale }
			for _, step := range op.Outline {
				switch step.Verb {
				case tex.PathMove:
					path.MoveTo(px(step.P[0]), py(step.P[1]))
				case tex.PathLine:
					path.LineTo(px(step.P[0]), py(step.P[1]))
				case tex.PathCurve:
					path.CubeTo(px(step.C1[0]), py(step.C1[1]), px(step.C2[0]), py(step.C2[1]), px(step.P[0]), py(step.P[1]))
				case tex.PathClose:
					path.Close()
				}
			}
			p.FillPath(&path, t.Text)
		case "path":
			pts := make([][2]float32, len(op.Points))
			for i, pt := range op.Points {
				pts[i] = [2]float32{x + pt[0]*scale, y + pt[1]*scale}
			}
			sw := op.Width * scale
			if op.Width > 0 && scale < 1 {
				sw = max(min(op.Width, 0.85), sw)
			}
			p.StrokePolyline(pts, sw, t.Text)
		}
	}
}

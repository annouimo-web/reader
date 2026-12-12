package ui

import (
	"github.com/annouimo-web/reader/navigation"
	"github.com/annouimo-web/reader/workspace"
	"github.com/egoist/mygo/ui"
	"slices"
	"strings"
)

// Measure the actual typeface, including fallback glyphs for mixed scripts.
// 列宽和展开空间分配以正常宽桌面窗口为主；空间不足自然横向滚动，
// 窄窗口保持基本可用即可，不再专门优化窄窗口排版。保留 leaf 与主动展开规则。
func measure(v string, size float32) float32 {
	var w float32
	for _, g := range ui.Shape(v, ui.Font{Size: size}) {
		w += g.Advance
	}
	return w
}
func naturalWidths(nodes []*navigation.Node, raw bool) []float32 {
	widths := make([]float32, len(nodes))
	for i, n := range nodes {
		w := max(float32(190), min(320, measure(n.Label(raw), 14)+60))
		for _, v := range n.Children {
			w = max(w, min(320, measure(v.Label(raw), 13)+94))
			if !raw && v.Method != "" {
				w = max(w, min(302, measure(v.Method, 12)*.53+92))
			}
		}
		widths[i] = w
	}
	return widths
}
func fitWidth(ws []float32, i int, total float32) float32 {
	if len(ws) == 1 {
		return min(total, 740)
	}
	var sum float32
	for _, w := range ws {
		sum += w - 172
	}
	free := max(0, total-172*float32(len(ws)))
	return min(470, 172+(ws[i]-172)*free/sum)
}
func wrapped(v string, size, width float32) float32 {
	if v == "" {
		return 0
	}
	var rows float32
	for line := range strings.SplitSeq(v, "\n") {
		rows++
		var x float32
		for _, g := range ui.Shape(line, ui.Font{Size: size}) {
			if x+g.Advance > width {
				x = 0
				rows++
			}
			x += g.Advance
		}
	}
	return rows*(size*1.4) + 2
}

// Charge an entire level before admitting any automatic descendants.
// Pinned rows may overflow; a collapsed pin and leaf always stop automatic descent.
func expansion(root *navigation.Node, b *workspace.Branch, width, budget float32) map[*navigation.Node]bool {
	open := map[*navigation.Node]bool{}
	// Ordinary files and column links alone leave nothing to expand.
	if !slices.ContainsFunc(root.Children, func(n *navigation.Node) bool { return n.Dir && (b.Raw || !n.Column) }) {
		return open
	}
	type candidate struct {
		n     *navigation.Node
		depth int
	}
	var queue []candidate
	rank := func(n *navigation.Node) int {
		if n.Changed() {
			return 0
		}
		if n.Marked {
			return 1
		}
		return 2
	}
	var level func(*navigation.Node, int, bool)
	level = func(parent *navigation.Node, depth int, pinned bool) {
		if !pinned && float32(len(parent.Children))*10 > budget {
			return
		}
		available := max(48, width-61-float32(min(depth, 7)*13))
		cost, compact := float32(0), float32(0)
		var children []candidate
		for _, n := range parent.Children {
			if n.Metadata() || (!b.Raw && n.Compact(b.File) && !b.Open[n.Path]) {
				chip := measure(n.Label(true), 11) + 27
				if compact == 0 || compact+chip > available+38 {
					cost += 24
					compact = 0
				}
				compact += chip
				continue
			}
			title := n.Label(b.Raw)
			for compressible(n, b.Raw) {
				n = n.Children[0]
				title += "/" + n.Label(true)
			}
			textWidth := available
			if n.Counts != [3]int{} {
				textWidth = max(45, textWidth-46)
			}
			cost += 8 + wrapped(title, 13, textWidth)
			if !b.Raw && !n.Column {
				cost += wrapped(n.Method, 12, textWidth)
				if n.Prior != n.Info {
					cost += wrapped("原 · "+n.Prior.Name+" "+n.Prior.Method, 12, textWidth)
				}
			}
			if n.Change.Kind == "R" {
				cost += wrapped("← "+n.Change.Old, 11, textWidth)
			}
			if !pinned && cost > budget {
				return
			}
			if n.Dir && (!n.Column || b.Raw) {
				children = append(children, candidate{n, depth + 1})
			}
		}
		open[parent] = true
		budget -= cost
		for _, v := range children {
			n := v.n
			if yes, ok := b.Open[n.Path]; ok {
				if yes {
					level(n, v.depth, true)
				}
				continue
			}
			if !b.Raw && n.Leaf {
				continue
			}
			if n.Changed() || !b.Raw && n.Marked {
				queue = append(queue, v)
			}
		}
	}
	level(root, 0, true)
	for len(queue) > 0 && budget > 20 {
		i := slices.IndexFunc(queue, func(v candidate) bool { return rank(v.n) == 0 })
		if i < 0 {
			i = 0
		}
		v := queue[i]
		queue = slices.Delete(queue, i, i+1)
		level(v.n, v.depth, false)
	}
	return open
}
func compressible(n *navigation.Node, raw bool) bool {
	return !raw && n.Dir && !n.Column && n.Info == (navigation.Info{}) && n.Info == n.Prior && len(n.Children) == 1 && n.Children[0].Dir && !n.Children[0].Column && n.Children[0].Info == (navigation.Info{})
}

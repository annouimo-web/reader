package reading

import (
	"context"
	"github.com/annouimo-web/reader/repository"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestFixedLinks(t *testing.T) {
	d := Document{Path: "docs/a.md", Files: map[string]repository.Entry{"图.png": {ID: "a"}}}
	for _, bad := range []string{"https://host/图.png", "//host/图.png", "../../图.png", "file:///图.png"} {
		if p, _ := d.resolve(bad); p != "" {
			t.Fatal(bad)
		}
	}
	if p, h := d.resolve("../图.png#标题"); p != "图.png" || h != "标题" {
		t.Fatal(p, h)
	}
}
func TestNativeMath(t *testing.T) {
	d := Document{Text: "行内 $x^2$ 和 $\\sqrt{b}$\n\n$$\n" + `\int_0^1 x^2 dx=\frac13\quad\begin{pmatrix}1&2\\3&4\end{pmatrix}` + "\n$$"}
	tt := ui.NewTester(func() { d.View(context.Background(), "", nil, false) }, 540, 220)
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		tt.Frame()
		if tt.Image().Bounds().Empty() {
			t.Fatal("empty")
		}
	}
}
func TestAstro(t *testing.T) {
	l := astroLanguage()
	var state uint64
	for _, line := range []string{"---", "const x: number = 1", "---", "<h1>Hi</h1>"} {
		tokens, next := l.Tokenizer.Tokenize(line, state, nil)
		if len(tokens) == 0 {
			t.Fatal(line)
		}
		state = next
	}
}

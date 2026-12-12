package navigation

import "testing"

func TestPriority(t *testing.T) {
	for _, s := range []string{"semantic.toml", "commits.toml"} {
		n := &Node{Path: s, Marked: true, Counts: [3]int{1}}
		if !n.Compact(s) {
			t.Fatal(s)
		}
	}
	if (&Node{Path: "agents", Dir: true}).Compact("") {
		t.Fatal("ordinary folder")
	}
	if !(&Node{Path: "go.sum"}).Compact("") || (&Node{Path: "go.sum", Semantic: true}).Compact("") {
		t.Fatal("secondary")
	}
}

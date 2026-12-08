package tui

import (
	"os"
	"testing"

	"github.com/widnyana/meta7-tui/internal/discover"
	"github.com/widnyana/meta7-tui/internal/render"
	"github.com/widnyana/meta7-tui/internal/stategraph"
)

func TestRealHarnessRendersEveryStateGraph(t *testing.T) {
	dir := os.Getenv("META7_TUI_HARNESS_REPO")
	if dir == "" {
		t.Skip("set META7_TUI_HARNESS_REPO to a repo containing .harness")
	}
	root, err := discover.FindRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := discover.Entries(root)
	if err != nil {
		t.Fatal(err)
	}
	drawn := 0
	for _, e := range entries {
		d := buildDoc(e, readFile, render.Options{Color: true})
		if len(d.problems) > 0 {
			t.Fatalf("%s: %v", e.Stem, d.problems)
		}
		if d.graph.Dialect != stategraph.DialectRaw && e.State != "" {
			if len(d.diagram.Lines) == 0 {
				t.Fatalf("%s: %s graph drew nothing", e.Stem, d.graph.Dialect)
			}
			drawn++
		}
		if d.implText != "" {
			for _, width := range []int{30, 60, 120} {
				lines, err := renderMarkdown(d.implText, width)
				if err != nil || len(lines) == 0 {
					t.Fatalf("%s: markdown at %d: %v", e.Stem, width, err)
				}
			}
		}
		for tb := tab(0); tb < tabCount; tb++ {
			if len(d.lines(tb)) == 0 {
				t.Fatalf("%s: tab %d empty", e.Stem, tb)
			}
		}
	}
	t.Logf("entries=%d drawn=%d", len(entries), drawn)
}

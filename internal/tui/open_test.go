package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/widnyana/meta7-tui/internal/discover"
	"github.com/widnyana/meta7-tui/internal/render"
)

func TestRelPath(t *testing.T) {
	cases := []struct{ cwd, path, want string }{
		{"/w/foras", "/w/foras/.harness/impl/.1.impl", ".harness/impl/.1.impl"},
		{"/w/other", "/w/foras/.harness/x", "../foras/.harness/x"},
		{"/w/foras/sub", "/w/foras/.harness/x", "../.harness/x"},
		{"", "/abs/x", "/abs/x"},
		{"/w", "", "-"},
	}
	for _, c := range cases {
		if got := relPath(c.cwd, c.path); got != c.want {
			t.Fatalf("relPath(%q,%q) = %q want %q", c.cwd, c.path, got, c.want)
		}
	}
}

func TestHeaderShowsRelativePathsAndTruncatesLeft(t *testing.T) {
	e := discover.Entry{Stem: "x", Bucket: discover.BucketActive, State: "/w/foras/.harness/impl/.x.state.graph", Impl: "/w/foras/.harness/impl/.x.impl"}
	m := newModel(discover.Root{}, []discover.Entry{e}, fakeRead(map[string]string{"/w/foras/.harness/impl/.x.state.graph": "A = x.y(status=\"done\")\n", "/w/foras/.harness/impl/.x.impl": "x"}), nil)
	m.cfg.Cwd = "/w/foras"
	m = press(sized(m, 120, 30), tea.KeyMsg{Type: tea.KeyEnter})
	out := ansi.Strip(m.View())
	for _, want := range []string{"impl:  .harness/impl/.x.impl", "state: .harness/impl/.x.state.graph"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
	lines := m.pathLines("state: ", e.State, 24)
	if len(lines) < 2 {
		t.Fatalf("long path must wrap: %q", lines)
	}
	joined := ""
	for _, l := range lines {
		plain := ansi.Strip(l)
		if ansi.StringWidth(plain) > 24 {
			t.Fatalf("wide line %q", plain)
		}
		joined += strings.TrimSpace(strings.TrimPrefix(plain, "state:"))
	}
	if joined != ".harness/impl/.x.state.graph" {
		t.Fatalf("wrapped path lost text: %q", joined)
	}
}

const openState = "A = x.y(status=\"done\")\nOPEN.1 = \"first long item that needs wrapping at narrow widths to stay readable\"\nOPEN.2 = \"second\"\nOPEN.1.status = \"closed\"   evidence=\"fixed in abc123\"\nviolation.1 = \"a violation\"\n"

func openModel(w, h int, state string) model {
	e := discover.Entry{Stem: "x", Bucket: discover.BucketActive, State: "/s"}
	m := newModel(discover.Root{}, []discover.Entry{e}, fakeRead(map[string]string{"/s": state}), nil)
	m = press(sized(m, w, h), tea.KeyMsg{Type: tea.KeyEnter})
	return press(m, runes("6"))
}

func TestOpenTabListsOpenFirstThenClosedWithEvidence(t *testing.T) {
	out := ansi.Strip(openModel(120, 30, openState).View())
	for _, want := range []string{"6 Open", "violations (1)", "open (1)", "closed (1)", "OPEN.2  second", "OPEN.1  first long item", "fixed in abc123", "violation.1  a violation"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
	if strings.Index(out, "open (1)") > strings.Index(out, "closed (1)") {
		t.Fatalf("open must precede closed:\n%s", out)
	}
}

func TestDiagramTabPointsToItemsInsteadOfListingThem(t *testing.T) {
	m := openModel(120, 30, openState)
	m = press(m, runes("1"))
	out := ansi.Strip(m.View())
	if !strings.Contains(out, "1 open, 1 closed items: press 6") || strings.Contains(out, "second") {
		t.Fatalf("view:\n%s", out)
	}
}

func TestOpenTabWithoutItems(t *testing.T) {
	if !strings.Contains(openModel(100, 24, "A = x.y(status=\"done\")\n").View(), "no open items") {
		t.Fatal("empty message missing")
	}
}

func TestOpenTabFitsEverySize(t *testing.T) {
	for _, size := range [][2]int{{120, 30}, {70, 20}, {45, 15}, {30, 10}, {12, 5}} {
		lines := strings.Split(openModel(size[0], size[1], openState).View(), "\n")
		if len(lines) != size[1] {
			t.Fatalf("%v: %d lines", size, len(lines))
		}
		for _, l := range lines {
			if ansi.StringWidth(l) > size[0] {
				t.Fatalf("%v: wide line %q", size, l)
			}
		}
	}
}

func TestQueueNodesChainAfterLastSink(t *testing.T) {
	var s strings.Builder
	s.WriteString("A = x.y(status=\"done\")\nB = x.y(status=\"done\")\nA -> B\n")
	for i := 1; i <= 3; i++ {
		fmt.Fprintf(&s, "Q%d = impl(status=\"pending\")\n", i)
	}
	e := discover.Entry{Stem: "x", Bucket: discover.BucketActive, State: "/s"}
	d := buildDoc(e, fakeRead(map[string]string{"/s": s.String()}), render.Options{})
	if !hasEdge(d.graph, "B", "Q1") || !hasEdge(d.graph, "Q1", "Q2") || !hasEdge(d.graph, "Q2", "Q3") {
		t.Fatalf("edges = %v", d.graph.Edges)
	}
	if !strings.Contains(d.summaryLine(), "queue chained after B (file order)") {
		t.Fatalf("summary = %q", d.summaryLine())
	}
	one := "A = x.y(status=\"done\")\nB = x.y(status=\"done\")\nA -> B\nQ1 = impl(status=\"pending\")\n"
	if d := buildDoc(e, fakeRead(map[string]string{"/s": one}), render.Options{}); d.edgeNote != "" {
		t.Fatalf("a single isolated node is not a queue: %q", d.edgeNote)
	}
}

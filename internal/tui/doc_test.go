package tui

import (
	"os"
	"strings"
	"testing"

	"github.com/widnyana/meta7-tui/internal/discover"
	"github.com/widnyana/meta7-tui/internal/render"
	"github.com/widnyana/meta7-tui/internal/stategraph"
)

func realRead(path string) (string, error) {
	b, err := os.ReadFile(path)
	return string(b), err
}

func hasEdge(g stategraph.Graph, from, to string) bool {
	for _, e := range g.Edges {
		if e.From == from && e.To == to {
			return true
		}
	}
	return false
}

func TestSparseGraphGetsEdgesFromItsImpl(t *testing.T) {
	e := discover.Entry{Stem: "95", Bucket: discover.BucketActive, State: "testdata/sparse95.state.graph", Impl: "testdata/sparse95.impl"}
	d := buildDoc(e, realRead, render.Options{})
	if len(d.graph.Nodes) != 8 {
		t.Fatalf("nodes = %d", len(d.graph.Nodes))
	}
	for _, edge := range [][2]string{{"p_lib", "p_cli"}, {"p_driver", "p_cli"}, {"a_cfg", "p_docs"}, {"p_gate", "p_docs"}} {
		if edge[0] == "p_gate" {
			if hasEdge(d.graph, "p_docs", "p_gate") != true {
				t.Fatalf("gate must follow p_docs")
			}
			continue
		}
		if !hasEdge(d.graph, edge[0], edge[1]) {
			t.Fatalf("missing edge %v in %v", edge, d.graph.Edges)
		}
	}
	for _, e := range d.graph.Edges {
		if e.From == "impl95" || e.To == "impl95" {
			t.Fatalf("run node must stay unchained: %v", e)
		}
	}
	if !strings.Contains(d.summaryLine(), "edges from impl") {
		t.Fatalf("summary = %q", d.summaryLine())
	}
	if len(d.diagram.Boxes) != 8 {
		t.Fatalf("boxes = %d", len(d.diagram.Boxes))
	}
	_, a := d.diagram.Box("p_cli")
	_, b := d.diagram.Box("p_lib")
	if !a || !b {
		t.Fatalf("p_cli and p_lib must be drawn")
	}
	cli, _ := d.diagram.Box("p_cli")
	lib, _ := d.diagram.Box("p_lib")
	if cli.Rank <= lib.Rank {
		t.Fatalf("p_cli must sit below p_lib: %d vs %d", cli.Rank, lib.Rank)
	}
}

func TestSparseGraphWithoutImplChainsInFileOrder(t *testing.T) {
	e := discover.Entry{Stem: "x", Bucket: discover.BucketActive, State: "/s"}
	state := "run = impl(status=\"running\")\nA.status = \"pending\"\nB.status = \"pending\"\nC.status = \"pending\"\n"
	d := buildDoc(e, fakeRead(map[string]string{"/s": state}), render.Options{})
	if !hasEdge(d.graph, "A", "B") || !hasEdge(d.graph, "B", "C") || len(d.graph.Edges) != 2 {
		t.Fatalf("edges = %v", d.graph.Edges)
	}
	if !strings.Contains(d.summaryLine(), "edges inferred (file order)") {
		t.Fatalf("summary = %q", d.summaryLine())
	}
}

func TestDeclaredEdgeGraphIsUntouched(t *testing.T) {
	e := discover.Entry{Stem: "x", Bucket: discover.BucketActive, State: "/s", Impl: "/i"}
	files := map[string]string{"/s": "A = x.y(status=\"done\")\nB = x.y(status=\"done\")\nA -> B\n", "/i": "- B: thing (depends on A)\n- A: first\n"}
	d := buildDoc(e, fakeRead(files), render.Options{})
	if len(d.graph.Edges) != 1 || d.edgeNote != "" {
		t.Fatalf("edges = %v note=%q", d.graph.Edges, d.edgeNote)
	}
}

package stategraph

import (
	"os"
	"path/filepath"
	"testing"
)

func load(t *testing.T, name string) Graph {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return Parse(string(data))
}

func TestFBPFoldsUpdatesLastWins(t *testing.T) {
	g := load(t, "fbp.state.graph")
	if g.Dialect != DialectFBP || g.Name != "foras_runtime" {
		t.Fatalf("dialect=%s name=%s", g.Dialect, g.Name)
	}
	if len(g.Nodes) != 6 || len(g.Edges) != 5 {
		t.Fatalf("nodes=%d edges=%d", len(g.Nodes), len(g.Edges))
	}
	commit2, _ := g.Node("COMMIT2")
	if commit2.Status != StatusDone || commit2.SHA != "c48f67c" {
		t.Fatalf("COMMIT2 = %+v", commit2)
	}
	w1, _ := g.Node("W1")
	if w1.Status != StatusDone || w1.Wave != "1" {
		t.Fatalf("W1 = %+v", w1)
	}
	gate1, _ := g.Node("GATE1")
	if gate1.Note == "" {
		t.Fatalf("GATE1 note empty")
	}
}

func TestFBPPassNormalizesToDone(t *testing.T) {
	g := load(t, "big.state.graph")
	n, ok := g.Node("GATE_DB")
	if !ok || n.Status != StatusDone || n.RawStat != "pass" {
		t.Fatalf("GATE_DB = %+v", n)
	}
}

func TestFBPChainedEdges(t *testing.T) {
	g := load(t, "chain.state.graph")
	if g.Dialect != DialectFBP {
		t.Fatalf("dialect = %s", g.Dialect)
	}
	want := Edge{From: "u_probe", To: "u_bun"}
	found := false
	for _, e := range g.Edges {
		if e == want {
			found = true
		}
	}
	if !found || len(g.Edges) != 11 {
		t.Fatalf("edges = %d found=%v", len(g.Edges), found)
	}
	if len(g.Open) != 20 {
		t.Fatalf("open = %d", len(g.Open))
	}
}

func TestPipeTableInfersChain(t *testing.T) {
	g := load(t, "table.state.graph")
	if g.Dialect != DialectTable || !g.Inferred {
		t.Fatalf("dialect=%s inferred=%v", g.Dialect, g.Inferred)
	}
	if len(g.Nodes) != 11 || len(g.Edges) != 10 {
		t.Fatalf("nodes=%d edges=%d", len(g.Nodes), len(g.Edges))
	}
	n, _ := g.Node("p_check")
	if n.Status != StatusDone || n.Note == "" {
		t.Fatalf("p_check = %+v", n)
	}
}

func TestArrowListDefinesNodesFromEdges(t *testing.T) {
	g := load(t, "arrows.state.graph")
	if g.Dialect != DialectArrows {
		t.Fatalf("dialect = %s", g.Dialect)
	}
	if len(g.Nodes) != 3 || len(g.Edges) != 2 {
		t.Fatalf("nodes=%d edges=%d", len(g.Nodes), len(g.Edges))
	}
}

func TestProseOnlyIsRaw(t *testing.T) {
	g := load(t, "raw.state.graph")
	if g.Dialect != DialectRaw || len(g.Nodes) != 0 || g.Raw == "" {
		t.Fatalf("dialect=%s nodes=%d", g.Dialect, len(g.Nodes))
	}
}

func TestEmptyIsRaw(t *testing.T) {
	if g := Parse(""); g.Dialect != DialectRaw {
		t.Fatalf("dialect = %s", g.Dialect)
	}
}

func TestUpdateOnUndefinedNodeCreatesIt(t *testing.T) {
	g := Parse("X.status = \"running\"\nX.retry_count = \"2\"\n")
	n, ok := g.Node("X")
	if !ok || n.Status != StatusRunning || n.Retries != "2" {
		t.Fatalf("X = %+v ok=%v", n, ok)
	}
}

func TestViolationAndOpenTracked(t *testing.T) {
	g := Parse("A = impl.subgraph(status=\"pending\")\nOPEN.1 = \"leak\"\nviolation.1 = \"E1 late\"\n")
	if len(g.Open) != 1 || len(g.Violations) != 1 {
		t.Fatalf("open=%d violations=%d", len(g.Open), len(g.Violations))
	}
}

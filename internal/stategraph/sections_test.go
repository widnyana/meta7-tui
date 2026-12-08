package stategraph

import (
	"strings"
	"testing"
)

func nodeOf(t *testing.T, g Graph, id string) Node {
	t.Helper()
	n, ok := g.Node(id)
	if !ok {
		t.Fatalf("node %s missing", id)
	}
	return n
}

func hasEdgeBetween(g Graph, from, to string) bool {
	for _, e := range g.Edges {
		if e.From == from && e.To == to {
			return true
		}
	}
	return false
}

func TestSectionsCDPWavesGatesAndCommits(t *testing.T) {
	g := load(t, "sections_cdp.state.graph")
	if g.Dialect != DialectSections || !g.Inferred {
		t.Fatalf("dialect=%s inferred=%v", g.Dialect, g.Inferred)
	}
	unit := nodeOf(t, g, "U_ANOA_SCHEMA")
	if unit.Wave != "1" || unit.Status != StatusDone || unit.Kind != "impl.subgraph" {
		t.Fatalf("unit = %+v", unit)
	}
	commit := nodeOf(t, g, "COMMIT_1")
	if commit.Kind != "impl.commit" || commit.SHA != "117cc84" || commit.Status != StatusDone {
		t.Fatalf("commit = %+v", commit)
	}
	if nodeOf(t, g, "GATE_ANOA_1").Kind != "impl.gate" || nodeOf(t, g, "GATE_INTEGRATION").Wave != "FINAL" {
		t.Fatalf("gate kinds wrong")
	}
	for _, e := range [][2]string{{"U_ANOA_SCHEMA", "GATE_ANOA_1"}, {"GATE_ANOA_1", "COMMIT_1"}, {"COMMIT_1", "U_ANOA_SUPERVISOR"}, {"U_ANOA_SUPERVISOR", "GATE_ANOA_2"}} {
		if !hasEdgeBetween(g, e[0], e[1]) {
			t.Fatalf("missing edge %v", e)
		}
	}
	if nodeOf(t, g, "U_ANOA_SCHEMA").Retries != "0" {
		t.Fatalf("retries not attached")
	}
	if len(Waves(g)) < 5 {
		t.Fatalf("waves = %v", labels(Waves(g)))
	}
}

func TestSectionsToolsProfilesNotesAndPendingPush(t *testing.T) {
	g := load(t, "sections_tools.state.graph")
	if g.Dialect != DialectSections {
		t.Fatalf("dialect = %s", g.Dialect)
	}
	u := nodeOf(t, g, "U_DB_PROFILES")
	if u.SHA != "2f0b0b0" || !strings.Contains(u.Note, "migration 00067") {
		t.Fatalf("unit = %+v", u)
	}
	push := nodeOf(t, g, "PUSH")
	if push.Status != StatusPending {
		t.Fatalf("PUSH = %+v", push)
	}
	if !strings.Contains(strings.Join(g.Meta, "\n"), "MODE: impl") {
		t.Fatalf("meta = %v", g.Meta)
	}
}

func TestSectionsW3WithoutWavesGivesUnlinkedNodes(t *testing.T) {
	g := load(t, "sections_w3.state.graph")
	if g.Dialect != DialectSections || len(g.Edges) != 0 || g.HasWaves() {
		t.Fatalf("dialect=%s edges=%d", g.Dialect, len(g.Edges))
	}
	if nodeOf(t, g, "SCHEDULES_FEATURE").Status != StatusSkipped || nodeOf(t, g, "GO_BUILD").Status != StatusDone {
		t.Fatalf("statuses wrong")
	}
	if nodeOf(t, g, "BACKEND").Status != StatusUnknown || nodeOf(t, g, "BACKEND").SHA != "3d78604" {
		t.Fatalf("BACKEND = %+v", nodeOf(t, g, "BACKEND"))
	}
}

func TestOtherDialectsStillWinOverSections(t *testing.T) {
	for _, f := range []string{"fbp.state.graph", "table.state.graph", "arrows.state.graph"} {
		if load(t, f).Dialect == DialectSections {
			t.Fatalf("%s must keep its own dialect", f)
		}
	}
	if Parse("just prose\nwith no structure\n").Dialect != DialectRaw {
		t.Fatalf("prose must stay raw")
	}
}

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

func TestInlineWaveDeclarationsAndRunStatus(t *testing.T) {
	g := load(t, "sections_inline.state.graph")
	if g.Dialect != DialectSections || len(g.Nodes) != 3 {
		t.Fatalf("dialect=%s nodes=%d", g.Dialect, len(g.Nodes))
	}
	unit := nodeOf(t, g, "U_REGRESSION_CONTRACTS")
	if unit.Wave != "1" || unit.Kind != "impl.subgraph" || unit.Status != StatusRunning {
		t.Fatalf("unit = %+v", unit)
	}
	if nodeOf(t, g, "GATE_REGRESSION_CONTRACTS").Kind != "impl.gate" || nodeOf(t, g, "COMMIT_1").Kind != "impl.commit" {
		t.Fatalf("kinds wrong")
	}
	if nodeOf(t, g, "GATE_REGRESSION_CONTRACTS").Status != StatusRunning || nodeOf(t, g, "COMMIT_1").Status != StatusPending {
		t.Fatalf("the dispatched wave runs, FINAL stays pending")
	}
	for _, e := range [][2]string{{"U_REGRESSION_CONTRACTS", "GATE_REGRESSION_CONTRACTS"}, {"GATE_REGRESSION_CONTRACTS", "COMMIT_1"}} {
		if !hasEdgeBetween(g, e[0], e[1]) {
			t.Fatalf("missing edge %v", e)
		}
	}
	if _, ok := g.Node("STATUS"); ok {
		t.Fatalf("STATUS must not be a node")
	}
	if !g.Progress().Incomplete() {
		t.Fatalf("a dispatched wave is incomplete: %+v", g.Progress())
	}
}

func TestInlineStatusDoneMarksEverythingDone(t *testing.T) {
	g := Parse("WAVE 1 : A\nGATE WAVE 1 : G\nFINAL : COMMIT_1\nSTATUS : complete\n")
	if g.Dialect != DialectSections || g.Progress().Incomplete() {
		t.Fatalf("dialect=%s progress=%+v", g.Dialect, g.Progress())
	}
}

func TestNotesBlockNeverBecomesNodes(t *testing.T) {
	g := Parse("WAVE 1 : A\nNOTES:\n  fix: something\n  other: thing\n")
	if len(g.Nodes) != 1 {
		t.Fatalf("nodes = %+v", g.Nodes)
	}
}

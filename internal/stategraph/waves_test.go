package stategraph

import (
	"strings"
	"testing"
)

func labels(ws []Wave) string {
	out := make([]string, len(ws))
	for i, w := range ws {
		out[i] = w.Label
	}
	return strings.Join(out, ",")
}

func TestWavesOrderNumericThenNamedThenFinal(t *testing.T) {
	g := Parse(strings.Join([]string{
		`A = x.y(wave="10", status="done")`,
		`B = x.y(wave="2", status="done")`,
		`C = x.y(wave="FINAL", status="done")`,
		`D = x.y(wave="X1", status="done")`,
		`E = x.y(wave="1", status="done")`,
		`F = x.y(wave="final", status="done")`,
		`G = x.y(wave="0", status="done")`,
	}, "\n"))
	if got := labels(Waves(g)); got != "0,1,2,10,X1,FINAL" {
		t.Fatalf("order = %s", got)
	}
	final := Waves(g)[5]
	if final.Total != 2 {
		t.Fatalf("final and FINAL must merge: %+v", final)
	}
}

func TestWaveProgressGateAndCommit(t *testing.T) {
	g := load(t, "fbp.state.graph")
	ws := Waves(g)
	if len(ws) != 2 {
		t.Fatalf("waves = %s", labels(ws))
	}
	w1 := ws[0]
	if w1.Label != "1" || w1.Total != 3 || w1.Done != 3 || w1.Gate != StatusDone || w1.Commit != "edf9891" {
		t.Fatalf("w1 = %+v", w1)
	}
	if strings.Join(w1.Nodes, ",") != "W1,GATE1,COMMIT1" {
		t.Fatalf("nodes = %v", w1.Nodes)
	}
}

func TestWaveGateAggregatesWorstStatus(t *testing.T) {
	g := Parse("G1 = impl.gate(wave=\"1\", status=\"done\")\nG2 = impl.gate(wave=\"1\", status=\"failed\")\nG3 = impl.gate(wave=\"1\", status=\"running\")\n")
	w := Waves(g)[0]
	if w.Gate != StatusFailed || w.Gates != 3 || w.Failed != 1 || w.Running != 1 {
		t.Fatalf("wave = %+v", w)
	}
	g = Parse("G1 = impl.gate(wave=\"1\", status=\"done\")\nG2 = impl.gate(wave=\"1\", status=\"pending\")\n")
	if Waves(g)[0].Gate != StatusPending {
		t.Fatalf("pending must outrank done: %+v", Waves(g)[0])
	}
}

func TestWavelessGraphHasNoWaves(t *testing.T) {
	g := load(t, "table.state.graph")
	if g.HasWaves() || len(Waves(g)) != 0 {
		t.Fatalf("table graph has no waves")
	}
	if !load(t, "fbp.state.graph").HasWaves() {
		t.Fatalf("fbp graph has waves")
	}
}

func TestRealPlanGraphWaves(t *testing.T) {
	ws := Waves(load(t, "plan.state.graph"))
	if got := labels(ws); !strings.HasPrefix(got, "0,1,2,3") {
		t.Fatalf("plan waves = %s", got)
	}
	if ws[1].Total != 4 {
		t.Fatalf("wave 1 explores = %+v", ws[1])
	}
}

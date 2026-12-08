package render

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/widnyana/meta7-tui/internal/stategraph"
)

func parse(src string) stategraph.Graph { return stategraph.Parse(src) }

const pair = "A = x.y(status=\"done\")\nB = x.y(status=\"pending\")\nA -> B\n"

func TestDrawPairGolden(t *testing.T) {
	got := strings.Join(Draw(parse(pair), Options{}).Lines, "\n")
	want := strings.Join([]string{
		"  ┌───────┐",
		"  │ A     │",
		"  │ done  │",
		"  └───┬───┘",
		"      │",
		"      ▼",
		" ┌─────────┐",
		" │ B       │",
		" │ pending │",
		" └─────────┘",
	}, "\n")
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestDrawASCIIOnlyHasNoBoxGlyphs(t *testing.T) {
	out := strings.Join(Draw(parse(pair), Options{ASCIIOnly: true}).Lines, "\n")
	for _, r := range out {
		if r > 127 {
			t.Fatalf("non-ascii rune %q in:\n%s", r, out)
		}
	}
	if !strings.Contains(out, "v") || !strings.Contains(out, "+") {
		t.Fatalf("expected ascii arrow and corners:\n%s", out)
	}
}

func TestDrawBackEdgeListed(t *testing.T) {
	d := Draw(parse("A = x.y(status=\"done\")\nB = x.y(status=\"done\")\nA -> B\nB -> A\n"), Options{})
	if len(d.Back) != 1 || d.Back[0] != "back-edge: B -> A" {
		t.Fatalf("back = %v", d.Back)
	}
}

func TestDrawEmptyGraph(t *testing.T) {
	if d := Draw(parse("just prose\n"), Options{}); len(d.Lines) != 0 {
		t.Fatalf("lines = %v", d.Lines)
	}
}

func TestDrawLongNodeIDTruncated(t *testing.T) {
	id := strings.Repeat("x", 60)
	d := Draw(parse(id+" = x.y(status=\"done\")\n"), Options{})
	if !strings.Contains(strings.Join(d.Lines, "\n"), "..") {
		t.Fatalf("id not truncated:\n%s", strings.Join(d.Lines, "\n"))
	}
	if d.Width > maxIDLength+8 {
		t.Fatalf("width = %d", d.Width)
	}
}

func TestDrawEveryFixtureWithoutPanic(t *testing.T) {
	files, err := filepath.Glob("../../testdata/*.state.graph")
	if err != nil || len(files) == 0 {
		t.Fatalf("fixtures: %v %v", files, err)
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		g := parse(string(data))
		d := Draw(g, Options{Color: true})
		if g.Dialect != stategraph.DialectRaw && len(d.Lines) == 0 {
			t.Fatalf("%s drew nothing", f)
		}
	}
}

func TestMermaidShape(t *testing.T) {
	out := Mermaid(parse(pair))
	for _, want := range []string{"flowchart TD", `n0["A<br/>done"]`, "n0 --> n1", "classDef done", "class n1 pending"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}

func TestMermaidEscapesQuotes(t *testing.T) {
	g := stategraph.Graph{Nodes: []stategraph.Node{{ID: `a"b`}}}
	if strings.Contains(Mermaid(g), `a"b`) {
		t.Fatalf("quote not escaped")
	}
}

const diamond = "A = x.y(status=\"done\")\nB = x.y(status=\"done\")\nC = x.y(status=\"running\")\nD = x.y(status=\"pending\")\nA -> B\nA -> C\nB -> D\nC -> D\nA -> D\n"

func TestBoxesExposeGeometryForRealNodesOnly(t *testing.T) {
	d := Draw(parse(diamond), Options{})
	if len(d.Boxes) != 4 {
		t.Fatalf("boxes = %+v", d.Boxes)
	}
	a, ok := d.Box("A")
	if !ok || a.Rank != 0 || a.H != boxHeight || a.W < 5 {
		t.Fatalf("A = %+v", a)
	}
	dBox, _ := d.Box("D")
	if dBox.Rank != 2 || dBox.Y <= a.Y {
		t.Fatalf("D = %+v", dBox)
	}
	for _, b := range d.Boxes {
		if strings.HasPrefix(b.ID, "~") {
			t.Fatalf("dummy leaked: %+v", b)
		}
	}
}

func TestSelectedBoxUsesDoubleFrameEvenWithoutColor(t *testing.T) {
	d := Draw(parse(pair), Options{Selected: "A"})
	out := strings.Join(d.Lines, "\n")
	if !strings.Contains(out, "╔") || strings.Count(out, "┌") != 1 {
		t.Fatalf("only A must be double-framed:\n%s", out)
	}
	ascii := strings.Join(Draw(parse(pair), Options{Selected: "A", ASCIIOnly: true}).Lines, "\n")
	if !strings.Contains(ascii, "=") {
		t.Fatalf("selection must stay visible in ascii mode:\n%s", ascii)
	}
}

func TestNeighborMovesSpatially(t *testing.T) {
	d := Draw(parse(diamond), Options{})
	if id, ok := Neighbor(d.Boxes, "A", Down); !ok || (id != "B" && id != "C") {
		t.Fatalf("down from A = %q %v", id, ok)
	}
	b, _ := Neighbor(d.Boxes, "A", Down)
	other := "C"
	if b == "C" {
		other = "B"
	}
	if id, ok := Neighbor(d.Boxes, b, Right); ok && id != other {
		t.Fatalf("right of %s = %q", b, id)
	}
	if id, ok := Neighbor(d.Boxes, "D", Up); !ok || (id != "B" && id != "C") {
		t.Fatalf("up from D = %q %v", id, ok)
	}
	if _, ok := Neighbor(d.Boxes, "A", Up); ok {
		t.Fatalf("nothing above A")
	}
	if _, ok := Neighbor(d.Boxes, "D", Down); ok {
		t.Fatalf("nothing below D")
	}
	if _, ok := Neighbor(d.Boxes, "ghost", Down); ok {
		t.Fatalf("unknown id must not navigate")
	}
}

func TestNeighborSkipsDummyOnlyRanks(t *testing.T) {
	d := Draw(parse("A = x.y(status=\"done\")\nB = x.y(status=\"done\")\nC = x.y(status=\"done\")\nA -> B\nB -> C\nA -> C\n"), Options{})
	if id, ok := Neighbor(d.Boxes, "A", Down); !ok || id != "B" {
		t.Fatalf("down from A = %q", id)
	}
	if id, ok := Neighbor(d.Boxes, "C", Up); !ok || id != "B" {
		t.Fatalf("up from C = %q", id)
	}
}

const waved = "A = x.y(wave=\"1\", status=\"done\")\nB = x.y(wave=\"2\", status=\"done\")\nC = x.y(wave=\"FINAL\", status=\"pending\")\nA -> B -> C\n"

func TestGutterLabelsEachRankWithItsWave(t *testing.T) {
	d := Draw(parse(waved), Options{})
	out := strings.Join(d.Lines, "\n")
	for _, want := range []string{"w1", "w2", "FINAL"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
	for _, b := range d.Boxes {
		if b.X < len("FINAL")+1 {
			t.Fatalf("box %+v overlaps the gutter", b)
		}
	}
}

func TestGutterShowsRangeForMixedRank(t *testing.T) {
	g := parse("A = x.y(wave=\"1\", status=\"done\")\nB = x.y(wave=\"3\", status=\"done\")\nR = x.y(wave=\"1\", status=\"done\")\nR -> A\nR -> B\n")
	out := strings.Join(Draw(g, Options{}).Lines, "\n")
	if !strings.Contains(out, "w1-3") {
		t.Fatalf("mixed rank must show a range:\n%s", out)
	}
}

func TestNoGutterWithoutWaves(t *testing.T) {
	d := Draw(parse(pair), Options{})
	a, _ := d.Box("A")
	if a.X != 2 {
		t.Fatalf("waveless graph must keep its layout, A.X = %d", a.X)
	}
}

func TestMermaidGroupsNodesByWave(t *testing.T) {
	out := Mermaid(parse(waved))
	for _, want := range []string{`subgraph wave_0["Wave 1"]`, `subgraph wave_2["Wave FINAL"]`, "end", "n0 --> n1"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(Mermaid(parse(pair)), "subgraph") {
		t.Fatalf("waveless graph must not get subgraphs")
	}
}

func TestBoxWaveLabelUsesWavePrefixOnlyForNumbers(t *testing.T) {
	out := strings.Join(Draw(parse("A = x.y(wave=\"2\", status=\"done\")\nB = x.y(wave=\"FINAL\", status=\"done\")\nA -> B\n"), Options{}).Lines, "\n")
	if !strings.Contains(out, "done w2") || !strings.Contains(out, "done FINAL") || strings.Contains(out, "wFINAL") {
		t.Fatalf("labels wrong:\n%s", out)
	}
}

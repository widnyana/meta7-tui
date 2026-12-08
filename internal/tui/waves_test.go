package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/widnyana/meta7-tui/internal/discover"
)

const wavedState = `GRAPH g
W1 = impl.subgraph(wave="1", status="done")
GATE1 = impl.gate(wave="1", status="done")
COMMIT1 = impl.commit(wave="1", status="done")
W2 = impl.subgraph(wave="2", status="running")
GATE2 = impl.gate(wave="2", status="pending")
FIN = impl.commit(wave="FINAL", status="pending")
W1 -> GATE1 -> COMMIT1 -> W2 -> GATE2 -> FIN
COMMIT1.status = "done"   commit_sha="8a2f9c1"
`

func wavesModel(w, h int, state string) model {
	e := discover.Entry{Stem: "x", Bucket: discover.BucketActive, State: "/s"}
	m := newModel(discover.Root{}, []discover.Entry{e}, fakeRead(map[string]string{"/s": state}), nil)
	m = sized(m, w, h)
	m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
	return press(m, runes("5"))
}

func TestWavesTabListsEachWaveWithProgressGateAndCommit(t *testing.T) {
	out := ansi.Strip(wavesModel(120, 30, wavedState).View())
	for _, want := range []string{"5 Waves", "w1", "3/3", "gate", "done", "@8a2f9c1", "w2", "0/2", "FINAL", "W1 GATE1 COMMIT1"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
	lines := strings.Split(out, "\n")
	w1, w2 := -1, -1
	for i, l := range lines {
		switch {
		case strings.Contains(l, "w1 "):
			w1 = i
		case strings.Contains(l, "w2 "):
			w2 = i
		}
	}
	if w1 < 0 || w2 <= w1 {
		t.Fatalf("waves must list in order (w1=%d w2=%d):\n%s", w1, w2, out)
	}
}

func TestWavesTabWithoutWaves(t *testing.T) {
	out := wavesModel(100, 24, "A = x.y(status=\"done\")\n").View()
	if !strings.Contains(out, "this state graph has no waves") {
		t.Fatalf("view:\n%s", out)
	}
}

func TestWavesCursorMovesAndClamps(t *testing.T) {
	m := wavesModel(120, 30, wavedState)
	m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	if m.waveCursor != 2 {
		t.Fatalf("cursor = %d", m.waveCursor)
	}
	for i := 0; i < 5; i++ {
		m = press(m, tea.KeyMsg{Type: tea.KeyUp})
	}
	if m.waveCursor != 0 {
		t.Fatalf("cursor = %d", m.waveCursor)
	}
}

func TestEnterOnWaveJumpsToItsFirstNodeInTheDiagram(t *testing.T) {
	m := wavesModel(120, 40, wavedState)
	m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.tab != tabGraph || m.dmode != stateSelect || m.selNode != "W2" {
		t.Fatalf("tab=%v dmode=%v sel=%q", m.tab, m.dmode, m.selNode)
	}
	if !strings.Contains(m.View(), "╔") {
		t.Fatalf("selected box not highlighted:\n%s", m.View())
	}
	m = press(m, tea.KeyMsg{Type: tea.KeyEscape})
	m = press(m, runes("5"))
	m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.selNode != "FIN" {
		t.Fatalf("FINAL wave must select its node, got %q", m.selNode)
	}
}

func TestWavesTabCyclesWithTabKeys(t *testing.T) {
	m := wavesModel(120, 30, wavedState)
	m = press(m, tea.KeyMsg{Type: tea.KeyTab})
	m = press(m, tea.KeyMsg{Type: tea.KeyTab})
	if m.tab != tabGraph {
		t.Fatalf("Tab after Open must wrap to Diagram, got %v", m.tab)
	}
}

func TestLongWaveListScrollsWithCursor(t *testing.T) {
	var g strings.Builder
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&g, "N%d = impl.subgraph(wave=\"%d\", status=\"done\")\n", i, i)
	}
	m := wavesModel(100, 16, g.String())
	for i := 0; i < 30; i++ {
		m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	}
	out := ansi.Strip(m.View())
	if m.waveCursor != 30 || !strings.Contains(out, "w30") || m.yoff == 0 {
		t.Fatalf("cursor=%d yoff=%d\n%s", m.waveCursor, m.yoff, out)
	}
}

func TestWaveRowsFitEverySize(t *testing.T) {
	for _, size := range [][2]int{{120, 30}, {70, 20}, {45, 15}, {30, 10}, {12, 5}} {
		lines := strings.Split(wavesModel(size[0], size[1], wavedState).View(), "\n")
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

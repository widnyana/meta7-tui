package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/widnyana/meta7-tui/internal/discover"
)

const inspectState = `GRAPH g
U_BUN = impl.subgraph(wave="2", status="pending", slug="bun", work_dirs=["mise.toml","docsite/package.json"])
U_RUN = impl.gate(wave="9", status="pending")
U_BUN -> U_RUN
U_BUN.status = "running"
U_BUN.status = "done"   commit_sha="abc1234"   evidence="lockfile resolved"   # pinned
`

const inspectImpl = "# Plan\n\n## AGENT SUBGRAPH u_bun\n\nTASK: pin the bun version\n\n## AGENT SUBGRAPH u_run (gate)\n\nrun the delivery gate\n"

func inspectModel(w, h int, impl string) model {
	files := map[string]string{"/s": inspectState}
	e := discover.Entry{Stem: "x", Bucket: discover.BucketActive, State: "/s"}
	if impl != "" {
		files["/i"] = impl
		e.Impl = "/i"
	}
	m := newModel(discover.Root{}, []discover.Entry{e}, fakeRead(files), nil)
	m = sized(m, w, h)
	m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
	return m
}

func key(t tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: t} }

func TestEnterSelectsFirstBoxAndHighlightsIt(t *testing.T) {
	m := press(inspectModel(120, 40, inspectImpl), key(tea.KeyEnter))
	if m.dmode != stateSelect || m.selNode != "U_BUN" {
		t.Fatalf("dmode=%v sel=%q", m.dmode, m.selNode)
	}
	out := m.View()
	if !strings.Contains(out, "╔") || !strings.Contains(out, "[U_BUN]") {
		t.Fatalf("selection not shown:\n%s", out)
	}
}

func TestArrowsMoveSelectionNotScroll(t *testing.T) {
	m := press(inspectModel(120, 40, inspectImpl), key(tea.KeyEnter))
	m = press(m, key(tea.KeyDown))
	if m.selNode != "U_RUN" {
		t.Fatalf("sel = %q", m.selNode)
	}
	m = press(m, key(tea.KeyUp))
	if m.selNode != "U_BUN" {
		t.Fatalf("sel = %q", m.selNode)
	}
}

func TestEnterOnBoxShowsContractAndDetails(t *testing.T) {
	m := press(inspectModel(120, 50, inspectImpl), key(tea.KeyEnter))
	m = press(m, key(tea.KeyEnter))
	if m.dmode != stateInspect {
		t.Fatalf("dmode = %v", m.dmode)
	}
	out := ansi.Strip(m.View())
	for _, want := range []string{"U_BUN", "impl.subgraph", "mise.toml", "docsite/package.json", "lockfile resolved", "abc1234", "U_RUN", "source: heading", "pin the bun version", "pending", "running", "done"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "run the delivery gate") {
		t.Fatalf("contract leaked the next unit:\n%s", out)
	}
}

func TestGateContractAndMissingImpl(t *testing.T) {
	m := press(inspectModel(120, 50, inspectImpl), key(tea.KeyEnter))
	m = press(press(m, key(tea.KeyDown)), key(tea.KeyEnter))
	if !strings.Contains(ansi.Strip(m.View()), "run the delivery gate") {
		t.Fatalf("gate contract missing:\n%s", m.View())
	}
	m = press(inspectModel(120, 50, ""), key(tea.KeyEnter))
	m = press(m, key(tea.KeyEnter))
	if !strings.Contains(ansi.Strip(m.View()), "no impl file for this entry") {
		t.Fatalf("view:\n%s", m.View())
	}
	m = press(inspectModel(120, 50, "unrelated text\n"), key(tea.KeyEnter))
	m = press(m, key(tea.KeyEnter))
	if !strings.Contains(ansi.Strip(m.View()), "no contract for U_BUN") {
		t.Fatalf("view:\n%s", m.View())
	}
}

func TestEscapeStepsBackOneLevelAtATime(t *testing.T) {
	m := inspectModel(120, 40, inspectImpl)
	m = press(press(m, key(tea.KeyEnter)), key(tea.KeyEnter))
	m = press(m, key(tea.KeyEscape))
	if m.dmode != stateSelect || m.focus != focusDetail {
		t.Fatalf("after 1st Esc: dmode=%v focus=%v", m.dmode, m.focus)
	}
	m = press(m, key(tea.KeyEscape))
	if m.dmode != stateBrowse || m.focus != focusDetail || strings.Contains(m.View(), "╔") {
		t.Fatalf("after 2nd Esc: dmode=%v focus=%v", m.dmode, m.focus)
	}
	m = press(m, key(tea.KeyEscape))
	if m.focus != focusList {
		t.Fatalf("after 3rd Esc: focus=%v", m.focus)
	}
}

func TestScrollPositionRestoredAfterInspect(t *testing.T) {
	var graph strings.Builder
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&graph, "N%d = impl.subgraph(status=\"done\")\n", i)
		if i > 0 {
			fmt.Fprintf(&graph, "N%d -> N%d\n", i-1, i)
		}
	}
	e := discover.Entry{Stem: "x", Bucket: discover.BucketActive, State: "/s"}
	m := newModel(discover.Root{}, []discover.Entry{e}, fakeRead(map[string]string{"/s": graph.String()}), nil)
	m = press(sized(m, 100, 24), key(tea.KeyEnter))
	m = press(m, key(tea.KeyEnter))
	for i := 0; i < 20; i++ {
		m = press(m, key(tea.KeyDown))
	}
	if m.selNode != "N20" {
		t.Fatalf("sel = %q", m.selNode)
	}
	b, _ := m.cache["impl/x"].diagram.Box("N20")
	_, vh := m.viewport()
	if b.Y < m.yoff || b.Y+b.H > m.yoff+vh {
		t.Fatalf("box %+v not inside viewport yoff=%d vh=%d", b, m.yoff, vh)
	}
	before := m.yoff
	m = press(m, key(tea.KeyEnter))
	if m.yoff != 0 {
		t.Fatalf("inspect starts at the top, yoff=%d", m.yoff)
	}
	m = press(m, key(tea.KeyEscape))
	if m.yoff != before || m.dmode != stateSelect {
		t.Fatalf("yoff=%d want %d dmode=%v", m.yoff, before, m.dmode)
	}
}

func TestLeavingTabOrEntryEndsSelection(t *testing.T) {
	m := press(inspectModel(120, 40, inspectImpl), key(tea.KeyEnter))
	m = press(m, runes("3"))
	if m.dmode != stateBrowse {
		t.Fatalf("dmode = %v", m.dmode)
	}
}

func TestEnterOffGraphTabDoesNothing(t *testing.T) {
	m := inspectModel(120, 40, inspectImpl)
	m = press(m, runes("4"))
	m = press(m, key(tea.KeyEnter))
	if m.dmode != stateBrowse {
		t.Fatalf("dmode = %v", m.dmode)
	}
}

func TestProseOnlyGraphHasNothingToSelect(t *testing.T) {
	e := discover.Entry{Stem: "x", Bucket: discover.BucketActive, State: "/s"}
	m := newModel(discover.Root{}, []discover.Entry{e}, fakeRead(map[string]string{"/s": "just prose\n"}), nil)
	m = press(press(sized(m, 100, 24), key(tea.KeyEnter)), key(tea.KeyEnter))
	if m.dmode != stateBrowse {
		t.Fatalf("dmode = %v", m.dmode)
	}
}

func TestRefreshKeepsSelectionAndDropsItWhenNodeVanishes(t *testing.T) {
	w := &world{
		files:   map[string]string{"/s": inspectState},
		stamps:  map[string]string{"/s": "1"},
		entries: []discover.Entry{{Stem: "x", Bucket: discover.BucketActive, State: "/s"}},
	}
	m := w.model()
	m = press(press(m, key(tea.KeyEnter)), key(tea.KeyEnter))
	m = press(m, key(tea.KeyDown))
	m, _ = tickOnce(m)
	if m.dmode != stateSelect || m.selNode != "U_RUN" {
		t.Fatalf("dmode=%v sel=%q", m.dmode, m.selNode)
	}
	w.files["/s"] = "GRAPH g\nONLY = impl.subgraph(status=\"done\")\n"
	w.stamps["/s"] = "2"
	m, _ = tickOnce(m)
	if m.dmode != stateBrowse {
		t.Fatalf("selection must drop when its node is gone: dmode=%v", m.dmode)
	}
}

func TestSelectAndInspectFitEverySize(t *testing.T) {
	for _, size := range [][2]int{{120, 30}, {70, 20}, {45, 15}, {40, 11}, {30, 10}, {12, 5}} {
		for _, st := range []diagramState{stateSelect, stateInspect} {
			m := press(inspectModel(size[0], size[1], inspectImpl), key(tea.KeyEnter))
			if st == stateInspect {
				m = press(m, key(tea.KeyEnter))
			}
			lines := strings.Split(m.View(), "\n")
			if len(lines) != size[1] {
				t.Fatalf("%v %v: %d lines", size, st, len(lines))
			}
			for _, l := range lines {
				if ansi.StringWidth(l) > size[0] {
					t.Fatalf("%v %v: wide line %q", size, st, l)
				}
			}
		}
	}
}

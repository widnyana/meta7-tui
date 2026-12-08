package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/widnyana/meta7-tui/internal/discover"
)

const sampleState = "GRAPH g\nA = impl.subgraph(wave=\"1\", status=\"done\")\nB = impl.gate(wave=\"1\", status=\"pending\")\nA -> B\nOPEN.1 = \"leak\"\n"

func fakeRead(files map[string]string) reader {
	return func(path string) (string, error) {
		text, ok := files[path]
		if !ok {
			return "", errors.New("missing " + path)
		}
		return text, nil
	}
}

func fixtureModel() model {
	entries := []discover.Entry{
		{Stem: "1-alpha", Bucket: discover.BucketActive, Impl: "/i1", State: "/s1"},
		{Stem: "2-beta", Bucket: discover.BucketActive, Impl: "/i2"},
		{Stem: "3-gamma", Bucket: discover.BucketDone, State: "/s3"},
	}
	files := map[string]string{
		"/i1": "CURRENT_NAME : x\nSOURCE : \"build alpha\"\n",
		"/i2": "IMPL_TYPE : code\n",
		"/s1": sampleState,
		"/s3": "prose only, no graph\n",
	}
	reload := func() ([]discover.Entry, error) { return entries[:1], nil }
	m := newModel(discover.Root{Harness: "/h"}, entries, fakeRead(files), reload)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	return next.(model)
}

func press(m model, msg tea.KeyMsg) model {
	next, _ := m.Update(msg)
	return next.(model)
}

func runes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func TestSelectionClampsAtEnds(t *testing.T) {
	m := fixtureModel()
	m = press(m, tea.KeyMsg{Type: tea.KeyUp})
	if m.cursor != 0 {
		t.Fatalf("cursor = %d", m.cursor)
	}
	for i := 0; i < 10; i++ {
		m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	}
	if m.cursor != 2 {
		t.Fatalf("cursor = %d", m.cursor)
	}
}

func TestViewDrawsPairedGraph(t *testing.T) {
	out := fixtureModel().View()
	for _, want := range []string{"1-alpha", "impl + state graph", "task: build alpha", "┌", "▼", "items: press 6"} {
		if !strings.Contains(out, want) {
			t.Fatalf("view missing %q:\n%s", want, out)
		}
	}
}

func TestOrphansAreLabelled(t *testing.T) {
	m := press(fixtureModel(), tea.KeyMsg{Type: tea.KeyDown})
	out := m.View()
	if !strings.Contains(out, "impl only") || !strings.Contains(out, "no state graph file for this impl") {
		t.Fatalf("view:\n%s", out)
	}
	m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	out = m.View()
	if !strings.Contains(out, "state graph only") || !strings.Contains(out, "showing the file as written") {
		t.Fatalf("view:\n%s", out)
	}
}

func TestFilterNarrowsAndEscapeRestores(t *testing.T) {
	m := fixtureModel()
	m = press(m, runes("/"))
	m = press(m, runes("beta"))
	if len(m.visible) != 1 || m.entries[m.visible[0]].Stem != "2-beta" {
		t.Fatalf("visible = %v", m.visible)
	}
	m = press(m, tea.KeyMsg{Type: tea.KeyBackspace})
	m = press(m, tea.KeyMsg{Type: tea.KeyEscape})
	if m.filtering || len(m.visible) != 3 {
		t.Fatalf("filtering=%v visible=%v", m.filtering, m.visible)
	}
}

func TestQuitKeyIgnoredWhileFiltering(t *testing.T) {
	m := press(fixtureModel(), runes("/"))
	next, cmd := m.Update(runes("q"))
	if cmd != nil || next.(model).filter != "q" {
		t.Fatalf("q must be typed into the filter")
	}
	if _, cmd := fixtureModel().Update(runes("q")); cmd == nil {
		t.Fatalf("q must quit outside filter mode")
	}
}

func TestTabSwitchResetsScrollAndShowsMermaid(t *testing.T) {
	m := fixtureModel()
	m.yoff = 3
	m = press(m, runes("3"))
	if m.tab != tabMermaid || m.yoff != 0 {
		t.Fatalf("tab=%v yoff=%d", m.tab, m.yoff)
	}
	if !strings.Contains(m.View(), "flowchart TD") {
		t.Fatalf("mermaid tab missing source:\n%s", m.View())
	}
}

func TestReloadReplacesEntries(t *testing.T) {
	m := press(fixtureModel(), runes("R"))
	if len(m.entries) != 1 || m.message != "reloaded" {
		t.Fatalf("entries=%d message=%q", len(m.entries), m.message)
	}
}

func TestReadErrorShownAsProblem(t *testing.T) {
	entries := []discover.Entry{{Stem: "x", Bucket: discover.BucketActive, State: "/gone"}}
	m := newModel(discover.Root{}, entries, fakeRead(nil), nil)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 20})
	if !strings.Contains(next.(model).View(), "! state graph: missing /gone") {
		t.Fatalf("view:\n%s", next.(model).View())
	}
}

func TestHorizontalScrollClamped(t *testing.T) {
	m := fixtureModel()
	for i := 0; i < 50; i++ {
		m = press(m, tea.KeyMsg{Type: tea.KeyRight})
	}
	d, _ := (&m).current()
	vw, _ := m.viewport()
	widest := 0
	for _, l := range d.lines(m.tab) {
		widest = max(widest, len([]rune(l)))
	}
	if m.xoff > max(widest-vw, 0)+40 {
		t.Fatalf("xoff = %d", m.xoff)
	}
}

func TestEmptyEntriesView(t *testing.T) {
	m := newModel(discover.Root{Harness: "/h"}, nil, fakeRead(nil), nil)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 12})
	out := next.(model).View()
	if !strings.Contains(out, "no entries") || !strings.Contains(out, "no .impl or .state.graph files found") {
		t.Fatalf("view:\n%s", out)
	}
}

func TestDownScrollsDetailOnEveryTab(t *testing.T) {
	long := strings.Repeat("line\n", 80)
	var graph strings.Builder
	for i := 0; i < 80; i++ {
		fmt.Fprintf(&graph, "N%d = impl.subgraph(status=\"done\")\n", i)
		if i > 0 {
			fmt.Fprintf(&graph, "N%d -> N%d\n", i-1, i)
		}
	}
	entries := []discover.Entry{{Stem: "x", Bucket: discover.BucketActive, Impl: "/i", State: "/s"}}
	files := map[string]string{"/i": long, "/s": graph.String()}
	m := newModel(discover.Root{}, entries, fakeRead(files), nil)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = press(next.(model), tea.KeyMsg{Type: tea.KeyEnter})
	if m.focus != focusDetail {
		t.Fatalf("focus = %v", m.focus)
	}
	for _, key := range []string{"1", "2", "3", "4"} {
		m = press(m, runes(key))
		m = press(m, tea.KeyMsg{Type: tea.KeyDown})
		m = press(m, tea.KeyMsg{Type: tea.KeyDown})
		if m.yoff != 2 {
			t.Fatalf("tab %s: yoff = %d after two Down presses", key, m.yoff)
		}
		m = press(m, tea.KeyMsg{Type: tea.KeyUp})
		if m.yoff != 1 {
			t.Fatalf("tab %s: yoff = %d after Up", key, m.yoff)
		}
	}
}

func TestDownMovesSelectionInListFocus(t *testing.T) {
	m := press(fixtureModel(), tea.KeyMsg{Type: tea.KeyDown})
	if m.cursor != 1 || m.yoff != 0 || m.focus != focusList {
		t.Fatalf("cursor=%d yoff=%d focus=%v", m.cursor, m.yoff, m.focus)
	}
}

func TestEscapeReturnsToList(t *testing.T) {
	m := press(fixtureModel(), tea.KeyMsg{Type: tea.KeyEnter})
	m = press(m, tea.KeyMsg{Type: tea.KeyEscape})
	if m.focus != focusList {
		t.Fatalf("focus = %v", m.focus)
	}
}

func TestPageKeysScrollRegardlessOfFocus(t *testing.T) {
	long := strings.Repeat("line\n", 200)
	entries := []discover.Entry{{Stem: "x", Bucket: discover.BucketActive, State: "/s"}}
	m := newModel(discover.Root{}, entries, fakeRead(map[string]string{"/s": long}), nil)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = press(next.(model), runes("4"))
	m = press(m, tea.KeyMsg{Type: tea.KeyPgDown})
	if m.focus != focusList || m.yoff == 0 {
		t.Fatalf("focus=%v yoff=%d", m.focus, m.yoff)
	}
	before := m.yoff
	m = press(m, tea.KeyMsg{Type: tea.KeyPgUp})
	if m.yoff >= before {
		t.Fatalf("yoff = %d, before %d", m.yoff, before)
	}
}

func TestEndJumpsToBottomWithinBounds(t *testing.T) {
	long := strings.Repeat("line\n", 100)
	entries := []discover.Entry{{Stem: "x", Bucket: discover.BucketActive, State: "/s"}}
	m := newModel(discover.Root{}, entries, fakeRead(map[string]string{"/s": long}), nil)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = press(next.(model), runes("4"))
	m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
	m = press(m, tea.KeyMsg{Type: tea.KeyEnd})
	_, vh := m.viewport()
	if m.yoff != 100-vh {
		t.Fatalf("yoff = %d, want %d", m.yoff, 100-vh)
	}
}

func TestShiftTabCyclesBackwards(t *testing.T) {
	m := press(fixtureModel(), tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.tab != tabOpen {
		t.Fatalf("tab = %v", m.tab)
	}
}

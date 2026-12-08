package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func sized(m model, w, h int) model {
	next, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return next.(model)
}

func TestPickShape(t *testing.T) {
	cases := []struct {
		w, h    int
		mode    layoutMode
		compact bool
	}{
		{120, 30, modeSplit, false},
		{80, 12, modeSplit, false},
		{80, 11, modeSplit, true},
		{79, 30, modeStacked, false},
		{60, 20, modeStacked, false},
		{39, 20, modeStacked, true},
		{60, 8, modeStacked, true},
		{9, 20, modeTooSmall, false},
		{60, 3, modeTooSmall, false},
	}
	for _, c := range cases {
		got := pickShape(c.w, c.h)
		if got.mode != c.mode || got.compact != c.compact {
			t.Errorf("pickShape(%d,%d) = %+v, want mode=%v compact=%v", c.w, c.h, got, c.mode, c.compact)
		}
	}
}

func TestEverySizeFitsTheTerminal(t *testing.T) {
	sizes := [][2]int{{200, 50}, {120, 30}, {100, 40}, {80, 24}, {79, 24}, {70, 20}, {60, 20}, {50, 12}, {45, 15}, {40, 15}, {39, 11}, {30, 10}, {20, 6}, {12, 5}, {10, 4}, {9, 3}, {5, 3}, {1, 1}}
	for _, size := range sizes {
		for _, focused := range []focus{focusList, focusDetail} {
			for tb := tab(0); tb < tabCount; tb++ {
				m := sized(fixtureModel(), size[0], size[1])
				m.focus = focused
				m.tab = tb
				m.clamp()
				out := m.View()
				lines := strings.Split(out, "\n")
				if len(lines) != size[1] {
					t.Fatalf("%dx%d focus=%v tab=%v: %d lines", size[0], size[1], focused, tb, len(lines))
				}
				for i, l := range lines {
					if w := ansi.StringWidth(l); w > size[0] {
						t.Fatalf("%dx%d focus=%v tab=%v line %d is %d wide: %q", size[0], size[1], focused, tb, i, w, l)
					}
				}
			}
		}
	}
}

func TestTooSmallMessage(t *testing.T) {
	out := sized(fixtureModel(), 9, 6).View()
	if !strings.Contains(out, "small") {
		t.Fatalf("view:\n%s", out)
	}
	if out := sized(fixtureModel(), 20, 3).View(); !strings.Contains(out, "too small") {
		t.Fatalf("view:\n%s", out)
	}
}

func TestStackedShowsOnePaneAtATime(t *testing.T) {
	m := sized(fixtureModel(), 60, 20)
	list := m.View()
	if !strings.Contains(list, "1-alpha") || strings.Contains(list, "1:Graph") || strings.Contains(list, "1 Diagram") {
		t.Fatalf("list screen:\n%s", list)
	}
	m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
	detail := m.View()
	if !strings.Contains(detail, "1 Diagram") || strings.Contains(detail, "2-beta") {
		t.Fatalf("detail screen:\n%s", detail)
	}
	m = press(m, tea.KeyMsg{Type: tea.KeyEscape})
	if !strings.Contains(m.View(), "2-beta") {
		t.Fatalf("Esc must return to the list screen")
	}
}

func TestCompactDropsHeaderRowsAndUsesShortTabs(t *testing.T) {
	m := press(sized(fixtureModel(), 36, 10), tea.KeyMsg{Type: tea.KeyEnter})
	out := m.View()
	if !strings.Contains(out, "1:Graph") || strings.Contains(out, "impl + state graph") {
		t.Fatalf("compact detail:\n%s", out)
	}
	if strings.Contains(out, "meta7-tui") {
		t.Fatalf("compact view must drop the title bar:\n%s", out)
	}
}

func TestSplitStillShowsBothPanes(t *testing.T) {
	out := sized(fixtureModel(), 100, 24).View()
	for _, want := range []string{"1-alpha", "2-beta", "1 Diagram", "impl + state graph"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
}

func TestViewportNeverNonPositive(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {0, 0}, {10, 4}, {200, 3}} {
		m := sized(fixtureModel(), size[0], size[1])
		if w, h := m.viewport(); w < 1 || h < 1 {
			t.Fatalf("%v viewport = %d x %d", size, w, h)
		}
	}
}

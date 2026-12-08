package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/widnyana/meta7-tui/internal/discover"
)

func progressWorld() *world {
	return &world{
		files: map[string]string{
			"/done.s":    "A = x.y(status=\"done\")\n",
			"/pending.s": "A = x.y(status=\"done\")\nB = x.y(status=\"pending\")\nOPEN.1 = \"todo\"\n",
			"/failed.s":  "A = x.y(status=\"failed\")\n",
			"/impl.i":    "# only an impl\n",
		},
		stamps: map[string]string{"/done.s": "1", "/pending.s": "1", "/failed.s": "1", "/impl.i": "1"},
		entries: []discover.Entry{
			{Stem: "a-done", Bucket: discover.BucketActive, State: "/done.s"},
			{Stem: "b-pending", Bucket: discover.BucketActive, State: "/pending.s"},
			{Stem: "c-failed", Bucket: discover.BucketActive, State: "/failed.s"},
			{Stem: "d-impl", Bucket: discover.BucketActive, Impl: "/impl.i"},
		},
	}
}

func TestListShowsCompletionMarkersAndCounts(t *testing.T) {
	m := sized(progressWorld().model(), 110, 20)
	out := ansi.Strip(m.View())
	for _, want := range []string{"✓ S a-done", "● S b-pending", "1p 1o", "✗ S c-failed", "1f", "  I d-impl"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
}

func TestBangFilterKeepsOnlyIncompleteEntries(t *testing.T) {
	m := sized(progressWorld().model(), 110, 20)
	m = press(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
	m = press(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("!")})
	if len(m.visible) != 2 {
		t.Fatalf("visible = %v", m.visible)
	}
	out := ansi.Strip(m.View())
	if !strings.Contains(out, "2/4 incomplete") || strings.Contains(out, "a-done") {
		t.Fatalf("view:\n%s", out)
	}
	m = press(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("pend")})
	if len(m.visible) != 1 {
		t.Fatalf("name filter combines with !: %v", m.visible)
	}
}

func TestHeaderStatesIncompleteOrComplete(t *testing.T) {
	m := sized(progressWorld().model(), 140, 24)
	m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(ansi.Strip(m.View()), "complete") {
		t.Fatalf("view:\n%s", m.View())
	}
	m = sized(progressWorld().model(), 140, 24)
	m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(ansi.Strip(m.View()), "incomplete: 1p 1o") {
		t.Fatalf("view:\n%s", m.View())
	}
}

func TestListRowsFitNarrowWidthsAndProgressIsCached(t *testing.T) {
	w := progressWorld()
	for _, width := range []int{30, 40, 60} {
		m := sized(w.model(), width, 14)
		for _, l := range strings.Split(m.View(), "\n") {
			if ansi.StringWidth(l) > width {
				t.Fatalf("w=%d: wide line %q", width, l)
			}
		}
	}
	m := sized(w.model(), 110, 20)
	_ = m.View()
	before := w.reads
	_ = m.View()
	if w.reads != before {
		t.Fatalf("progress re-read on an unchanged render: %d -> %d", before, w.reads)
	}
}

func TestHeaderWrapsInsteadOfCuttingText(t *testing.T) {
	long := "task: " + strings.Repeat("alpha beta gamma ", 8)
	w := &world{
		files:   map[string]string{"/s": "A = x.y(status=\"done\")\n", "/i": "SOURCE: \"" + long + "END\"\n"},
		stamps:  map[string]string{"/s": "1", "/i": "1"},
		entries: []discover.Entry{{Stem: "x", Bucket: discover.BucketActive, State: "/s", Impl: "/i"}},
	}
	m := sized(w.model(), 90, 30)
	m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
	out := ansi.Strip(m.View())
	if !strings.Contains(out, "END") || !strings.Contains(out, "complete") {
		t.Fatalf("text was cut:\n%s", out)
	}
	for _, size := range [][2]int{{90, 30}, {60, 20}, {45, 16}, {30, 12}} {
		m = sized(w.model(), size[0], size[1])
		m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
		lines := strings.Split(m.View(), "\n")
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

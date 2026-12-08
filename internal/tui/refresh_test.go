package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/widnyana/meta7-tui/internal/discover"
)

type world struct {
	files   map[string]string
	stamps  map[string]string
	entries []discover.Entry
	reads   int
	failing bool
}

func (w *world) model() model {
	read := func(path string) (string, error) {
		w.reads++
		text, ok := w.files[path]
		if !ok {
			return "", errors.New("missing " + path)
		}
		return text, nil
	}
	reload := func() ([]discover.Entry, error) {
		if w.failing {
			return nil, errors.New("disk gone")
		}
		return append([]discover.Entry{}, w.entries...), nil
	}
	m := newModel(discover.Root{Harness: "/h"}, w.entries, read, reload)
	m.stat = func(path string) (string, error) { return w.stamps[path], nil }
	m.now = func() time.Time { return time.Date(2026, 12, 8, 14, 2, 11, 0, time.UTC) }
	m.cfg = Config{Refresh: 30 * time.Second}
	return sized(m, 120, 30)
}

func newWorld() *world {
	return &world{
		files: map[string]string{
			"/a.s": "A = x.y(status=\"pending\")\n",
			"/b.s": "B = x.y(status=\"done\")\n",
		},
		stamps: map[string]string{"/a.s": "1", "/b.s": "1"},
		entries: []discover.Entry{
			{Stem: "1-a", Bucket: discover.BucketActive, State: "/a.s"},
			{Stem: "2-b", Bucket: discover.BucketActive, State: "/b.s"},
		},
	}
}

func tickOnce(m model) (model, tea.Cmd) {
	next, cmd := m.Update(tickMsg(time.Now()))
	return next.(model), cmd
}

func TestInitArmsTickOnlyWhenEnabled(t *testing.T) {
	w := newWorld()
	m := w.model()
	if m.Init() == nil {
		t.Fatalf("30s interval must arm a tick")
	}
	m.cfg.Refresh = 0
	if m.Init() != nil {
		t.Fatalf("zero interval must not tick")
	}
}

func TestTickRefreshesAndRearms(t *testing.T) {
	w := newWorld()
	m := w.model()
	w.entries = append(w.entries, discover.Entry{Stem: "3-c", Bucket: discover.BucketActive, State: "/c.s"})
	w.files["/c.s"] = "C = x.y(status=\"done\")\n"
	m, cmd := tickOnce(m)
	if len(m.entries) != 3 || cmd == nil {
		t.Fatalf("entries=%d cmd=%v", len(m.entries), cmd)
	}
	if !strings.Contains(m.View(), "14:02:11") {
		t.Fatalf("title must show the last refresh time:\n%s", m.View())
	}
}

func TestRefreshKeepsSelectionTabFocusAndScroll(t *testing.T) {
	w := newWorld()
	w.files["/b.s"] = strings.Repeat("filler\n", 100)
	m := w.model()
	m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	m = press(m, runes("4"))
	m = press(m, tea.KeyMsg{Type: tea.KeyEnter})
	m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	m = press(m, tea.KeyMsg{Type: tea.KeyDown})
	w.entries = append([]discover.Entry{{Stem: "0-new", Bucket: discover.BucketActive, State: "/a.s"}}, w.entries...)
	m, _ = tickOnce(m)
	e, _ := m.selected()
	if e.Stem != "2-b" || m.tab != tabRaw || m.focus != focusDetail || m.yoff != 2 {
		t.Fatalf("stem=%s tab=%v focus=%v yoff=%d", e.Stem, m.tab, m.focus, m.yoff)
	}
}

func TestOnlyChangedDocumentsAreReread(t *testing.T) {
	w := newWorld()
	m := w.model()
	_ = m.View()
	base := w.reads
	m, _ = tickOnce(m)
	_ = m.View()
	if w.reads != base {
		t.Fatalf("unchanged files re-read: %d -> %d", base, w.reads)
	}
	w.files["/a.s"] = "A = x.y(status=\"done\")\n"
	w.stamps["/a.s"] = "2"
	m, _ = tickOnce(m)
	out := m.View()
	if w.reads != base+2 || !strings.Contains(out, "1 done") {
		t.Fatalf("reads=%d (base %d)\n%s", w.reads, base, out)
	}
}

func TestFailedRefreshKeepsLastGoodData(t *testing.T) {
	w := newWorld()
	m := w.model()
	w.failing = true
	m, cmd := tickOnce(m)
	if len(m.entries) != 2 || cmd == nil {
		t.Fatalf("entries=%d cmd=%v", len(m.entries), cmd)
	}
	if !strings.Contains(m.footer(), "refresh failed: disk gone") {
		t.Fatalf("footer = %q", m.footer())
	}
	w.failing = false
	m, _ = tickOnce(m)
	if m.message != "" {
		t.Fatalf("message must clear after a good refresh: %q", m.message)
	}
}

func TestPauseSkipsRefreshButKeepsTicking(t *testing.T) {
	w := newWorld()
	m := press(w.model(), runes("p"))
	w.entries = w.entries[:1]
	m, cmd := tickOnce(m)
	if len(m.entries) != 2 || cmd == nil {
		t.Fatalf("paused refresh ran: entries=%d cmd=%v", len(m.entries), cmd)
	}
	if !strings.Contains(m.View(), "paused") {
		t.Fatalf("title must say paused:\n%s", m.View())
	}
	m = press(m, runes("p"))
	m, _ = tickOnce(m)
	if len(m.entries) != 1 {
		t.Fatalf("entries after resume = %d", len(m.entries))
	}
}

func TestForcedRefreshRereadsEverything(t *testing.T) {
	w := newWorld()
	m := w.model()
	_ = m.View()
	base := w.reads
	m = press(m, runes("R"))
	_ = m.View()
	if w.reads <= base || m.message != "reloaded" {
		t.Fatalf("reads=%d base=%d message=%q", w.reads, base, m.message)
	}
}

func TestRefreshLabel(t *testing.T) {
	w := newWorld()
	m := w.model()
	if got := m.refreshLabel(); got != "↻ 30s" && !strings.HasPrefix(got, "↻ 30s") {
		t.Fatalf("label = %q", got)
	}
	m.cfg.Refresh = 0
	if m.refreshLabel() != "↻ off" {
		t.Fatalf("label = %q", m.refreshLabel())
	}
}

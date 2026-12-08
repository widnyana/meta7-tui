package tui

import (
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/widnyana/meta7-tui/internal/discover"
	"github.com/widnyana/meta7-tui/internal/render"
)

const (
	listWidthMax = 40
	listWidthMin = 26
	columnStep   = 8
)

type focus int

const (
	focusList focus = iota
	focusDetail
)

type model struct {
	root        discover.Root
	entries     []discover.Entry
	read        reader
	reload      func() ([]discover.Entry, error)
	visible     []int
	cursor      int
	filter      string
	filtering   bool
	tab         tab
	focus       focus
	xoff        int
	yoff        int
	w, h        int
	ascii       bool
	cache       map[string]doc
	progress    map[string]progressEntry
	markdown    map[string][]string
	message     string
	cfg         Config
	paused      bool
	stat        statter
	now         func() time.Time
	lastRefresh time.Time
	dmode       diagramState
	selNode     string
	waveCursor  int
	savedX      int
	savedY      int
	drawn       struct {
		key     string
		diagram render.Diagram
	}
}

func New(root discover.Root, entries []discover.Entry, cfg Config) tea.Model {
	reload := func() ([]discover.Entry, error) { return discover.Entries(root) }
	m := newModel(root, entries, readFile, reload)
	m.cfg = cfg
	m.lastRefresh = m.now()
	return m
}

func readFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	return string(data), err
}

func newModel(root discover.Root, entries []discover.Entry, read reader, reload func() ([]discover.Entry, error)) model {
	m := model{root: root, entries: entries, read: read, reload: reload, cache: map[string]doc{}, progress: map[string]progressEntry{}, markdown: map[string][]string{}, stat: fileStamp, now: time.Now}
	m.applyFilter()
	return m
}

func (m model) Init() tea.Cmd {
	if m.cfg.Refresh > 0 {
		return tick(m.cfg.Refresh)
	}
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.clamp()
	case tea.KeyMsg:
		return m.handleKey(msg)
	case tickMsg:
		if !m.paused {
			m.refresh(false)
		}
		return m, tick(m.cfg.Refresh)
	}
	return m, nil
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if m.filtering {
		m.filterKey(msg)
		return m, nil
	}
	if key == "q" || key == "ctrl+c" {
		return m, tea.Quit
	}
	if action, ok := m.actionFor(key); ok {
		action(&m)
		m.clamp()
	}
	return m, nil
}

func (m model) detailAction(key string) (func(*model), bool) {
	switch m.dmode {
	case stateSelect:
		if action, ok := selectActions[key]; ok {
			return action, true
		}
	case stateInspect:
		if action, ok := inspectActions[key]; ok {
			return action, true
		}
	}
	if m.tab == tabWaves {
		if action, ok := wavesActions[key]; ok {
			return action, true
		}
	}
	action, ok := detailActions[key]
	return action, ok
}

func (m model) actionFor(key string) (func(*model), bool) {
	if action, ok := globalActions[key]; ok {
		return action, true
	}
	if m.focus == focusDetail {
		return m.detailAction(key)
	}
	action, ok := listActions[key]
	return action, ok
}

var globalActions = map[string]func(*model){
	"pgup":      func(m *model) { m.scrollRows(-m.pageRows()) },
	"b":         func(m *model) { m.scrollRows(-m.pageRows()) },
	"pgdown":    func(m *model) { m.scrollRows(m.pageRows()) },
	" ":         func(m *model) { m.scrollRows(m.pageRows()) },
	"space":     func(m *model) { m.scrollRows(m.pageRows()) },
	"ctrl+u":    func(m *model) { m.scrollRows(-m.pageRows() / 2) },
	"ctrl+d":    func(m *model) { m.scrollRows(m.pageRows() / 2) },
	"tab":       func(m *model) { m.setTab((m.tab + 1) % tabCount) },
	"shift+tab": func(m *model) { m.setTab((m.tab + tabCount - 1) % tabCount) },
	"1":         func(m *model) { m.setTab(tabGraph) },
	"2":         func(m *model) { m.setTab(tabImpl) },
	"3":         func(m *model) { m.setTab(tabMermaid) },
	"4":         func(m *model) { m.setTab(tabRaw) },
	"5":         func(m *model) { m.setTab(tabWaves) },
	"6":         func(m *model) { m.setTab(tabOpen) },
	"a":         func(m *model) { m.toggleASCII() },
	"R":         func(m *model) { m.refresh(true) },
	"p":         func(m *model) { m.paused = !m.paused },
	"/":         func(m *model) { m.filtering = true },
}

var listActions = map[string]func(*model){
	"up":    func(m *model) { m.move(-1) },
	"k":     func(m *model) { m.move(-1) },
	"down":  func(m *model) { m.move(1) },
	"j":     func(m *model) { m.move(1) },
	"home":  func(m *model) { m.moveTo(0) },
	"g":     func(m *model) { m.moveTo(0) },
	"end":   func(m *model) { m.moveTo(len(m.visible) - 1) },
	"G":     func(m *model) { m.moveTo(len(m.visible) - 1) },
	"enter": func(m *model) { m.focusDetail() },
	"right": func(m *model) { m.focusDetail() },
	"l":     func(m *model) { m.focusDetail() },
}

var detailActions = map[string]func(*model){
	"up":    func(m *model) { m.scrollRows(-1) },
	"k":     func(m *model) { m.scrollRows(-1) },
	"down":  func(m *model) { m.scrollRows(1) },
	"j":     func(m *model) { m.scrollRows(1) },
	"left":  func(m *model) { m.xoff -= columnStep },
	"h":     func(m *model) { m.xoff -= columnStep },
	"right": func(m *model) { m.xoff += columnStep },
	"l":     func(m *model) { m.xoff += columnStep },
	"home":  func(m *model) { m.yoff = 0 },
	"g":     func(m *model) { m.yoff = 0 },
	"end":   func(m *model) { m.yoff = int(^uint(0) >> 1) },
	"G":     func(m *model) { m.yoff = int(^uint(0) >> 1) },
	"esc":   func(m *model) { m.focus = focusList },
	"enter": func(m *model) { m.enterSelect() },
}

func (m *model) focusDetail() {
	if len(m.visible) > 0 {
		m.focus = focusDetail
	}
}

func (m *model) scrollRows(delta int) { m.yoff += delta }

func (m model) pageRows() int {
	_, vh := m.viewport()
	return max(vh-1, 1)
}

func (m *model) setTab(t tab) {
	m.tab = t
	m.dmode = stateBrowse
	m.xoff, m.yoff = 0, 0
}

func (m *model) toggleASCII() {
	m.ascii = !m.ascii
	m.cache = map[string]doc{}
}

func (m *model) move(delta int) { m.moveTo(m.cursor + delta) }

func (m *model) moveTo(i int) {
	if len(m.visible) == 0 {
		m.cursor = 0
		return
	}
	next := min(max(i, 0), len(m.visible)-1)
	if next != m.cursor {
		m.xoff, m.yoff = 0, 0
		m.dmode = stateBrowse
		m.selNode = ""
		m.waveCursor = 0
	}
	m.cursor = next
}

func (m *model) filterKey(msg tea.KeyMsg) {
	switch msg.String() {
	case "enter":
		m.filtering = false
	case "esc":
		m.filtering = false
		m.filter = ""
		m.applyFilter()
	case "backspace":
		if r := []rune(m.filter); len(r) > 0 {
			m.filter = string(r[:len(r)-1])
			m.applyFilter()
		}
	default:
		if msg.Type == tea.KeyRunes {
			m.filter += string(msg.Runes)
			m.applyFilter()
		}
	}
}

func (m *model) applyFilter() {
	needle := strings.ToLower(m.filter)
	onlyIncomplete := strings.HasPrefix(needle, "!")
	needle = strings.TrimPrefix(needle, "!")
	m.visible = m.visible[:0]
	for i, e := range m.entries {
		if onlyIncomplete && !m.progressOf(e).Incomplete() {
			continue
		}
		if needle == "" || strings.Contains(strings.ToLower(e.Stem), needle) {
			m.visible = append(m.visible, i)
		}
	}
	m.cursor = min(m.cursor, max(len(m.visible)-1, 0))
	m.xoff, m.yoff = 0, 0
}

func (m *model) selected() (discover.Entry, bool) {
	if len(m.visible) == 0 {
		return discover.Entry{}, false
	}
	return m.entries[m.visible[m.cursor]], true
}

func (m *model) current() (doc, bool) {
	e, ok := m.selected()
	if !ok {
		return doc{}, false
	}
	key := entryKey(e)
	if d, hit := m.cache[key]; hit {
		return d, true
	}
	d := buildDoc(e, m.read, render.Options{Color: true, ASCIIOnly: m.ascii})
	d.stamp = m.stampOf(e)
	m.cache[key] = d
	return d, true
}

func (m *model) clamp() {
	d, ok := m.current()
	if !ok {
		m.xoff, m.yoff = 0, 0
		return
	}
	vw, vh := m.viewport()
	m.validateSelection(d)
	lines := m.linesFor(d)
	widest := 0
	for _, l := range lines {
		widest = max(widest, ansi.StringWidth(l))
	}
	m.yoff = min(max(m.yoff, 0), max(len(lines)-vh, 0))
	m.xoff = min(max(m.xoff, 0), max(widest-vw, 0))
}

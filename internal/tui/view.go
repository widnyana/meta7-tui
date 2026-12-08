package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/widnyana/meta7-tui/internal/discover"
	"github.com/widnyana/meta7-tui/internal/stategraph"
)

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	selectedStyle = lipgloss.NewStyle().Reverse(true)
	restingStyle  = lipgloss.NewStyle().Bold(true).Underline(true)
	focusedTitle  = lipgloss.NewStyle().Bold(true).Reverse(true).Foreground(lipgloss.Color("39"))
	activeTab     = lipgloss.NewStyle().Bold(true).Underline(true).Foreground(lipgloss.Color("42"))
	warnStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
)

func (m model) View() string {
	if m.w <= 0 || m.h <= 0 {
		return "loading..."
	}
	sh := m.shape()
	if sh.mode == modeTooSmall {
		return joinFitted(tooSmallRows(m.w, m.h), m.w)
	}
	bodyHeight := m.h - sh.chromeRows()
	var rows []string
	switch {
	case sh.mode == modeSplit:
		rows = m.splitRows(bodyHeight)
	case m.focus == focusDetail:
		rows = m.detailPane(bodyHeight)
	default:
		rows = m.listPane(m.w, bodyHeight)
	}
	lines := make([]string, 0, m.h)
	if !sh.compact {
		lines = append(lines, m.titleBar())
	}
	lines = append(lines, rows...)
	lines = append(lines, m.footer())
	return joinFitted(lines, m.w)
}

func (m model) splitRows(height int) []string {
	left := m.listPane(m.listWidth(), height)
	right := m.detailPane(height)
	rightWidth, _ := m.viewport()
	sep := dimStyle.Render(" │ ")
	rows := make([]string, height)
	for i := range rows {
		rows[i] = fit(left[i], m.listWidth()) + sep + fit(right[i], rightWidth)
	}
	return rows
}

func joinFitted(lines []string, width int) string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = fit(l, width)
	}
	return strings.Join(out, "\n")
}

func (m model) titleBar() string {
	title := titleStyle.Render("meta7-tui")
	noun := "entries"
	if strings.HasPrefix(m.filter, "!") {
		noun = "incomplete"
	}
	counts := fmt.Sprintf("%d/%d %s · %s", len(m.visible), len(m.entries), noun, m.refreshLabel())
	if m.w < shortHintWidth {
		return title + dimStyle.Render("  "+counts)
	}
	return title + dimStyle.Render(fmt.Sprintf("  %s · %s", counts, m.root.Harness))
}

func (m model) footer() string {
	if m.filtering {
		return warnStyle.Render("filter: ") + m.filter + "█"
	}
	hint := m.hint()
	if m.w < shortHintWidth {
		if m.message != "" {
			return warnStyle.Render(m.message)
		}
		return dimStyle.Render(hint)
	}
	if m.message != "" {
		hint = m.message + "  ·  " + hint
	}
	if m.filter != "" {
		hint = "filter=" + m.filter + "  ·  " + hint
	}
	return dimStyle.Render(hint)
}

func (m model) hint() string {
	wide := m.w >= shortHintWidth
	switch {
	case m.focus == focusDetail && m.dmode == stateSelect:
		return "[" + m.selNode + "] ←↑↓→ move  Enter inspect  Esc back"
	case m.focus == focusDetail && m.dmode == stateInspect:
		return "[" + m.selNode + "] ↑↓ scroll  Esc back"
	case m.focus == focusDetail && m.tab == tabWaves:
		return "↑↓ wave  Enter show in diagram  Esc back  q quit"
	case m.focus == focusDetail && wide:
		return "↑↓ scroll  ←→ pan  Enter select node  Esc back  1-6 tabs  q quit"
	case m.focus == focusDetail:
		return "↑↓ scroll  Esc back  q quit"
	case wide:
		return "↑↓ select  Enter open  1-5 tabs  / filter  a ascii  R reload  q quit"
	}
	pos := fmt.Sprintf("%d/%d ", min(m.cursor+1, len(m.visible)), len(m.visible))
	return pos + "Enter open  / filter  q quit"
}

func (m model) listPane(width, height int) []string {
	rows := make([]string, height)
	if len(m.visible) == 0 {
		rows[0] = dimStyle.Render("no entries")
		return rows
	}
	start := min(max(m.cursor-height/2, 0), max(len(m.visible)-height, 0))
	for i := range rows {
		idx := start + i
		if idx >= len(m.visible) {
			break
		}
		e := m.entries[m.visible[idx]]
		p := m.progressOf(e)
		line := entryRow(e, p, width)
		switch {
		case idx == m.cursor && m.focus == focusList:
			line = selectedStyle.Render(line)
		case idx == m.cursor:
			line = restingStyle.Render(line)
		default:
			line = markerStyle(p).Render(p.Marker()) + strings.TrimPrefix(line, p.Marker())
		}
		rows[i] = line
	}
	return rows
}

func entryLabel(e discover.Entry) string {
	flag := "◆"
	switch {
	case e.Impl != "" && e.State == "":
		flag = "I"
	case e.Impl == "" && e.State != "":
		flag = "S"
	}
	label := flag + " " + e.Stem
	if e.Bucket != discover.BucketActive {
		label += " (" + string(e.Bucket) + ")"
	}
	return label
}

const countsMinWidth = 30

func entryRow(e discover.Entry, p stategraph.Progress, width int) string {
	label := p.Marker() + " " + entryLabel(e)
	counts := p.Counts()
	if counts == "" || width < countsMinWidth {
		return fit(label, width)
	}
	room := width - ansi.StringWidth(counts) - 1
	return fit(ansi.Truncate(label, room, "…"), room) + " " + counts
}

func markerStyle(p stategraph.Progress) lipgloss.Style {
	switch {
	case p.Failed > 0:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	case p.Incomplete():
		return lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	case p.Measurable():
		return lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	}
	return lipgloss.NewStyle()
}

func (m model) detailPane(height int) []string {
	width, vh := m.viewport()
	rows := make([]string, 0, height)
	d, ok := (&m).current()
	if !ok {
		rows = append(rows, dimStyle.Render("no .impl or .state.graph files found under .harness"))
		return pad(rows, height)
	}
	rows = append(rows, m.detailHeader(d, width)...)
	lines := (&m).linesFor(d)
	end := min(m.yoff+vh, len(lines))
	for _, l := range lines[min(m.yoff, end):end] {
		rows = append(rows, fit(ansi.Cut(l, m.xoff, m.xoff+width), width))
	}
	return pad(rows, height)
}

func (m model) detailHeader(d doc, width int) []string {
	if m.shape().compact {
		return []string{m.tabBar(width)}
	}
	stem := titleStyle.Render(d.entry.Stem)
	if m.focus == focusDetail {
		stem = focusedTitle.Render(" " + d.entry.Stem + " ")
	}
	body := []string{fit(stem+dimStyle.Render("  "+pairLabel(d.entry)), width)}
	body = append(body, wrapDim(d.summaryLine(), width)...)
	if text := implText(d); text != "" {
		body = append(body, wrapDim(text, width)...)
	}
	body = append(body, m.pathLines("impl:  ", d.entry.Impl, width)...)
	body = append(body, m.pathLines("state: ", d.entry.State, width)...)
	limit := max((m.h-pickShape(m.w, m.h).chromeRows())/3, 2)
	if len(body) > limit {
		body = body[:limit]
	}
	return append(body, m.tabBar(width))
}

func wrapDim(text string, width int) []string {
	lines := strings.Split(ansi.Wrap(text, max(width, 1), "/-._,"), "\n")
	for i, l := range lines {
		lines[i] = dimStyle.Render(l)
	}
	return lines
}

func pairLabel(e discover.Entry) string {
	switch {
	case e.Paired():
		return "impl + state graph · " + string(e.Bucket)
	case e.Impl != "":
		return "impl only · " + string(e.Bucket)
	default:
		return "state graph only · " + string(e.Bucket)
	}
}

func implText(d doc) string {
	if d.entry.Impl == "" {
		return ""
	}
	if source := d.implSummary.Get("SOURCE"); source != "" {
		return ("task: " + source)
	}
	if kind := d.implSummary.Get("IMPL_TYPE"); kind != "" {
		return ("impl: " + kind)
	}
	return ""
}

func (m model) tabBar(width int) string {
	parts := make([]string, 0, int(tabCount))
	for t := tab(0); t < tabCount; t++ {
		label := t.label()
		if width < shortTabWidth {
			label = t.short()
		}
		if t == m.tab {
			parts = append(parts, activeTab.Render(label))
		} else {
			parts = append(parts, dimStyle.Render(label))
		}
	}
	return strings.Join(parts, "  ")
}

func pad(rows []string, height int) []string {
	for len(rows) < height {
		rows = append(rows, "")
	}
	return rows[:height]
}

func fit(s string, width int) string {
	if width <= 0 {
		return ""
	}
	w := ansi.StringWidth(s)
	switch {
	case w > width:
		return ansi.Truncate(s, width, "")
	case w < width:
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

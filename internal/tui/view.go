package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/widnyana/meta7-tui/internal/discover"
)

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	selectedStyle = lipgloss.NewStyle().Reverse(true)
	activeTab     = lipgloss.NewStyle().Bold(true).Underline(true).Foreground(lipgloss.Color("42"))
	warnStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
)

func (m model) View() string {
	if m.w == 0 || m.h == 0 {
		return "loading..."
	}
	bodyHeight := m.h - chromeRows
	left := m.listPane(m.listWidth(), bodyHeight)
	right := m.detailPane(bodyHeight)
	rows := make([]string, bodyHeight)
	sep := dimStyle.Render(" │ ")
	for i := range rows {
		rows[i] = fit(left[i], m.listWidth()) + sep + right[i]
	}
	return m.titleBar() + "\n" + strings.Join(rows, "\n") + "\n" + m.footer()
}

func (m model) titleBar() string {
	title := titleStyle.Render("meta7-tui")
	info := dimStyle.Render(fmt.Sprintf("  %s · %d/%d entries", m.root.Harness, len(m.visible), len(m.entries)))
	return fit(title+info, m.w)
}

func (m model) footer() string {
	if m.filtering {
		return fit(warnStyle.Render("filter: ")+m.filter+"█", m.w)
	}
	hint := "↑↓ select  ←→ scroll  PgUp/PgDn  1-4 tabs  / filter  a ascii  R reload  q quit"
	if m.message != "" {
		hint = m.message + "  ·  " + hint
	}
	if m.filter != "" {
		hint = "filter=" + m.filter + "  ·  " + hint
	}
	return fit(dimStyle.Render(hint), m.w)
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
		line := fit(entryLabel(m.entries[m.visible[idx]]), width)
		if idx == m.cursor {
			line = selectedStyle.Render(line)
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

func (m model) detailPane(height int) []string {
	width, vh := m.viewport()
	rows := make([]string, 0, height)
	d, ok := (&m).current()
	if !ok {
		rows = append(rows, dimStyle.Render("no .impl or .state.graph files found under .harness"))
		return pad(rows, height, width)
	}
	rows = append(rows, fit(titleStyle.Render(d.entry.Stem)+dimStyle.Render("  "+pairLabel(d.entry)), width))
	rows = append(rows, fit(dimStyle.Render(d.summaryLine()), width))
	rows = append(rows, fit(implLine(d), width))
	rows = append(rows, fit(m.tabBar(), width))

	lines := d.lines(m.tab)
	end := min(m.yoff+vh, len(lines))
	for _, l := range lines[min(m.yoff, end):end] {
		rows = append(rows, fit(ansi.Cut(l, m.xoff, m.xoff+width), width))
	}
	return pad(rows, height, width)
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

func implLine(d doc) string {
	if d.entry.Impl == "" {
		return dimStyle.Render("impl: none")
	}
	if source := d.implSummary.Get("SOURCE"); source != "" {
		return dimStyle.Render("task: " + source)
	}
	if kind := d.implSummary.Get("IMPL_TYPE"); kind != "" {
		return dimStyle.Render("impl: " + kind)
	}
	return dimStyle.Render("impl: " + filepath.Base(d.entry.Impl))
}

func (m model) tabBar() string {
	parts := make([]string, 0, int(tabCount))
	for t := tab(0); t < tabCount; t++ {
		if t == m.tab {
			parts = append(parts, activeTab.Render(t.label()))
		} else {
			parts = append(parts, dimStyle.Render(t.label()))
		}
	}
	return strings.Join(parts, "  ")
}

func pad(rows []string, height, width int) []string {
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

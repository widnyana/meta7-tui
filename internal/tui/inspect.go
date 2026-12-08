package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/widnyana/meta7-tui/internal/implfile"
	"github.com/widnyana/meta7-tui/internal/render"
)

const fieldLabelWidth = 11

type diagramState int

const (
	stateBrowse diagramState = iota
	stateSelect
	stateInspect
)

var selectActions = map[string]func(*model){
	"up":    func(m *model) { m.moveNode(render.Up) },
	"k":     func(m *model) { m.moveNode(render.Up) },
	"down":  func(m *model) { m.moveNode(render.Down) },
	"j":     func(m *model) { m.moveNode(render.Down) },
	"left":  func(m *model) { m.moveNode(render.Left) },
	"h":     func(m *model) { m.moveNode(render.Left) },
	"right": func(m *model) { m.moveNode(render.Right) },
	"l":     func(m *model) { m.moveNode(render.Right) },
	"enter": func(m *model) { m.inspectNode() },
	"esc":   func(m *model) { m.dmode = stateBrowse },
}

var inspectActions = map[string]func(*model){
	"esc":   func(m *model) { m.leaveInspect() },
	"enter": func(m *model) {},
}

func (m *model) enterSelect() {
	if m.tab != tabGraph {
		return
	}
	d, ok := m.current()
	if !ok || len(d.diagram.Boxes) == 0 {
		return
	}
	if _, known := d.diagram.Box(m.selNode); !known {
		m.selNode = d.diagram.Boxes[0].ID
	}
	m.dmode = stateSelect
	m.followSelection()
}

func (m *model) moveNode(dir render.Direction) {
	d, ok := m.current()
	if !ok {
		return
	}
	if id, moved := render.Neighbor(d.diagram.Boxes, m.selNode, dir); moved {
		m.selNode = id
		m.followSelection()
	}
}

func (m *model) inspectNode() {
	m.savedX, m.savedY = m.xoff, m.yoff
	m.xoff, m.yoff = 0, 0
	m.dmode = stateInspect
}

func (m *model) leaveInspect() {
	m.dmode = stateSelect
	m.xoff, m.yoff = m.savedX, m.savedY
}

func (m *model) followSelection() {
	d, ok := m.current()
	if !ok {
		return
	}
	b, found := d.diagram.Box(m.selNode)
	if !found {
		return
	}
	vw, vh := m.viewport()
	top := b.Y + len(d.problems)
	switch {
	case top < m.yoff:
		m.yoff = top
	case top+b.H > m.yoff+vh:
		m.yoff = top + b.H - vh
	}
	switch {
	case b.X < m.xoff:
		m.xoff = b.X
	case b.X+b.W > m.xoff+vw:
		m.xoff = b.X + b.W - vw
	}
}

func (m *model) validateSelection(d doc) {
	if m.dmode == stateBrowse {
		return
	}
	if _, known := d.diagram.Box(m.selNode); !known || m.tab != tabGraph {
		m.dmode = stateBrowse
	}
}

func (m *model) selectedDiagram(d doc) render.Diagram {
	key := fmt.Sprintf("%s|%s|%v", entryKey(d.entry), m.selNode, m.ascii)
	if m.drawn.key == key {
		return m.drawn.diagram
	}
	diagram := render.Draw(d.graph, render.Options{Color: true, ASCIIOnly: m.ascii, Selected: m.selNode})
	m.drawn.key, m.drawn.diagram = key, diagram
	return diagram
}

func (m *model) diagramLines(d doc) []string {
	switch m.dmode {
	case stateInspect:
		return append(problemLines(d.problems), m.inspectLines(d)...)
	case stateSelect:
		return append(problemLines(d.problems), d.graphLinesWith(m.selectedDiagram(d))...)
	}
	return d.lines(tabGraph)
}

func (m *model) inspectLines(d doc) []string {
	n, ok := d.graph.Node(m.selNode)
	if !ok {
		return []string{"node not found: " + m.selNode}
	}
	width, _ := m.viewport()
	out := []string{titleStyle.Render(n.ID) + dimStyle.Render("  "+orDash(n.Kind))}
	out = append(out, field("wave", orDash(n.Wave)+"   model "+orDash(n.Model)))
	status := orDash(n.RawStat)
	if n.SHA != "" {
		status += "   sha " + n.SHA
	}
	if n.Retries != "" {
		status += "   retries " + n.Retries
	}
	out = append(out, field("status", status))
	out = append(out, field("after", orDash(strings.Join(neighbors(d, n.ID, true), ", "))))
	out = append(out, field("next", orDash(strings.Join(neighbors(d, n.ID, false), ", "))))
	out = append(out, listField("work_dirs", n.WorkDirs, width)...)
	if n.Evidence != "" {
		out = append(out, wrapField("evidence", n.Evidence, width)...)
	}
	out = append(out, "", dimStyle.Render("history"))
	out = append(out, historyLines(n, width)...)
	out = append(out, "", dimStyle.Render("── contract ──────────────────────"))
	return append(out, m.contractLines(d, n, width)...)
}

func neighbors(d doc, id string, incoming bool) []string {
	var out []string
	for _, e := range d.graph.Edges {
		switch {
		case incoming && e.To == id:
			out = append(out, e.From)
		case !incoming && e.From == id:
			out = append(out, e.To)
		}
	}
	return out
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func field(label, value string) string {
	return dimStyle.Render(fmt.Sprintf("%-*s", fieldLabelWidth, label)) + value
}

func listField(label string, items []string, width int) []string {
	if len(items) == 0 {
		return []string{field(label, "-")}
	}
	return wrapField(label, strings.Join(items, ", "), width)
}

func wrapField(label, value string, width int) []string {
	const labelWidth = fieldLabelWidth
	lines := strings.Split(ansi.Wrap(value, max(width-labelWidth, 10), ""), "\n")
	out := make([]string, len(lines))
	for i, l := range lines {
		prefix := strings.Repeat(" ", labelWidth)
		if i == 0 {
			prefix = dimStyle.Render(fmt.Sprintf("%-*s", labelWidth, label))
		}
		out[i] = prefix + l
	}
	return out
}

func historyLines(n nodeView, width int) []string {
	if len(n.History) == 0 {
		return []string{"  -"}
	}
	var out []string
	for i, h := range n.History {
		text := h.Status
		if h.SHA != "" {
			text += " @" + h.SHA
		}
		if h.Evidence != "" {
			text += " · " + h.Evidence
		}
		if h.Note != "" {
			text += " # " + h.Note
		}
		for j, l := range strings.Split(ansi.Wrap(text, max(width-6, 10), ""), "\n") {
			prefix := "      "
			if j == 0 {
				prefix = fmt.Sprintf("  %2d  ", i+1)
			}
			out = append(out, prefix+l)
		}
	}
	return out
}

func (m *model) contractLines(d doc, n nodeView, width int) []string {
	if d.entry.Impl == "" {
		return []string{"no impl file for this entry"}
	}
	c := implfile.Extract(d.implText, implfile.Target{ID: n.ID, Kind: n.Kind, Wave: n.Wave})
	if !c.Found {
		return []string{"no contract for " + n.ID + " found in the impl file"}
	}
	out := []string{dimStyle.Render("source: " + c.Source), ""}
	if !strings.HasPrefix(c.Source, "heading") && !strings.HasPrefix(c.Source, "unit block") {
		return append(out, c.Lines...)
	}
	key := fmt.Sprintf("%s@inspect:%s:%d", entryKey(d.entry), n.ID, width)
	rendered, hit := m.markdown[key]
	if !hit {
		lines, err := renderMarkdown(strings.Join(c.Lines, "\n"), width)
		if err != nil {
			lines = c.Lines
		}
		rendered = lines
		m.markdown[key] = rendered
	}
	return append(out, rendered...)
}

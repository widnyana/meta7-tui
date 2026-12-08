package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/glamour"
)

const markdownMinWidth = 20

func renderMarkdown(text string, width int) ([]string, error) {
	renderer, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dark"),
		glamour.WithWordWrap(max(width, markdownMinWidth)),
		glamour.WithPreservedNewLines(),
	)
	if err != nil {
		return nil, err
	}
	out, err := renderer.Render(strings.ReplaceAll(text, "\r", ""))
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.Trim(out, "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return lines, nil
}

func (m *model) implLines(d doc, width int) []string {
	if d.implText == "" {
		return d.lines(tabImpl)
	}
	key := fmt.Sprintf("%s/%s@%d", d.entry.Bucket, d.entry.Stem, width)
	rendered, hit := m.markdown[key]
	if !hit {
		lines, err := renderMarkdown(d.implText, width)
		if err != nil {
			lines = append([]string{"! markdown unavailable: " + err.Error(), ""}, textLines(d.implText, "")...)
		}
		rendered = lines
		m.markdown[key] = rendered
	}
	return append(append([]string{}, problemLines(d.problems)...), rendered...)
}

func (m *model) linesFor(d doc) []string {
	switch m.tab {
	case tabImpl:
		width, _ := m.viewport()
		return m.implLines(d, width)
	case tabGraph:
		return m.diagramLines(d)
	case tabWaves:
		return m.wavesLines(d)
	case tabOpen:
		width, _ := m.viewport()
		return append(problemLines(d.problems), d.openLines(width)...)
	}
	return d.lines(m.tab)
}

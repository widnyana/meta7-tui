package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/widnyana/meta7-tui/internal/stategraph"
)

func relPath(cwd, path string) string {
	if path == "" {
		return "-"
	}
	if cwd == "" {
		return path
	}
	rel, err := filepath.Rel(cwd, path)
	if err != nil {
		return path
	}
	return rel
}

func (m model) pathLines(label, path string, width int) []string {
	text := relPath(m.cfg.Cwd, path)
	room := max(width-len(label), 1)
	parts := strings.Split(ansi.Wrap(text, room, "/"), "\n")
	out := make([]string, len(parts))
	for i, p := range parts {
		prefix := strings.Repeat(" ", len(label))
		if i == 0 {
			prefix = label
		}
		out[i] = dimStyle.Render(prefix + p)
	}
	return out
}

func (d doc) itemPointer() []string {
	open, closed := d.graph.OpenCount()
	var out []string
	if open+closed > 0 {
		out = append(out, "", dimStyle.Render(fmt.Sprintf("%d open, %d closed items: press 6", open, closed)))
	}
	if n := len(d.graph.Violations); n > 0 {
		out = append(out, dimStyle.Render(fmt.Sprintf("%d violations: press 6", n)))
	}
	return out
}

func (d doc) openLines(width int) []string {
	if d.entry.State == "" {
		return []string{"no state graph file for this impl"}
	}
	var openItems, closedItems, violations []stategraph.Item
	for _, it := range d.graph.Items {
		switch {
		case it.Kind != "OPEN":
			violations = append(violations, it)
		case it.Closed:
			closedItems = append(closedItems, it)
		default:
			openItems = append(openItems, it)
		}
	}
	if len(openItems)+len(closedItems)+len(violations) == 0 {
		return []string{"this state graph has no open items"}
	}
	var out []string
	out = append(out, itemSection("violations", violations, width, false)...)
	out = append(out, itemSection("open", openItems, width, false)...)
	return append(out, itemSection("closed", closedItems, width, true)...)
}

func itemSection(title string, items []stategraph.Item, width int, dim bool) []string {
	if len(items) == 0 {
		return nil
	}
	out := []string{titleStyle.Render(fmt.Sprintf("%s (%d)", title, len(items)))}
	for _, it := range items {
		head := it.Kind + "." + it.Key + "  "
		body := strings.Split(ansi.Wrap(head+it.Text, max(width, 10), ""), "\n")
		for _, l := range body {
			if dim {
				l = dimStyle.Render(l)
			}
			out = append(out, l)
		}
		if it.Evidence != "" {
			for _, l := range strings.Split(ansi.Wrap("  ↳ "+it.Evidence, max(width, 10), ""), "\n") {
				out = append(out, dimStyle.Render(l))
			}
		}
	}
	return append(out, "")
}

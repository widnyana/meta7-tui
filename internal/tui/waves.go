package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/widnyana/meta7-tui/internal/stategraph"
)

const (
	waveBarWidth   = 10
	waveHeaderRows = 2
	waveLabelCol   = 7
	waveCountCol   = 7
	waveGateCol    = 10
	waveCommitCol  = 10
)

var wavesActions = map[string]func(*model){
	"up":    func(m *model) { m.moveWave(-1) },
	"k":     func(m *model) { m.moveWave(-1) },
	"down":  func(m *model) { m.moveWave(1) },
	"j":     func(m *model) { m.moveWave(1) },
	"enter": func(m *model) { m.jumpToWave() },
}

func (m *model) moveWave(delta int) {
	d, ok := m.current()
	if !ok {
		return
	}
	last := len(stategraph.Waves(d.graph)) - 1
	m.waveCursor = min(max(m.waveCursor+delta, 0), max(last, 0))
	row := m.waveCursor + waveHeaderRows + len(d.problems)
	_, vh := m.viewport()
	switch {
	case row < m.yoff:
		m.yoff = row
	case row >= m.yoff+vh:
		m.yoff = row - vh + 1
	}
}

func (m *model) jumpToWave() {
	d, ok := m.current()
	if !ok {
		return
	}
	waves := stategraph.Waves(d.graph)
	if m.waveCursor >= len(waves) {
		return
	}
	for _, id := range waves[m.waveCursor].Nodes {
		if _, drawn := d.diagram.Box(id); drawn {
			m.setTab(tabGraph)
			m.selNode = id
			m.dmode = stateSelect
			m.followSelection()
			return
		}
	}
	m.message = "no drawn node in wave " + waves[m.waveCursor].Label
}

func (m *model) wavesLines(d doc) []string {
	return append(problemLines(d.problems), d.waveLines(m.waveCursor)...)
}

func (d doc) waveLines(cursor int) []string {
	waves := stategraph.Waves(d.graph)
	if len(waves) == 0 {
		return []string{"this state graph has no waves"}
	}
	out := []string{
		dimStyle.Render(padRight("wave", waveLabelCol) + padRight("progress", waveBarWidth+1) + padRight("done", waveCountCol) + padRight("gate", waveGateCol) + padRight("commit", waveCommitCol) + "nodes"),
		dimStyle.Render(strings.Repeat("─", waveLabelCol+waveBarWidth+1+waveCountCol+waveGateCol+waveCommitCol+5)),
	}
	for i, w := range waves {
		out = append(out, waveRow(w, i == cursor))
	}
	return out
}

func waveRow(w stategraph.Wave, selected bool) string {
	gate, commit := "-", "-"
	if w.Gates > 0 {
		gate = string(w.Gate)
		if gate == "" {
			gate = "?"
		}
	}
	if w.Commit != "" {
		commit = "@" + w.Commit
	}
	label := padRight("w"+w.Label, waveLabelCol)
	if _, numeric := numericWave(w.Label); !numeric {
		label = padRight(w.Label, waveLabelCol)
	}
	bar := progressBar(w.Done, w.Total)
	count := padRight(fmt.Sprintf("%d/%d", w.Done, w.Total), waveCountCol)
	tail := padRight(gate, waveGateCol) + padRight(commit, waveCommitCol) + strings.Join(w.Nodes, " ")
	if selected {
		return selectedStyle.Render(label + bar + " " + count + tail)
	}
	return label + waveBarStyle(w).Render(bar) + " " + count + tail
}

func numericWave(label string) (int, bool) {
	n := 0
	for _, r := range label {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	return n, label != ""
}

func progressBar(done, total int) string {
	filled := 0
	if total > 0 {
		filled = done * waveBarWidth / total
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", waveBarWidth-filled)
}

func waveBarStyle(w stategraph.Wave) lipgloss.Style {
	switch {
	case w.Failed > 0:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	case w.Done == w.Total && w.Total > 0:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	case w.Running > 0:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
}

func padRight(s string, width int) string {
	if n := len([]rune(s)); n < width {
		return s + strings.Repeat(" ", width-n)
	}
	return s + " "
}

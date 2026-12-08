package tui

import (
	"github.com/widnyana/meta7-tui/internal/discover"
	"github.com/widnyana/meta7-tui/internal/stategraph"
)

type progressEntry struct {
	stamp string
	p     stategraph.Progress
}

func (m model) progressOf(e discover.Entry) stategraph.Progress {
	if e.State == "" {
		return stategraph.Progress{}
	}
	key := entryKey(e)
	stamp := m.stampOf(e)
	if hit, ok := m.progress[key]; ok && hit.stamp == stamp {
		return hit.p
	}
	var p stategraph.Progress
	if text, err := m.read(e.State); err == nil {
		p = stategraph.Parse(text).Progress()
	}
	m.progress[key] = progressEntry{stamp: stamp, p: p}
	return p
}

func progressLabel(p stategraph.Progress) string {
	if !p.Measurable() {
		return "nothing to measure"
	}
	if !p.Incomplete() {
		return "complete"
	}
	return "incomplete: " + p.Counts()
}

package stategraph

import (
	"fmt"
	"strings"
)

type Progress struct {
	Total   int
	Pending int
	Running int
	Failed  int
	Open    int
}

func (g Graph) Progress() Progress {
	var p Progress
	for _, n := range g.Nodes {
		p.Total++
		switch n.Status {
		case StatusPending:
			p.Pending++
		case StatusRunning:
			p.Running++
		case StatusFailed:
			p.Failed++
		}
	}
	open, closed := g.OpenCount()
	p.Open = open
	p.Total += open + closed
	return p
}

func (p Progress) Measurable() bool { return p.Total > 0 }

func (p Progress) Incomplete() bool {
	return p.Pending+p.Running+p.Failed+p.Open > 0
}

func (p Progress) Marker() string {
	switch {
	case !p.Measurable():
		return " "
	case p.Failed > 0:
		return "✗"
	case p.Incomplete():
		return "●"
	}
	return "✓"
}

func (p Progress) Counts() string {
	var parts []string
	if n := p.Pending + p.Running; n > 0 {
		parts = append(parts, fmt.Sprintf("%dp", n))
	}
	if p.Failed > 0 {
		parts = append(parts, fmt.Sprintf("%df", p.Failed))
	}
	if p.Open > 0 {
		parts = append(parts, fmt.Sprintf("%do", p.Open))
	}
	return strings.Join(parts, " ")
}

package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/widnyana/meta7-tui/internal/discover"
	"github.com/widnyana/meta7-tui/internal/implfile"
	"github.com/widnyana/meta7-tui/internal/render"
	"github.com/widnyana/meta7-tui/internal/stategraph"
)

type reader func(path string) (string, error)

type nodeView = stategraph.Node

type tab int

const (
	tabGraph tab = iota
	tabImpl
	tabMermaid
	tabRaw
	tabWaves
	tabOpen
	tabCount
)

func (t tab) label() string {
	return [...]string{"1 Diagram", "2 Impl", "3 Mermaid", "4 Raw", "5 Waves", "6 Open"}[t]
}

func (t tab) short() string {
	return [...]string{"1:Graph", "2:Impl", "3:Mmd", "4:Raw", "5:Wave", "6:Open"}[t]
}

type doc struct {
	entry       discover.Entry
	graph       stategraph.Graph
	diagram     render.Diagram
	mermaid     string
	implText    string
	implSummary implfile.Summary
	stateText   string
	edgeNote    string
	problems    []string
	stamp       string
}

func buildDoc(e discover.Entry, read reader, opt render.Options) doc {
	d := doc{entry: e}
	if e.Impl != "" {
		text, err := read(e.Impl)
		if err != nil {
			d.problems = append(d.problems, "impl: "+err.Error())
		} else {
			d.implText = text
			d.implSummary = implfile.Summarize(text)
		}
	}
	if e.State != "" {
		text, err := read(e.State)
		if err != nil {
			d.problems = append(d.problems, "state graph: "+err.Error())
		} else {
			d.stateText = text
			d.graph = stategraph.Parse(text)
			d.edgeNote = deriveEdges(&d.graph, d.implText)
			d.diagram = render.Draw(d.graph, opt)
			d.mermaid = render.Mermaid(d.graph)
		}
	}
	return d
}

func deriveEdges(g *stategraph.Graph, implText string) string {
	if g.Dialect == stategraph.DialectSections {
		return ""
	}
	if len(g.Edges) > 0 {
		return chainQueue(g)
	}
	if len(g.Nodes) < 2 {
		return ""
	}
	ids := make([]string, 0, len(g.Nodes))
	var chain []string
	for _, n := range g.Nodes {
		ids = append(ids, n.ID)
		if n.Kind != "impl" {
			chain = append(chain, n.ID)
		}
	}
	deps := implfile.DependsOn(implText, ids)
	for _, id := range ids {
		for _, from := range deps[id] {
			g.Edges = append(g.Edges, stategraph.Edge{From: from, To: id})
		}
	}
	if len(g.Edges) > 0 {
		return "edges from impl"
	}
	for i := 0; i+1 < len(chain); i++ {
		g.Edges = append(g.Edges, stategraph.Edge{From: chain[i], To: chain[i+1]})
	}
	if len(g.Edges) == 0 {
		return ""
	}
	return "edges inferred (file order)"
}

func (d doc) summaryLine() string {
	if d.entry.State == "" {
		return "no state graph for this impl"
	}
	g := d.graph
	if g.Dialect == stategraph.DialectRaw {
		return "state graph has no parseable nodes (raw)"
	}
	counts := map[string]int{}
	for _, n := range g.Nodes {
		label := n.RawStat
		if n.Status != stategraph.StatusUnknown {
			label = string(n.Status)
		}
		if label == "" {
			label = "?"
		}
		counts[label]++
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%d %s", counts[k], k))
	}
	open, closed := g.OpenCount()
	line := fmt.Sprintf("%s · %d nodes (%s) · open %d · closed %d · violations %d", g.Dialect, len(g.Nodes), strings.Join(parts, ", "), open, closed, len(g.Violations))
	if g.Inferred {
		line += " · edges inferred"
	}
	if d.edgeNote != "" {
		line += " · " + d.edgeNote
	}
	line += " · " + progressLabel(g.Progress())
	return line
}

func (d doc) lines(t tab) []string {
	var out []string
	switch t {
	case tabGraph:
		out = d.graphLinesWith(d.diagram)
	case tabImpl:
		out = textLines(d.implText, "no impl file for this state graph")
	case tabMermaid:
		out = textLines(d.mermaidOrEmpty(), "no nodes to export")
	case tabWaves:
		out = d.waveLines(-1)
	case tabOpen:
		out = d.openLines(80)
	default:
		out = textLines(d.stateText, "no state graph file")
	}
	return append(append([]string{}, problemLines(d.problems)...), out...)
}

func (d doc) mermaidOrEmpty() string {
	if len(d.graph.Nodes) == 0 {
		return ""
	}
	return d.mermaid
}

func (d doc) graphLinesWith(diagram render.Diagram) []string {
	if d.entry.State == "" {
		return []string{"no state graph file for this impl"}
	}
	if len(d.graph.Nodes) == 0 {
		return append([]string{"no nodes could be parsed; showing the file as written", ""}, textLines(d.stateText, "")...)
	}
	out := append([]string{}, diagram.Lines...)
	out = append(out, "")
	out = append(out, diagram.Back...)
	return append(out, d.itemPointer()...)
}

func problemLines(problems []string) []string {
	out := make([]string, len(problems))
	for i, p := range problems {
		out[i] = "! " + p
	}
	return out
}

func textLines(text, empty string) []string {
	if text == "" {
		return []string{empty}
	}
	text = strings.ReplaceAll(text, "\r", "")
	text = strings.ReplaceAll(text, "\t", "    ")
	return strings.Split(strings.TrimRight(text, "\n"), "\n")
}

func chainQueue(g *stategraph.Graph) string {
	linked := map[string]bool{}
	hasOut := map[string]bool{}
	for _, e := range g.Edges {
		linked[e.From], linked[e.To] = true, true
		hasOut[e.From] = true
	}
	var queue []string
	sink := ""
	for _, n := range g.Nodes {
		switch {
		case !linked[n.ID]:
			queue = append(queue, n.ID)
		case !hasOut[n.ID]:
			sink = n.ID
		}
	}
	if len(queue) < 2 || sink == "" {
		return ""
	}
	prev := sink
	for _, id := range queue {
		g.Edges = append(g.Edges, stategraph.Edge{From: prev, To: id})
		prev = id
	}
	return "queue chained after " + sink + " (file order)"
}

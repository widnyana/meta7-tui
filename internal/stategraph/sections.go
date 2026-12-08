package stategraph

import (
	"regexp"
	"strings"
)

const DialectSections Dialect = "sections"

var (
	headingLine = regexp.MustCompile(`^([A-Z][A-Z0-9_ ]*):\s*$`)
	waveHeading = regexp.MustCompile(`^WAVE\s+(\w+?)(\s+GATES)?$`)
	entryLine   = regexp.MustCompile(`^\s+([A-Za-z0-9_][A-Za-z0-9_.-]*):\s*(.*)$`)
	topLine     = regexp.MustCompile(`^([A-Z][A-Z0-9_]*)\s*:\s*(.+)$`)
	inlineWave  = regexp.MustCompile(`^(GATE WAVE|WAVE)\s+(\w+)\s*:\s*(.+)$`)
	inlineFinal = regexp.MustCompile(`^FINAL\s*:\s*(.+)$`)
	runStatus   = regexp.MustCompile(`(?i)wave_(\w+)_dispatched`)
	shaToken    = regexp.MustCompile(`\b[0-9a-f]{7,40}\b`)
)

type sectionScope struct {
	title string
	wave  string
	gates bool
}

func parseSections(text string) (Graph, bool) {
	b := &builder{graph: Graph{Raw: text, Dialect: DialectSections}, index: map[string]int{}, edges: map[Edge]bool{}}
	scope := sectionScope{}
	retries := map[string]string{}
	inline := map[string]bool{}
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, "\r")
		switch {
		case strings.TrimSpace(line) == "":
		case headingLine.MatchString(line):
			scope = scopeOf(headingLine.FindStringSubmatch(line)[1])
		case strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t"):
			if m := entryLine.FindStringSubmatch(line); m != nil && scope.title != "" && scope.title != "NOTES" {
				b.sectionEntry(scope, m[1], m[2], retries)
			}
		default:
			scope = sectionScope{}
			if !b.inlineDeclaration(line, inline) {
				b.topEntry(line)
			}
		}
	}
	for id, n := range retries {
		if i, ok := b.index[id]; ok {
			b.graph.Nodes[i].Retries = n
		}
	}
	if len(b.graph.Nodes) == 0 {
		return Graph{}, false
	}
	b.applyRunStatus(inline)
	b.graph.Edges = waveEdges(b.graph.Nodes)
	b.graph.Inferred = len(b.graph.Edges) > 0
	return b.graph, true
}

func scopeOf(title string) sectionScope {
	if m := waveHeading.FindStringSubmatch(title); m != nil {
		return sectionScope{title: title, wave: m[1], gates: m[2] != ""}
	}
	if title == "FINAL" {
		return sectionScope{title: title, wave: "FINAL"}
	}
	return sectionScope{title: title}
}

func (b *builder) topEntry(line string) {
	m := topLine.FindStringSubmatch(line)
	if m != nil && (m[1] == "STATUS" || m[1] == "STATE") {
		b.graph.Meta = append(b.graph.Meta, m[1]+": "+m[2])
		return
	}
	if m == nil {
		b.graph.Meta = append(b.graph.Meta, strings.TrimSpace(line))
		return
	}
	if normalize(firstWord(m[2])) == StatusUnknown && !strings.EqualFold(firstWord(m[2]), "n/a") {
		b.graph.Meta = append(b.graph.Meta, m[1]+": "+m[2])
		return
	}
	b.sectionEntry(sectionScope{title: "TOP"}, m[1], m[2], nil)
}

func (b *builder) sectionEntry(scope sectionScope, id, value string, retries map[string]string) {
	if scope.title == "RETRY_COUNTS" {
		retries[id] = strings.TrimSpace(value)
		return
	}
	n := b.node(id)
	n.Wave = scope.wave
	n.Kind = kindOf(scope, id)
	word := firstWord(value)
	rest := strings.TrimSpace(strings.TrimPrefix(value, word))
	switch {
	case strings.EqualFold(word, "n/a"):
		n.Status, n.RawStat = StatusSkipped, "n/a"
	case normalize(word) != StatusUnknown:
		n.Status, n.RawStat = normalize(word), strings.ToLower(word)
	default:
		rest = strings.TrimSpace(value)
	}
	n.Note = strings.Trim(rest, "() ")
	if m := shaToken.FindString(rest); m != "" && hasDigit(m) {
		n.SHA = m
	}
}

func kindOf(scope sectionScope, id string) string {
	upper := strings.ToUpper(id)
	switch {
	case strings.HasPrefix(upper, "COMMIT"):
		return "impl.commit"
	case scope.gates || strings.HasPrefix(upper, "GATE"):
		return "impl.gate"
	case scope.wave != "":
		return "impl.subgraph"
	}
	return strings.ToLower(strings.ReplaceAll(scope.title, " ", "_"))
}

func firstWord(s string) string {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return ""
	}
	return strings.TrimRight(fields[0], ",;")
}

func hasDigit(s string) bool {
	return strings.ContainsAny(s, "0123456789")
}

type waveGroup struct{ units, gates, commits []string }

func (w waveGroup) heads() []string {
	if len(w.units) > 0 {
		return w.units
	}
	if len(w.gates) > 0 {
		return w.gates
	}
	return w.commits
}

func (w waveGroup) tails() []string {
	if len(w.commits) > 0 {
		return w.commits
	}
	if len(w.gates) > 0 {
		return w.gates
	}
	return w.units
}

func waveEdges(nodes []Node) []Edge {
	var order []string
	groups := map[string]*waveGroup{}
	for _, n := range nodes {
		if n.Wave == "" {
			continue
		}
		g := groups[n.Wave]
		if g == nil {
			g = &waveGroup{}
			groups[n.Wave] = g
			order = append(order, n.Wave)
		}
		switch n.Kind {
		case "impl.commit":
			g.commits = append(g.commits, n.ID)
		case "impl.gate":
			g.gates = append(g.gates, n.ID)
		default:
			g.units = append(g.units, n.ID)
		}
	}
	var edges []Edge
	link := func(from, to []string) {
		for _, f := range from {
			for _, t := range to {
				edges = append(edges, Edge{From: f, To: t})
			}
		}
	}
	var prev []string
	for _, label := range order {
		g := groups[label]
		link(prev, g.heads())
		link(g.units, g.gates)
		if len(g.gates) > 0 {
			link(g.gates, g.commits)
		} else {
			link(g.units, g.commits)
		}
		prev = g.tails()
	}
	return edges
}

func (b *builder) inlineDeclaration(line string, inline map[string]bool) bool {
	var scope sectionScope
	var ids string
	switch {
	case inlineWave.MatchString(line):
		m := inlineWave.FindStringSubmatch(line)
		scope, ids = sectionScope{title: "WAVE " + m[2], wave: m[2], gates: m[1] == "GATE WAVE"}, m[3]
	case inlineFinal.MatchString(line):
		scope, ids = sectionScope{title: "FINAL", wave: "FINAL"}, inlineFinal.FindStringSubmatch(line)[1]
	default:
		return false
	}
	for _, id := range strings.Split(ids, ",") {
		id = strings.TrimSpace(id)
		if id == "" || strings.ContainsAny(id, " :") {
			continue
		}
		n := b.node(id)
		n.Wave, n.Kind = scope.wave, kindOf(scope, id)
		n.Status, n.RawStat = StatusPending, "pending"
		inline[id] = true
	}
	return true
}

func (b *builder) applyRunStatus(inline map[string]bool) {
	var value string
	for _, m := range b.graph.Meta {
		if v, ok := strings.CutPrefix(m, "STATUS: "); ok {
			value = v
		}
	}
	if value == "" {
		return
	}
	running := ""
	if m := runStatus.FindStringSubmatch(value); m != nil {
		running = m[1]
	}
	for i := range b.graph.Nodes {
		n := &b.graph.Nodes[i]
		switch {
		case !inline[n.ID]:
		case running != "" && n.Wave == running:
			n.Status, n.RawStat = StatusRunning, "running"
		case normalize(firstWord(value)) == StatusDone:
			n.Status, n.RawStat = StatusDone, "done"
		}
	}
}

package stategraph

import (
	"regexp"
	"strings"
)

type Dialect string

const (
	DialectFBP    Dialect = "fbp"
	DialectTable  Dialect = "table"
	DialectArrows Dialect = "arrows"
	DialectRaw    Dialect = "raw"
)

type Status string

const (
	StatusUnknown Status = ""
	StatusPending Status = "pending"
	StatusRunning Status = "running"
	StatusDone    Status = "done"
	StatusFailed  Status = "failed"
	StatusEvolved Status = "evolved"
	StatusSkipped Status = "skipped"
)

type Node struct {
	ID      string
	Kind    string
	Wave    string
	Slug    string
	Model   string
	Status  Status
	RawStat string
	SHA     string
	Retries string
	Note    string

	WorkDirs []string
	Evidence string
	History  []Update
}

type Update struct {
	Status   string
	SHA      string
	Evidence string
	Note     string
}

type Edge struct {
	From string
	To   string
}

type Item struct {
	Kind     string
	Key      string
	Text     string
	Closed   bool
	Evidence string
}

func (g Graph) OpenCount() (open, closed int) {
	for _, it := range g.Items {
		if it.Kind != "OPEN" {
			continue
		}
		if it.Closed {
			closed++
		} else {
			open++
		}
	}
	return open, closed
}

type Graph struct {
	Dialect    Dialect
	Name       string
	Meta       []string
	Nodes      []Node
	Edges      []Edge
	Open       []string
	Items      []Item
	Violations []string
	Inferred   bool
	Raw        string
}

func (g Graph) Node(id string) (Node, bool) {
	for _, n := range g.Nodes {
		if n.ID == id {
			return n, true
		}
	}
	return Node{}, false
}

var (
	idPattern     = `[A-Za-z0-9_][A-Za-z0-9_-]*`
	defLine       = regexp.MustCompile(`^(` + idPattern + `)\s*=\s*([A-Za-z_][\w.]*)\((.*)\)\s*(?:#.*)?$`)
	updateLine    = regexp.MustCompile(`^(` + idPattern + `)\.([A-Za-z_]\w*)\s*=\s*"([^"]*)"(.*)$`)
	itemStatus    = regexp.MustCompile(`^(OPEN|violation)\.([\w.]+?)\.status\s*=\s*"([^"]*)"(.*)$`)
	trackedLine   = regexp.MustCompile(`^(OPEN|violation)\.([\w.]+)\s*=\s*"?(.*?)"?\s*$`)
	tableLine     = regexp.MustCompile(`^(` + idPattern + `)\|([A-Za-z_]+)\|(.*)$`)
	graphLine     = regexp.MustCompile(`^GRAPH\s+(\S+)`)
	attrPair      = regexp.MustCompile(`([A-Za-z_]\w*)\s*=\s*"([^"]*)"`)
	workDirsAttr  = regexp.MustCompile(`work_dirs\s*=\s*\[(.*?)\]`)
	quoted        = regexp.MustCompile(`"([^"]*)"`)
	idOnly        = regexp.MustCompile(`^` + idPattern + `$`)
	arrowSplitter = regexp.MustCompile(`\s*(?:->|→)\s*`)
)

type builder struct {
	graph Graph
	index map[string]int
	edges map[Edge]bool
	defs  int
	rows  int
}

func Parse(text string) Graph {
	b := &builder{graph: Graph{Raw: text}, index: map[string]int{}, edges: map[Edge]bool{}}
	for _, line := range strings.Split(text, "\n") {
		b.line(strings.TrimRight(line, "\r"))
	}
	g := b.finish()
	if g.Dialect == DialectRaw {
		if sg, ok := parseSections(text); ok {
			sg.Items, sg.Open, sg.Violations = g.Items, g.Open, g.Violations
			return sg
		}
	}
	return g
}

func (b *builder) itemStatus(kind, key, status, rest string) {
	for i := range b.graph.Items {
		it := &b.graph.Items[i]
		if it.Kind != kind || it.Key != key {
			continue
		}
		it.Closed = strings.EqualFold(status, "closed")
		for _, pair := range attrPair.FindAllStringSubmatch(rest, -1) {
			if pair[1] == "evidence" {
				it.Evidence = pair[2]
			}
		}
		return
	}
}

func (b *builder) node(id string) *Node {
	if i, ok := b.index[id]; ok {
		return &b.graph.Nodes[i]
	}
	b.graph.Nodes = append(b.graph.Nodes, Node{ID: id})
	b.index[id] = len(b.graph.Nodes) - 1
	return &b.graph.Nodes[len(b.graph.Nodes)-1]
}

func (b *builder) line(line string) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return
	}
	if m := graphLine.FindStringSubmatch(trimmed); m != nil {
		b.graph.Name = m[1]
		return
	}
	if strings.HasPrefix(trimmed, "#") {
		b.graph.Meta = append(b.graph.Meta, strings.TrimSpace(strings.TrimPrefix(trimmed, "#")))
		return
	}
	if m := itemStatus.FindStringSubmatch(trimmed); m != nil {
		b.itemStatus(m[1], m[2], m[3], m[4])
		return
	}
	if m := trackedLine.FindStringSubmatch(trimmed); m != nil {
		b.graph.Items = append(b.graph.Items, Item{Kind: m[1], Key: m[2], Text: m[3]})
		return
	}
	if m := defLine.FindStringSubmatch(trimmed); m != nil {
		b.definition(m[1], m[2], m[3])
		return
	}
	if m := updateLine.FindStringSubmatch(trimmed); m != nil {
		b.update(m[1], m[2], m[3], m[4])
		return
	}
	if m := tableLine.FindStringSubmatch(trimmed); m != nil {
		b.row(m[1], m[2], m[3])
		return
	}
	if strings.Contains(trimmed, "->") || strings.Contains(trimmed, "→") {
		b.chain(trimmed)
	}
}

func (b *builder) definition(id, kind, attrs string) {
	b.defs++
	n := b.node(id)
	n.Kind = kind
	for _, pair := range attrPair.FindAllStringSubmatch(attrs, -1) {
		setField(n, pair[1], pair[2])
	}
	if m := workDirsAttr.FindStringSubmatch(attrs); m != nil {
		for _, q := range quoted.FindAllStringSubmatch(m[1], -1) {
			n.WorkDirs = append(n.WorkDirs, q[1])
		}
	}
	if n.RawStat != "" {
		n.History = append(n.History, Update{Status: n.RawStat, SHA: n.SHA, Evidence: n.Evidence})
	}
}

func (b *builder) update(id, field, value, rest string) {
	n := b.node(id)
	setField(n, field, value)
	up := Update{Status: value}
	for _, pair := range attrPair.FindAllStringSubmatch(stripComment(rest), -1) {
		setField(n, pair[1], pair[2])
		switch pair[1] {
		case "commit_sha", "sha":
			up.SHA = pair[2]
		case "evidence":
			up.Evidence = pair[2]
		}
	}
	up.Note = commentOf(rest)
	if up.Note != "" {
		n.Note = up.Note
	}
	if field == "status" {
		n.History = append(n.History, up)
	}
}

func (b *builder) row(id, status, note string) {
	b.rows++
	n := b.node(id)
	setField(n, "status", status)
	n.Note = strings.TrimSpace(note)
	n.History = append(n.History, Update{Status: status, Note: n.Note})
}

func (b *builder) chain(line string) {
	parts := arrowSplitter.Split(line, -1)
	tokens := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if !idOnly.MatchString(p) {
			return
		}
		tokens = append(tokens, p)
	}
	for i := 0; i+1 < len(tokens); i++ {
		b.edge(tokens[i], tokens[i+1])
	}
}

func (b *builder) edge(from, to string) {
	e := Edge{From: from, To: to}
	if b.edges[e] {
		return
	}
	b.edges[e] = true
	b.node(from)
	b.node(to)
	b.graph.Edges = append(b.graph.Edges, e)
}

func (b *builder) finish() Graph {
	g := b.graph
	for _, it := range g.Items {
		entry := it.Kind + "." + it.Key + ": " + it.Text
		if it.Kind == "OPEN" {
			g.Open = append(g.Open, entry)
		} else {
			g.Violations = append(g.Violations, entry)
		}
	}
	switch {
	case b.defs > 0:
		g.Dialect = DialectFBP
	case b.rows > 0:
		g.Dialect = DialectTable
		for i := 0; i+1 < len(g.Nodes); i++ {
			g.Edges = append(g.Edges, Edge{From: g.Nodes[i].ID, To: g.Nodes[i+1].ID})
		}
		g.Inferred = len(g.Edges) > 0
	case len(g.Edges) > 0:
		g.Dialect = DialectArrows
	case len(g.Nodes) > 0:
		g.Dialect = DialectFBP
	default:
		g.Dialect = DialectRaw
		g.Nodes = nil
	}
	return g
}

func setField(n *Node, field, value string) {
	switch field {
	case "status":
		n.RawStat = value
		n.Status = normalize(value)
	case "wave":
		n.Wave = value
	case "slug":
		n.Slug = value
	case "model":
		n.Model = value
	case "commit_sha", "sha":
		n.SHA = value
	case "retry_count":
		n.Retries = value
	case "evidence":
		n.Evidence = value
	}
}

func normalize(s string) Status {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "pending", "open", "todo":
		return StatusPending
	case "running", "in_progress", "dispatched":
		return StatusRunning
	case "done", "pass", "passed", "complete", "completed", "ok":
		return StatusDone
	case "failed", "fail", "error":
		return StatusFailed
	case "evolved":
		return StatusEvolved
	case "skipped", "skip":
		return StatusSkipped
	}
	return StatusUnknown
}

func commentOf(rest string) string {
	i := strings.Index(rest, "#")
	if i < 0 {
		return ""
	}
	return strings.TrimSpace(rest[i+1:])
}

func stripComment(rest string) string {
	if i := strings.Index(rest, "#"); i >= 0 {
		return rest[:i]
	}
	return rest
}

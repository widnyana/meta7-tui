package render

import (
	"fmt"
	"strings"

	"github.com/widnyana/meta7-tui/internal/stategraph"
)

var mermaidClasses = []struct {
	name  string
	style string
}{
	{"pending", "fill:#eee,stroke:#999,color:#333"},
	{"running", "fill:#ffe9a8,stroke:#c90,color:#333"},
	{"done", "fill:#c8f0d0,stroke:#2a7,color:#133"},
	{"failed", "fill:#ffc8c8,stroke:#c22,color:#411"},
	{"evolved", "fill:#e4d4ff,stroke:#84c,color:#324"},
	{"skipped", "fill:#f5f5f5,stroke:#bbb,color:#888"},
	{"unknown", "fill:#fff,stroke:#bbb,color:#555"},
}

func Mermaid(g stategraph.Graph) string {
	var b strings.Builder
	b.WriteString("flowchart TD\n")
	safe := map[string]string{}
	for i, n := range g.Nodes {
		safe[n.ID] = fmt.Sprintf("n%d", i)
	}
	grouped := map[string]bool{}
	for _, w := range stategraph.Waves(g) {
		fmt.Fprintf(&b, "    subgraph wave_%d[\"Wave %s\"]\n", len(grouped), escape(w.Label))
		for _, id := range w.Nodes {
			writeNode(&b, g, safe, id, "        ")
			grouped[id] = true
		}
		b.WriteString("    end\n")
	}
	for _, n := range g.Nodes {
		if !grouped[n.ID] {
			writeNode(&b, g, safe, n.ID, "    ")
		}
	}
	for _, e := range g.Edges {
		from, okFrom := safe[e.From]
		to, okTo := safe[e.To]
		if okFrom && okTo {
			fmt.Fprintf(&b, "    %s --> %s\n", from, to)
		}
	}
	for _, c := range mermaidClasses {
		fmt.Fprintf(&b, "    classDef %s %s\n", c.name, c.style)
	}
	for _, n := range g.Nodes {
		name := mermaidClassName(n.Status)
		fmt.Fprintf(&b, "    class %s %s\n", safe[n.ID], name)
	}
	return b.String()
}

func mermaidClassName(s stategraph.Status) string {
	if s == stategraph.StatusUnknown {
		return "unknown"
	}
	return string(s)
}

func escape(s string) string {
	return strings.NewReplacer(`"`, "'", "<", "&lt;", ">", "&gt;").Replace(s)
}

func writeNode(b *strings.Builder, g stategraph.Graph, safe map[string]string, id, indent string) {
	n, _ := g.Node(id)
	label := escape(n.ID)
	if n.RawStat != "" {
		label += "<br/>" + escape(n.RawStat)
	}
	fmt.Fprintf(b, "%s%s[\"%s\"]\n", indent, safe[n.ID], label)
}

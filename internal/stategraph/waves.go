package stategraph

import (
	"sort"
	"strconv"
	"strings"
)

type Wave struct {
	Label   string
	Nodes   []string
	Total   int
	Done    int
	Running int
	Failed  int
	Gate    Status
	Gates   int
	Commit  string
}

func NormalizeWave(label string) string {
	label = strings.TrimSpace(label)
	if strings.EqualFold(label, "final") {
		return "FINAL"
	}
	return label
}

func Waves(g Graph) []Wave {
	byLabel := map[string]*Wave{}
	var order []string
	for _, n := range g.Nodes {
		label := NormalizeWave(n.Wave)
		if label == "" {
			continue
		}
		w := byLabel[label]
		if w == nil {
			w = &Wave{Label: label, Gate: StatusUnknown}
			byLabel[label] = w
			order = append(order, label)
		}
		w.add(n)
	}
	out := make([]Wave, 0, len(order))
	for _, label := range order {
		out = append(out, *byLabel[label])
	}
	sort.SliceStable(out, func(i, j int) bool { return waveLess(out[i].Label, out[j].Label) })
	return out
}

func (w *Wave) add(n Node) {
	w.Nodes = append(w.Nodes, n.ID)
	w.Total++
	switch n.Status {
	case StatusDone:
		w.Done++
	case StatusRunning:
		w.Running++
	case StatusFailed:
		w.Failed++
	}
	kind := strings.ToLower(n.Kind)
	if strings.Contains(kind, "gate") {
		w.Gates++
		w.Gate = mergeGate(w.Gate, n.Status, w.Gates == 1)
	}
	if strings.Contains(kind, "commit") && w.Commit == "" {
		w.Commit = n.SHA
	}
}

func mergeGate(current, next Status, first bool) Status {
	if first {
		return next
	}
	rank := map[Status]int{StatusFailed: 4, StatusRunning: 3, StatusPending: 2, StatusUnknown: 2, StatusDone: 1, StatusSkipped: 0, StatusEvolved: 1}
	if rank[next] > rank[current] {
		return next
	}
	return current
}

func waveLess(a, b string) bool {
	an, aerr := strconv.Atoi(a)
	bn, berr := strconv.Atoi(b)
	switch {
	case aerr == nil && berr == nil:
		return an < bn
	case aerr == nil:
		return true
	case berr == nil:
		return false
	case a == "FINAL":
		return false
	case b == "FINAL":
		return true
	}
	return a < b
}

func (g Graph) HasWaves() bool {
	for _, n := range g.Nodes {
		if n.Wave != "" {
			return true
		}
	}
	return false
}

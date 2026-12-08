package layout

import (
	"fmt"
	"sort"
)

type Edge struct {
	From string
	To   string
}

type Item struct {
	ID    string
	Dummy bool
}

type Layout struct {
	Ranks [][]Item
	Links []Edge
	Back  []Edge
}

func Layer(ids []string, edges []Edge) Layout {
	known := map[string]bool{}
	for _, id := range ids {
		known[id] = true
	}
	forward, back := splitBackEdges(ids, edges, known)
	rank := longestPath(ids, forward)

	maxRank := 0
	for _, r := range rank {
		if r > maxRank {
			maxRank = r
		}
	}
	ranks := make([][]Item, maxRank+1)
	for _, id := range ids {
		ranks[rank[id]] = append(ranks[rank[id]], Item{ID: id})
	}

	var links []Edge
	for _, e := range forward {
		prev := e.From
		for r := rank[e.From] + 1; r < rank[e.To]; r++ {
			dummy := fmt.Sprintf("~%s>%s#%d", e.From, e.To, r)
			ranks[r] = append(ranks[r], Item{ID: dummy, Dummy: true})
			links = append(links, Edge{From: prev, To: dummy})
			prev = dummy
		}
		links = append(links, Edge{From: prev, To: e.To})
	}

	order(ranks, links)
	return Layout{Ranks: ranks, Links: links, Back: back}
}

func splitBackEdges(ids []string, edges []Edge, known map[string]bool) (forward, back []Edge) {
	adj := map[string][]Edge{}
	seen := map[Edge]bool{}
	for _, e := range edges {
		if !known[e.From] || !known[e.To] || seen[e] {
			continue
		}
		seen[e] = true
		if e.From == e.To {
			back = append(back, e)
			continue
		}
		adj[e.From] = append(adj[e.From], e)
	}
	const (
		white = iota
		grey
		black
	)
	color := map[string]int{}
	var visit func(string)
	visit = func(id string) {
		color[id] = grey
		for _, e := range adj[id] {
			switch color[e.To] {
			case grey:
				back = append(back, e)
			default:
				forward = append(forward, e)
				if color[e.To] == white {
					visit(e.To)
				}
			}
		}
		color[id] = black
	}
	for _, id := range ids {
		if color[id] == white {
			visit(id)
		}
	}
	return forward, back
}

func longestPath(ids []string, forward []Edge) map[string]int {
	rank := map[string]int{}
	indegree := map[string]int{}
	out := map[string][]string{}
	for _, e := range forward {
		indegree[e.To]++
		out[e.From] = append(out[e.From], e.To)
	}
	var queue []string
	for _, id := range ids {
		if indegree[id] == 0 {
			queue = append(queue, id)
		}
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, to := range out[id] {
			if rank[id]+1 > rank[to] {
				rank[to] = rank[id] + 1
			}
			indegree[to]--
			if indegree[to] == 0 {
				queue = append(queue, to)
			}
		}
	}
	return rank
}

func order(ranks [][]Item, links []Edge) {
	up := map[string][]string{}
	down := map[string][]string{}
	for _, l := range links {
		down[l.From] = append(down[l.From], l.To)
		up[l.To] = append(up[l.To], l.From)
	}
	for pass := 0; pass < 4; pass++ {
		for r := 1; r < len(ranks); r++ {
			sortByBarycenter(ranks[r], ranks[r-1], up)
		}
		for r := len(ranks) - 2; r >= 0; r-- {
			sortByBarycenter(ranks[r], ranks[r+1], down)
		}
	}
}

func sortByBarycenter(row, neighbor []Item, adj map[string][]string) {
	pos := map[string]int{}
	for i, it := range neighbor {
		pos[it.ID] = i
	}
	original := map[string]int{}
	for i, it := range row {
		original[it.ID] = i
	}
	weight := func(id string) float64 {
		linked := adj[id]
		if len(linked) == 0 {
			return float64(original[id])
		}
		sum := 0.0
		for _, n := range linked {
			sum += float64(pos[n])
		}
		return sum / float64(len(linked))
	}
	sort.SliceStable(row, func(i, j int) bool {
		wi, wj := weight(row[i].ID), weight(row[j].ID)
		if wi != wj {
			return wi < wj
		}
		return original[row[i].ID] < original[row[j].ID]
	})
}

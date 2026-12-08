package render

import "sort"

type Direction int

const (
	Up Direction = iota
	Down
	Left
	Right
)

func (b Box) centerX() int { return b.X + b.W/2 }

func Neighbor(boxes []Box, from string, dir Direction) (string, bool) {
	var cur Box
	found := false
	for _, b := range boxes {
		if b.ID == from {
			cur, found = b, true
		}
	}
	if !found {
		return "", false
	}
	if dir == Left || dir == Right {
		return sideNeighbor(boxes, cur, dir)
	}
	return verticalNeighbor(boxes, cur, dir)
}

func sideNeighbor(boxes []Box, cur Box, dir Direction) (string, bool) {
	var row []Box
	for _, b := range boxes {
		if b.Rank == cur.Rank {
			row = append(row, b)
		}
	}
	sort.Slice(row, func(i, j int) bool { return row[i].X < row[j].X })
	for i, b := range row {
		if b.ID != cur.ID {
			continue
		}
		switch {
		case dir == Left && i > 0:
			return row[i-1].ID, true
		case dir == Right && i+1 < len(row):
			return row[i+1].ID, true
		}
	}
	return "", false
}

func verticalNeighbor(boxes []Box, cur Box, dir Direction) (string, bool) {
	targetRank, ok := adjacentRank(boxes, cur.Rank, dir)
	if !ok {
		return "", false
	}
	best, bestDist := Box{}, -1
	for _, b := range boxes {
		if b.Rank != targetRank {
			continue
		}
		dist := abs(b.centerX() - cur.centerX())
		if bestDist < 0 || dist < bestDist || (dist == bestDist && b.X < best.X) {
			best, bestDist = b, dist
		}
	}
	return best.ID, bestDist >= 0
}

func adjacentRank(boxes []Box, rank int, dir Direction) (int, bool) {
	best, ok := 0, false
	for _, b := range boxes {
		switch {
		case dir == Up && b.Rank < rank && (!ok || b.Rank > best):
			best, ok = b.Rank, true
		case dir == Down && b.Rank > rank && (!ok || b.Rank < best):
			best, ok = b.Rank, true
		}
	}
	return best, ok
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func (d Diagram) Box(id string) (Box, bool) {
	for _, b := range d.Boxes {
		if b.ID == id {
			return b, true
		}
	}
	return Box{}, false
}

package layout

import "testing"

func rankOf(l Layout, id string) int {
	for r, row := range l.Ranks {
		for _, it := range row {
			if it.ID == id {
				return r
			}
		}
	}
	return -1
}

func TestChainRanksAscend(t *testing.T) {
	l := Layer([]string{"a", "b", "c"}, []Edge{{"a", "b"}, {"b", "c"}})
	if rankOf(l, "a") != 0 || rankOf(l, "b") != 1 || rankOf(l, "c") != 2 {
		t.Fatalf("ranks = %+v", l.Ranks)
	}
}

func TestDiamondJoinIsLongestPath(t *testing.T) {
	l := Layer([]string{"a", "b", "c", "d"}, []Edge{{"a", "b"}, {"a", "c"}, {"b", "d"}, {"c", "d"}})
	if rankOf(l, "d") != 2 || len(l.Ranks[1]) != 2 {
		t.Fatalf("ranks = %+v", l.Ranks)
	}
}

func TestLongEdgeGetsDummies(t *testing.T) {
	l := Layer([]string{"a", "b", "c"}, []Edge{{"a", "b"}, {"b", "c"}, {"a", "c"}})
	dummies := 0
	for _, row := range l.Ranks {
		for _, it := range row {
			if it.Dummy {
				dummies++
			}
		}
	}
	if dummies != 1 {
		t.Fatalf("dummies = %d ranks=%+v", dummies, l.Ranks)
	}
	for _, link := range l.Links {
		if rankOf(l, link.To)-rankOf(l, link.From) != 1 {
			t.Fatalf("link %+v spans more than one rank", link)
		}
	}
}

func TestCycleBecomesBackEdge(t *testing.T) {
	l := Layer([]string{"a", "b"}, []Edge{{"a", "b"}, {"b", "a"}})
	if len(l.Back) != 1 || l.Back[0] != (Edge{"b", "a"}) {
		t.Fatalf("back = %+v", l.Back)
	}
	if rankOf(l, "a") != 0 || rankOf(l, "b") != 1 {
		t.Fatalf("ranks = %+v", l.Ranks)
	}
}

func TestSelfLoopIsBack(t *testing.T) {
	l := Layer([]string{"a"}, []Edge{{"a", "a"}})
	if len(l.Back) != 1 || len(l.Ranks) != 1 {
		t.Fatalf("layout = %+v", l)
	}
}

func TestDisconnectedAndUnknownEdges(t *testing.T) {
	l := Layer([]string{"a", "b"}, []Edge{{"a", "ghost"}})
	if rankOf(l, "a") != 0 || rankOf(l, "b") != 0 || len(l.Links) != 0 {
		t.Fatalf("layout = %+v", l)
	}
}

func TestBarycenterAvoidsCrossing(t *testing.T) {
	l := Layer(
		[]string{"a", "b", "x", "y"},
		[]Edge{{"a", "y"}, {"b", "x"}},
	)
	if rankOf(l, "x") != 1 {
		t.Fatalf("ranks = %+v", l.Ranks)
	}
	rowTop, rowBottom := l.Ranks[0], l.Ranks[1]
	posTop := map[string]int{}
	for i, it := range rowTop {
		posTop[it.ID] = i
	}
	posBottom := map[string]int{}
	for i, it := range rowBottom {
		posBottom[it.ID] = i
	}
	if (posTop["a"] < posTop["b"]) != (posBottom["y"] < posBottom["x"]) {
		t.Fatalf("crossing remains: %+v", l.Ranks)
	}
}

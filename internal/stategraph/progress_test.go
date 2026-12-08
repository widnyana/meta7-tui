package stategraph

import "testing"

func TestProgressMarkersAndCounts(t *testing.T) {
	cases := []struct {
		name   string
		text   string
		marker string
		counts string
	}{
		{"complete", "A = x.y(status=\"done\")\nB = x.y(status=\"skipped\")\n", "✓", ""},
		{"pending and running", "A = x.y(status=\"pending\")\nB = x.y(status=\"running\")\nC = x.y(status=\"done\")\n", "●", "2p"},
		{"failed wins", "A = x.y(status=\"failed\")\nB = x.y(status=\"pending\")\n", "✗", "1p 1f"},
		{"open item", "A = x.y(status=\"done\")\nOPEN.1 = \"x\"\nOPEN.2 = \"y\"\nOPEN.2.status = \"closed\"\n", "●", "1o"},
		{"only closed items", "A = x.y(status=\"done\")\nOPEN.1 = \"x\"\nOPEN.1.status = \"closed\"\n", "✓", ""},
		{"nothing to measure", "prose only\n", " ", ""},
	}
	for _, c := range cases {
		p := Parse(c.text).Progress()
		if p.Marker() != c.marker || p.Counts() != c.counts {
			t.Fatalf("%s: marker=%q counts=%q progress=%+v", c.name, p.Marker(), p.Counts(), p)
		}
	}
}

func TestProgressOnSectionGraphs(t *testing.T) {
	if p := load(t, "sections_tools.state.graph").Progress(); !p.Incomplete() || p.Pending != 1 {
		t.Fatalf("tools-profiles has PUSH pending: %+v", p)
	}
	if p := load(t, "sections_cdp.state.graph").Progress(); p.Incomplete() {
		t.Fatalf("cdp is complete: %+v", p)
	}
}

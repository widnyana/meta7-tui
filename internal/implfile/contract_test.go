package implfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func joined(c Contract) string { return strings.Join(c.Lines, "\n") }

func TestContractFromHeadingSection(t *testing.T) {
	c := Extract(fixture(t, "contract_headings.impl"), Target{ID: "u_bun", Kind: "impl.subgraph", Wave: "2"})
	if !c.Found || !strings.HasPrefix(c.Source, "heading") || !strings.Contains(c.Source, "u_bun") {
		t.Fatalf("source = %q found=%v", c.Source, c.Found)
	}
	if !strings.Contains(joined(c), "work_dirs:") || strings.Contains(joined(c), "AGENT SUBGRAPH u_clean") {
		t.Fatalf("block leaked or empty:\n%s", joined(c))
	}
}

func TestContractHeadingIsCaseInsensitiveAndKeepsGateSuffix(t *testing.T) {
	c := Extract(fixture(t, "contract_headings.impl"), Target{ID: "U_RUN", Kind: "impl.gate", Wave: "9"})
	if !c.Found || !strings.Contains(c.Source, "(gate)") {
		t.Fatalf("source = %q", c.Source)
	}
}

func TestContractFromEnvelopeByID(t *testing.T) {
	text := fixture(t, "contract_envelope.impl")
	for id, want := range map[string]string{
		"U_SECTIONED_DELIVERABLE":    "IMPL SUBGRAPH",
		"GATE_SECTIONED_DELIVERABLE": "GATE WAVE 1",
		"COMMIT_1":                   "COMMIT:",
	} {
		c := Extract(text, Target{ID: id})
		if !c.Found || !strings.HasPrefix(c.Source, "envelope") || !strings.Contains(joined(c), want) {
			t.Fatalf("%s: source=%q\n%s", id, c.Source, joined(c))
		}
	}
}

func TestEnvelopeBlocksDoNotOverlap(t *testing.T) {
	text := fixture(t, "contract_envelope.impl")
	gate := Extract(text, Target{ID: "GATE_SECTIONED_DELIVERABLE"})
	if strings.Contains(joined(gate), "COMMIT: feat") {
		t.Fatalf("gate block swallowed the commit envelope:\n%s", joined(gate))
	}
}

func TestContractFromColumnZeroUnitBlock(t *testing.T) {
	c := Extract(fixture(t, "contract_units.impl"), Target{ID: "W1", Kind: "impl.subgraph", Wave: "1"})
	if !c.Found || !strings.HasPrefix(c.Source, "unit block") {
		t.Fatalf("source = %q", c.Source)
	}
	if !strings.Contains(joined(c), "pin gofumpt") || strings.Contains(joined(c), "W2 reformat") {
		t.Fatalf("block wrong:\n%s", joined(c))
	}
}

func TestGateAndCommitByWaveWhenIDsDoNotAppear(t *testing.T) {
	text := "## Gate wave 1\n\nrun make check\n\n## Commit 1\n\nstage explicit paths\n\n## Gate wave 2\n\nother\n"
	g := Extract(text, Target{ID: "GATE1", Kind: "impl.gate", Wave: "1"})
	if !g.Found || !strings.Contains(joined(g), "run make check") || strings.Contains(joined(g), "other") {
		t.Fatalf("gate = %+v", g)
	}
	c := Extract(text, Target{ID: "COMMIT1", Kind: "impl.commit", Wave: "1"})
	if !c.Found || !strings.Contains(joined(c), "explicit paths") {
		t.Fatalf("commit = %+v", c)
	}
}

func TestFallbackListsMentionsWithLineNumbers(t *testing.T) {
	c := Extract("intro\nthe node zeta runs after alpha\nnothing\n  zeta again\n", Target{ID: "zeta"})
	if !c.Found || c.Source != "mentions" || len(c.Lines) != 2 || !strings.HasPrefix(c.Lines[0], "2: ") {
		t.Fatalf("contract = %+v", c)
	}
}

func TestNoContractWhenIDAbsent(t *testing.T) {
	if c := Extract("nothing relevant\n", Target{ID: "ghost"}); c.Found {
		t.Fatalf("contract = %+v", c)
	}
}

func TestHeadingInsideCodeFenceIgnored(t *testing.T) {
	text := "```\n## fake u_x\n```\n## real u_x\nbody\n"
	c := Extract(text, Target{ID: "u_x"})
	if !strings.Contains(c.Source, "line 4") {
		t.Fatalf("source = %q", c.Source)
	}
}

func TestContractCapped(t *testing.T) {
	text := "## u_big\n" + strings.Repeat("row\n", 900)
	c := Extract(text, Target{ID: "u_big"})
	if len(c.Lines) != maxContractLines+1 || !strings.HasPrefix(c.Lines[len(c.Lines)-1], "... ") {
		t.Fatalf("lines = %d last=%q", len(c.Lines), c.Lines[len(c.Lines)-1])
	}
}

func TestIDMatchRespectsBoundaries(t *testing.T) {
	c := Extract("## u_bun_extra\nbody\n", Target{ID: "u_bun"})
	if c.Found && c.Source != "mentions" {
		t.Fatalf("u_bun must not match u_bun_extra heading: %+v", c)
	}
}

func TestGateAndCommitBulletsInsideUnitBlocks(t *testing.T) {
	text := fixture(t, "contract_units.impl")
	cases := []struct {
		target Target
		want   string
	}{
		{Target{ID: "GATE1", Kind: "impl.gate", Wave: "1"}, "make fmt-check lists files"},
		{Target{ID: "COMMIT1", Kind: "impl.commit", Wave: "1"}, "build(fmt): use gofumpt"},
		{Target{ID: "GATE2", Kind: "impl.gate", Wave: "2"}, "make fmt-check empty"},
		{Target{ID: "COMMIT2", Kind: "impl.commit", Wave: "2"}, "style: gofumpt -extra across the tree"},
	}
	for _, c := range cases {
		got := Extract(text, c.target)
		if !got.Found || !strings.HasPrefix(got.Source, "bullet") || !strings.Contains(joined(got), c.want) {
			t.Fatalf("%s: source=%q\n%s", c.target.ID, got.Source, joined(got))
		}
	}
}

func TestWavePrefixedStateIDMatchesUnprefixedImplID(t *testing.T) {
	text := "## AGENT SUBGRAPH U_RBAC_FOUNDATION\n\nbody line\n\n## AGENT SUBGRAPH U_POOL\n\nother\n"
	c := Extract(text, Target{ID: "W1_U_RBAC_FOUNDATION"})
	if !c.Found || !strings.Contains(joined(c), "body line") || strings.Contains(joined(c), "other") {
		t.Fatalf("contract = %+v", c)
	}
}

func TestExactIDWinsOverStrippedPrefix(t *testing.T) {
	text := "## W1_U_X\n\nexact\n\n## U_X\n\nstripped\n"
	c := Extract(text, Target{ID: "W1_U_X"})
	if !strings.Contains(joined(c), "exact") {
		t.Fatalf("contract = %+v", c)
	}
}

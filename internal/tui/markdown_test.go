package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/widnyana/meta7-tui/internal/discover"
)

const sampleImpl = "# Identity\n\nCURRENT_NAME : foras\nPROJECT_REPO : /x\n\n## Work Units\n\n- first `unit`\n- second unit\n\n```\ncode block line\n```\n"

func plain(lines []string) string { return ansi.Strip(strings.Join(lines, "\n")) }

func TestMarkdownRendersHeadingsListsAndInlineCode(t *testing.T) {
	lines, err := renderMarkdown(sampleImpl, 60)
	if err != nil {
		t.Fatal(err)
	}
	out := plain(lines)
	if strings.Contains(out, "# Identity") || !strings.Contains(out, "Identity") {
		t.Fatalf("h1 marker not rendered:\n%s", out)
	}
	if strings.Contains(out, "`unit`") || !strings.Contains(out, "unit") {
		t.Fatalf("inline code backticks left in:\n%s", out)
	}
	if !strings.Contains(out, "•") && !strings.Contains(out, "* ") && !strings.Contains(out, "- ") {
		t.Fatalf("list bullets missing:\n%s", out)
	}
	if !strings.Contains(out, "code block line") {
		t.Fatalf("fenced block lost:\n%s", out)
	}
}

func TestMarkdownKeepsPlainLinesSeparate(t *testing.T) {
	lines, err := renderMarkdown(sampleImpl, 60)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(plain(lines), "\n") {
		if strings.Contains(l, "CURRENT_NAME") && strings.Contains(l, "PROJECT_REPO") {
			t.Fatalf("plain lines were joined into one paragraph: %q", l)
		}
	}
}

func TestMarkdownWrapsToWidth(t *testing.T) {
	long := strings.Repeat("word ", 60)
	lines, err := renderMarkdown(long, 40)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) < 4 {
		t.Fatalf("expected wrapping, got %d lines", len(lines))
	}
	for _, l := range lines {
		if w := ansi.StringWidth(l); w > 40 {
			t.Fatalf("line %d wide: %q", w, l)
		}
	}
}

func TestImplTabRendersMarkdownAndCachesPerWidth(t *testing.T) {
	entries := []discover.Entry{{Stem: "x", Bucket: discover.BucketActive, Impl: "/i"}}
	m := newModel(discover.Root{}, entries, fakeRead(map[string]string{"/i": sampleImpl}), nil)
	m = sized(m, 100, 30)
	m = press(m, runes("2"))
	out := ansi.Strip(m.View())
	if strings.Contains(out, "# Identity") || !strings.Contains(out, "Identity") {
		t.Fatalf("impl tab not rendered as markdown:\n%s", out)
	}
	if len(m.markdown) != 1 {
		t.Fatalf("cache entries = %d", len(m.markdown))
	}
	m = sized(m, 70, 30)
	_ = m.View()
	if len(m.markdown) != 2 {
		t.Fatalf("resize must render once more for the new width, cache = %d", len(m.markdown))
	}
}

func TestImplTabWithoutImplFileShowsNotice(t *testing.T) {
	entries := []discover.Entry{{Stem: "x", Bucket: discover.BucketActive, State: "/s"}}
	m := newModel(discover.Root{}, entries, fakeRead(map[string]string{"/s": sampleState}), nil)
	m = press(sized(m, 100, 30), runes("2"))
	if !strings.Contains(m.View(), "no impl file for this state graph") {
		t.Fatalf("view:\n%s", m.View())
	}
}

func TestMarkdownOtherTabsStayRaw(t *testing.T) {
	entries := []discover.Entry{{Stem: "x", Bucket: discover.BucketActive, Impl: "/i", State: "/s"}}
	m := newModel(discover.Root{}, entries, fakeRead(map[string]string{"/i": sampleImpl, "/s": "A = x.y(status=\"done\")\n# raw hash line\n"}), nil)
	m = press(sized(m, 100, 30), runes("4"))
	if !strings.Contains(ansi.Strip(m.View()), "# raw hash line") {
		t.Fatalf("raw tab must show the file as written:\n%s", m.View())
	}
}

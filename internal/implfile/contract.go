package implfile

import (
	"fmt"
	"regexp"
	"strings"
)

const maxContractLines = 400

type Target struct {
	ID   string
	Kind string
	Wave string
}

type Contract struct {
	Found  bool
	Source string
	Lines  []string
}

var (
	headingLine = regexp.MustCompile(`^(#{1,6})\s+(.*\S)\s*$`)
	fenceLine   = regexp.MustCompile("^\\s*(```|~~~)")
)

func Extract(text string, t Target) Contract {
	lines := strings.Split(strings.ReplaceAll(text, "\r", ""), "\n")
	for _, candidate := range idCandidates(t) {
		if c, ok := firstStrategy(lines, candidate); ok {
			return c
		}
	}
	for _, candidate := range idCandidates(t) {
		if c := mentions(lines, candidate); c.Found {
			return c
		}
	}
	return Contract{}
}

var wavePrefix = regexp.MustCompile(`^[Ww]\d+_(.+)$`)

func idCandidates(t Target) []Target {
	out := []Target{t}
	if m := wavePrefix.FindStringSubmatch(t.ID); m != nil {
		stripped := t
		stripped.ID = m[1]
		out = append(out, stripped)
	}
	return out
}

func firstStrategy(lines []string, t Target) (Contract, bool) {
	strategies := []func([]string, Target) (Contract, bool){
		headingBlock, envelopeBlock, unitBlock, gateOrCommitBlock, bulletBlock,
	}
	for _, strategy := range strategies {
		if c, ok := strategy(lines, t); ok {
			return c, true
		}
	}
	return Contract{}, false
}

func idPattern(id string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(^|[^A-Za-z0-9_])` + regexp.QuoteMeta(id) + `($|[^A-Za-z0-9_])`)
}

func headingBlock(lines []string, t Target) (Contract, bool) {
	re := idPattern(t.ID)
	inFence := false
	for i, line := range lines {
		if fenceLine.MatchString(line) {
			inFence = !inFence
			continue
		}
		m := headingLine.FindStringSubmatch(line)
		if inFence || m == nil || !re.MatchString(m[2]) {
			continue
		}
		end := headingEnd(lines, i, len(m[1]))
		return block(fmt.Sprintf("heading, line %d: %s", i+1, m[2]), lines[i:end]), true
	}
	return Contract{}, false
}

func headingEnd(lines []string, start, level int) int {
	inFence := false
	for j := start + 1; j < len(lines); j++ {
		if fenceLine.MatchString(lines[j]) {
			inFence = !inFence
			continue
		}
		if m := headingLine.FindStringSubmatch(lines[j]); !inFence && m != nil && len(m[1]) <= level {
			return j
		}
	}
	return len(lines)
}

func isBorder(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "═══")
}

func envelopeTitles(lines []string) []int {
	var titles []int
	for i := 1; i+1 < len(lines); i++ {
		if isBorder(lines[i-1]) && isBorder(lines[i+1]) && !isBorder(lines[i]) && strings.TrimSpace(lines[i]) != "" {
			titles = append(titles, i)
		}
	}
	return titles
}

func envelopeBlock(lines []string, t Target) (Contract, bool) {
	re := idPattern(t.ID)
	return envelopeMatching(lines, func(title string) bool { return re.MatchString(title) })
}

func envelopeMatching(lines []string, match func(title string) bool) (Contract, bool) {
	titles := envelopeTitles(lines)
	for k, title := range titles {
		if !match(lines[title]) {
			continue
		}
		end := len(lines)
		if k+1 < len(titles) {
			end = titles[k+1] - 1
		}
		return block(fmt.Sprintf("envelope, line %d: %s", title+1, strings.TrimSpace(lines[title])), lines[title-1:end]), true
	}
	return Contract{}, false
}

func unitBlock(lines []string, t Target) (Contract, bool) {
	re := regexp.MustCompile(`(?i)^` + regexp.QuoteMeta(t.ID) + `(\s|\(|:|$)`)
	for i, line := range lines {
		if !re.MatchString(line) {
			continue
		}
		end := i + 1
		for end < len(lines) && (strings.TrimSpace(lines[end]) == "" || startsIndented(lines[end])) {
			end++
		}
		return block(fmt.Sprintf("unit block, line %d: %s", i+1, strings.TrimSpace(line)), lines[i:end]), true
	}
	return Contract{}, false
}

func startsIndented(line string) bool {
	return strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
}

func gateOrCommitBlock(lines []string, t Target) (Contract, bool) {
	kind := strings.ToLower(t.Kind + " " + t.ID)
	var word string
	switch {
	case strings.Contains(kind, "gate"):
		word = "gate"
	case strings.Contains(kind, "commit"):
		word = "commit"
	default:
		return Contract{}, false
	}
	wave := regexp.QuoteMeta(strings.TrimLeft(strings.ToLower(t.Wave), "w"))
	if wave == "" {
		return Contract{}, false
	}
	re := regexp.MustCompile(`(?i)\b` + word + `[ _]*(wave[ _]*)?` + wave + `\b`)
	if c, ok := envelopeMatching(lines, re.MatchString); ok {
		return c, true
	}
	for i, line := range lines {
		if m := headingLine.FindStringSubmatch(line); m != nil && re.MatchString(m[2]) {
			end := headingEnd(lines, i, len(m[1]))
			return block(fmt.Sprintf("heading, line %d: %s", i+1, m[2]), lines[i:end]), true
		}
	}
	return Contract{}, false
}

func mentions(lines []string, t Target) Contract {
	re := idPattern(t.ID)
	var out []string
	for i, line := range lines {
		if re.MatchString(line) {
			out = append(out, fmt.Sprintf("%d: %s", i+1, strings.TrimRight(line, " ")))
		}
	}
	if len(out) == 0 {
		return Contract{}
	}
	return block("mentions", out)
}

func block(source string, lines []string) Contract {
	out := append([]string{}, lines...)
	for len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
		out = out[:len(out)-1]
	}
	if len(out) > maxContractLines {
		out = append(out[:maxContractLines], fmt.Sprintf("... %d more lines", len(lines)-maxContractLines))
	}
	return Contract{Found: true, Source: source, Lines: out}
}

func gateOrCommitWord(t Target) string {
	kind := strings.ToLower(t.Kind + " " + t.ID)
	switch {
	case strings.Contains(kind, "gate"):
		return "gate"
	case strings.Contains(kind, "commit"):
		return "commit"
	}
	return ""
}

func bulletBlock(lines []string, t Target) (Contract, bool) {
	word := gateOrCommitWord(t)
	wave := strings.TrimLeft(strings.ToLower(t.Wave), "w")
	if word == "" || wave == "" {
		return Contract{}, false
	}
	if word == "commit" {
		re := regexp.MustCompile(`(?i)^\s*[-*]\s*commit[ _]*(wave[ _]*)?` + regexp.QuoteMeta(wave) + `\b`)
		return firstBullet(lines, re)
	}
	unit, ok := unitBlock(lines, Target{ID: "W" + wave})
	if !ok {
		return Contract{}, false
	}
	return firstBullet(unit.Lines, regexp.MustCompile(`(?i)^\s*[-*]\s*gate\b`))
}

func firstBullet(lines []string, re *regexp.Regexp) (Contract, bool) {
	for i, line := range lines {
		if !re.MatchString(line) {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		end := i + 1
		for end < len(lines) && strings.TrimSpace(lines[end]) != "" && len(lines[end])-len(strings.TrimLeft(lines[end], " \t")) > indent {
			end++
		}
		return block(fmt.Sprintf("bullet, line %d: %s", i+1, strings.TrimSpace(line)), lines[i:end]), true
	}
	return Contract{}, false
}

package implfile

import (
	"regexp"
	"strings"
)

var (
	unitLine  = regexp.MustCompile("^\\s*[-*]\\s*`?([A-Za-z0-9_.-]+)`?\\s*:")
	dependsOn = regexp.MustCompile(`(?i)depends on ([^)]*)`)
	nameSplit = regexp.MustCompile(`(?i)\s*,\s*|\s+and\s+`)
)

func DependsOn(text string, ids []string) map[string][]string {
	byLower := make(map[string]string, len(ids))
	for _, id := range ids {
		byLower[strings.ToLower(id)] = id
	}
	deps := map[string][]string{}
	var defined []string
	for _, line := range strings.Split(text, "\n") {
		m := unitLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		id, known := byLower[strings.ToLower(m[1])]
		if !known {
			continue
		}
		found := namedDeps(line, byLower, id, defined)
		if len(found) == 0 && strings.Contains(strings.ToLower(id), "gate") {
			found = append(found, defined...)
		}
		if len(found) > 0 {
			deps[id] = found
		}
		defined = append(defined, id)
	}
	return deps
}

func namedDeps(line string, byLower map[string]string, self string, defined []string) []string {
	m := dependsOn.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	var out []string
	for _, name := range nameSplit.Split(strings.TrimSpace(m[1]), -1) {
		name = strings.ToLower(strings.Trim(name, "` ."))
		if name == "all" {
			return append([]string(nil), defined...)
		}
		if id, ok := byLower[name]; ok && id != self {
			out = append(out, id)
		}
	}
	return out
}

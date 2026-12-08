package implfile

import (
	"regexp"
	"strings"
)

type Field struct {
	Key   string
	Value string
}

type Summary struct {
	Fields []Field
}

var (
	fieldLine = regexp.MustCompile(`^([A-Z][A-Z0-9_]*)\s*:\s*(\S.*)$`)
	wanted    = map[string]bool{
		"CURRENT_NAME": true,
		"IMPL_TYPE":    true,
		"MODE":         true,
		"TOOLCHAIN":    true,
		"SOURCE":       true,
	}
)

const scanLimit = 80

func Summarize(text string) Summary {
	var s Summary
	seen := map[string]bool{}
	for i, line := range strings.Split(text, "\n") {
		if i >= scanLimit {
			break
		}
		m := fieldLine.FindStringSubmatch(strings.TrimRight(line, "\r"))
		if m == nil || !wanted[m[1]] || seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		s.Fields = append(s.Fields, Field{Key: m[1], Value: strings.Trim(m[2], `"`)})
	}
	return s
}

func (s Summary) Get(key string) string {
	for _, f := range s.Fields {
		if f.Key == key {
			return f.Value
		}
	}
	return ""
}

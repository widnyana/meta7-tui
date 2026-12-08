package tui

type layoutMode int

const (
	modeTooSmall layoutMode = iota
	modeStacked
	modeSplit
)

const (
	minWidth         = 10
	minHeight        = 4
	splitMinWidth    = 80
	compactMaxWidth  = 40
	compactMaxHeight = 12
	shortTabWidth    = 40
	shortHintWidth   = 72
	separatorWidth   = 3
)

type shape struct {
	mode    layoutMode
	compact bool
}

func pickShape(w, h int) shape {
	if w < minWidth || h < minHeight {
		return shape{mode: modeTooSmall}
	}
	s := shape{mode: modeStacked, compact: w < compactMaxWidth || h < compactMaxHeight}
	if w >= splitMinWidth {
		s.mode = modeSplit
	}
	return s
}

func (s shape) chromeRows() int {
	if s.compact {
		return 1
	}
	return 2
}

func (m model) headerHeight(width int) int {
	if m.shape().compact {
		return 1
	}
	d, ok := (&m).current()
	if !ok {
		return 1
	}
	return len(m.detailHeader(d, width))
}

func (m model) shape() shape { return pickShape(m.w, m.h) }

func (m model) listWidth() int {
	if m.shape().mode != modeSplit {
		return m.w
	}
	return min(max(m.w/3, listWidthMin), listWidthMax)
}

func (m model) viewport() (width, height int) {
	sh := m.shape()
	width = m.w
	if sh.mode == modeSplit {
		width = m.w - m.listWidth() - separatorWidth
	}
	width = max(width, 1)
	return width, max(m.h-sh.chromeRows()-m.headerHeight(width), 1)
}

func tooSmallRows(w, h int) []string {
	rows := make([]string, max(h, 1))
	for _, text := range []string{"terminal too small", "too small", "small"} {
		if len(text) <= w {
			rows[0] = text
			break
		}
	}
	return rows
}

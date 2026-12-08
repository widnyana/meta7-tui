package render

import (
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/widnyana/meta7-tui/internal/layout"
	"github.com/widnyana/meta7-tui/internal/stategraph"
)

const (
	dirUp uint8 = 1 << iota
	dirDown
	dirLeft
	dirRight
)

const (
	boxHeight   = 4
	boxGap      = 3
	maxIDLength = 30
)

type Options struct {
	Color     bool
	ASCIIOnly bool
	Selected  string
}

type Box struct {
	ID   string
	X, Y int
	W, H int
	Rank int
}

type Diagram struct {
	Lines []string
	Width int
	Back  []string
	Boxes []Box
}

type class int

const (
	classNone class = iota
	classEdge
	classPending
	classRunning
	classDone
	classFailed
	classEvolved
	classSkipped
	classUnknown
	classSelected
	classWave
)

type cell struct {
	r     rune
	mask  uint8
	class class
}

type canvas struct {
	w, h  int
	cells [][]cell
}

func newCanvas(w, h int) *canvas {
	c := &canvas{w: w, h: h, cells: make([][]cell, h)}
	for y := range c.cells {
		c.cells[y] = make([]cell, w)
	}
	return c
}

func (c *canvas) link(x, y int, dirs uint8) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return
	}
	c.cells[y][x].mask |= dirs
	if c.cells[y][x].class == classNone {
		c.cells[y][x].class = classEdge
	}
}

func (c *canvas) vertical(x, y1, y2 int) {
	for y := y1; y <= y2; y++ {
		var d uint8
		if y > y1 {
			d |= dirUp
		}
		if y < y2 {
			d |= dirDown
		}
		c.link(x, y, d)
	}
}

func (c *canvas) horizontal(y, x1, x2 int) {
	if x1 > x2 {
		x1, x2 = x2, x1
	}
	for x := x1; x <= x2; x++ {
		var d uint8
		if x > x1 {
			d |= dirLeft
		}
		if x < x2 {
			d |= dirRight
		}
		c.link(x, y, d)
	}
}

func (c *canvas) put(x, y int, r rune, cl class) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return
	}
	c.cells[y][x].r = r
	c.cells[y][x].class = cl
}

func (c *canvas) text(x, y int, s string, cl class) {
	for _, r := range s {
		c.put(x, y, r, cl)
		x++
	}
}

type placed struct {
	item   layout.Item
	x, w   int
	y      int
	lines  [2]string
	status class
}

func (p placed) center() int { return p.x + p.w/2 }

type scene struct {
	lay        layout.Layout
	rows       [][]placed
	byID       map[string]*placed
	linksFrom  map[int][]layout.Edge
	lanes      []map[layout.Edge]int
	laneCount  []int
	rankY      []int
	canvasSize [2]int
	waveLabels []string
}

func Draw(g stategraph.Graph, opt Options) Diagram {
	if len(g.Nodes) == 0 {
		return Diagram{}
	}
	lay := layerGraph(g)
	sc := buildScene(lay, g)
	cv := newCanvas(sc.canvasSize[0], sc.canvasSize[1])
	sc.drawEdges(cv)
	sc.drawNodes(cv, opt.Selected)
	sc.drawGutter(cv)

	d := Diagram{Width: sc.canvasSize[0], Lines: cv.render(opt), Boxes: sc.boxes()}
	for _, b := range lay.Back {
		d.Back = append(d.Back, "back-edge: "+b.From+" -> "+b.To)
	}
	return d
}

func layerGraph(g stategraph.Graph) layout.Layout {
	ids := make([]string, len(g.Nodes))
	for i, n := range g.Nodes {
		ids[i] = n.ID
	}
	edges := make([]layout.Edge, len(g.Edges))
	for i, e := range g.Edges {
		edges[i] = layout.Edge{From: e.From, To: e.To}
	}
	return layout.Layer(ids, edges)
}

func buildScene(lay layout.Layout, g stategraph.Graph) *scene {
	nodes := map[string]stategraph.Node{}
	for _, n := range g.Nodes {
		nodes[n.ID] = n
	}
	labels := rankWaveLabels(lay, nodes)
	rows, width := place(lay, nodes, gutterWidth(labels))
	sc := &scene{lay: lay, rows: rows, waveLabels: labels, byID: map[string]*placed{}, linksFrom: map[int][]layout.Edge{}}
	for r := range rows {
		for i := range rows[r] {
			sc.byID[rows[r][i].item.ID] = &rows[r][i]
		}
	}
	for r := range rows {
		for _, p := range rows[r] {
			for _, l := range lay.Links {
				if l.From == p.item.ID {
					sc.linksFrom[r] = append(sc.linksFrom[r], l)
				}
			}
		}
	}
	sc.lanes = make([]map[layout.Edge]int, len(rows))
	sc.laneCount = make([]int, len(rows))
	for r := 0; r+1 < len(rows); r++ {
		sc.lanes[r], sc.laneCount[r] = assignLanes(sc.linksFrom[r], sc.byID)
	}
	sc.rankY = make([]int, len(rows))
	y := 0
	for r := range rows {
		sc.rankY[r] = y
		for i := range rows[r] {
			rows[r][i].y = y
		}
		y += boxHeight
		if r+1 < len(rows) {
			y += sc.laneCount[r] + 2
		}
	}
	sc.canvasSize = [2]int{width, y}
	return sc
}

func (sc *scene) drawEdges(cv *canvas) {
	for r := 0; r+1 < len(sc.rows); r++ {
		gapTop := sc.rankY[r] + boxHeight
		arrowRow := gapTop + sc.laneCount[r] + 1
		for _, l := range sc.linksFrom[r] {
			from, to := sc.byID[l.From], sc.byID[l.To]
			px, cx := from.center(), to.center()
			if px == cx {
				cv.vertical(px, gapTop, arrowRow)
			} else {
				hy := gapTop + 1 + sc.lanes[r][l]
				cv.vertical(px, gapTop, hy)
				cv.horizontal(hy, px, cx)
				cv.vertical(cx, hy, arrowRow)
			}
			cv.link(px, gapTop, dirUp)
			if to.item.Dummy {
				cv.link(cx, arrowRow, dirDown)
			} else {
				cv.put(cx, arrowRow, '▼', classEdge)
			}
		}
	}
}

func (sc *scene) boxes() []Box {
	var out []Box
	for r, row := range sc.rows {
		for _, p := range row {
			if !p.item.Dummy {
				out = append(out, Box{ID: p.item.ID, X: p.x, Y: p.y, W: p.w, H: boxHeight, Rank: r})
			}
		}
	}
	return out
}

func (sc *scene) drawNodes(cv *canvas, selected string) {
	exits := map[string]bool{}
	for _, l := range sc.lay.Links {
		exits[l.From] = true
	}
	for r := range sc.rows {
		for _, p := range sc.rows[r] {
			if p.item.Dummy {
				cv.vertical(p.center(), p.y, p.y+boxHeight-1)
				continue
			}
			drawBox(cv, p, exits[p.item.ID], p.item.ID == selected)
		}
	}
}

func place(lay layout.Layout, nodes map[string]stategraph.Node, gutter int) ([][]placed, int) {
	rows := make([][]placed, len(lay.Ranks))
	widest := 0
	rowWidths := make([]int, len(lay.Ranks))
	for r, items := range lay.Ranks {
		total := 0
		for _, it := range items {
			p := placed{item: it, w: 1}
			if !it.Dummy {
				p = describe(it, nodes[it.ID])
			}
			if len(rows[r]) > 0 {
				total += boxGap
			}
			total += p.w
			rows[r] = append(rows[r], p)
		}
		rowWidths[r] = total
		if total > widest {
			widest = total
		}
	}
	canvasWidth := widest + 2 + gutter
	for r := range rows {
		x := 1 + gutter + (widest-rowWidths[r])/2
		for i := range rows[r] {
			rows[r][i].x = x
			x += rows[r][i].w + boxGap
		}
	}
	return rows, canvasWidth
}

func describe(it layout.Item, n stategraph.Node) placed {
	id := truncate(it.ID, maxIDLength)
	status := n.RawStat
	if status == "" {
		status = "?"
	}
	detail := status
	if n.Wave != "" {
		detail += " " + waveText(n.Wave)
	}
	if n.SHA != "" {
		detail += " @" + truncate(n.SHA, 7)
	}
	inner := utf8.RuneCountInString(id)
	if l := utf8.RuneCountInString(detail); l > inner {
		inner = l
	}
	return placed{item: it, w: oddWidth(inner + 4), lines: [2]string{id, detail}, status: statusClass(n.Status)}
}

func truncate(s string, limit int) string {
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	runes := []rune(s)
	return string(runes[:limit-2]) + ".."
}

type frame struct{ horizontal, vertical, topLeft, topRight, bottomLeft, bottomRight rune }

var (
	singleFrame = frame{'─', '│', '┌', '┐', '└', '┘'}
	doubleFrame = frame{'═', '║', '╔', '╗', '╚', '╝'}
)

func drawBox(cv *canvas, p placed, hasExit, selected bool) {
	f, cl := singleFrame, p.status
	if selected {
		f, cl = doubleFrame, classSelected
	}
	top, bottom := p.y, p.y+boxHeight-1
	for x := p.x + 1; x < p.x+p.w-1; x++ {
		cv.put(x, top, f.horizontal, cl)
		cv.put(x, bottom, f.horizontal, cl)
	}
	cv.put(p.x, top, f.topLeft, cl)
	cv.put(p.x+p.w-1, top, f.topRight, cl)
	cv.put(p.x, bottom, f.bottomLeft, cl)
	cv.put(p.x+p.w-1, bottom, f.bottomRight, cl)
	for row := 1; row <= 2; row++ {
		cv.put(p.x, p.y+row, f.vertical, cl)
		cv.put(p.x+p.w-1, p.y+row, f.vertical, cl)
		for x := p.x + 1; x < p.x+p.w-1; x++ {
			cv.put(x, p.y+row, ' ', cl)
		}
		cv.text(p.x+2, p.y+row, p.lines[row-1], cl)
	}
	if hasExit {
		cv.put(p.center(), bottom, '┬', cl)
	}
}

func assignLanes(links []layout.Edge, byID map[string]*placed) (map[layout.Edge]int, int) {
	type span struct {
		edge   layout.Edge
		lo, hi int
	}
	var spans []span
	for _, l := range links {
		px, cx := byID[l.From].center(), byID[l.To].center()
		if px == cx {
			continue
		}
		lo, hi := px, cx
		if lo > hi {
			lo, hi = hi, lo
		}
		spans = append(spans, span{l, lo, hi})
	}
	sort.SliceStable(spans, func(i, j int) bool {
		if spans[i].lo != spans[j].lo {
			return spans[i].lo < spans[j].lo
		}
		return spans[i].hi < spans[j].hi
	})
	assigned := map[layout.Edge]int{}
	var laneEnd []int
	for _, s := range spans {
		lane := -1
		for i, end := range laneEnd {
			if end < s.lo {
				lane = i
				break
			}
		}
		if lane < 0 {
			laneEnd = append(laneEnd, s.hi)
			lane = len(laneEnd) - 1
		} else {
			laneEnd[lane] = s.hi
		}
		assigned[s.edge] = lane
	}
	return assigned, len(laneEnd)
}

func statusClass(s stategraph.Status) class {
	switch s {
	case stategraph.StatusPending:
		return classPending
	case stategraph.StatusRunning:
		return classRunning
	case stategraph.StatusDone:
		return classDone
	case stategraph.StatusFailed:
		return classFailed
	case stategraph.StatusEvolved:
		return classEvolved
	case stategraph.StatusSkipped:
		return classSkipped
	}
	return classUnknown
}

var maskGlyph = map[uint8]rune{
	dirUp:                                '│',
	dirDown:                              '│',
	dirUp | dirDown:                      '│',
	dirLeft:                              '─',
	dirRight:                             '─',
	dirLeft | dirRight:                   '─',
	dirDown | dirRight:                   '┌',
	dirDown | dirLeft:                    '┐',
	dirUp | dirRight:                     '└',
	dirUp | dirLeft:                      '┘',
	dirUp | dirDown | dirRight:           '├',
	dirUp | dirDown | dirLeft:            '┤',
	dirLeft | dirRight | dirDown:         '┬',
	dirLeft | dirRight | dirUp:           '┴',
	dirUp | dirDown | dirLeft | dirRight: '┼',
}

var asciiGlyph = map[rune]rune{
	'┌': '+', '┐': '+', '└': '+', '┘': '+',
	'├': '+', '┤': '+', '┬': '+', '┴': '+', '┼': '+',
	'─': '-', '│': '|', '▼': 'v',
	'═': '=', '║': '|', '╔': '+', '╗': '+', '╚': '+', '╝': '+',
}

var palette = map[class]lipgloss.Style{
	classEdge:     lipgloss.NewStyle().Foreground(lipgloss.Color("244")),
	classPending:  lipgloss.NewStyle().Foreground(lipgloss.Color("245")),
	classRunning:  lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true),
	classDone:     lipgloss.NewStyle().Foreground(lipgloss.Color("42")),
	classFailed:   lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true),
	classEvolved:  lipgloss.NewStyle().Foreground(lipgloss.Color("141")),
	classSkipped:  lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
	classUnknown:  lipgloss.NewStyle().Foreground(lipgloss.Color("250")),
	classSelected: lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Bold(true),
	classWave:     lipgloss.NewStyle().Foreground(lipgloss.Color("243")),
}

func (c *canvas) render(opt Options) []string {
	lines := make([]string, c.h)
	for y := 0; y < c.h; y++ {
		var out strings.Builder
		var run strings.Builder
		runClass := classNone
		flush := func() {
			if run.Len() == 0 {
				return
			}
			text := run.String()
			if style, ok := palette[runClass]; ok && opt.Color && strings.TrimSpace(text) != "" {
				out.WriteString(style.Render(text))
			} else {
				out.WriteString(text)
			}
			run.Reset()
		}
		for x := 0; x < c.w; x++ {
			cl := c.cells[y][x]
			r := cl.r
			if r == 0 {
				if cl.mask != 0 {
					r = maskGlyph[cl.mask]
				} else {
					r = ' '
				}
			}
			if opt.ASCIIOnly {
				if a, ok := asciiGlyph[r]; ok {
					r = a
				}
			}
			if cl.class != runClass {
				flush()
				runClass = cl.class
			}
			run.WriteRune(r)
		}
		flush()
		lines[y] = strings.TrimRight(out.String(), " ")
	}
	return lines
}

func oddWidth(w int) int {
	if w%2 == 0 {
		return w + 1
	}
	return w
}

func rankWaveLabels(lay layout.Layout, nodes map[string]stategraph.Node) []string {
	labels := make([]string, len(lay.Ranks))
	for r, items := range lay.Ranks {
		seen := map[string]bool{}
		var waves []string
		for _, it := range items {
			if it.Dummy {
				continue
			}
			w := stategraph.NormalizeWave(nodes[it.ID].Wave)
			if w != "" && !seen[w] {
				seen[w] = true
				waves = append(waves, w)
			}
		}
		labels[r] = waveRangeLabel(waves)
	}
	return labels
}

func waveRangeLabel(waves []string) string {
	if len(waves) == 0 {
		return ""
	}
	sort.SliceStable(waves, func(i, j int) bool { return stategraph.WaveLess(waves[i], waves[j]) })
	first := waveText(waves[0])
	if len(waves) == 1 {
		return first
	}
	return first + "-" + strings.TrimPrefix(waveText(waves[len(waves)-1]), "w")
}

func waveText(w string) string {
	if _, err := strconv.Atoi(w); err == nil {
		return "w" + w
	}
	return w
}

func gutterWidth(labels []string) int {
	widest := 0
	for _, l := range labels {
		widest = max(widest, utf8.RuneCountInString(l))
	}
	if widest == 0 {
		return 0
	}
	return widest + 1
}

func (sc *scene) drawGutter(cv *canvas) {
	for r, label := range sc.waveLabels {
		if label != "" {
			cv.text(0, sc.rankY[r]+1, label, classWave)
		}
	}
}

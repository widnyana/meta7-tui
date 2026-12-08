package tui

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/widnyana/meta7-tui/internal/discover"
)

const DefaultRefresh = 30 * time.Second

type Config struct {
	Refresh time.Duration
	Cwd     string
}

type tickMsg time.Time

type statter func(path string) (string, error)

func tick(every time.Duration) tea.Cmd {
	return tea.Tick(every, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func fileStamp(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d:%d", info.ModTime().UnixNano(), info.Size()), nil
}

func (m model) stampOf(e discover.Entry) string {
	var parts []string
	for _, path := range []string{e.Impl, e.State} {
		if path == "" {
			continue
		}
		stamp, err := m.stat(path)
		if err != nil {
			stamp = "gone"
		}
		parts = append(parts, stamp)
	}
	return strings.Join(parts, "|")
}

func (m *model) refresh(force bool) {
	if m.reload == nil {
		return
	}
	entries, err := m.reload()
	if err != nil {
		m.message = "refresh failed: " + err.Error()
		return
	}
	key, hadKey := m.selectedKey()
	xoff, yoff := m.xoff, m.yoff
	dmode, selNode := m.dmode, m.selNode
	m.entries = entries
	m.invalidate(force)
	m.applyFilter()
	if hadKey && m.selectKey(key) {
		m.xoff, m.yoff = xoff, yoff
		m.dmode, m.selNode = dmode, selNode
	}
	m.lastRefresh = m.now()
	m.message = ""
	if force {
		m.message = "reloaded"
	}
	m.clamp()
}

func (m model) selectedKey() (string, bool) {
	e, ok := m.selected()
	if !ok {
		return "", false
	}
	return entryKey(e), true
}

func entryKey(e discover.Entry) string { return string(e.Bucket) + "/" + e.Stem }

func (m *model) selectKey(key string) bool {
	for i, idx := range m.visible {
		if entryKey(m.entries[idx]) == key {
			m.cursor = i
			return true
		}
	}
	return false
}

func (m *model) invalidate(force bool) {
	for key, d := range m.cache {
		if !force && m.stampOf(d.entry) == d.stamp {
			continue
		}
		delete(m.cache, key)
		for mdKey := range m.markdown {
			if strings.HasPrefix(mdKey, key+"@") {
				delete(m.markdown, mdKey)
			}
		}
	}
}

func (m model) refreshLabel() string {
	switch {
	case m.cfg.Refresh <= 0:
		return "↻ off"
	case m.paused:
		return "↻ paused"
	case m.lastRefresh.IsZero() || m.w < shortHintWidth:
		return "↻ " + m.cfg.Refresh.String()
	}
	return "↻ " + m.cfg.Refresh.String() + " · " + m.lastRefresh.Format("15:04:05")
}

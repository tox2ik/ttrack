package tui

import (
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"genja.org/ttrack/ttio"
)

const (
	emptyText  = "no stamps yet - press enter to stamp in"
	helpText   = "enter stamp  a at time  l note  d del  w write  s swap  v view  c status  q quit"
	statusRows = 3
)

var (
	styleCursor = lipgloss.NewStyle().Reverse(true)
	styleMarked = lipgloss.NewStyle().Strikethrough(true).Faint(true)
	styleDim    = lipgloss.NewStyle().Faint(true)
	styleError  = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
)

func (m *Model) statusLines() []string {
	if !m.showStatus {
		return nil
	}
	n := len(m.status)
	if n > statusRows {
		n = statusRows
	}
	return m.status[len(m.status)-n:]
}

// listHeight is the number of rows that fit, 0 when the size is unknown.
func (m *Model) listHeight() int {
	if m.height <= 0 {
		return 0
	}
	h := m.height - 2 - len(presentations[m.pres].footer(m)) - len(m.statusLines())
	if m.mode != modeList {
		h--
	}
	if h < 1 {
		h = 1
	}
	return h
}

func (m *Model) fit(s string) string {
	if m.width <= 0 {
		return s
	}
	return ansi.Truncate(s, m.width, "~")
}

func (m *Model) View() string {
	var b strings.Builder
	line := func(s string) { b.WriteString(s); b.WriteString("\n") }

	p := presentations[m.pres]
	month := strings.TrimSuffix(filepath.Base(ttio.LogPath(m.args)), ".log")
	line(m.fit(styleDim.Render("tt " + month + " - " + p.name())))

	rs := p.rows(m)
	if len(rs) == 0 {
		line(m.fit(emptyText))
	}
	end := len(rs)
	if h := m.listHeight(); h > 0 && m.offset+h < end {
		end = m.offset + h
	}
	for i := m.offset; i < end; i++ {
		line(m.renderRow(rs[i], i == m.cursor))
	}
	for _, f := range p.footer(m) {
		line(m.fit(f))
	}
	if m.mode != modeList {
		line(m.fit(m.input.View()))
	}
	for _, s := range m.statusLines() {
		s = m.fit(s)
		if strings.HasPrefix(s, "error: ") {
			s = styleError.Render(s)
		}
		line(s)
	}
	b.WriteString(m.fit(styleDim.Render(helpText)))
	return b.String()
}

// renderRow is "> " for the cursor, "x " for marked rows, then the text and
// the note, cut to the width.
func (m *Model) renderRow(r row, cursor bool) string {
	marked := len(r.recs) > 0
	for _, rec := range r.recs {
		marked = marked && m.marked[rec]
	}
	prefix := "  "
	switch {
	case cursor && marked:
		prefix = ">x"
	case cursor:
		prefix = "> "
	case marked:
		prefix = " x"
	}
	s := prefix + " " + r.text
	if r.note != "" {
		s += "  " + r.note
	}
	s = m.fit(s)
	if marked {
		s = styleMarked.Render(s)
	}
	if cursor {
		s = styleCursor.Render(s)
	}
	return s
}

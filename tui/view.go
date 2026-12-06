package tui

import (
	"path/filepath"
	"strings"

	"genja.org/ttrack/ttio"
)

const (
	emptyText  = "no stamps yet - press enter to stamp in"
	helpText   = "enter stamp  a at time  l note  d del  w write  s swap  v view  c status  q quit"
	statusRows = 3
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

// fit cuts plain text to the window width.
func (m *Model) fit(s string) string { return cut(s, m.width) }

// View draws the whole screen as lines separated by "\n".
func (m *Model) View() string {
	var b strings.Builder
	line := func(s string) { b.WriteString(s); b.WriteString("\n") }

	p := presentations[m.pres]
	month := strings.TrimSuffix(filepath.Base(ttio.LogPath(m.args)), ".log")
	line(sty(faint, m.fit("tt "+month+" - "+p.name())))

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
		line(m.input.view(m.width))
	}
	for _, s := range m.statusLines() {
		s = m.fit(s)
		if strings.HasPrefix(s, "error: ") {
			s = sty(red, s)
		}
		line(s)
	}
	b.WriteString(sty(faint, m.fit(helpText)))
	return b.String()
}

// renderRow is "> " for the cursor, "x " for marked rows, then the text and
// the note (projects and tags coloured), cut to the width.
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
	head := prefix + " " + r.text
	plain := head
	if r.note != "" {
		plain += "  " + r.note
	}
	plain = m.fit(plain)
	s := plain
	if len(plain) > len(head) {
		s = plain[:len(head)] + colorTags(plain[len(head):])
	}
	if marked {
		s = sty(strike, sty(faint, s))
	}
	if cursor {
		s = sty(reverse, s)
	}
	return s
}

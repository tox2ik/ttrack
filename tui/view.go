package tui

import (
	"path/filepath"
	"strings"

	"github.com/tox2ik/ttrack/ttio"
)

const (
	emptyText  = "no stamps yet - press o to stamp in"
	helpText   = "hjkl cell  ^A/^X +-  enter type  e note  o stamp  / find  q quit  ? help"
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
	if m.bottomInput() {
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
	month := filepath.Base(ttio.RecordsPath(m.args))
	line(sty(faint, m.fit("tt "+month+" - "+p.name())))

	if m.help {
		for i, l := range helpLines {
			if m.height <= 0 || i < m.height-2 {
				line(m.fit(l))
			}
		}
		b.WriteString(sty(faint, m.fit(helpHint)))
		return b.String()
	}

	rs := m.rows()
	if len(rs) == 0 {
		text := emptyText
		if m.mode == modeSearch {
			text = "no match"
		}
		line(m.fit(text))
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
	if m.bottomInput() {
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

// bottomInput says whether the input has a line of its own; notes and cells
// are typed in their row.
func (m *Model) bottomInput() bool {
	return m.mode == modeAt || m.mode == modeSearch || m.mode == modeCommand
}

// renderRow is "> " for the cursor, "x " for marked and " *" for changed
// rows, then the text and the note (projects and tags coloured), cut to the
// width. In the sessions view the cursor highlights one cell.
func (m *Model) renderRow(r row, cursor bool) string {
	marked := len(r.recs) > 0
	changed := false
	for _, rec := range r.recs {
		marked = marked && m.marked[rec]
		changed = changed || m.isEdited(rec)
	}
	flag := " "
	switch {
	case marked:
		flag = "x"
	case changed:
		flag = "*"
	}
	prefix := " " + flag
	if cursor {
		prefix = ">" + flag
	}
	head := prefix + " " + r.text
	cells := false
	if _, ok := presentations[m.pres].(presSessions); ok {
		cells = true
	}
	editing := cursor && (m.mode == modeNote || m.mode == modeCell)

	if editing && m.mode == modeNote {
		room := 0
		if m.width > 0 {
			room = max(10, m.width-len(head)-2)
		}
		return m.fit(head) + "  " + m.input.view(room)
	}

	plain := head
	if r.note != "" {
		plain += "  " + r.note
	}
	plain = m.fit(plain)
	s := plain
	if len(plain) > len(head) {
		s = plain[:len(head)] + colorTags(plain[len(head):])
	}
	if cursor && cells {
		span := cellSpan[m.col]
		if len(plain) >= span[1] {
			text := sty(reverse, plain[span[0]:span[1]])
			after := s[span[1]:]
			if editing {
				text = m.input.view(0)
				// the cursor behind the text takes a space, so nothing shifts
				if m.input.pos == len(m.input.text) {
					after = strings.TrimPrefix(after, " ")
				}
			}
			s = s[:span[0]] + text + after
		}
	}
	if marked {
		s = sty(strike, sty(faint, s))
	}
	if cursor && !cells {
		s = sty(reverse, s)
	}
	return s
}

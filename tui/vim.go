package tui

import (
	"strconv"
	"strings"

	"github.com/tox2ik/ttrack/model"
)

// Vim-like keys of the list: counts (5j, 3G), two-key commands (gg, dd, cc,
// ZZ, ZQ), search (/ n N) and the command line (:w :q :q! :wq :x :12).

const maxCount = 99999

func (m *Model) updateList(k Key) (quit bool) {
	key := k.Name

	if len(key) == 1 && key >= "0" && key <= "9" && m.pending == "" && (m.count > 0 || key != "0") {
		m.count = min(maxCount, m.count*10+int(key[0]-'0'))
		return false
	}
	if key == "esc" && (m.count > 0 || m.pending != "") { // drop the half-typed command
		m.count, m.pending = 0, ""
		return false
	}
	if m.pending == "" && (key == "g" || key == "d" || key == "c" || key == "Z") {
		m.pending = key
		return false
	}

	key, m.pending = m.pending+key, ""
	count := m.count
	m.count = 0
	n := max(1, count)
	page := max(1, m.listHeight()-1)
	half := max(1, m.listHeight()/2)

	switch key {
	case "q", "esc", "ZZ":
		return m.writeAndQuit()
	case "ctrl+c", "ZQ": // quit without writing the marked deletions
		return true
	case "j", "down":
		m.cursor += n
	case "k", "up":
		m.cursor -= n
	case "ctrl+d":
		m.cursor += n * half
	case "ctrl+u":
		m.cursor -= n * half
	case "ctrl+f", "pgdown":
		m.cursor += n * page
	case "ctrl+b", "pgup":
		m.cursor -= n * page
	case "gg", "home":
		m.cursor = n - 1
	case "G", "end":
		m.cursor = len(m.rows()) - 1
		if count > 0 {
			m.cursor = count - 1
		}
	case "h", "left", "shift+tab":
		m.col = max(colDate, m.col-n)
	case "l", "right", "tab":
		m.col = min(colOut, m.col+n)
	case "0", "^":
		m.col = colDate
	case "$":
		m.col = colOut
	case "enter":
		m.editCell()
	case "ctrl+a":
		m.step(n, false)
	case "ctrl+x":
		m.step(-n, false)
	case "ctrl+shift+a", "alt+a":
		m.step(n, true)
	case "ctrl+shift+x", "alt+x":
		m.step(-n, true)
	case "o":
		a := m.args
		a.Stamp = m.now()
		m.stamp(a)
	case "O":
		m.ask(modeAt, promptAt, "")
	case "e", "a", "A":
		if m.askNote(); m.mode == modeNote {
			m.appending = true
		}
	case "i", "I":
		if m.askNote(); m.mode == modeNote {
			m.input.pos = 0
		}
	case "cc", "S":
		if m.askNote(); m.mode == modeNote {
			m.input.SetValue("")
		}
	case "dd", "D", "delete":
		m.mark(n)
	case ".": // repeat the last delete or appended note text
		if m.repeat == nil {
			m.statusf("nothing to repeat")
			break
		}
		m.repeat(count)
	case "u":
		m.unmark()
	case "w":
		m.write()
	case "/":
		m.startSearch()
	case "n":
		m.find(1)
	case "N":
		m.find(-1)
	case ":":
		m.ask(modeCommand, ":", "")
	case "?":
		m.help = true
	case "s":
		m.swap()
	case "K", "alt+enter":
		m.details()
	case "v":
		m.pres = (m.pres + 1) % len(presentations)
	case "t":
		m.showStatus = !m.showStatus
	case "ctrl+l":
		m.clearScreen = true
	}
	m.clamp()
	return false
}

// mark marks the records of n rows from the cursor for deletion and moves past
// them. One u takes them all back and returns the cursor.
func (m *Model) mark(n int) {
	rs := m.rows()
	var batch []model.Record
	rows := 0
	for i := m.cursor; i >= 0 && i < len(rs) && i < m.cursor+n; i++ {
		if len(rs[i].recs) > 0 {
			rows++
		}
		for _, rec := range rs[i].recs {
			if !m.marked[rec] {
				m.marked[rec] = true
				batch = append(batch, rec)
			}
		}
	}
	if rows == 0 {
		m.statusf("nothing to delete here (sessions and records views)")
		return
	}
	m.repeat = func(count int) {
		if count == 0 {
			count = n
		}
		m.mark(count)
	}
	at := m.cursor
	if len(batch) > 0 {
		m.undo = append(m.undo, func() {
			for _, rec := range batch {
				delete(m.marked, rec)
			}
			m.cursor = at
		})
	}
	m.cursor += n // like Vim, where the next line moves up
}

// unmark is u: take back the last dd or cell change that is not written.
func (m *Model) unmark() {
	if len(m.undo) == 0 {
		m.statusf("nothing to undo")
		return
	}
	m.undo[len(m.undo)-1]()
	m.undo = m.undo[:len(m.undo)-1]
}

// find moves to the next (dir 1) or previous (dir -1) row that holds the
// searched text, ignoring case and wrapping around.
func (m *Model) find(dir int) {
	if m.search == "" {
		m.statusf("no search yet (/)")
		return
	}
	rs := m.rows()
	for step := 1; step <= len(rs); step++ {
		i := ((m.cursor+dir*step)%len(rs) + len(rs)) % len(rs)
		if col, _, ok := m.match(rs[i], m.search); ok {
			if col >= 0 {
				m.col = col
			}
			m.cursor = i
			m.clamp()
			return
		}
	}
	m.statusf("not found: %s", m.search)
}

// submitCommand runs a ":" command and reports whether the TUI should quit.
func (m *Model) submitCommand() bool {
	c := strings.TrimSpace(m.input.Value())
	m.closeInput()
	switch c {
	case "":
	case "w":
		m.write()
	case "q", "g", "JJ", "wq", "x":
		return m.writeAndQuit()
	case "q!":
		return true
	default:
		line, err := strconv.Atoi(c)
		if err != nil {
			m.errorf("not a command: %s", c)
			return false
		}
		m.cursor = line - 1
		m.clamp()
	}
	return false
}

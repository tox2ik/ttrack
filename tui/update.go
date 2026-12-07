package tui

import (
	"bytes"
	"strings"

	"github.com/tox2ik/ttrack/model"
	"github.com/tox2ik/ttrack/ttio"
)

const (
	promptAt   = "at: "
	promptNote = "What was this for? "
)

// Update handles one key and reports whether the TUI should quit.
func (m *Model) Update(k Key) (quit bool) {
	if m.mode != modeList {
		return m.updateInput(k)
	}
	if k.Paste { // pasted text is never taken as commands
		return false
	}
	return m.updateList(k)
}

func (m *Model) updateList(k Key) bool {
	key := k.Name
	if key != "q" && key != "ctrl+c" {
		m.quitArmed = false
	}
	switch key {
	case "q", "ctrl+c":
		if len(m.marked) > 0 && !m.quitArmed {
			m.quitArmed = true
			m.statusf("%d records marked for deletion: w writes them, q again discards them", len(m.marked))
			return false
		}
		return true
	case "j", "down":
		m.cursor++
	case "k", "up":
		m.cursor--
	case "pgdown", "ctrl+d":
		m.cursor += max(1, m.listHeight()-1)
	case "pgup", "ctrl+u":
		m.cursor -= max(1, m.listHeight()-1)
	case "g", "home":
		m.cursor = 0
	case "G", "end":
		m.cursor = len(m.rows()) - 1
	case "enter":
		a := m.args
		a.Stamp = m.now()
		m.stamp(a)
	case "a":
		m.ask(modeAt, promptAt, "")
	case "l", "n":
		m.askNote()
	case "d":
		m.toggleMark()
	case "w":
		m.writeDeletions()
	case "s":
		m.swap()
	case "alt+enter", "i":
		m.details()
	case "v":
		m.pres = (m.pres + 1) % len(presentations)
	case "c":
		m.showStatus = !m.showStatus
	case "ctrl+l":
		m.clearScreen = true
	}
	m.clamp()
	return false
}

func (m *Model) updateInput(k Key) bool {
	switch k.Name {
	case "esc", "ctrl+c":
		m.closeInput()
		m.quitOnNote = false
		m.statusf("cancelled")
		return false
	case "enter":
		if m.mode == modeAt {
			m.submitAt()
			return false
		}
		return m.submitNote() && m.quitOnNote
	}
	m.input.handle(k)
	return false
}

func (m *Model) ask(md mode, prompt, value string) {
	m.mode = md
	m.input.prompt = prompt
	m.input.placeholder = ""
	if md == modeAt {
		m.input.placeholder = "hh:mm, yyyy-mm-dd hh:mm or -10m"
	}
	m.input.SetValue(value)
	m.clamp()
}

func (m *Model) closeInput() {
	m.mode = modeList
	m.input.SetValue("")
	m.clamp()
}

func (m *Model) submitAt() {
	t, err := ttio.ParseDate(m.input.Value())
	if err != nil {
		m.errorf("%v", err)
		return
	}
	m.closeInput()
	a := m.args
	a.Stamp = t
	m.stamp(a)
}

// stamp appends an in or out record at a.Stamp and moves to the last row.
func (m *Model) stamp(a model.Arguments) {
	var w bytes.Buffer
	err := safe(func() error {
		_, err := ttio.AddStamp(a, &w)
		return err
	})
	if err != nil {
		m.errorf("%v", err)
		return
	}
	m.statusf("%s", strings.TrimSpace(w.String()))
	m.reload()
	m.cursor = len(m.rows()) - 1
}

func (m *Model) askNote() {
	if _, ok := presentations[m.pres].(presSessions); !ok {
		m.statusf("notes are made in the sessions view (v)")
		return
	}
	r, ok := m.selected()
	if !ok {
		m.statusf("no session to note yet")
		return
	}
	m.noteFor = m.stamps.Items[r.tuple]
	m.ask(modeNote, promptNote, m.noteFor.Note())
}

// submitNote writes the note and reports whether it is saved (or was
// already the note), false on an error.
func (m *Model) submitNote() bool {
	text := ttio.CleanNote(m.input.Value())
	t := m.noteFor
	m.closeInput()
	if text == t.Note() && (t.Out.Note == text || !t.Out.IsValid()) {
		m.statusf("note unchanged")
		return true
	}
	if err := ttio.SetNote(m.args, t, text); err != nil {
		m.errorf("%v", err)
		return false
	}
	m.reload()
	if text == "" {
		m.statusf("note cleared: %s", ttio.FormatNote(t, ""))
	} else {
		m.statusf("noted: %s", ttio.FormatNote(t, text))
	}
	return true
}

// toggleMark marks the records of the selected row for deletion, or unmarks
// them when they are all marked already.
func (m *Model) toggleMark() {
	r, ok := m.selected()
	if !ok || len(r.recs) == 0 {
		m.statusf("nothing to delete here (sessions and records views)")
		return
	}
	all := true
	for _, rec := range r.recs {
		all = all && m.marked[rec]
	}
	for _, rec := range r.recs {
		if all {
			delete(m.marked, rec)
		} else {
			m.marked[rec] = true
		}
	}
}

func (m *Model) writeDeletions() {
	if len(m.marked) == 0 {
		m.statusf("nothing marked for deletion (d)")
		return
	}
	n := 0
	for rec := range m.marked {
		err := safe(func() error { return ttio.RemoveFileRecord(m.args, rec) })
		if err != nil {
			m.errorf("remove %s: %v", rec, err)
			continue
		}
		delete(m.marked, rec)
		n++
	}
	m.statusf("removed %d records", n)
	m.reload()
}

// swap exchanges in and out of the selected session on screen only.
func (m *Model) swap() {
	r, ok := m.selected()
	if !ok || r.tuple < 0 {
		m.statusf("nothing to swap here")
		return
	}
	m.stamps.Items[r.tuple].Swap()
	m.statusf("swapped in/out on screen (not written)")
}

func (m *Model) details() {
	r, ok := m.selected()
	if !ok || r.tuple < 0 {
		return
	}
	t := m.stamps.Items[r.tuple]
	m.statusf("%s", ttio.FormatNote(t, t.Note()))
}

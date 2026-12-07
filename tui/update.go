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
	if k.Name == "f1" && !m.help {
		m.help = true
		return false
	}
	if m.help {
		return m.helpKey(k)
	}
	if m.mode == modeSearch {
		m.searchKey(k)
		return false
	}
	if m.mode != modeList {
		return m.updateInput(k)
	}
	if k.Paste { // pasted text is never taken as commands
		return false
	}
	if m.swallowed(k) {
		return false
	}
	return m.updateList(k)
}

func (m *Model) updateInput(k Key) bool {
	switch k.Name {
	case "esc":
		if m.mode == modeNote { // save the note and leave
			return m.submitNote() && m.writeAndQuit()
		}
		fallthrough
	case "ctrl+c":
		m.closeInput()
		m.quitOnNote = false
		m.statusf("cancelled")
		return false
	case "enter":
		switch m.mode {
		case modeAt:
			m.submitAt()
		case modeCell:
			m.submitCell()
		case modeCommand:
			return m.submitCommand()
		default:
			return m.submitNote() && m.quitOnNote
		}
		return false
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
	m.appending = false
	m.ask(modeNote, "", m.noteFor.Note())
	m.input.placeholder = strings.TrimSpace(promptNote)
}

// submitNote saves the typed note and remembers appended text for ".".
func (m *Model) submitNote() bool {
	text := ttio.CleanNote(m.input.Value())
	t := m.noteFor
	m.closeInput()
	old := t.Note()
	if !m.saveNote(t, text) {
		return false
	}
	switch {
	case text == old:
	case m.appending && strings.HasPrefix(text, old):
		add := text[len(old):] // as typed, with its leading space
		if old == "" {
			add = " " + add
		}
		m.repeat = func(int) { m.appendNote(add) }
	default: // another kind of change: nothing to repeat
		m.repeat = nil
	}
	return true
}

// appendNote adds text to the note of the selected session.
func (m *Model) appendNote(add string) {
	if m.askNote(); m.mode != modeNote {
		return
	}
	m.closeInput()
	m.saveNote(m.noteFor, ttio.CleanNote(m.noteFor.Note()+add))
}

// saveNote writes the note and reports whether it is saved (or was already
// the note), false on an error.
func (m *Model) saveNote(t model.Tuple, text string) bool {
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

func (m *Model) writeDeletions() {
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
	m.undo = nil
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

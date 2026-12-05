package tui

import (
	"bytes"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"genja.org/ttrack/model"
	"genja.org/ttrack/ttio"
)

const (
	promptAt   = "at: "
	promptNote = "What was this for? "
)

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.input.Width = m.width - len(promptNote) - 2
		m.clamp()
		return m, nil
	case tea.KeyMsg:
		if msg.Paste { // pasted text is never taken as commands
			if m.mode == modeList {
				return m, nil
			}
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}
		// Fast typing or a paste arrives as one message with several runes;
		// handle them one by one so "l" + text opens the input first.
		if msg.Type == tea.KeyRunes && len(msg.Runes) > 1 {
			var cmds []tea.Cmd
			for _, r := range msg.Runes {
				one := msg
				one.Runes = []rune{r}
				_, cmd := m.Update(one)
				cmds = append(cmds, cmd)
			}
			return m, tea.Sequence(cmds...)
		}
		if m.mode != modeList {
			return m.updateInput(msg)
		}
		return m.updateList(msg)
	}
	if m.mode != modeList {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key != "q" && key != "ctrl+c" {
		m.quitArmed = false
	}
	switch key {
	case "q", "ctrl+c":
		if len(m.marked) > 0 && !m.quitArmed {
			m.quitArmed = true
			m.statusf("%d records marked for deletion: w writes them, q again discards them", len(m.marked))
			return m, nil
		}
		return m, tea.Quit
	case "j", "down":
		m.cursor++
	case "k", "up":
		m.cursor--
	case "g", "home":
		m.cursor = 0
	case "G", "end":
		m.cursor = len(m.rows()) - 1
	case "enter":
		a := m.args
		a.Stamp = m.now()
		m.stamp(a)
	case "a":
		return m, m.ask(modeAt, promptAt, "")
	case "l", "n":
		return m, m.askNote()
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
		m.clamp()
		return m, tea.ClearScreen
	}
	m.clamp()
	return m, nil
}

func (m *Model) updateInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "ctrl+c":
		m.closeInput()
		m.statusf("cancelled")
		return m, nil
	case "enter":
		if m.mode == modeAt {
			m.submitAt()
		} else {
			m.submitNote()
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *Model) ask(md mode, prompt, value string) tea.Cmd {
	m.mode = md
	m.input.Prompt = prompt
	m.input.Placeholder = ""
	if md == modeAt {
		m.input.Placeholder = "hh:mm or yyyy-mm-dd hh:mm"
	}
	m.input.SetValue(value)
	m.input.CursorEnd()
	m.clamp()
	return m.input.Focus()
}

func (m *Model) closeInput() {
	m.mode = modeList
	m.input.Blur()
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

func (m *Model) askNote() tea.Cmd {
	if _, ok := presentations[m.pres].(presSessions); !ok {
		m.statusf("notes are made in the sessions view (v)")
		return nil
	}
	r, ok := m.selected()
	if !ok {
		m.statusf("no session to note yet")
		return nil
	}
	m.noteFor = m.stamps.Items[r.tuple]
	return m.ask(modeNote, promptNote, m.notes[m.noteFor.In.Stamp])
}

func (m *Model) submitNote() {
	text := ttio.CleanNote(m.input.Value())
	t := m.noteFor
	m.closeInput()
	if text == m.notes[t.In.Stamp] {
		m.statusf("note unchanged")
		return
	}
	if err := ttio.AppendNote(m.args, t, text); err != nil {
		m.errorf("%v", err)
		return
	}
	m.reload()
	if text == "" {
		m.statusf("note cleared: %s", ttio.FormatNote(t, ""))
	} else {
		m.statusf("noted: %s", ttio.FormatNote(t, text))
	}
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
	m.statusf("%s", ttio.FormatNote(t, m.notes[t.In.Stamp]))
}

package tui

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"genja.org/ttrack/model"
	"genja.org/ttrack/ttio"
)

type mode int

const (
	modeList mode = iota
	modeAt        // asking for a date-time to stamp at
	modeNote      // asking for the note of a session
)

const maxStatus = 50

// Model is the TUI state: Update takes keys, View draws.
type Model struct {
	args model.Arguments // Stamp picks the month shown; never changed
	now  func() time.Time

	stamps model.Tuples
	notes  map[int64]string      // in-stamp -> note
	marked map[model.Record]bool // records marked for deletion

	pres   int // index into presentations
	cursor int // selected row
	offset int // first row shown

	width, height int

	mode    mode
	input   lineInput
	noteFor model.Tuple

	status      []string
	showStatus  bool
	quitArmed   bool // q pressed once with unwritten deletions
	clearScreen bool // ctrl+l: the loop clears the screen before the next draw
}

// New loads the month of args.Stamp (now when zero) with the cursor on the
// last row.
func New(args model.Arguments) *Model {
	if args.Stamp.IsZero() {
		args.Stamp = time.Now()
	}
	args.Mark = ""
	args.InStamp = ""
	m := &Model{
		args:       args,
		now:        time.Now,
		marked:     map[model.Record]bool{},
		input:      lineInput{limit: 300},
		showStatus: true,
	}
	m.reload()
	m.cursor = len(m.rows()) - 1
	m.clamp()
	return m
}

// Resize sets the window size; 0 means unknown (no scrolling, no cutting).
func (m *Model) Resize(w, h int) {
	m.width, m.height = w, h
	m.clamp()
}

// reload reads the records and notes again.
func (m *Model) reload() {
	var ew bytes.Buffer
	_, tuples, err := ttio.ParseRecords(m.args, &ew)
	if err != nil {
		m.errorf("%v", err)
	}
	m.stamps = tuples
	for _, l := range strings.Split(ew.String(), "\n") {
		if l != "" && l != "file contains unfinished stamps" {
			m.statusf("%s", l)
		}
	}
	notes, err := ttio.ReadNotes(m.args)
	if err != nil {
		m.errorf("%v", err)
	}
	m.notes = notes
	m.clamp()
}

func (m *Model) rows() []row { return presentations[m.pres].rows(m) }

// clamp keeps the cursor on a row (0 when there are none) and in the window.
func (m *Model) clamp() {
	n := len(m.rows())
	if m.cursor >= n {
		m.cursor = n - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	h := m.listHeight()
	if h <= 0 {
		m.offset = 0
		return
	}
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+h {
		m.offset = m.cursor - h + 1
	}
	if m.offset > n-h {
		m.offset = n - h
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

// selected is the row under the cursor, ok is false for an empty list.
func (m *Model) selected() (row, bool) {
	rs := m.rows()
	if m.cursor < 0 || m.cursor >= len(rs) {
		return row{}, false
	}
	return rs[m.cursor], true
}

func (m *Model) statusf(f string, a ...interface{}) {
	m.status = append(m.status, fmt.Sprintf(f, a...))
	if len(m.status) > maxStatus {
		m.status = m.status[len(m.status)-maxStatus:]
	}
}

func (m *Model) errorf(f string, a ...interface{}) { m.statusf("error: "+f, a...) }

// safe runs f and turns a panic (ttio still uses glue.Die) into an error.
func safe(f func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	return f()
}

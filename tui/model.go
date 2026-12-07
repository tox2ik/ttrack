package tui

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/tox2ik/ttrack/model"
	"github.com/tox2ik/ttrack/ttio"
)

type mode int

const (
	modeList    mode = iota
	modeAt           // asking for a date-time to stamp at
	modeNote         // asking for the note of a session
	modeSearch       // "/"
	modeCommand      // ":"
	modeCell         // typing a date or time in its cell
)

const maxStatus = 50

// Model is the TUI state: Update takes keys, View draws.
type Model struct {
	args model.Arguments // Stamp picks the month shown; never changed
	now  func() time.Time

	stamps  model.Tuples
	marked  map[model.Record]bool // records marked for deletion
	undo    []func()              // takes back one dd or cell change, for u
	edits   map[recID]ttio.Retime // unwritten time changes
	col     int                   // highlighted cell: colDate, colIn, colOut
	cellFor int                   // session of the cell being typed

	count   int    // typed before a command, 0 when none
	pending string // first key of gg, dd, cc, ZZ, ZQ

	// repeat does the last delete or append again, for "."; count is the typed
	// one, 0 when none
	repeat    func(count int)
	appending bool   // the note input was opened at its end (e a A)
	search    string // last "/" text, for n and N

	searchFrom int    // cursor before "/", for esc
	typeahead  []rune // rest of the word after an early pick
	swallow    bool
	help       bool // "?" or F1

	pres   int // index into presentations
	cursor int // selected row
	offset int // first row shown

	width, height int

	mode       mode
	input      lineInput
	noteFor    model.Tuple
	quitOnNote bool // opened by RunNote: saving the note quits

	status      []string
	showStatus  bool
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
		edits:      map[recID]ttio.Retime{},
		input:      lineInput{limit: 300},
		showStatus: true,
	}
	m.reload()
	m.cursor = len(m.rows()) - 1
	m.clamp()
	return m
}

// NewNote is New with the cursor on session t (the last one when t is not
// in the month) and the note input open; saving the note quits.
func NewNote(args model.Arguments, t model.Tuple) *Model {
	if args.Stamp.IsZero() && t.In.Stamp > 0 {
		args.Stamp = time.Unix(t.In.Stamp, 0)
	}
	m := New(args)
	for i, s := range m.stamps.Items {
		if s.In.Equals(t.In) {
			m.cursor = i
		}
	}
	m.clamp()
	m.quitOnNote = true
	m.askNote()
	return m
}

// Resize sets the window size; 0 means unknown (no scrolling, no cutting).
func (m *Model) Resize(w, h int) {
	m.width, m.height = w, h
	m.clamp()
}

// reload reads the records (and with them the notes) again.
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
	m.clamp()
}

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

package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/tox2ik/ttrack/model"
	"github.com/tox2ik/ttrack/ttio"
)

// The sessions view has three editable cells per row. Changes to them are
// kept here until they are written (:w, w or quitting).

const (
	colDate = iota
	colIn
	colOut
	columns
)

// cellSpan is where each cell sits in a drawn session row.
var cellSpan = [columns][2]int{{3, 13}, {16, 21}, {24, 29}}

const (
	dayLayout    = "2006-01-02"
	recordLayout = "2006-01-02 15:04:05"
)

type recID struct {
	mark  string
	stamp int64
}

func idOf(r model.Record) recID { return recID{r.Mark, r.Stamp} }

// edited is r with its pending time change.
func (m *Model) edited(r model.Record) model.Record {
	c, ok := m.edits[idOf(r)]
	if !ok || !r.IsValid() {
		return r
	}
	r.Day = c.To.Format(dayLayout)
	r.Time = c.To.Format("15:04:05")
	r.Stamp = c.To.Unix()
	return r
}

func (m *Model) isEdited(r model.Record) bool {
	_, ok := m.edits[idOf(r)]
	return ok && r.IsValid()
}

// shown is the month as it will be once the pending changes are written.
func (m *Model) shown() model.Tuples {
	out := model.Tuples{Items: make([]model.Tuple, len(m.stamps.Items))}
	for i, t := range m.stamps.Items {
		if m.isEdited(t.In) || m.isEdited(t.Out) {
			t.In, t.Out = m.edited(t.In), m.edited(t.Out)
			t.Day = t.In.Day
			if t.Out.IsValid() {
				t.Seconds = t.Out.Stamp - t.In.Stamp
			} else {
				t.Seconds = m.now().Unix() - t.In.Stamp
			}
		}
		out.Items[i] = t
	}
	return out
}

func recordTime(r model.Record) (time.Time, error) {
	return time.ParseInLocation(recordLayout, r.Day+" "+r.Time, time.Local)
}

// cell is the session under the cursor, when cells can be edited there.
func (m *Model) cell() (int, bool) {
	if _, ok := presentations[m.pres].(presSessions); !ok {
		m.statusf("cells are edited in the sessions view (v)")
		return 0, false
	}
	r, ok := m.selected()
	if !ok {
		return 0, false
	}
	if m.col == colOut && !m.stamps.Items[r.tuple].Out.IsValid() {
		m.statusf("no out time yet: o stamps out")
		return 0, false
	}
	return r.tuple, true
}

// addMonths is t moved by n months, staying on the last day of a shorter
// month (Jan 31 + 1 is Feb 28).
func addMonths(t time.Time, n int) time.Time {
	first := time.Date(t.Year(), t.Month()+time.Month(n), 1, t.Hour(), t.Minute(), t.Second(), 0, t.Location())
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(t.Day(), last)-1)
}

// step is ctrl+a / ctrl+x: add n to the highlighted cell, in days or minutes,
// or with big in months or hours.
func (m *Model) step(n int, big bool) {
	i, ok := m.cell()
	if !ok {
		return
	}
	t := m.stamps.Items[i]
	r := m.edited(t.In)
	if m.col == colOut {
		r = m.edited(t.Out)
	}
	when, err := recordTime(r)
	if err != nil {
		m.errorf("%v", err)
		return
	}
	switch {
	case m.col == colDate && big:
		m.moveDate(t, addMonths(when, n))
	case m.col == colDate:
		m.moveDate(t, when.AddDate(0, 0, n))
	case big:
		m.setTime(t, m.col, when.Add(time.Duration(n)*time.Hour))
	default:
		m.setTime(t, m.col, when.Add(time.Duration(n)*time.Minute))
	}
}

// setTime changes the in or out time of session t.
func (m *Model) setTime(t model.Tuple, col int, to time.Time) bool {
	rec, other := t.In, t.Out
	if col == colOut {
		rec, other = t.Out, t.In
	}
	if other.IsValid() {
		o, err := recordTime(m.edited(other))
		if err == nil && (col == colIn && to.After(o) || col == colOut && to.Before(o)) {
			m.errorf("in would be after out")
			return false
		}
	}
	m.change(ttio.Retime{Rec: rec, To: to})
	return true
}

// moveDate puts the whole session on the day of in: the out time keeps its
// distance in days.
func (m *Model) moveDate(t model.Tuple, in time.Time) {
	old, err := recordTime(m.edited(t.In))
	if err != nil {
		m.errorf("%v", err)
		return
	}
	changes := []ttio.Retime{{Rec: t.In, To: in}}
	if t.Out.IsValid() {
		out, err := recordTime(m.edited(t.Out))
		if err != nil {
			m.errorf("%v", err)
			return
		}
		days := int(dayStart(in).Sub(dayStart(old)).Round(24*time.Hour) / (24 * time.Hour))
		changes = append(changes, ttio.Retime{Rec: t.Out, To: out.AddDate(0, 0, days)})
	}
	m.change(changes...)
}

func dayStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// change records pending time changes as one step for u.
func (m *Model) change(changes ...ttio.Retime) {
	before := map[recID]*ttio.Retime{}
	for _, c := range changes {
		id := idOf(c.Rec)
		if old, ok := m.edits[id]; ok {
			before[id] = &old
		} else {
			before[id] = nil
		}
		if was, err := recordTime(c.Rec); err == nil && was.Equal(c.To) {
			delete(m.edits, id)
		} else {
			m.edits[id] = c
		}
	}
	m.undo = append(m.undo, func() {
		for id, old := range before {
			if old == nil {
				delete(m.edits, id)
			} else {
				m.edits[id] = *old
			}
		}
	})
}

// editCell is enter: type the highlighted cell.
func (m *Model) editCell() {
	i, ok := m.cell()
	if !ok {
		return
	}
	t := m.shown().Items[i]
	value := t.In.Day
	switch m.col {
	case colIn:
		value = fmt.Sprintf("%.5s", t.In.Time)
	case colOut:
		value = fmt.Sprintf("%.5s", t.Out.Time)
	}
	m.cellFor = i
	m.ask(modeCell, "", value)
}

// submitCell takes a yyyy-mm-dd date or an hh:mm[:ss] time.
func (m *Model) submitCell() {
	t := m.stamps.Items[m.cellFor]
	r := m.edited(t.In)
	if m.col == colOut {
		r = m.edited(t.Out)
	}
	old, err := recordTime(r)
	if err != nil {
		m.errorf("%v", err)
		return
	}
	s := strings.TrimSpace(m.input.Value())
	if m.col == colDate {
		d, err := time.ParseInLocation(dayLayout, s, time.Local)
		if err != nil {
			m.errorf("not a date (yyyy-mm-dd): %s", s)
			return
		}
		m.closeInput()
		m.moveDate(t, time.Date(d.Year(), d.Month(), d.Day(), old.Hour(), old.Minute(), old.Second(), 0, time.Local))
		return
	}
	c, err := time.Parse("15:04:05", s)
	if err != nil {
		if c, err = time.Parse("15:04", s); err != nil {
			m.errorf("not a time (hh:mm): %s", s)
			return
		}
		if s == old.Format("15:04") { // untouched: keep the seconds
			m.closeInput()
			return
		}
	}
	if m.setTime(t, m.col, time.Date(old.Year(), old.Month(), old.Day(), c.Hour(), c.Minute(), c.Second(), 0, time.Local)) {
		m.closeInput()
	}
}

// writeTimes writes the pending time changes.
func (m *Model) writeTimes() {
	if len(m.edits) == 0 {
		return
	}
	changes := make([]ttio.Retime, 0, len(m.edits))
	for _, c := range m.edits {
		changes = append(changes, c)
	}
	if err := ttio.SetTimes(m.args, changes); err != nil {
		m.errorf("%v", err)
		return
	}
	m.statusf("changed %d records", len(changes))
	m.edits = map[recID]ttio.Retime{}
	m.undo = nil
	m.reload()
}

// pending is the number of records with unwritten changes.
func (m *Model) unwritten() int { return len(m.marked) + len(m.edits) }

// write saves deletions first, then time changes of what is left.
func (m *Model) write() {
	if m.unwritten() == 0 {
		m.statusf("nothing to write")
		return
	}
	if len(m.marked) > 0 {
		for rec := range m.marked {
			delete(m.edits, idOf(rec))
		}
		m.writeDeletions()
	}
	m.writeTimes()
}

// writeAndQuit writes the pending changes and reports whether the TUI may
// quit: not when one of them could not be written.
func (m *Model) writeAndQuit() bool {
	if m.unwritten() > 0 {
		m.write()
	}
	return m.unwritten() == 0
}

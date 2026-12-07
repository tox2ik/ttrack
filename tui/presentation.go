package tui

import (
	"fmt"
	"strings"

	"github.com/tox2ik/ttrack/model"
)

// row is one selectable line of a presentation.
type row struct {
	text  string
	note  string         // sessions only
	recs  []model.Record // records that `d` marks
	tuple int            // index into Model.stamps.Items, -1 when none
}

// presentation is one way to list the month, cycled with `v`.
type presentation interface {
	name() string
	rows(m *Model) []row
	footer(m *Model) []string
}

type (
	presSessions struct{}
	presPerDay   struct{}
	presRecords  struct{}
)

var presentations = []presentation{presSessions{}, presPerDay{}, presRecords{}}

func (presSessions) name() string { return "sessions" }
func (presPerDay) name() string   { return "hours per day" }
func (presRecords) name() string  { return "records" }

func validRecs(rr ...model.Record) []model.Record {
	var out []model.Record
	for _, r := range rr {
		if r.IsValid() {
			r.Note = "" // identity only, so a mark outlives a new note
			out = append(out, r)
		}
	}
	return out
}

func (presSessions) rows(m *Model) []row {
	rs := make([]row, 0, len(m.stamps.Items))
	shown := m.shown()
	for i, t := range m.stamps.Items {
		rs = append(rs, row{
			text:  strings.TrimSuffix(shown.Items[i].FormatHuman(), "\n"),
			note:  t.Note(),
			recs:  validRecs(t.In, t.Out),
			tuple: i,
		})
	}
	return rs
}

func (presSessions) footer(m *Model) []string {
	return []string{
		fmt.Sprintf("%19s   total: %s", " ", m.shown().HoursH()),
		fmt.Sprintf("%19s average: %s", " ", m.shown().HoursAverageH()),
	}
}

func (presPerDay) rows(m *Model) []row {
	days, secs := m.shown().SecondsPerDay()
	rs := make([]row, 0, len(days))
	for _, d := range days {
		rs = append(rs, row{text: fmt.Sprintf("%10s %5.2f", d, float32(secs[d])/3600), tuple: -1})
	}
	return rs
}

func (presPerDay) footer(m *Model) []string {
	days, _ := m.shown().SecondsPerDay()
	avg := float32(0)
	if len(days) > 0 {
		avg = m.shown().Hours() / float32(len(days))
	}
	return []string{
		fmt.Sprintf("    total: %5.2f", m.shown().Hours()),
		fmt.Sprintf("  average: %5.2f", avg),
	}
}

func (presRecords) rows(m *Model) []row {
	var rs []row
	for i, t := range m.stamps.Items {
		for _, r := range validRecs(t.In, t.Out) {
			rs = append(rs, row{
				text:  strings.TrimSuffix(m.edited(r).FormatText(), "\n"),
				recs:  validRecs(r),
				tuple: i,
			})
		}
	}
	return rs
}

func (presRecords) footer(m *Model) []string { return nil }

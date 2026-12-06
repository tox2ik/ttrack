package model

import (
	"bytes"
	"reflect"
	"testing"
)

func session(secs int64, inNote, outNote string) Tuple {
	return Tuple{
		Day:     "2026-12-05",
		Seconds: secs,
		In:      Record{Mark: "in", Day: "2026-12-05", Time: "09:00:00", Stamp: 1000, Note: inNote},
		Out:     Record{Mark: "out", Day: "2026-12-05", Time: "10:00:00", Stamp: 1000 + secs, Note: outNote},
	}
}

func TestTupleNote(t *testing.T) {
	if n := session(60, "in", "out").Note(); n != "out" {
		t.Errorf("out note wins: %q", n)
	}
	if n := session(60, "in", "").Note(); n != "in" {
		t.Errorf("in note when out has none: %q", n)
	}
	open := session(60, "started", "")
	open.Out = Record{Mark: "out", Time: " ... "}
	if n := open.Note(); n != "started" {
		t.Errorf("open session: %q", n)
	}
}

func TestFormatTextWithNote(t *testing.T) {
	r := Record{Mark: "out", Day: "2026-12-05", Time: "18:31:48", Stamp: 1796491908, Note: "fix @ttrack"}
	if got := r.FormatText(); got != "out: 2026-12-05 18:31:48 1796491908 fix @ttrack\n" {
		t.Errorf("%q", got)
	}
	r.Note = ""
	if got := r.FormatText(); got != "out: 2026-12-05 18:31:48 1796491908\n" {
		t.Errorf("%q", got)
	}
}

func TestParseTags(t *testing.T) {
	p, tg := ParseTags("review @acme/invoices and @ops, #meeting #Remote. mail a@b # @ @acme/invoices")
	if !reflect.DeepEqual(p, []string{"acme/invoices", "ops"}) {
		t.Errorf("projects %q", p)
	}
	if !reflect.DeepEqual(tg, []string{"meeting", "remote"}) {
		t.Errorf("tags %q", tg)
	}
}

func TestIsFilterWord(t *testing.T) {
	for w, want := range map[string]bool{
		"@ttrack": true, "#debug": true, "tag:x": true, "TAG:x": true,
		"@": false, "#": false, "tag:": false, "dec": false, "12:30": false,
	} {
		if IsFilterWord(w) != want {
			t.Errorf("%q: want %v", w, want)
		}
	}
}

func TestFilter(t *testing.T) {
	tt := Tuples{Items: []Tuple{
		session(3600, "", "fix @ttrack #debug"),
		session(1800, "", "tests @ttrack/tests"),
		session(900, "", "mail @acme"),
		session(600, "@ttrackish", ""),
	}}
	count := func(f ...string) int { return len(tt.Filter(f).Items) }
	cases := []struct {
		f    []string
		want int
	}{
		{nil, 4},
		{[]string{"@ttrack"}, 2},
		{[]string{"@ttrack/tests"}, 1},
		{[]string{"@TTRACK"}, 2},
		{[]string{"#debug"}, 1},
		{[]string{"tag:debug"}, 1},
		{[]string{"@ttrack", "#debug"}, 1},
		{[]string{"@nope"}, 0},
	}
	for _, c := range cases {
		if got := count(c.f...); got != c.want {
			t.Errorf("%q: %d sessions, want %d", c.f, got, c.want)
		}
	}
}

func TestHoursPerTag(t *testing.T) {
	tt := Tuples{Items: []Tuple{
		session(3600, "", "fix @ttrack #debug"),
		session(1800, "", "tests @ttrack/tests @ttrack"),
		session(900, "", "mail"),
		session(0, "", "@zero"),
	}}
	var b bytes.Buffer
	if err := tt.ReportTags(&b); err != nil {
		t.Fatal(err)
	}
	want := "" +
		"@ttrack         1.50\n" +
		"@ttrack/tests   0.50\n" +
		"#debug          1.00\n" +
		"(none)          0.25\n"
	if b.String() != want {
		t.Errorf("got\n%s\nwant\n%s", b.String(), want)
	}
}

func TestLastClosed(t *testing.T) {
	open := session(60, "", "")
	open.Out = Record{Mark: "out", Time: " ... "}
	tt := Tuples{Items: []Tuple{session(60, "", "first"), open}}
	if s, ok := tt.LastClosed(); !ok || s.Note() != "first" {
		t.Errorf("LastClosed %v %v", s, ok)
	}
	if _, ok := (Tuples{}).LastClosed(); ok {
		t.Errorf("no sessions")
	}
}
